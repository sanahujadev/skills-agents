# ADR-022 — Hardening del Poller Remoto (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`)

| Campo | Valor |
|---|---|
| **ID** | ADR-022 |
| **Título** | Hardening del Poller Remoto (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`) |
| **Estado** | `en implementación` |
| **Fecha** | 2026-12-21 |
| **PDR de origen** | [`pdr-022-hardening-poller-labels-y-diagnostico.md`](pdr-022-hardening-poller-labels-y-diagnostico.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v3`, `aprobado`); [`../../017-remote-ergonomia/017/adr-017-zpoller-tui-y-systemd-user.md`](../../017-remote-ergonomia/017/adr-017-zpoller-tui-y-systemd-user.md) (`remote/zpoller.sh`); [`../../../issues.md`](../../../issues.md) (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`) |

---

## 1. Contexto

En corridas reales del flujo remoto sobre `sanahujadev/dominio-online` (Issue #2) se detectaron tres problemas operativos en `remote/poller.sh` y `remote/zpoller.sh`:
1. **`ISSUE-002`:** los repositorios nuevos en `REMOTE_REPOS` no tienen los 9 labels normativos sembrados y `poller.sh` falla al marcar `state:running` sin indicar la causa.
2. **`ISSUE-003`:** si `gh issue/pr edit --add-label state:blocked --remove-label <csv>` falla atómicamente (p. ej. porque `state:blocked` tampoco existe), `run:*` no se consume y el poller reintenta en bucle en cada tick.
3. **`ISSUE-008`:** `remote/poller.sh` descarta `stderr` de `remote_parse_allowed_paths` con `2>/dev/null`, no aclara que `ALLOWED_PATHS:` debe estar en el **body** del Issue/PR (no en comentarios), y los `state:blocked` no se registran en `poller.log` ni en `stderr`/`journald` (`zpoller log --error`).

---

## 2. Decisión

Se corrigen los tres issues en dos mini-sprints sin modificar `remote/lib.sh`, `install.sh`, `memory/**` ni `skills/**`:

- **MS1 (`remote/poller.sh` + `tests/test_remote_poller.sh`):**
  - `apply_surface_state` captura el código de error real (`local rc=0; gh "${args[@]}" || rc=$?`), ejecuta fallback de solo retiro de `run:*` cuando falla `add == "state:blocked"` (intentando primero `--remove-label "$remove_csv"` y luego cada `run:*` individualmente) y retorna `$rc` no-cero original (`ISSUE-003`).
  - Captura separada y sanitizada de `stderr` de `remote_parse_allowed_paths` (`allowed_paths_pr.err`, `allowed_paths_issue.err` en `$TMP_WORK`, manejo explícito de fallo en `gh issue view`, agregación determinista PR + Issue enlazado) + aviso explícito de que `ALLOWED_PATHS:` debe ir en el **body** del Issue/PR (`ISSUE-008`).
  - Helper `log_blocked` con formato `[YYYY-MM-DDTHH:MM:SSZ] state:blocked <surface> <repo>#<number>: <title_1line> | <detail_1line>` hacia `poller.log` y `stderr` (no-op en `--dry-run`) cubriendo los 6 helpers `publish_*_blocked` y las transiciones directas a `state:blocked` en `process_pr` y `handle_revisor_issue` (`ISSUE-008`).
  - Mensaje accionable sugiriendo `$SCRIPT_DIR/zpoller.sh labels --repo <repo_slug>` (o `zpoller labels --repo <repo_slug>`) cuando falla el marcado de `state:running` (`ISSUE-002`).
- **MS2 (`remote/zpoller.sh` + `tests/test_zpoller.sh` + `README.md`):**
  - Nuevo subcomando `zpoller labels [--repo <owner/repo>]... [--config <path>] [--dry-run]` sembrando en orden 1..9 con `gh label create --force` los 9 labels normativos, precedencia `--repo`/`--repo=` sobre `--config` (default `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf`), errores sanitizados y ayuda vía `parse_help_first` (`ISSUE-002`).

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

*(Pendiente de registro incremental por `@Revisor Técnico` tras aprobación de MS1 y MS2.)*

---

## 4. Motivo y alternativas descartadas

- **Capturar `rc` después de `if gh ...; then return 0; fi`:** descartada (`I1`) porque en Bash el `if` sin rama ejecutada reinicia `$?` a `0`; se usa `local rc=0; gh "${args[@]}" || rc=$?`.
- **Reutilizar un único archivo temporal para PR + Issue enlazado:** descartada (`I3`) porque sobrescribe el motivo del PR al evaluar el Issue enlazado; se usan dos archivos separados en `$TMP_WORK`.
- **Cambiar `parse_help_first` de `zpoller.sh` solo para `labels`:** descartada (`I4`) para mantener coherencia de interfaz entre todos los subcomandos de `zpoller`.
- **Sembrar labels automáticamente desde `poller.sh` en cada tick:** descartada para mantener a `poller.sh` libre de mutaciones administrativas de repositorio y concentrar el bootstrap en `zpoller labels`.

---

## 5. Consecuencias

**Positivas:**
- Cero bucles infinitos por `run:*` no consumido ante repos sin `state:blocked`.
- Diagnóstico inmediato en comentarios de GitHub, `poller.log` y `zpoller log --error` (`journald`).
- Bootstrap de los 9 labels en un solo comando idempotente (`zpoller labels`).

**Restricciones y riesgos:**
- Si falla `gh` por falta de red o permisos incluso en el fallback de retiro individual de `run:*`, el error queda registrado y requiere intervención manual.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/poller.sh` | Modificado (`MS1` pendiente) — fallback `apply_surface_state`, `log_blocked`, captura `stderr` `ALLOWED_PATHS`, sugerencia `zpoller labels` |
| `tests/test_remote_poller.sh` | Modificado (`MS1` pendiente) — tests de regresión `ISSUE-002`/`003`/`008` |
| `remote/zpoller.sh` | Modificado (`MS2` pendiente) — subcomando `labels` y `usage()` |
| `tests/test_zpoller.sh` | Modificado (`MS2` pendiente) — tests `MOCK_BIN` para `zpoller labels` |
| `README.md` | Modificado (`MS2` pendiente) — referencia aditiva a `zpoller labels` |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `remote/poller.sh` y `tests/test_remote_poller.sh` verificados en verde (`ISSUE-003`, `ISSUE-008`, diagnóstico `ISSUE-002`) — pendiente de registro en `## 3.1`.
- [ ] `MS2`: `remote/zpoller.sh labels`, `tests/test_zpoller.sh` y `README.md` verificados en verde (`ISSUE-002`) — pendiente de registro en `## 3.2`.
- [ ] Todas las suites del repositorio (`test_remote_poller.sh`, `test_zpoller.sh`, `test_install.sh`, `test_install_memory.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `remote/poller.sh` + `tests/test_remote_poller.sh` (`ISSUE-003`, `ISSUE-008`, diagnóstico `ISSUE-002`) | Pendiente |
| MS2 | `remote/zpoller.sh` + `tests/test_zpoller.sh` + `README.md` (`zpoller labels`, `ISSUE-002`) | Pendiente |

---

## 9. Features resueltos en este incremento

*(Pendiente de actualización tras cierre de MS1 y MS2.)*

---

## 10. Fuera del incremento actual

- `ISSUE-005` (cutover manual de Engram), `ISSUE-006` (refuerzo de activación `skills-memory` en `SKILL.md`) e `ISSUE-007` (`--snap` relativo en `migracion-engram-zmem.sh`).

---

## Historial

- **2026-12-21 — `Arquitecto`**: inicialización de `ADR-022` tras sellar `PDR-022` `v1` (`aprobado`, `I1`–`I4` y menores integrados); estado `en implementación`.
