# PDR-017 — Asistente de `remote.conf` y Fachada `zpoller` (`systemd --user` + `journald`)

> Propuesta de Decisión de Diseño. Documento previo al ADR-017.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — `I1` y `M1`–`M7` de `.minisprints/pdr-017-review.md` integrados; habilita `ADR-017` y `MS1`–`MS2`)
> Fecha de propuesta: 2026-12-11
> Última iteración: 2026-12-11
> Requerimientos relacionados: [`../pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2`, `aprobado limpio`)

---

## Contexto

El PDR Funcional [`pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2`, `aprobado limpio`) promueve `R-003` (asistente/bootstrap validado de `remote.conf`) y los timers `systemd --user` de `R-001` sobre el motor remoto `remote/lib.sh` + `remote/poller.sh` (`ADR-008`–`010`).

Este `Sprint 017` entrega el script ejecutable **`remote/zpoller.sh`** en Bash `5+` puro (sin dependencias externas adicionales, sin tocar `install.sh` ni `memory/`, `M7`) cubriendo:
1. **`zpoller config`:** asistente guiado en modo canónico (no raw-mode) y modo scriptable para crear, editar y validar `remote.conf` reutilizando `remote_load_config` de `remote/lib.sh` como única fuente de verdad, preservando claves avanzadas, con `--validate`, `--dry-run`, backup `.bak.<ts>.<4hex>` y escritura atómica `0600`.
2. **Fachada operativa sobre `systemd --user` + `journald` (`init`, `status`, `pause`, `resume`, `run`, `log`, `uninstall`):** gestión completa de `skills-remote-poller.{service,timer}` con quoting seguro de rutas en systemd (`I1`), captura explícita de `PATH` en el `.service`, validación estricta de `--every`, `status` limpio sin `init`, contrato de logging para `log --error` (`M4`), y suite sociable 100% aislada con `MOCK_BIN` (`tests/test_zpoller.sh`).

---

## Decisión propuesta

1. **Script autocontenido `remote/zpoller.sh` (`chmod 0755`) reutilizando `remote/lib.sh`:** hace `source` de `remote/lib.sh` (resuelto relativamente a `BASH_SOURCE[0]`) para validar cualquier `remote.conf` con `remote_load_config` antes de escribir o inicializar `systemd --user`. Nunca duplica reglas de parsing ni de rangos.
2. **Asistente `zpoller config` en modo canónico guiado + modo scriptable (`M1`, `M2`, `M3`, `M6`):**
   - **Regla de modo (`M3`):** si se pasa **cualquier flag de valor** (`--repos`, `--trusted-actors`, `--reviewer-cmd`, `--engineer-cmd`, `--architect-cmd`, `--turn-timeout`, `--engineer-timeout`, `--architect-timeout`, `--max-engineer-runs`), opera en **modo puramente scriptable** (sin prompts, aplicando defaults o valores previos del archivo para claves no pasadas); si no se pasa ningún flag de valor y hay TTY, opera en **modo canónico guiado**; si no hay TTY ni flags de valor (y no es `--validate`), falla con error claro (`exit 2`).
   - En modo guiado: precarga valores actuales (si el archivo ya existe) o defaults de `remote/lib.sh` (sugiriendo el slug del repo Git actual si existe `origin`), pregunta campo a campo las claves principales y **preserva intactas** las claves avanzadas ya presentes (`AGENT_SANDBOX_CMD`, `AGENT_ENV_ALLOWLIST`, `AGENT_CONFIG_SEED`, `*_SKILL_DIR`, `MAX_COMMENTS_CONTEXT`, `MAX_DIFF_LINES`, `REVIEWER_MAX_ATTEMPTS`).
   - `--validate` (`M6`): valida un `remote.conf` existente con `remote_load_config` **sin crear archivo** ni inventar defaults; si falta o es inválido → `exit 1`.
   - Valida el archivo temporal candidato con `remote_load_config "$tmp_file"` (en subshell) antes de tocar el destino; si falla → `exit 1` sin corromper el archivo existente. Si el archivo ya existía, crea backup `<config>.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` (`0600`, `M2`) antes del `mv` atómico (`0600`).
3. **Unit files de `systemd --user` con quoting seguro (`I1`) y `PATH` explícito:**
   - Directorio de units: `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user` (override vía `ZPOLLER_SYSTEMD_DIR` para tests aislados).
   - Nombres normativos: `skills-remote-poller.service` y `skills-remote-poller.timer`.
   - **Quoting systemd obligatorio (`I1`):** helper `systemd_escape_arg` que escapa `\`, `"` y `%` (`%` → `%%`, evitando expansión de especificadores systemd) y envuelve las rutas en comillas dobles:
     - `WorkingDirectory="<escaped_repo_root>"`
     - `ExecStart="<escaped_repo_root>/remote/poller.sh" --once --config "<escaped_config_path>"`
     - Rechaza explícitamente rutas con saltos de línea (`exit 1`).
   - `skills-remote-poller.service`: `Type=oneshot`, `StandardOutput=journal`, `StandardError=journal`, `SyslogIdentifier=skills-remote-poller`, `Environment="PATH=<captured_path>"` (capturando `PATH` del usuario + `~/.local/bin`, `~/.local/share/pnpm`, `/usr/local/bin`, `/usr/bin`, `/bin` deduplicados y escapados).
   - `skills-remote-poller.timer`: `OnBootSec=1m`, `OnUnitActiveSec=<interval>`, `Persistent=true`, `Unit=skills-remote-poller.service`. `--every <interval>` validado con regex `^[1-9][0-9]*[smh]$` y rango `30s..24h` (`30..86400` s; default `5m`); inválidos → `exit 2`.
4. **Contrato de `status` (`M5`), `log --error` (`M4`), `run` y `uninstall`:**
   - `status` sin unit files instalados → imprime `Timer: not initialized (run 'zpoller init')` + resumen de `remote.conf` (si existe) y sale **`exit 0`**. Cuando los units existen, consulta estado, última corrida y próxima ejecución vía `systemctl --user show skills-remote-poller.timer -p ActiveState,UnitFileState,LastTriggerUSec,NextElapseUSecRealtime --value` (con fallback informativo si `systemctl --user` falla) + resumen de `remote.conf`.
   - `log [-f] [--error] [--since <win>] [-n <N>]`: delega en `journalctl --user -u skills-remote-poller.service --no-pager` (sin `--no-pager` si `-f`); con `--error` filtra la salida completa del journal (sin restringir previamente con `-p err`, para **no perder** líneas `state:blocked` emitidas a stdout/stderr por `poller.sh`, `M4`) con `grep -Ei 'state:blocked|Main process exited|Failed|\[ERROR\]|bloqueado|error:'`.
   - `run [--dry-run]`: con `--dry-run` ejecuta directamente `<REPO_ROOT>/remote/poller.sh --dry-run --config <CONFIG_PATH>`; sin `--dry-run`, si el `.service` existe y `systemd --user` responde, ejecuta `systemctl --user start skills-remote-poller.service` (registrado en `journald`), y si no está inicializado ejecuta `<REPO_ROOT>/remote/poller.sh --once --config <CONFIG_PATH>` directo con aviso.
   - `uninstall`: ejecuta `systemctl --user disable --now skills-remote-poller.timer`, elimina ambos unit files, ejecuta `systemctl --user daemon-reload`, e informa que `remote.conf` se conserva intacto.

---

## Especificaciones Técnicas

### 1. Configuración y Rutas

- **Config por defecto:** `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf` (override `--config <path>` en cualquier subcomando).
- **Units por defecto:** `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/skills-remote-poller.{service,timer}` (override `ZPOLLER_SYSTEMD_DIR` para pruebas aisladas).
- **Resolución de `REPO_ROOT`:** `cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P`.

### 2. Contrato CLI (`remote/zpoller.sh`)

| Subcomando | Flags | Códigos de salida |
|---|---|---|
| `config` | `[--config <path>] [--validate] [--dry-run] [--repos <csv>] [--trusted-actors <csv>] [--reviewer-cmd <cmd>] [--engineer-cmd <cmd>] [--architect-cmd <cmd>] [--turn-timeout <sec>] [--engineer-timeout <sec>] [--architect-timeout <sec>] [--max-engineer-runs <1\|2>]` | `0` éxito/válido; `1` validación fallida o error E/S; `2` uso inválido |
| `init` | `[--every <30s..24h>] [--config <path>] [--dry-run]` | `0` inicializado; `1` pre-check fallido (`remote.conf`, `gh`, `gh auth`, `systemctl --user`); `2` `--every` o flag inválido |
| `status` | `[--config <path>]` | `0` siempre que CLI sea válido (incluye `not initialized`); `2` flag inválido |
| `pause` | *(ninguno específico)* | `0` pausado (`systemctl --user stop skills-remote-poller.timer`); `1` no inicializado o error `systemctl`; `2` flag inválido |
| `resume` | *(ninguno específico)* | `0` reanudado (`systemctl --user start skills-remote-poller.timer`); `1` no inicializado o error `systemctl`; `2` flag inválido |
| `run` | `[--dry-run] [--config <path>]` | Propaga exit code de `poller.sh` o `systemctl --user start`; `2` flag inválido |
| `log` | `[-f\|--follow] [--error] [--since <ventana>] [-n\|--lines <N>]` | `0` éxito (incluyendo 0 coincidencias en `--error`); `1` `journalctl` no disponible; `2` flag inválido |
| `uninstall` | `[--dry-run]` | `0` desinstalado o ya limpio (idempotente; preserva `remote.conf`); `2` flag inválido |
| `-h`, `--help` | *(global)* | `0` |

### 3. Validaciones e Invariantes

- **Validación de `--every`:** regex `^[1-9][0-9]*[smh]$`; conversión a segundos en `[30, 86400]`. Rechaza `0m`, `-5m`, `10s`, `48h`, `5d`, `abc` con `exit 2`.
- **Quoting systemd (`I1`):** `systemd_escape_arg` escapa `\`, `"` y `%` (`%%`), aplicado a `WorkingDirectory`, ejecutable de `ExecStart` y valor de `--config` (cubierto con test de ruta con espacios).
- **Linger informativo (sin `sudo`):** en `init`, si `command -v loginctl >/dev/null 2>&1` consulta `loginctl show-user "$USER" -p Linger --value` (no fatal); si no es `yes`, imprime `Hint: to keep polling when logged out, run: loginctl enable-linger $USER`.
- **Alcance estricto (`M7`):** cero cambios en `remote/lib.sh`, `remote/poller.sh`, `install.sh` ni `memory/`.

### Gates de Validación y Dependencias

- **Aislamiento total en tests:** `tests/test_zpoller.sh` usa exclusivamente `MOCK_BIN` (`systemctl`, `journalctl`, `gh`, `loginctl` simulados) y `XDG_CONFIG_HOME`/`ZPOLLER_SYSTEMD_DIR` en `mktemp -d`; nunca invoca el `systemd` real del host.
- **No regresión:** `bash -n remote/zpoller.sh tests/test_zpoller.sh` + las 7 suites previas del repositorio en verde al 100%.

### Criterios de Aceptación

- [ ] `remote/zpoller.sh config` crea/edita `remote.conf` en modo guiado canónico y scriptable (incluyendo timeouts/limits `M1`, regla modo mixto `M3`), preserva claves avanzadas previas, valida contra `remote_load_config`, genera backup `.bak.<ts>.<4hex>` (`M2`), escribe atómicamente `0600`, y soporta `--validate` sin crear archivo (`M6`) y `--dry-run`.
- [ ] `remote/zpoller.sh init --every <val>` valida `remote.conf`, `gh`, `gh auth status`, `systemctl --user` y `--every` (`30s..24h`), escribe `skills-remote-poller.{service,timer}` con quoting systemd seguro ante espacios (`I1`) y `PATH` explícito, activa el timer e informa sobre `linger` sin `sudo`.
- [ ] `status` (vía `systemctl --user show` y limpio sin `init`, `M5`), `pause`, `resume`, `run [--dry-run]`, `log [-f] [--error] [--since]` (sin perder `state:blocked`, `M4`) y `uninstall` (preservando `remote.conf`) operan según contrato.
- [ ] `tests/test_zpoller.sh` cubre toda la matriz (incluido path con espacios en `init` y `state:blocked` en `log --error`) con comentarios `GIVEN / WHEN / THEN / WHY` sobre `MOCK_BIN`, y `README.md` documenta `remote/zpoller.sh` y `tests/test_zpoller.sh`.
- [ ] Cero cambios en `remote/lib.sh`, `remote/poller.sh`, `install.sh` ni `memory/`, y todas las suites previas en verde.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | `remote/zpoller.sh` (esqueleto CLI, `--help`, y subcomando `config` completo: modo guiado canónico, detección de repo Git, flags scriptables incluyendo timeouts/limits `M1`, regla modo mixto `M3`, preservación de claves avanzadas, validación con `remote_load_config`, `--validate` `M6`, `--dry-run`, backup `.bak.<ts>.<4hex>` `M2` y escritura atómica `0600`) + suite sociable inicial en `tests/test_zpoller.sh`. | Aprobación de `PDR-017` `v1` y apertura de `ADR-017`. |
| **MS2** | Subcomandos `init`, `status`, `pause`, `resume`, `run`, `log` y `uninstall` en `remote/zpoller.sh` (validación `--every`, quoting systemd `I1`, captura `PATH`, `systemctl show` `M5`, `log --error` con `state:blocked` `M4`, `status` sin `init`, aviso `linger`, `uninstall` preservando `remote.conf`) + tests aislados con `MOCK_BIN` en `tests/test_zpoller.sh` + actualización de `README.md`. | `MS1` completado y certificado en `ADR-017`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **TUI raw-mode para 18 claves de `remote.conf`** | Rechazada | Sobrecosto de mantenimiento y fragilidad en PTY; flujo canónico guiado cubre las claves principales y preserva las avanzadas. |
| **Daemon propio con archivo de log en disco** | Rechazada | Reinventa `systemd --user` + `journald`, obligando a mantener pidfiles, locks adicionales y rotación de logs manual. |
| **Integrar `install.sh --with-remote` ya en `017`** | Pospuesta a `018` | Separa la fachada `remote/zpoller.sh` (aditiva, cero riesgo en `install.sh`) de la integración en `install.sh` y `tests/test_install.sh`. |

---

## Consecuencias

**Positivas:**
- Elimina la edición manual de `remote.conf` y de units `systemd --user` en Fedora, blindado ante rutas con espacios (`I1`) y pérdida de `PATH`.
- 100% aditivo en `remote/` y testeable sin tocar el `systemd` del host.

**Negativas o restricciones:**
- La programación periódica requiere `systemd --user` (Linux con systemd); `config` y `run --dry-run` siguen funcionando sin él.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/zpoller.sh` | Nuevo (`MS1`–`MS2` — asistente `config` y fachada `systemd --user`/`journald`) |
| `tests/test_zpoller.sh` | Nuevo (`MS1`–`MS2` — suite sociable `GIVEN/WHEN/THEN/WHY` con `MOCK_BIN`) |
| `README.md` | Modificado (`MS2` — documentación de `remote/zpoller.sh` y `tests/test_zpoller.sh`) |
| `docs/sprints/017-remote-ergonomia/017/adr-017-zpoller-tui-y-systemd-user.md` | Nuevo (inicializado tras aprobación de `PDR-017` `v1`) |

---

## Historial de revisión

- **2026-12-11 — `Arquitecto` (v0)**: propuesta técnica inicial a partir de `pdr-remote-ergonomia.md` (`v2`) integrando `M1`–`M7` del dictamen funcional.
- **2026-12-11 — `Revisor Técnico` (v0)**: `Aprobado con condiciones` (`.minisprints/pdr-017-review.md`, sin `🔴`). Condición `I1` (quoting systemd de `ExecStart`/`WorkingDirectory`/`--config` ante espacios) y `M1`–`M7`.
- **2026-12-11 — `Arquitecto` (v1)**: integración completa de `I1` (`systemd_escape_arg` escapando `\`, `"` y `%` en `ExecStart`/`WorkingDirectory`/`--config` + test de ruta con espacios) y `M1`–`M7` (flags scriptables de timeouts/limits, backup `.bak.<ts>.<4hex>`, modo mixto → scriptable, `log --error` sobre salida completa del journal, `status` vía `systemctl show`, `--validate` sin crear). Sellado `aprobado`; se abre `ADR-017` y se emite orden `MS1`.
