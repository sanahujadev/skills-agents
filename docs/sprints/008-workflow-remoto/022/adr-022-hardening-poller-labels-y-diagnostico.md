# ADR-022 — Hardening del Poller Remoto (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`)

| Campo | Valor |
|---|---|
| **ID** | ADR-022 |
| **Título** | Hardening del Poller Remoto (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`) |
| **Estado** | `implementado` |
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

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- `remote/poller.sh` — `apply_surface_state`: captura real `local rc=0; gh "${args[@]}" || rc=$?`; retorno 0 si éxito; fallback cuando `add == "state:blocked"` y `remove_csv` no vacío: intento combinado `--remove-label "$remove_csv"` y, si falla, retiro individual de cada `run:*` con `|| true`; `return "$rc"` conserva el fallo no-cero original para que el caller registre su `log`.
- `remote/poller.sh` — `log_blocked <surface> <repo> <number> <title> <detail>`: no-op en `--dry-run`; título/detalle sanitizados y aplanados con `remote_sanitize_error` (2/3 líneas) + `tr`; línea `[YYYY-MM-DDTHH:MM:SSZ] state:blocked <surface> <repo>#<number>: <title> | <detail>`; escribe en `$LOG_FILE` si existe `$DATA_DIR/logs` y siempre en `stderr`; cobertura de 10 transiciones `state:blocked` (6 helpers `publish_*_blocked` + 4 directas en `process_pr`/`process_issue_revisor`).
- `remote/poller.sh` — captura de `stderr` de `remote_parse_allowed_paths`: archivos separados `$TMP_WORK/allowed_paths_issue.err` y `$TMP_WORK/allowed_paths_pr.err`; `remote_sanitize_error ... 5` con fallback `"remote_parse_allowed_paths fallo"`; aviso explícito de que `ALLOWED_PATHS:` ... `END_ALLOWED_PATHS` debe ir en el **body** (no en un comentario); agregación determinista en PR con/sin `Closes #N`, incluyendo fallo de `gh issue view` (`no se pudo leer el body del Issue #N (gh issue view fallo)`).
- `remote/poller.sh` — diagnóstico `ISSUE-002`: los 6 sitios de fallo de `state:running` usan detalle con `gh <surface> edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug).`
- `tests/test_remote_poller.sh`: tests sociables de regresión con mocks (`GIVEN/WHEN/THEN/WHY`) para fallback + `rc != 0` + log del caller; Issue/PR sin `Closes #N`, con `Closes #N` (Issue inválido y `gh issue view` fallido), transiciones directas, `--dry-run` no-op y sugerencia `zpoller labels`; helpers de aserción de regex/líneas/log.

### 3.1.2 Cobertura revisada en código
- Evidencia determinista reportada (2026-12-21, MS1-022): `bash -n remote/poller.sh` OK; `./tests/test_remote_poller.sh` **927/927** (base 840, +87, 0 FAIL); `./tests/test_zpoller.sh` 26/26; `./tests/test_install.sh` 50/50 (bwrap+script); `./memory/scripts/test_install_memory.sh` 83/83; `./tests/test_validate_skills.sh` 43/43; `./tests/test_triad_skills.sh` 40/40; `cd memory && go test ./...` 11/11; `go vet ./...` sin hallazgos; `git diff --check` OK.
- Auditoría estática del `git diff --cached`: exactamente 2 archivos (`remote/poller.sh` + tests, +434/−15), `worktree == index`, 0 untracked; `remote/lib.sh`, `remote/zpoller.sh`, `tests/test_zpoller.sh`, `README.md`, `install.sh`, `memory/**`, `skills/**` y `docs/**` intactos.
## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- `remote/zpoller.sh`: catálogo único ordenado `REMOTE_LABEL_SPECS` con los 9 labels normativos (`name|color|description`) en orden 1..9; subcomando `labels` (`--repo`/`--repo=` repetible, `--config`/`--config=`, `--dry-run`, `--help` vía `parse_help_first`) con despacho en `main()` y `usage()` actualizado (`labels` en Subcommands y bloque `labels options:`); precedencia `--repo` sobre `--config` (no exige config); validación de slug (`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`, `exit 2`); sin `--repo` carga `remote_load_config` y parsea `REMOTE_REPOS` con trim/omisión de vacíos (`exit 1` si falta/inválido/vacío); `--dry-run` imprime `[DRY-RUN] gh label create ...` en orden 1..9 por repo sin invocar `gh` ni auth; modo real con prechecks `gh`/`gh auth status`, `gh label create "$name" --repo "$repo" --color "$color" --description "$desc" --force` en orden, `stderr` temporal propio bajo `${TMPDIR:-/tmp}` limpiado con `trap` en subshell, `remote_sanitize_error ... 5` con fallback `gh label create fallo: <name>` y `exit 1`; resumen final `exit 0`.
- `tests/test_zpoller.sh`: helpers `MOCK_BIN` para `labels` (registro de llamadas, fallo de auth/etiqueta/stderr vacío, `TMPDIR` aislado) + 7 tests sociables con `GIVEN/WHEN/THEN/WHY`: config + orden exacto + idempotencia (2 corridas, 36 llamadas), `--repo`/`--repo=` con config inexistente (18 llamadas), `--dry-run` sin `gh`/0 llamadas, fallo sanitizado/fallback/cero temporales, auth/config ausente o inválida `exit 1`, matriz de errores `exit 2` (incluye `--repo=`/`--config=` vacíos) y `labels --help`.
- `README.md`: viñeta aditiva en inglés en la sección Remote Runner documentando `zpoller labels [--repo <owner/repo>]... [--config <path>] [--dry-run]` (sin alterar otras secciones).

### 3.2.2 Cobertura revisada en código
- Evidencia determinista reportada (2026-12-21, MS2-022): `bash -n remote/zpoller.sh` OK; `./tests/test_zpoller.sh` **33/33** (base 26, +7, 0 FAIL); `./tests/test_remote_poller.sh` 927/927; `./tests/test_install.sh` 50/50 (bwrap+script); `./memory/scripts/test_install_memory.sh` 83/83; `./tests/test_validate_skills.sh` 43/43; `./tests/test_triad_skills.sh` 40/40; `./tests/validate_skills.sh` 3 skills; `cd memory && go test ./...` 11/11; `go vet` OK; `git diff --check` OK.
- Auditoría estática del `git diff --cached`: exactamente 3 archivos (`README.md`, `remote/zpoller.sh`, `tests/test_zpoller.sh`; +386), `worktree == index`, 0 untracked; `remote/lib.sh`, `remote/poller.sh`, `tests/test_remote_poller.sh`, `install.sh`, `memory/**`, `skills/**` y `docs/**` intactos.
- `MS2` es el último mini-sprint planificado de `ADR-022`: `§7` completo; `ADR-022` sellado `implementado` (Sprint `022` cerrado; issues `ISSUE-002/003/008` resueltos en código).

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
| `remote/poller.sh` | Modificado (`MS1` registrado) — fallback `apply_surface_state`, `log_blocked`, captura `stderr` `ALLOWED_PATHS`, sugerencia `zpoller labels` |
| `tests/test_remote_poller.sh` | Modificado (`MS1` registrado) — tests de regresión `ISSUE-002`/`003`/`008` |
| `remote/zpoller.sh` | Modificado (`MS2` registrado) — subcomando `labels` y `usage()` |
| `tests/test_zpoller.sh` | Modificado (`MS2` registrado) — tests `MOCK_BIN` para `zpoller labels` |
| `README.md` | Modificado (`MS2` registrado) — referencia aditiva a `zpoller labels` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/poller.sh` y `tests/test_remote_poller.sh` verificados en verde (`ISSUE-003`, `ISSUE-008`, diagnóstico `ISSUE-002`) — registrado en `## 3.1`.
- [x] `MS2`: `remote/zpoller.sh labels`, `tests/test_zpoller.sh` y `README.md` verificados en verde (`ISSUE-002`) — registrado en `## 3.2`.
- [x] Todas las suites del repositorio (`test_remote_poller.sh`, `test_zpoller.sh`, `test_install.sh`, `test_install_memory.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `remote/poller.sh` + `tests/test_remote_poller.sh` (`ISSUE-003`, `ISSUE-008`, diagnóstico `ISSUE-002`) | Código revisado; registrado en ADR (`MS1`) |
| MS2 | `remote/zpoller.sh` + `tests/test_zpoller.sh` + `README.md` (`zpoller labels`, `ISSUE-002`) | Código revisado; registrado en ADR (`MS2`) |

---

## 9. Features resueltos en este incremento

- **MS1** — hardening `remote/poller.sh`: fallback `run:*` preservando `rc` en `apply_surface_state`; `log_blocked` en 10 transiciones `state:blocked` hacia `poller.log`+`stderr` (no-op en `--dry-run`); captura separada y sanitizada de `ALLOWED_PATHS` con agregación PR/Issue y fallo `gh issue view`; sugerencia accionable `zpoller labels` en fallos `state:running`; 927/927 tests.
- **MS2** — `zpoller labels` en `remote/zpoller.sh` (catálogo 9 labels 1..9 con `--force`, `--repo`/`--repo=` y precedencia sobre `--config`, `--config`, `--dry-run` sin `gh`, `remote_load_config`, sanitización con fallback, ayuda raíz vía `parse_help_first`), 7 tests `MOCK_BIN` (`test_zpoller.sh` 33/33) y viñeta aditiva en `README.md`; `Sprint 022` completo.

---

## 10. Fuera del incremento actual

- `ISSUE-005` (cutover manual de Engram), `ISSUE-006` (refuerzo de activación `skills-memory` en `SKILL.md`) e `ISSUE-007` (`--snap` relativo en `migracion-engram-zmem.sh`).

---

## Historial

- **2026-12-21 — `Arquitecto`**: inicialización de `ADR-022` tras sellar `PDR-022` `v1` (`aprobado`, `I1`–`I4` y menores integrados); estado `en implementación`.
- **2026-12-21 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (`remote/poller.sh` + `tests/test_remote_poller.sh`; +434/−15); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–10` e `Historial`. Evidencia reportada: `bash -n` OK; `test_remote_poller.sh` 927/927 (base 840, +87); `test_zpoller.sh` 26/26; `test_install.sh` 50/50 (bwrap+script); `test_install_memory.sh` 83/83; `test_validate_skills.sh` 43/43; `test_triad_skills.sh` 40/40; `go test ./...` 11/11; `go vet` OK; `git diff --check` OK. `MS2` pendiente; sin sellar `implementado`.
- **2026-12-21 — `Revisor Técnico`**: registro de `MS2` tras `APROBADO para merge` en `git diff --cached` (`README.md`, `remote/zpoller.sh`, `tests/test_zpoller.sh`; +386); anexado `## 3.2`, actualizados `§6–10` y `Estado` sellado `implementado` (último mini-sprint; `§7` completo; cierre Sprint 022). Evidencia reportada: `bash -n` OK; `test_zpoller.sh` 33/33 (base 26, +7); `test_remote_poller.sh` 927/927; `test_install.sh` 50/50 (bwrap+script); `test_install_memory.sh` 83/83; `test_validate_skills.sh` 43/43; `test_triad_skills.sh` 40/40; `validate_skills.sh` 3 skills; `go test ./...` 11/11; `go vet` OK; `git diff --check` OK; `worktree == index`, 0 untracked, protected files intactos.
