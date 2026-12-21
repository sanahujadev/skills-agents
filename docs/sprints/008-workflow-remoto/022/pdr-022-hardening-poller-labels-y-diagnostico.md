# PDR Técnico — Sprint 022: Hardening del Poller Remoto (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`)

> **Tipo de documento:** PDR Técnico de Sprint
> **Estado:** `aprobado` — v1 sellada (`Aprobado limpio` por `@Revisor Técnico`)
> **Fecha de creación:** 2026-12-21
> **Última actualización:** 2026-12-21
> **Iniciativa padre:** [`pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`aprobado`, v3) y [`pdr-remote-ergonomia.md`](../../017-remote-ergonomia/pdr-remote-ergonomia.md) (`implementado`)
> **Issues cubiertos:** `ISSUE-002`, `ISSUE-003`, `ISSUE-008` en [`docs/issues.md`](../../../issues.md)
> **ADR objetivo:** [`adr-022-hardening-poller-labels-y-diagnostico.md`](adr-022-hardening-poller-labels-y-diagnostico.md) (`en implementación`)

---

## 1. Objetivo del Sprint 022

Resolver en un sprint acotado los tres problemas operativos descubiertos en corridas reales del flujo remoto (`sanahujadev/dominio-online` Issue #2), sin alterar la arquitectura ni los contratos de seguridad de `remote/lib.sh`, `install.sh`, `memory/` ni `skills/`:

1. **Consumo garantizado de triggers `run:*` ante fallo de `state:blocked` (`ISSUE-003`):** evitar bucles infinitos en cada tick cuando `gh issue/pr edit --add-label state:blocked --remove-label <csv>` falla atómicamente (por ejemplo, si `state:blocked` no existe en el repositorio destino), preservando el código de retorno no-cero original.
2. **Diagnóstico real de `ALLOWED_PATHS` y trazabilidad total en `poller.log` + `journald` (`ISSUE-008`):** capturar `stderr` separado de `remote_parse_allowed_paths` (en Issue, PR y en Issue enlazado `Closes #N`), aclarar explícitamente que el bloque `ALLOWED_PATHS:` ... `END_ALLOWED_PATHS` (en líneas separadas) debe ir en el **body** del Issue/PR (no en un comentario), y registrar **todas** las transiciones a `state:blocked` (helpers `publish_*` y transiciones directas en `process_pr`/`handle_revisor_issue`) sanitizadas tanto en `poller.log` como en `stderr` para que `zpoller log --error` (`journalctl --user`) las muestre.
3. **Bootstrap idempotente de los 9 labels normativos (`ISSUE-002`):** añadir el subcomando `zpoller labels [--repo <owner/repo>]... [--config <path>] [--dry-run]` en `remote/zpoller.sh` y sugerirlo en el mensaje de bloqueo de `remote/poller.sh` cuando falla el marcado de `state:running`.

**Invariante de aislamiento:** `remote/lib.sh` (contrato puro), `install.sh`, `memory/**` y `skills/**` **no se modifican**.

---

## 2. Trazabilidad Issue → Diseño Técnico

| Issue | Problema raíz verificado | Solución técnica en Sprint 022 | Módulo / Evidencia |
|---|---|---|---|
| **ISSUE-003** | `apply_surface_state` combina `--add-label state:blocked` y `--remove-label <csv>` en un solo `gh edit`; si `state:blocked` no existe, `run:*` nunca se retira y el poller reintenta en cada tick. | En `apply_surface_state`, capturar `rc` real (`gh "${args[@]}" \|\| rc=$?`); cuando `rc != 0`, `add == "state:blocked"` y `remove_csv` no vacío, ejecutar fallback de solo retiro (`--remove-label <csv>`, y si falla, retiro individual de cada `run:*`), retornando `$rc` no-cero original. | `remote/poller.sh`, `tests/test_remote_poller.sh` |
| **ISSUE-008** | `poller.sh:1725,2017,2021` descartan `stderr` con `2>/dev/null`; `publish_*_blocked` y transiciones directas no loguean el bloqueo; `log()` no escribe a `stderr` (`journald`). | Captura separada en `$TMP_WORK/allowed_paths_pr.err` y `$TMP_WORK/allowed_paths_issue.err`, sanitización con `remote_sanitize_error` (5 líneas), agregación determinista PR + Issue enlazado + aviso de **body**, y helper `log_blocked` cubriendo todos los `state:blocked` hacia `poller.log` + `stderr` (no en `--dry-run`). | `remote/poller.sh`, `tests/test_remote_poller.sh` |
| **ISSUE-002** | Repos nuevos en `REMOTE_REPOS` no tienen los 9 labels normativos; `poller.sh` falla al marcar `state:running` sin indicar la causa. | Subcomando `zpoller labels [--repo <owner/repo>]... [--config <path>] [--dry-run]` sembrando los 9 labels en orden con `gh label create --force`, y mensaje accionable en `poller.sh` sugiriendo `./remote/zpoller.sh labels --repo <owner/repo>` (o `zpoller labels`). | `remote/zpoller.sh`, `remote/poller.sh`, `tests/test_zpoller.sh`, `README.md` |

---

## 3. Arquitectura y Módulos Afectados

| Archivo | MS | Tipo de cambio |
|---|---|---|
| `remote/poller.sh` | MS1 | Fallback de retiro `run:*` preservando `rc` en `apply_surface_state`, helper `log_blocked` en todos los `state:blocked`, captura separada y sanitizada de `stderr` de `remote_parse_allowed_paths` (Issue/PR/Issue enlazado), mensaje explícito de **body** y sugerencia `zpoller labels` en fallo de `state:running`. |
| `tests/test_remote_poller.sh` | MS1 | Tests de regresión para `ISSUE-003` (fallback + `rc != 0` + log caller), `ISSUE-008` (Issue, PR sin `Closes #N`, PR con `Closes #N`, `gh issue view` fallido, `poller.log` + `stderr`, y `--dry-run` sin `log_blocked`) y diagnóstico de `ISSUE-002`. |
| `remote/zpoller.sh` | MS2 | Subcomando `labels` (`--repo <slug>` / `--repo=<slug>` repetible, `--config`, `--dry-run`) + actualización de `usage()` (ayuda raíz interceptada por `parse_help_first`). |
| `tests/test_zpoller.sh` | MS2 | Tests con `MOCK_BIN` para `zpoller labels` (orden de las 9 llamadas `--force`, `remote.conf`, `--repo` y `--repo=`, `--dry-run` sin `gh`, error `gh` sanitizado → `exit 1`, slug inválido → `exit 2`, `--help` → ayuda raíz `exit 0`). |
| `README.md` | MS2 | Mención aditiva breve de `zpoller labels` en la sección de Remote Runner. |

---

## 4. Contratos Técnicos Detallados

### 4.1 Fallback de consumo de `run:*` en `apply_surface_state` (`remote/poller.sh`, `ISSUE-003`, `I1`)

```bash
apply_surface_state() {
  local surface="$1"
  local repo="$2"
  local number="$3"
  local add="$4"
  local remove_csv="$5"
  local -a args=("$surface" edit "$number" --repo "$repo")
  if [[ -n "$add" ]]; then
    args+=(--add-label "$add")
  fi
  if [[ -n "$remove_csv" ]]; then
    args+=(--remove-label "$remove_csv")
  fi
  local rc=0
  gh "${args[@]}" || rc=$?
  if [[ "$rc" -eq 0 ]]; then
    return 0
  fi
  if [[ "$add" == "state:blocked" && -n "$remove_csv" ]]; then
    if ! gh "$surface" edit "$number" --repo "$repo" --remove-label "$remove_csv" 2>/dev/null; then
      local -a rem_arr=()
      local lbl
      IFS=',' read -r -a rem_arr <<<"$remove_csv"
      for lbl in "${rem_arr[@]}"; do
        if [[ "$lbl" == run:* ]]; then
          gh "$surface" edit "$number" --repo "$repo" --remove-label "$lbl" 2>/dev/null || true
        fi
      done
    fi
  fi
  return "$rc"
}
```

- **Invariante `STOP`:** incluso si `state:blocked` (y otros labels de `remove_csv` como `state:running`) no existen en el repo destino, el label `run:*` que activó el turno se retira antes de finalizar el tick, rompiendo el bucle infinito.
- **Preservación real de `$rc` (`I1`):** `gh "${args[@]}" || rc=$?` captura el código de salida real bajo `set -e` y `return "$rc"` garantiza que el caller reciba el fallo no-cero y registre su `log`.

### 4.2 Captura separada y sanitizada de `stderr` de `remote_parse_allowed_paths` (`remote/poller.sh`, `ISSUE-008`, `I3`)

- **En `handle_engineer_issue` (`:1725`):**
  - Usar `local ap_err_issue="$TMP_WORK/allowed_paths_issue.err"` (`2>"$ap_err_issue"`, truncado en cada llamada).
  - Si falla: `ap_reason="$(remote_sanitize_error "$(cat -- "$ap_err_issue" 2>/dev/null || true)" 5)"` (fallback `"remote_parse_allowed_paths fallo"` si vacío).
  - Detalle del bloqueo:
    `"$ap_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del Issue, no en un comentario."`
- **En `handle_engineer_pr` (`:2017`–`:2028`, `I3`):**
  - Usar dos archivos temporales separados dentro de `$TMP_WORK`:
    - `local ap_err_pr="$TMP_WORK/allowed_paths_pr.err"` para `remote_parse_allowed_paths "$pr_body" 2>"$ap_err_pr"`.
    - `local ap_err_issue="$TMP_WORK/allowed_paths_issue.err"` para `remote_parse_allowed_paths "$linked_body" 2>"$ap_err_issue"`.
  - Si falla el PR y **no** hay `Closes #N`:
    - `pr_reason="$(remote_sanitize_error "$(cat -- "$ap_err_pr" 2>/dev/null || true)" 5)"` (fallback `"remote_parse_allowed_paths fallo"`).
    - Detalle: `"PR #$pr_number: $pr_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del PR o del Issue enlazado (Closes #N), no en un comentario."`
  - Si falla el PR y **sí** hay `Closes #N`:
    - Si `gh issue view "$issue_link"` falla (código no-cero): `issue_reason="no se pudo leer el body del Issue #$issue_link (gh issue view fallo)"`.
    - Si `gh issue view` tiene éxito pero `remote_parse_allowed_paths "$linked_body" 2>"$ap_err_issue"` falla: `issue_reason="$(remote_sanitize_error "$(cat -- "$ap_err_issue" 2>/dev/null || true)" 5)"` (fallback `"remote_parse_allowed_paths fallo"`).
    - Detalle determinista agregando ambos motivos:
      `"PR #$pr_number: $pr_reason | Issue #$issue_link: $issue_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del PR o del Issue enlazado (Closes #N), no en un comentario."`
- **Frontera de datos no confiables:** todo texto proveniente de `ap_err_*` pasa por `remote_sanitize_error` (y luego por `remote_sanitize_output` al publicar el comentario).

### 4.3 Observabilidad total de `state:blocked` en `poller.log` y `stderr`/`journald` (`remote/poller.sh`, `ISSUE-008`, `I2`)

- Nuevo helper `log_blocked <surface> <repo> <number> <title> <detail>`:
  - En `--dry-run` (`$OPT_DRY_RUN -ne 0`), es **no-op** (no escribe en `$LOG_FILE` ni emite `state:blocked` a `stderr`).
  - En corrida real (`$OPT_DRY_RUN -eq 0`):
    - Sanitiza y aplana `<title>` y `<detail>` a 1 línea mediante `remote_sanitize_error` (reemplazando saltos de línea por espacio).
    - Formato fijo con timestamp ISO-8601 UTC:
      `[YYYY-MM-DDTHH:MM:SSZ] state:blocked <surface> <repo>#<number>: <title_1line> | <detail_1line>`
    - Escribe la línea en `$LOG_FILE` (si existe `$DATA_DIR/logs`) **y** la emite a `stderr` (`>&2`) para que `systemd --user` la capture en `journald` y `zpoller log --error` (que ya filtra `state:blocked`) la muestre.
- **Cobertura exhaustiva (`I2`):** invocar `log_blocked` en **todos** los caminos que transicionan a `state:blocked`:
  1. Helpers `publish_engineer_issue_blocked`, `publish_engineer_pr_blocked`, `publish_architect_issue_blocked`, `publish_architect_pr_blocked`, `publish_blocked` (PR revisor) y `publish_issue_blocked` (Issue revisor).
  2. Transiciones directas a `state:blocked` en `process_pr` (`~1469`, `~1492`, `~1517`) y en `handle_revisor_issue` (`~1654`), verificando mediante grep en auditoría que **no exista ningún `apply_surface_state ... "state:blocked"` sin su correspondiente `log_blocked`**.

### 4.4 Diagnóstico accionable en fallo de `state:running` (`remote/poller.sh`, `ISSUE-002`)

- En todos los sitios donde falla `apply_surface_state ... "state:running" ...` (`No se pudo marcar state:running`), incluir en el detalle:
  `"gh <surface> edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo <repo_slug> o zpoller labels --repo <repo_slug>)."`

### 4.5 Subcomando `zpoller labels` (`remote/zpoller.sh`, `ISSUE-002`, `I4`)

```text
zpoller labels [--repo <owner/repo>]... [--config <path>] [--dry-run]
```

- **Ayuda (`I4`):** se mantiene el mecanismo global `parse_help_first` de `remote/zpoller.sh` (cualquier `-h`/`--help` muestra la ayuda raíz `usage()`, actualizada con `labels` y sus flags, con `exit 0`), preservando coherencia con `config`/`init`/`status`/`alias`.
- **Catálogo único ordenado de los 9 labels normativos:**
  1. `run:arquitecto` | `1D76DB` | `Trigger manual: turno de Arquitecto`
  2. `run:revisor` | `5319E7` | `Trigger manual: turno de Revisor Tecnico`
  3. `run:ingeniero` | `0E8A16` | `Trigger manual: turno de Ingeniero`
  4. `state:running` | `FBCA04` | `Turno remoto en ejecucion`
  5. `state:waiting-human` | `C5DEF5` | `Esperando decision humana`
  6. `state:go` | `0E8A16` | `Orden MSx aprobada (GO)`
  7. `state:needs-changes` | `D93F0B` | `Requiere ajustes / NO-GO`
  8. `state:approved` | `006B75` | `PR aprobado para Squash and Merge`
  9. `state:blocked` | `B60205` | `Turno bloqueado; requiere intervencion humana`
- **Parsing y precedencia `--repo` / `--config`:**
  - Acepta `--repo <owner/repo>` y `--repo=<owner/repo>` (repetible), `--config <path>` y `--config=<path>`, `--dry-run`.
  - Si se pasa uno o más `--repo`, valida cada slug contra `^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$` (`exit 2` si inválido) y opera sobre esos repos (tiene precedencia sobre `--config` y no exige que exista `remote.conf`).
  - Si no se pasa `--repo`, carga `--config` (default `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf`) vía `remote_load_config` y usa `REMOTE_REPOS` (si falta o es inválido → `exit 1`).
- **Ejecución:**
  - Con `--dry-run`: no exige `gh auth status` ni invoca `gh`; imprime los 9 labels previstos por repo y retorna `exit 0`.
  - Sin `--dry-run`: verifica `command -v gh` y `gh auth status` (`exit 1` si falla), y ejecuta `gh label create "$name" --repo "$repo" --color "$color" --description "$desc" --force` en el orden exacto 1..9 por cada repo. Si algún `gh label create` falla, sanitiza la salida de error con `remote_sanitize_error`, la reporta en `stderr` y retorna `exit 1`.
- **Flags desconocidos o argumentos posicionales:** `stderr` + `exit 2`.

---

## 5. Plan de Mini-Sprints (Sprint 022)

| MS | Alcance | Archivos | Verificación obligatoria |
|---|---|---|---|
| **MS1** | Hardening de `remote/poller.sh` (`ISSUE-003` fallback `run:*` preservando `rc`, `ISSUE-008` captura separada y sanitizada de `stderr` en Issue/PR/Issue enlazado + mensaje de `body` + `log_blocked` en todos los `state:blocked` hacia `poller.log` y `stderr`, `ISSUE-002` sugerencia `zpoller labels` en fallo `state:running`) + tests de regresión en `tests/test_remote_poller.sh`. | `remote/poller.sh`, `tests/test_remote_poller.sh` | `bash -n remote/poller.sh`, `./tests/test_remote_poller.sh`, suites Bash y Go del repo |
| **MS2** | Subcomando `zpoller labels` en `remote/zpoller.sh` (`--repo`/`--repo=`, `--config`, `--dry-run`, 9 labels con `--force`, errores sanitizados, `usage()` actualizado) + tests `MOCK_BIN` en `tests/test_zpoller.sh` + mención aditiva en `README.md`. | `remote/zpoller.sh`, `tests/test_zpoller.sh`, `README.md` | `bash -n remote/zpoller.sh`, `./tests/test_zpoller.sh`, `./tests/test_remote_poller.sh`, suites Bash y Go del repo |

---

## 6. Criterios de Aceptación del Sprint 022

- [ ] Ante fallo de `gh issue/pr edit --add-label state:blocked --remove-label <csv>`, `apply_surface_state` retira `run:*` mediante fallback **y retorna el `$rc` no-cero original** para que el caller loguee el fallo (`ISSUE-003`), verificado en `tests/test_remote_poller.sh`.
- [ ] Ante `ALLOWED_PATHS` ausente o inválido en Issue, PR sin `Closes #N`, PR con `Closes #N` o fallo de `gh issue view`, el comentario `state:blocked` incluye los motivos reales sanitizados por separado y aclara explícitamente que el bloque debe ir en el **body** (no en un comentario) (`ISSUE-008`).
- [ ] **Todas** las transiciones a `state:blocked` (helpers `publish_*` y transiciones directas en `process_pr` y `handle_revisor_issue`) registran una línea `[UTC] state:blocked ...` sanitizada en `poller.log` y en `stderr` (`journald` / `zpoller log --error`) en corrida real, y son no-op en `--dry-run` (`ISSUE-008`).
- [ ] Ante fallo al marcar `state:running`, el mensaje de bloqueo sugiere ejecutar `./remote/zpoller.sh labels --repo <owner/repo>` (o `zpoller labels --repo <owner/repo>`) (`ISSUE-002`).
- [ ] `zpoller labels` siembra en orden idempotente (`--force`) los 9 labels normativos para `REMOTE_REPOS` o `--repo`/`--repo=` explícito, soporta `--dry-run` sin invocar `gh`, valida slugs (`exit 2`), sanitiza errores de `gh`, mantiene `--help` vía `parse_help_first` (`exit 0`), y está cubierto en `tests/test_zpoller.sh` y `README.md`.
- [ ] `remote/lib.sh`, `install.sh`, `memory/**` y `skills/**` permanecen intactos y todas las suites del repositorio (`test_remote_poller.sh`, `test_zpoller.sh`, `test_install.sh`, `test_install_memory.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `go test ./...`, `go vet ./...`) pasan al 100%.

---

## 7. Historial de Iteraciones

- **2026-12-21 — v0 (`Arquitecto`):** borrador técnico inicial del Sprint `022` agrupando `ISSUE-002`, `ISSUE-003` e `ISSUE-008` en 2 mini-sprints.
- **2026-12-21 — Revisión v0 (`Revisor Técnico`):** `Aprobado con condiciones` (`.minisprints/pdr-022-review.md`, `0` bloqueantes, `I1`–`I4` y menores).
- **2026-12-21 — v1 (`Arquitecto`):** integradas `I1`–`I4` y menores: captura real de `$rc` en `apply_surface_state` (`gh "${args[@]}" || rc=$?`) retornando `$rc` no-cero tras fallback (`I1`); `log_blocked` con formato `[UTC] state:blocked ...` cubriendo todos los `publish_*` y transiciones directas en `process_pr`/`handle_revisor_issue` (no-op en `--dry-run`) (`I2`); captura separada `allowed_paths_pr.err` + `allowed_paths_issue.err` con agregación determinista y manejo de `gh issue view` fallido (`I3`); `zpoller labels --help` alineado con `parse_help_first` mostrando ayuda raíz actualizada (`I4`); precedencia `--repo`/`--repo=` sobre `--config`, sugerencia `./remote/zpoller.sh labels` en `poller.sh`, errores sanitizados en `gh label create` y tests de orden/idempotencia `--force`.
- **2026-12-21 — Cierre v1 (`Revisor Técnico` + `Arquitecto`):** re-auditoría `Aprobado limpio` (`.minisprints/pdr-022-review.md`, `I1`–`I4` y menores verificados). Ajustadas notas de cierre (`${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf` y `$SCRIPT_DIR/zpoller.sh labels`), PDR sellado `aprobado`, abierto `ADR-022` y emitida orden `MS1`.
