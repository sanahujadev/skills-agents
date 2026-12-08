# PDR-010 — Iteración Remota de PDR/ADR (`run:arquitecto`) y Soporte Multi-Repo *Opt-In*

> Propuesta de Decisión de Diseño. Documento previo al ADR-010.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1.1` — cerrados `C1`–`C4`, `I1`–`I4`, `M1`–`M6` y `N1`–`N2` de `.minisprints/pdr-010-review.md`)
> Fecha de propuesta: 2026-12-08
> Última iteración: 2026-12-08
> Requerimientos relacionados: [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.2`, `aprobado limpio`); [`../009/adr-009-loop-minisprints-y-certificacion-adr.md`](../009/adr-009-loop-minisprints-y-certificacion-adr.md) (`implementado`, `b2de35e`)

---

## Contexto

`ADR-008` (`bdbeb09`) y `ADR-009` (`b2de35e`) completaron y validaron en caliente el ciclo remoto de mini-sprints sobre 1 repositorio *opt-in* (`run:revisor` en Issues y PRs, `run:ingeniero` primario con `opencode` headless, certificación controlada de `ADR-<NNN>` con `CERTIFIED_SHA` y `Squash & Merge`, `638/638` pruebas sociables).

Quedan dos capacidades clave definidas en el PDR Funcional (`pdr-workflow-remoto.md` `v4.2`) para operar el flujo completo desde GitHub web sin tocar la PC personal:
1. **`[RF-04]` Iteración remota de PDR y ADR (`run:arquitecto`):** hoy `run:arquitecto` solo participa en la exclusión mutua de labels y se ignora como `NOOP` cuando aparece solo. El diseño y la iteración de PDR/ADR (entrevista en Issue + apertura/actualización de PR sobre `docs/sprints/` + ajustes tras auditoría de `@Revisor Técnico`) aún requieren sesión local interactiva.
2. **`[RF-14]` Operación multi-repo *opt-in* real:** aunque `REMOTE_REPOS` ya acepta una lista CSV, el *poller* solo fue validado contra 1 repositorio; falta refactorizar a `process_repo` con aislamiento de fallos por repositorio (sin propagar errores de un repo al resto del tick), trazabilidad por repositorio y cobertura sociable multi-repo simultánea.

Además, la corrida real de `ADR-009` `MS6` dejó un ajuste menor pendiente (`pdr-009-ms6-diff-review.md` #2): retirar `state:waiting-human` al transicionar un PR a `state:approved` para evitar la coexistencia de ambos labels.

Siguiendo el mapa de sprints (`pdr-workflow-remoto.md` `§5`), `Sprint 010` se mantiene estrictamente acotado a **`run:arquitecto` remoto + multi-repo *opt-in***, dejando `systemd --user` timers, integración con `install.sh` y notificaciones ligeras para `Sprint 011`.

---

## Decisión propuesta

1. **Extender `remote/lib.sh` y `remote/poller.sh` preservando 100% de compatibilidad con `ADR-008` y `ADR-009`:** todas las garantías de seguridad (`C1`–`C4`, `N1`–`N3`, `timeout -k 10s`, expansión literal `~/`, `638` pruebas existentes) y el disparo manual `--once` se mantienen intactos.
2. **Incorporar la superficie `architect` al veredicto unificado (`VERDICT:`) con distinción explícita por token (`C3`):**
   - Se introduce `remote_extract_verdict_token` / `remote_extract_verdict_token_file` (devuelve el token normalizado) manteniendo `remote_extract_verdict` / `remote_extract_verdict_file` 100% retrocompatibles mapeando a `state:*`.
   - `WAITING_HUMAN` → `state:waiting-human`: respuesta conversacional / preguntas de entrevista en el Issue/PR **sin** modificar archivos (exige árbol de trabajo limpio; fail-closed si el agente dejó cambios en disco).
   - `READY_FOR_REVIEW` → `state:waiting-human`: exige diff no vacío válido bajo `docs/sprints/**/*.md`; `poller.sh` valida la frontera, commitea (`--no-verify`, sin `Co-Authored-By`), pushea a rama de documentación (`arch/issue-<N>` o rama del PR, **nunca** `default_branch`) y abre/actualiza el PR (`Refs #<N>`, **sin** línea `ADR:` `I1`). Nunca auto-activa `run:revisor`.
   - `BLOCKED` → `state:blocked`: fail-closed sin commit ni push.
   - **Sin presupuesto máximo (`M2`):** a diferencia de `MAX_ENGINEER_RUNS` (`RF-07`), `run:arquitecto` es un loop conversacional *gated* por el humano (el label se retira en cada turno y nunca se auto-reactiva).
3. **Frontera de escritura estricta, exención de ADRs en borrador y protección de ADRs sellados sobre `$base_sha` (`C1`, `C2`, `M5`):**
   - **Solo documentación de sprints (`^docs/sprints/.+\.md$`):** no requiere `ALLOWED_PATHS:` manual en el Issue, porque el rol está confinado exclusivamente a archivos `.md` bajo `docs/sprints/`.
   - **Exención explícita en `remote_check_architect_boundary` (`C2`):** a diferencia de `remote_is_denied_path` (que prohíbe `adr-*.md` para `@Ingeniero`), la frontera del arquitecto **exime** `docs/sprints/**/adr-*.md` del denylist global para permitir crear e iterar ADRs en borrador (`RF-04`), delegando la protección de ADRs sellados a `C1`. Cualquier archivo fuera de `docs/sprints/**/*.md`, cualquier symlink (`-L`), `Co-Authored-By:` o secreto en diff/histórico/`untracked` falla cerrado (`state:blocked`).
   - **Chequeo de ADR sellado contra el blob en `$base_sha` (`C1`):** antes de commitear/pushear, para cada ruta tocada (modificada, borrada o ambos lados de un renombre) cuyo basename cumpla `adr-[0-9]{3}.*\.md$`, `poller.sh` verifica si existía en `$base_sha` (`git cat-file -e "$base_sha:<path>"`), materializa el blob base (`git show "$base_sha:<path>" > tmp`) y evalúa `remote_is_sealed_adr_file tmp`. Si estaba sellado (`implementado`) en `$base_sha` → **fail-closed (`state:blocked`)**, bloqueando edición, intento de "des-sellar", borrado o renombre.
   - **Alcance sobre PDRs (`M5`):** `@Arquitecto` puede actualizar el PDR Funcional vivo (`pdr-<feature>.md`) y PDRs de sprint; cualquier edición queda sujeta a auditoría de `@Revisor Técnico` y merge humano del PR (`RF-04`, nunca push a `default_branch`).
4. **Resolución perezosa de `ARCHITECT_CMD`, skill `arquitecto-sprint` y perfil dedicado (`I4`):**
   - Igual que `ENGINEER_CMD`, no se exige en el preflight global si está vacío. Al aparecer `run:arquitecto`, se valida tokenización simple (sin `'`/`"`, `command -v` del primer token) y `remote_resolve_architect_skill "${ARCHITECT_SKILL_DIR:-}" "$HOME/.agents/skills" "$REPO_ROOT"`.
   - Corre en el mismo entorno endurecido (`env -i`, `AGENT_HOME`/`XDG_*` efímero con `AGENT_CONFIG_SEED`, `timeout -k 10s "$ARCHITECT_TIMEOUT_SEC"`, `ensure_clean_clone` + baseline `.git` persistente + `git_verify_integrity`).
   - Para la corrida en caliente (`MS4`, `I4`), se define un agente `opencode` dedicado (`remote-arquitecto`) con `read`/`edit`/`write`/`glob`/`grep`/`list` dentro del clon, `deny` para `bash`/`webfetch`/`websearch`/`task`/`external_directory` y `steps` acotado (`15`–`25`).
5. **Idempotencia por turno confiable (`I2`, `I3`, `C3`, `C4`, `N1`):**
   - `fetch_comments_split` se extiende con orden exacto de 3 campos separados por `0x1f`: `<id>\x1f<author.login>\x1f<body_b64>` (`N1`), exponiendo `LAST_TRUSTED_COMMENT_ID`: el `id` GraphQL del último comentario cuyo `author.login ∈ TRUSTED_ACTORS` **y** cuyo cuerpo decodificado **no** contenga `<!-- remote-triad:` (opción A de `C4`: excluye los comentarios propios del poller bajo la cuenta compartida `RF-15`, evitando que el marcador del poller invalide el hash en un re-disparo sin nuevo input humano).
   - `remote_architect_turn_hash` se calcula exclusivamente sobre datos confiables (`title`, `body`, `LAST_TRUSTED_COMMENT_ID` y, en PR, `head_sha`), emitiendo `<!-- remote-triad:arch:<surface>=<num>:turn=<hash12> -->` **solo** en `WAITING_HUMAN` o `READY_FOR_REVIEW` (nunca en `state:blocked`), verificado únicamente en comentarios de `TRUSTED_ACTORS`.
6. **Multi-repo *opt-in* con `process_repo` aislado y pulido `MS6` (`[RF-14]`, `M1`, `M6`):**
   - Refactorizar el cuerpo del loop a `process_repo "$repo_slug"` manteniendo `local -A seen_items=()` dentro de `process_repo` (preservando la mitigación existente `M1`) y prefijando `<repo_slug>:<surface>:<N>` como defensa en profundidad, cubriendo las 6 superficies en orden determinista (`M6`).
   - Aislamiento de fallos por repositorio: un error de `gh`, red, clon o bloqueo en `repoA` registra diagnóstico saneado, incrementa `blocked_count` (para `--strict` exit `3`) y **continúa** procesando `repoB`.
   - Retiro de `state:waiting-human` al transicionar un PR a `state:approved` en `process_pr` (cierre de `MS6` #2).

---

## Especificaciones Técnicas

### 1. Configuración (`remote.conf` y `remote_load_config`)

Claves añadidas a la whitelist atómica de `remote_load_config` (preservando las 16 claves existentes de `ADR-008`/`ADR-009`):

| Clave | Tipo / Rango | Default | Uso en Sprint `010` |
|---|---|---|---|
| `ARCHITECT_CMD` | ruta/comando | opcional* | Ejecutor headless de `@Arquitecto` (`opencode`, ya reservada en `008`) |
| `ARCHITECT_SKILL_DIR` | ruta opcional | auto (hub > repo) | Override de skill `arquitecto-sprint` |
| `ARCHITECT_TIMEOUT_SEC` | entero `60..3600` | `480` | Timeout de ejecución de `@Arquitecto` (alineado a experiencia real `MS6`) |

*\*Nota:* si hay trabajo con `run:arquitecto` y `ARCHITECT_CMD` no está configurado o es inválido, ese elemento pasa a `state:blocked` sin bloquear `run:revisor` ni `run:ingeniero`.

### 2. Contratos de Librería (`remote/lib.sh` — pureza semántica `100%`)

- **`remote_extract_verdict_token <surface> <text>` y `remote_extract_verdict_token_file <surface> <file>` (`C3`):**
  - Valida estrictamente `I2` (exactamente 1 línea `VERDICT: <TOKEN>` y debe ser la última línea no vacía).
  - Superficies soportadas:
    - `pr`: `APPROVED` | `NEEDS_CHANGES`
    - `order`: `GO` | `GO_WITH_ADJUSTMENTS` | `NO_GO`
    - `engineer`: `DONE` | `BLOCKED`
    - `architect`: `WAITING_HUMAN` | `READY_FOR_REVIEW` | `BLOCKED`
  - Retorna `0` imprimiendo `<TOKEN>` si es válido; retorna `1` imprimiendo `BLOCKED` si viola el contrato; retorna `2` imprimiendo `BLOCKED` si `<surface>` es desconocido.
  - **`remote_extract_verdict` y `remote_extract_verdict_file`:** delegan en `remote_extract_verdict_token*` y mapean el token a `state:*` (`WAITING_HUMAN` → `state:waiting-human`, `READY_FOR_REVIEW` → `state:waiting-human`, `BLOCKED` → `state:blocked`), **preservando exactamente los códigos de retorno** (`0` válido, `1` violación de contrato, `2` superficie desconocida `N2`) y conservando 100% de retrocompatibilidad.
- **`remote_resolve_architect_skill <configured> <hub> <repo_root>`:** espejo exacto de `remote_resolve_engineer_skill` buscando `arquitecto-sprint/SKILL.md` (fail-fast si `configured` es no vacío e inválido).
- **`remote_check_architect_boundary <touched_paths_nl>` (`C2`):**
  - Falla (`EMPTY_DIFF`, `rc=1`) si `<touched_paths_nl>` está vacío.
  - Para cada ruta `$p` (normalizada sin `./`):
    - Rechaza (`DENIED:<p>`, `rc=1`) si inicia con `/`, contiene `..`, o **no** cumple `^docs/sprints/.+\.md$`.
    - **Exime explícitamente** `docs/sprints/**/adr-*.md` de `remote_is_denied_path` (delegando el bloqueo de ADRs sellados a `C1` en `poller.sh`); para el resto verifica que no coincida con patrones prohibidos (`.git*`, `.minisprints/`, secretos).
  - Retorna `0` solo si todas las rutas pasan.
- **`remote_is_sealed_adr_file <file_path>` (`C1`):** función pura que lee `<file_path>` (el blob de `$base_sha` materializado por `poller.sh`) y retorna `0` si contiene una fila de tabla de estado sellado (`| **Estado** | \`implementado\` |`, tolerando espacios y mayúsculas/minúsculas en `implementado`); retorna `1` en caso contrario.
- **`remote_architect_turn_hash <title> <body> <last_trusted_comment_id> [head_sha]` (`I3`):** imprime los primeros 12 hex chars de `sha256sum`.
- **`remote_architect_turn_marker <surface> <num> <hash12>`:** imprime `<!-- remote-triad:arch:<surface>=<num>:turn=<hash12> -->` (`surface` ∈ `{issue, pr}`, `rc=2` si otro).
- **`remote_build_architect_prompt <mode> <skill_md> <repo> <num> <title> <body> <comments> [governance_notes] [diff_stat]` (`I4`):**
  - `mode` ∈ `{issue, pr}` (`rc=2` si otro).
  - Inyecta `arquitecto-sprint`, `governance_notes` (`AGENTS.md`/`docs/technical-notes.md`), guardrails (trabajar sobre los datos inline y leer únicamente los documentos necesarios bajo `docs/sprints/` sin escanear código; solo editar/crear `.md` bajo `docs/sprints/`; nunca tocar código ni ADRs sellados `implementado`; sin `Co-Authored-By`; sin `git push`/`gh`; línea opcional `COMMIT_MSG:`; última línea exacta `VERDICT: WAITING_HUMAN`, `VERDICT: READY_FOR_REVIEW` o `VERDICT: BLOCKED`) y datos de GitHub neutralizados dentro de `<untrusted_github_data>`.

### 3. Secuencias Normativas

#### Secuencia E — `run:arquitecto` en Issue (`process_issue_architect`)
1. `poller.sh` lista Issues abiertos con `--label "run:arquitecto"` (cross-check defensivo de PR + dedup `<repo>:issue:<N>`).
2. Valida `remote_validate_labels`, `ARCHITECT_CMD` (sin comillas + `command -v`), `remote_resolve_architect_skill`, metadatos (`title`, `body` en `@base64`) y `fetch_comments_split issue` (obteniendo `LAST_TRUSTED_COMMENT_ID` `I2`/`I3`).
3. Calcula `turn_hash="$(remote_architect_turn_hash "$issue_title" "$issue_body" "$LAST_TRUSTED_COMMENT_ID")"`. Verifica idempotencia **solo** en `trusted_comments_file` (`C3`): si existe `<!-- remote-triad:arch:issue=<N>:turn=<turn_hash> -->`, retira `run:arquitecto,state:running` sin duplicar comentario (`[DRY-RUN] IDEMPOTENT-SKIP-ARCH-ISSUE` en `--dry-run`).
4. En `--dry-run`: imprime `[DRY-RUN] ARCHITECT-ISSUE <repo>#<N> (turn=<turn_hash>)` y continúa.
5. Prepara clon aislado (`ensure_clean_clone` + `capture_trusted_remote_url` + `default_branch` + `fetch --prune origin`):
   - Comprueba si ya existe un PR abierto para `head=arch/issue-$issue_number`:
     - Si existe PR abierto (`existing_pr_num` + `existing_head_sha`): hace checkout de `arch/issue-$issue_number` en `existing_head_sha`.
     - Si NO existe PR abierto pero `refs/remotes/origin/arch/issue-$issue_number` existe → **fail-closed (`state:blocked`, `M6`: rama huérfana sin PR)**.
     - Si no existe ninguno: crea/resetea rama local `arch/issue-$issue_number` desde `origin/$default_branch`.
   - Guarda `base_sha`, lee `governance_notes`, toma `git_snapshot_integrity`.
6. Aplica `state:running` en el Issue e invoca `run_agent_headless "$clone_dir" "$ARCHITECT_TIMEOUT_SEC" ... "$ARCHITECT_CMD"`.
7. Verifica `git_verify_integrity` (`C2`; tamper → descarta clon + baseline, `state:blocked`).
8. Extrae token con `remote_extract_verdict_token_file architect "$stdout_file"` (`C3`):
   - **`WAITING_HUMAN`:** verifica `collect_engineer_touched_files` vacío (si dejó cambios en disco → fail-closed `state:blocked`). Publica comentario saneado (`### [Arquitecto]`) + marcador `arch:issue=<N>:turn=<turn_hash>`, retira `run:arquitecto,state:running,state:needs-changes,state:blocked` (`state:needs-changes` por consistencia `M4`) y aplica `state:waiting-human`.
   - **`READY_FOR_REVIEW`:**
     - Valida `collect_engineer_touched_files` (no vacío, cero symlinks), `remote_check_architect_boundary` (`C2`: solo `docs/sprints/**/*.md`), chequeo de ADR sellado contra el blob `$base_sha` (`C1`: para toda ruta `adr-[0-9]{3}.*\.md$` tocada/borrada/renombrada que exista en `$base_sha`, `git show "$base_sha:<p>"` + `remote_is_sealed_adr_file` → si sellado, `state:blocked`), cero `Co-Authored-By`, y secret-scan (`diff "$base_sha"` + `log --format= --patch "$base_sha..HEAD"` + *untracked*).
     - Valida `arch/issue-$issue_number != $default_branch`.
     - Commitea cambios pendientes (`--no-verify`, fallback `docs(sprints): update docs for issue #<N>`) y ejecuta `git_push_trusted "$clone_dir" "$TRUSTED_REMOTE_URL" "HEAD:refs/heads/arch/issue-$issue_number"` (push rechazado → `state:blocked`).
     - Si no había PR abierto: crea PR con `gh pr create` incluyendo `Refs #<N>`, resumen saneado y marcador `arch:issue=<N>:turn=<turn_hash>`, **sin línea `ADR:`** (`I1`, garantizando auditoría *comment-only* de `@Revisor Técnico`); si `gh pr create` falla tras push → **rollback *best-effort*** (`N2`, `:refs/heads/arch/issue-$issue_number`) + `state:blocked`. Si triunfa, aplica `state:waiting-human` al PR.
     - Si ya había PR abierto: comenta el nuevo `head_sha` + resumen saneado en el PR y aplica `state:waiting-human`.
     - Comenta el enlace al PR + marcador `arch:issue=<N>:turn=<turn_hash>` en el Issue, retira `run:arquitecto,state:running,state:needs-changes,state:blocked` y aplica `state:waiting-human`.
   - **`BLOCKED` / error / timeout:** limpia clon, comenta diagnóstico saneado **sin** marcador de turno y transiciona a `state:blocked`.

#### Secuencia F — `run:arquitecto` en PR de documentación (`process_pr_architect`)
1. `poller.sh` lista PRs abiertos con `--label "run:arquitecto"` (dedup `<repo>:pr:<N>`).
2. Valida `remote_validate_labels`, `ARCHITECT_CMD`, `remote_resolve_architect_skill`, metadatos de 5 campos (`isCrossRepository=true` → `state:blocked`), `pr_head_ref != default_branch`, y `fetch_comments_split pr` (obteniendo `LAST_TRUSTED_COMMENT_ID` `I2`/`I3`).
3. Verifica idempotencia por `remote_architect_turn_hash "$pr_title" "$pr_body" "$LAST_TRUSTED_COMMENT_ID" "$head_before"` solo en `trusted_comments_file`.
4. En `--dry-run`: imprime `[DRY-RUN] ARCHITECT-PR <repo>#<N> (head_sha=<HEAD_BEFORE>, turn=<turn_hash>)` y continúa.
5. Prepara clon en `HEAD_BEFORE` (`ensure_clean_clone` + fetch `pull/$pr_number/head` + assert `FETCH_HEAD == HEAD_BEFORE` + fetch `origin "$base_ref"` para `diff_stat` + `git_snapshot_integrity`), aplica `state:running` e invoca `run_agent_headless`.
6. Verifica `git_verify_integrity` (`C2`) y extrae token con `remote_extract_verdict_token_file architect "$stdout_file"` (`C3`):
   - **`WAITING_HUMAN`:** exige árbol limpio, publica respuesta saneada + marcador `arch:pr=<N>:turn=<turn_hash>` y aplica `state:waiting-human`.
   - **`READY_FOR_REVIEW`:** valida frontera `docs/sprints/**/*.md` (`C2`) + ADR sellado sobre `$base_sha` (`C1`) + anti-symlink + no `Co-Authored-By` + secret-scan multi-commit, revalida `HEAD_AFTER == HEAD_BEFORE`, commitea (`--no-verify`) y pushea a `$TRUSTED_REMOTE_URL` (`HEAD:refs/heads/$pr_head_ref`; rechazo → `state:blocked`). Comenta nuevo `head_sha` + resumen saneado + marcador `arch:pr=<N>:turn=<turn_hash>`, retira `run:arquitecto,state:running,state:needs-changes,state:blocked` y aplica `state:waiting-human`.

#### Secuencia G — Multi-Repo *Opt-In*, Orden de Superficies y Pulido `MS6` (`M1`, `M6`)
1. Refactorizar el loop por repositorio a `process_repo "$repo_slug"`:
   - Declara `local -A seen_items=()` dentro de `process_repo` (no global, `M1`) usando claves `<repo_slug>:pr:<N>` y `<repo_slug>:issue:<N>`.
   - Orden determinista de superficies (`M6`): (1) PRs `run:revisor`, (2) Issues `run:revisor`, (3) PRs `run:ingeniero`, (4) Issues `run:ingeniero`, (5) PRs `run:arquitecto`, (6) Issues `run:arquitecto`.
   - Si falla la consulta de PRs/Issues de `repoA`, registra error saneado, incrementa `blocked_count` (para `--strict` exit `3`) y **continúa** procesando `repoB` sin abortar el tick.
   - Al cerrar cada repo, registra línea resumen `[REPO <repo_slug>] blocked=<B>` en log.
2. En `process_pr` (`run:revisor` → `state:approved`): añadir `state:waiting-human` a `--remove-label` (cierra la observación no bloqueante #2 de `ADR-009` `MS6`).

### Gates de Validación y Criterios de Aceptación

- [ ] `remote/lib.sh` permanece semánticamente pura y cubre `ARCHITECT_SKILL_DIR`, `ARCHITECT_TIMEOUT_SEC`, `remote_extract_verdict_token*` (`C3`), superficie `architect`, `remote_resolve_architect_skill`, `remote_check_architect_boundary` con exención de `adr-*.md` (`C2`), `remote_is_sealed_adr_file` (`C1`), `remote_architect_turn_hash`/`marker` y `remote_build_architect_prompt`.
- [ ] `remote/poller.sh` implementa `fetch_comments_split` con `id` + `LAST_TRUSTED_COMMENT_ID` (`I2`/`I3`), `process_issue_architect`, `process_pr_architect` (chequeo de ADR sellado sobre blob `$base_sha` incluyendo delete/rename `C1`, PR sin `ADR:` `I1`, rollback `N2`, sin push a `default_branch`), `process_repo` aislado multi-repo (`M1`/`M6`) y retiro de `state:waiting-human` al aprobar PRs.
- [ ] Tests sociables `GIVEN / WHEN / THEN / WHY` en `tests/test_remote_poller.sh` cubren: `WAITING_HUMAN` vs `READY_FOR_REVIEW`, preservación exacta de `rc=0/1/2` en la delegación (`N2`), editar ADR en borrador (OK), editar/des-sellar/borrar/renombrar ADR sellado (blocked `C1`), archivo fuera de `docs/sprints/**/*.md` o symlink (blocked `C2`), PR de doc sin `ADR:` auditado por `run:revisor` en modo comment-only (`I1`), re-añadir `run:arquitecto` tras corrida exitosa sin nuevo comentario humano → `IDEMPOTENT-SKIP` sin segundo comentario (`C4`), comentario de tercero no altera turno (`I3`), rollback `N2`, push a `default_branch` bloqueado, y multi-repo con 2 bare repos simultáneos (mismo `#1` + fallo aislado en repo 1).
- [ ] Validación real en caliente (`MS4`) con `opencode` headless (`remote-arquitecto` `I4` + `remote-revisor`) completando una iteración remota de PDR en `docs/sprints/` (Issue → `run:arquitecto` → PR → `run:revisor` → ajuste `run:arquitecto` → `state:approved` → merge) y un tick multi-repo con 2 repositorios *opt-in*.
- [ ] Las 4 suites previas (`T7` y `#36` preservados en `README.md` `M3`) y `tests/test_remote_poller.sh` pasan al 100% desde raíz y `/tmp`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Extensión de librería pura `remote/lib.sh` (`ARCHITECT_SKILL_DIR`, `ARCHITECT_TIMEOUT_SEC`, `remote_extract_verdict_token*` `C3`, superficie `architect`, `remote_resolve_architect_skill`, `remote_check_architect_boundary` con exención `adr-*.md` `C2`, `remote_is_sealed_adr_file` `C1`, `arch_turn_hash`/`marker`, `remote_build_architect_prompt`) + suite sociable en `tests/test_remote_poller.sh`. | Sobre `ADR-009` (`b2de35e`); pureza semántica 100%. |
| **MS2** | Motor `remote/poller.sh`: `fetch_comments_split` con `id`/`LAST_TRUSTED_COMMENT_ID` (`I2`/`I3`), `process_issue_architect` y `process_pr_architect` (chequeo de ADR sellado contra blob `$base_sha` `C1`, PR sin `ADR:` `I1`, rollback `N2`, retiro de `state:waiting-human` en `process_pr`) + tests sociables sobre bare repo. | `MS1` certificado y commiteado. |
| **MS3** | Hardening multi-repo *opt-in* en `remote/poller.sh` (`process_repo` con `local -A seen_items` `M1`/`M6`, aislamiento de fallos por repo, resumen por repo) + tests sociables multi-repo (2 bare repos simultáneos) + actualización concisa de `README.md` (preservando `T7`/`#36` `M3`). | `MS2` certificado y commiteado. |
| **MS4** | Validación real en caliente (`--once --strict` con `opencode` headless: agente dedicado `remote-arquitecto` `I4` + `remote-revisor`) del ciclo remoto de PDR y tick multi-repo *opt-in* + cierre de `ADR-010`. | `MS3` certificado y commiteado; operación humana en repos descartables. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Evaluar `remote_is_sealed_adr_file` sobre el worktree post-agente | Rechazada (`C1`) | Un agente comprometido puede alterar `Estado` a `en implementación` o borrar/renombrar el ADR sellado; evaluar el blob en `$base_sha` cierra ese bypass. |
| Reutilizar `remote_is_denied_path` sin exención de `adr-*.md` para `@Arquitecto` | Rechazada (`C2`) | Bloquearía la creación e iteración de ADRs en borrador (`adr-010-*.md`), rompiendo `RF-04`. |
| Incluir línea `ADR:` en el PR de documentación del arquitecto | Rechazada (`I1`) | Activaría la certificación `N1` del revisor sobre el ADR en borrador (doble escritura); el PR del arquitecto usa `Refs #<N>` sin `ADR:` para auditoría *comment-only*. |
| Derivar el hash de turno desde el último comentario global (incluyendo terceros) | Rechazada (`I3`) | Permitiría a terceros perturbar el estado de turno; derivarlo de `LAST_TRUSTED_COMMENT_ID` mantiene coherencia con `RF-10` y `C3`. |
| Incluir `systemd --user` timers e integración con `install.sh` en `010` | Pospuesta | Decisión de producto explícita: mantener `010` acotado al mapa (`run:arquitecto` + multi-repo) y diferir timers/notificaciones a `Sprint 011`. |

---

## Consecuencias

**Positivas:**
- Completa los **3 roles de la tríada en remoto** (`run:arquitecto`, `run:revisor`, `run:ingeniero`) 100% operables desde GitHub web/App sin colisión de responsabilidades (`I1`).
- Protege determinísticamente los ADRs ya sellados contra edición, "des-sellado", borrado o renombre (`C1`).
- Permite operar múltiples proyectos del autor desde un único *poller* con aislamiento estricto de clones, baselines, deduplicación y fallos.

**Restricciones y riesgos:**
- El disparo sigue siendo `--once` manual hasta `Sprint 011` (`systemd --user` timers).
- La calidad de los PDRs iterados remotamente depende del modelo y `steps` (`15`–`25`) del agente dedicado `remote-arquitecto` (`I4`).
- Un `ADR` ya sellado (`implementado`) queda protegido contra edición remota por `@Arquitecto` (cualquier `## Addendum Arquitectónico` excepcional se realiza en local o en un sprint futuro).

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Modificado (`MS1`) — config `ARCHITECT_*`, `remote_extract_verdict_token*`, superficie `architect`, resolver/frontera (`adr-*.md` exento)/ADR sellado, `arch_turn_hash`/`marker`, prompt |
| `remote/poller.sh` | Modificado (`MS2`–`MS3`) — `fetch_comments_split` con `id`/`LAST_TRUSTED_COMMENT_ID`, `process_issue_architect`, `process_pr_architect` (sellado sobre `$base_sha`), `process_repo` multi-repo y retiro de `state:waiting-human` en aprobación |
| `tests/test_remote_poller.sh` | Modificado (`MS1`–`MS3`) — cobertura sociable de librería, frontera arquitecto, sellado `$base_sha`, comment-only en PR de doc, rollback, idempotencia y multi-repo (2 bare repos) |
| `README.md` | Modificado (`MS3`) — documentación de `run:arquitecto`, `ARCHITECT_CMD` y `REMOTE_REPOS` multi-repo (preservando `T7`/`#36`) |

---

## Historial de revisión

- **2026-12-08 — `Arquitecto`**: `v0` inicial alineado a `pdr-workflow-remoto.md` (`v4.2`) y `ADR-009` (`implementado`, `b2de35e`), acotado a `run:arquitecto` remoto para PDR/ADR + multi-repo *opt-in* (`MS1`–`MS4`).
- **2026-12-08 — `Revisor Técnico`**: `v0` — `Aprobado con condiciones` (`.minisprints/pdr-010-review.md`): `C1`–`C3` críticos (sellado ADR sobre `$base_sha`, exención `adr-*.md` en frontera, mecanismo token `architect`), `I1`–`I4` importantes y `M1`–`M6` menores.
- **2026-12-08 — `Arquitecto`**: `v1` — integración completa de `C1`–`C3`, `I1`–`I4` y `M1`–`M6` para re-auditoría antes de abrir `ADR-010`.
- **2026-12-08 — `Revisor Técnico`**: re-auditoría `v1` — `Aprobado con condiciones` (`.minisprints/pdr-010-review.md`): `C1`–`C3`/`I1`–`I4`/`M1`–`M6` cerrados limpios; detectado `C4` (excluir comentarios con `<!-- remote-triad:` de `LAST_TRUSTED_COMMENT_ID`) y menores `N1`/`N2`.
- **2026-12-08 — `Arquitecto`**: `v1.1` (`aprobado`) — integración de `C4` (opción A: `LAST_TRUSTED_COMMENT_ID` excluye comentarios propios del poller con `<!-- remote-triad:` + test de re-disparo sin input humano), `N1` (orden exacto `<id>\x1f<author.login>\x1f<body_b64>`) y `N2` (preservación exacta de `rc=0/1/2` en `remote_extract_verdict*`). Listo para abrir `ADR-010` y emitir `MS1`.
