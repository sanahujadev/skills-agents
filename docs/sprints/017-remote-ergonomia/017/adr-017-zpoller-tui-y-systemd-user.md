# ADR-017 — Asistente de `remote.conf` y Fachada `zpoller` (`systemd --user` + `journald`)

| Campo | Valor |
|---|---|
| **ID** | ADR-017 |
| **Título** | Asistente de `remote.conf` y Fachada `zpoller` (`systemd --user` + `journald`) |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-11 |
| **PDR de origen** | [`pdr-017-zpoller-tui-y-systemd-user.md`](pdr-017-zpoller-tui-y-systemd-user.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2`, `aprobado limpio`); [`../../008-workflow-remoto/010/adr-010-arquitecto-remoto-y-multirepo.md`](../../008-workflow-remoto/010/adr-010-arquitecto-remoto-y-multirepo.md) (`remote/lib.sh`, `remote/poller.sh`), sin cambios |

---

## 1. Contexto

El PDR Funcional [`pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2`, `aprobado limpio`) promueve `R-003` y los timers de `R-001` para eliminar la edición manual de `remote.conf` y la operación manual de ticks/units del flujo remoto. El PDR Técnico [`pdr-017-zpoller-tui-y-systemd-user.md`](pdr-017-zpoller-tui-y-systemd-user.md) (`v1`, `aprobado`) diseña la fachada Bash `remote/zpoller.sh` sobre `remote/lib.sh`, `systemd --user` y `journald`.

---

## 2. Decisión

Se incorpora `remote/zpoller.sh` en Bash `5+` puro (sin dependencias externas y sin tocar `remote/lib.sh`, `remote/poller.sh`, `install.sh` ni `memory/`) en dos mini-sprints:

- **MS1:** esqueleto CLI, `--help` y subcomando `config` (flujo canónico guiado + modo scriptable con flags de repos/actores/comandos/timeouts/limits, preservación de claves avanzadas, validación con `remote_load_config`, `--validate` sin crear archivo, `--dry-run`, backup `.bak.<ts>.<4hex>` y escritura atómica `0600`) + suite sociable inicial `tests/test_zpoller.sh`.
- **MS2:** subcomandos `init`, `status`, `pause`, `resume`, `run`, `log` y `uninstall` (validación `--every` `30s..24h`, quoting systemd seguro `I1`, `PATH` explícito en `.service`, `systemctl --user show` en `status`, `log --error` capturando `state:blocked`, aviso `linger` sin `sudo`, `uninstall` preservando `remote.conf`) + tests aislados con `MOCK_BIN` en `tests/test_zpoller.sh` + actualización de `README.md`.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- Nuevo `remote/zpoller.sh` (`0755`, Bash puro): `SCRIPT_DIR`/`REPO_ROOT`, `source remote/lib.sh` (única fuente de verdad), dispatcher, `--help` y subcomandos reservados (`init`/`status`/…) → `exit 2` “not implemented”.
- `config`: modo **guiado canónico** (`read` línea a línea, con hook de test `ZPOLLER_FORCE_INTERACTIVE=1`) y **scriptable** (flags `--repos/--trusted-actors/--reviewer-cmd/--engineer-cmd/--architect-cmd/--turn-timeout/--engineer-timeout/--architect-timeout/--max-engineer-runs`; cualquier flag de valor → scriptable, `M3`); `--validate` (solo valida un archivo existente, no crea, `0/1`) y `--dry-run` (construye+valida+imprime, `0/1`) resueltos **antes** de la regla de modo (`I1`); `--validate` + flags de valor → `exit 2`.
- Precarga del archivo existente con `remote_load_config`; preserva las 9 claves avanzadas cuando están presentes y no vacías (`M5`); sugiere `owner/repo` desde `origin` Git (`git@`/`https`/`ssh`, `M4`).
- Validación del candidato en subshell con `remote_load_config`; backup `<config>.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` `0600` (`date`/`od`) y escritura atómica `0600` (temp en el mismo dir + `mv`); `trap` de limpieza; archivo previo corrupto → warning + reconstrucción con backup (`M3`).

### 3.1.2 Cobertura revisada en código
- Evidencia determinista (2026-12-11, MS1-017): `bash -n` OK; `./tests/test_zpoller.sh` **11/11**; `test_remote_poller.sh` 840/840 (baseline); `test_validate_skills` 43/43; `test_triad` 40/40; `test_install.sh` 44/44 (overlay de `script`); `test_install_memory` 83/83; `go test ./...` 9/9 + `go vet` OK.
- Tests sociables `GIVEN/WHEN/THEN/WHY` sobre `remote_load_config` real: help/reservados, creación scriptable `0600`+validación, claves avanzadas + backup (`*.bak.<ts>.<4hex>` `0600`), guiado vía hook, mixto→scriptable, `--validate` headless (válido/faltante/corrupto/+flag→2), `--dry-run` headless sin mutar, valor inválido preserva el archivo (sin backup/temp), errores CLI (`exit 2`, sin TTY), slug Git y reconstrucción de corrupto con backup.
- `MS2` (systemd/journald) y `README` pendientes; `Estado` permanece `en implementación — MS1 registrado` (sin sellar `implementado`).

---

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- Helpers: `systemd_escape_arg` (`\`→`\\`, `"`→`\"`, `%`→`%%`, rechaza newline/CR; `I1`), `build_service_path` (captura `$PATH` + `~/.local/bin`, `~/.local/share/pnpm`, `/usr/local/bin`, `/usr/bin`, `/bin`, dedup y rechazo de newline/quote), `validate_every_interval` (`^[1-9][0-9]*[smh]$`, `30..86400` s), `systemd_user_dir` (override `ZPOLLER_SYSTEMD_DIR`), `write_unit_file` (`mktemp`+`chmod 0644`+`mv`), `systemctl_user_available` (`command -v` + `show-environment`).
- `init [--every] [--config] [--dry-run]`: valida `remote.conf`, `gh`/`gh auth`, `systemctl --user`; genera `skills-remote-poller.{service,timer}` con quoting systemd, `Environment="PATH=..."`, `SyslogIdentifier`, `OnUnitActiveSec=<every>`, `Persistent`, `WantedBy=timers.target`; real → `daemon-reload`+`enable --now`; `--dry-run` → preview + `[WARN]` (no falla) si faltan `gh`/systemd (`M1`); hint `loginctl enable-linger` sin `sudo`.
- `status` (siempre `exit 0`: not-initialized o `systemctl --user show` por propiedad con fallback + resumen `remote.conf`), `pause`/`resume` (`exit 1` sin init; stop/start del `.timer`), `run [--dry-run]` (`poller.sh --dry-run` o `systemctl start .service`; fallback `poller.sh --once` con aviso, propagando exit), `log [-f] [--error] [--since] [-n]` (`journalctl`; `--error` filtra la salida completa conservando `state:blocked`; sin coincidencias → `exit 0`), `uninstall [--dry-run]` (idempotente; `disable --now` + borra units + `daemon-reload`; preserva `remote.conf`).
- `usage()` actualizado; `README.md` aditivo (layout + sección `zpoller` + `test_zpoller.sh` en validación).

### 3.2.2 Cobertura revisada en código
- Evidencia determinista (2026-12-11, MS2-017): `bash -n` OK; `./tests/test_zpoller.sh` **20/20** (11+9); `test_remote_poller` 840/840; `test_validate` 43/43; `test_triad` 40/40; `test_install.sh` 44/44 (overlay de `script`); `test_install_memory` 83/83; `go test ./...` 9/9 + `go vet` OK.
- Tests 100% aislados (`MOCK_BIN` systemctl/journalctl/gh/loginctl, `ZPOLLER_SYSTEMD_DIR`/`HOME` en `mktemp -d`, `run` con stub poller): init+units+linger, ruta con espacios (`I1`), `--every`/prechecks, `--dry-run` con warnings, status sin/con init, pause/resume, run systemd/fallback, `log --error` con `state:blocked` (sin coincidencias `exit 0`), uninstall idempotente preservando `remote.conf`.
- `MS2` es el último mini-sprint de `Sprint 017`: `§7` completo al cerrar; `ADR-017` sellado `implementado`.

---

## 4. Motivo y alternativas descartadas

- **TUI raw-mode para 18 claves:** descartada frente al flujo canónico guiado con preservación de claves avanzadas.
- **Daemon propio + archivo de log en disco:** descartado frente a `systemd --user` + `journald`.
- **Integrar `install.sh --with-remote` en `017`:** pospuesta a `Sprint 018` para mantener `017` 100% aditivo en `remote/`.

---

## 5. Consecuencias

**Positivas:**
- Configuración validada de `remote.conf` en segundos y operación completa del timer sin memorizar flags de `systemctl`/`journalctl`.
- Blindado ante rutas con espacios en units (`I1`) y pérdida de `PATH` en `systemd --user`.

**Restricciones y riesgos:**
- La programación periódica requiere `systemd --user`; `config` y `run --dry-run` siguen disponibles sin él.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/zpoller.sh` | Modificado (`MS1`+`MS2` registrados) — `config` + `init`/`status`/`pause`/`resume`/`run`/`log`/`uninstall` |
| `tests/test_zpoller.sh` | Modificado (`MS1`+`MS2` registrados) — 20 tests sociables aislados con `MOCK_BIN` |
| `README.md` | Modificado (`MS2` registrado) — `zpoller.sh` en layout/Remote Runner y `test_zpoller.sh` en validación |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/zpoller.sh` (`config`) y tests `config` en `tests/test_zpoller.sh` verificados en verde — registrado en `## 3.1`.
- [x] `MS2`: `init`/`status`/`pause`/`resume`/`run`/`log`/`uninstall`, tests con `MOCK_BIN` y `README.md` verificados en verde — registrado en `## 3.2`.
- [x] Cero cambios en `remote/lib.sh`, `remote/poller.sh`, `install.sh` ni `memory/`, y todas las suites del repositorio en verde sin regresiones (`MS1`+`MS2`; `test_install.sh` 44/44 vía overlay de `script`).

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `remote/zpoller.sh` (CLI + `config` guiado/scriptable/validación/backup `0600`) + `tests/test_zpoller.sh` | Código revisado; registrado en ADR (`MS1`) |
| MS2 | `remote/zpoller.sh` (`init`/`status`/`pause`/`resume`/`run`/`log`/`uninstall`) + `tests/test_zpoller.sh` + `README.md` | Código revisado; registrado en ADR (`MS2`) |

---

## 9. Features resueltos en este incremento

`Sprint 017` entrega `remote/zpoller.sh` completo: asistente `config` (guiado/scriptable, validación con `remote_load_config`, claves avanzadas, backup+atómico `0600`, `--validate`/`--dry-run`) y la fachada `systemd --user`/`journald` (`init` con quoting systemd y `PATH` explícito, `status` read-only, `pause`/`resume`, `run` con fallback directo, `log --error` conservando `state:blocked`, `uninstall` idempotente preservando `remote.conf`), 100% aditivo sobre `remote/lib.sh`/`poller.sh` y testable sin `systemd` real. La integración `--with-remote` en `install.sh` queda para `Sprint 018`.

---

## 10. Fuera del incremento actual

- Integración *opt-in* `--with-remote` / `--with-zpoller-alias` en `install.sh` (`Sprint 018`).
- Notificaciones push (`ntfy`) e identidad bot separada (`docs/roadmap.md` `R-001`).

---

## Historial

- **2026-12-11 — `Arquitecto`**: inicialización de `ADR-017` tras sellar `PDR-017` `v1` (`aprobado`); estado `en implementación`.
- **2026-12-11 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (`remote/zpoller.sh`, `tests/test_zpoller.sh`); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–9` e `Historial`. Evidencia: `bash -n` OK, `test_zpoller.sh` 11/11, `test_remote_poller` 840/840, suites repo verdes. I1 (`--validate`/`--dry-run` antes de la regla de modo) y M1–M7 integrados. `MS2`/`README` pendientes; sin sellar `implementado`.
- **2026-12-11 — `Revisor Técnico`**: registro de `MS2` tras `APROBADO para merge` en `git diff --cached` (`remote/zpoller.sh`, `tests/test_zpoller.sh`, `README.md`); anexado `## 3.2`, `§6–9` e `Historial` actualizados y `Estado` sellado `implementado` (último mini-sprint de `Sprint 017`, `§7` completo). Evidencia: `bash -n` OK, `test_zpoller.sh` 20/20, `test_remote_poller` 840/840, suites repo verdes. Quoting systemd (`I1`), `PATH` explícito, `--every`, `show-environment`, `status exit 0`, `log --error` con `state:blocked` y `uninstall` preservando `remote.conf` verificados; tests 100% `MOCK_BIN`.
