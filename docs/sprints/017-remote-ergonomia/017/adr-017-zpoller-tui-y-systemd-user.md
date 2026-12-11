# ADR-017 — Asistente de `remote.conf` y Fachada `zpoller` (`systemd --user` + `journald`)

| Campo | Valor |
|---|---|
| **ID** | ADR-017 |
| **Título** | Asistente de `remote.conf` y Fachada `zpoller` (`systemd --user` + `journald`) |
| **Estado** | `en implementación — inicializado; pendiente de MS1` |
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

<!-- Para mini-sprints certificados por @Revisor Técnico, añadir aquí:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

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
| `remote/zpoller.sh` | Pendiente (`MS1`–`MS2`) — asistente `config` y fachada `systemd --user`/`journald` |
| `tests/test_zpoller.sh` | Pendiente (`MS1`–`MS2`) — suite sociable aislada con `MOCK_BIN` |
| `README.md` | Pendiente (`MS2`) — documentación de `remote/zpoller.sh` y `tests/test_zpoller.sh` |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `remote/zpoller.sh` (`config`) y tests `config` en `tests/test_zpoller.sh` verificados en verde.
- [ ] `MS2`: `init`/`status`/`pause`/`resume`/`run`/`log`/`uninstall`, tests con `MOCK_BIN` y `README.md` verificados en verde.
- [ ] Cero cambios en `remote/lib.sh`, `remote/poller.sh`, `install.sh` ni `memory/`, y todas las suites del repositorio en verde sin regresiones.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `remote/zpoller.sh` (CLI + `config` guiado/scriptable/validación/backup `0600`) + `tests/test_zpoller.sh` | Pendiente de implementación y registro |
| MS2 | `remote/zpoller.sh` (`init`/`status`/`pause`/`resume`/`run`/`log`/`uninstall`) + `tests/test_zpoller.sh` + `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*Pendiente de registro en `MS1`–`MS2` por `@Revisor Técnico`.*

---

## 10. Fuera del incremento actual

- Integración *opt-in* `--with-remote` / `--with-zpoller-alias` en `install.sh` (`Sprint 018`).
- Notificaciones push (`ntfy`) e identidad bot separada (`docs/roadmap.md` `R-001`).

---

## Historial

- **2026-12-11 — `Arquitecto`**: inicialización de `ADR-017` tras sellar `PDR-017` `v1` (`aprobado`); estado `en implementación`.
