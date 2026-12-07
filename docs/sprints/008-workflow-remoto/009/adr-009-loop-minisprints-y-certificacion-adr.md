# ADR-009 — Loop Completo de Mini-Sprints (`run:ingeniero` Primario) y Certificación de ADR

| Campo | Valor |
|---|---|
| **ID** | ADR-009 |
| **Título** | Loop Completo de Mini-Sprints (`run:ingeniero` Primario) y Certificación de ADR |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-07 |
| **PDR de origen** | [`pdr-009-loop-minisprints-y-certificacion-adr.md`](pdr-009-loop-minisprints-y-certificacion-adr.md), aprobado tras re-auditoría `v1` e integración `v1.1` (`N1`–`N3`, `M-b`–`M-f`) |
| **Decisiones relacionadas** | [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.1`, `aprobado limpio`); [`../008/adr-008-contrato-remoto-y-spike-headless.md`](../008/adr-008-contrato-remoto-y-spike-headless.md) (`implementado`, sin cambios) |

---

## 1. Contexto

`ADR-008` (`implementado`, `bdbeb09`) estableció la base del flujo remoto GitHub-first (`remote/lib.sh`, `remote/poller.sh` y `230` pruebas sociables) y cerró `M4` promoviendo **Plan B (`run:ingeniero` local)** a ejecutor primario tras la deprecación de Jules (`Plan A`). El PDR Funcional [`pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.1`, `aprobado limpio`) y el PDR Técnico [`pdr-009-loop-minisprints-y-certificacion-adr.md`](pdr-009-loop-minisprints-y-certificacion-adr.md) (`v1.1`, `aprobado`) formalizan el loop completo de mini-sprints sobre 1 repositorio *opt-in* con `opencode` headless como objetivo validado para `ENGINEER_CMD` (manteniendo el adaptador configurable).

El diseño particiona la entrega en **5 mini-sprints (`MS1`–`MS5`)** que integran los endurecimientos heredados de `ADR-008` (`@base64` por comentario, reintento único acotado ante veredicto inválido con `rc=0`) y cierran los vectores de privilegios entre los agentes headless y el *poller* gatekeeper (`C1`–`C4`, `N1`–`N3`).

---

## 2. Decisión

Se extiende el runner local `remote/lib.sh` + `remote/poller.sh` (preservando el 100% de compatibilidad con `ADR-008`) para completar el ciclo de mini-sprints bajo el principio **`poller.sh` como único gatekeeper de Git/GitHub**:

1. **Veredicto unificado (`VERDICT:`):** `pr` (`APPROVED`/`NEEDS_CHANGES`), `order` (`GO`/`GO_WITH_ADJUSTMENTS`/`NO_GO`) y `engineer` (`DONE`/`BLOCKED`), fail-closed ante cualquier anomalía.
2. **Defensa en profundidad (`C1`–`C4`, `N1`–`N3`):**
   - Doble frontera fail-closed para `@Ingeniero` (denylist dura + bloque `ALLOWED_PATHS:` obligatorio, cubriendo *untracked* y renombres).
   - Integridad `.git` (snapshot `sha256` de `.git/config`/`.gitattributes`/`.git/hooks/*`, `core.hooksPath=/dev/null`, `--no-verify`, `TRUSTED_REMOTE_URL` explícita con `-c credential.helper='!gh auth git-credential'`).
   - Marcadores de control válidos únicamente si `author.login ∈ TRUSTED_ACTORS`.
   - `env -i` + `AGENT_HOME`/`XDG_*` efímero (`AGENT_CONFIG_SEED`, `AGENT_SANDBOX_CMD` opcional), `remote_sanitize_output` (`gh[pousr]_`, `github_pat_`, claves) y `remote_scan_diff_secrets` pre-push.
   - Revisor 100% solo-lectura en certificación de ADR (`N1`): emite el bloque `<<<ADR_CONTENT_START>>>`..`<<<ADR_CONTENT_END>>>` y `poller.sh` valida `realpath` (`I8`), escribe, commitea y pushea con `CERTIFIED_SHA`.
   - Rollback *best-effort* de `origin/ms/issue-<N>` si `gh pr create` falla tras el push (`N2`).
3. **Entrega incremental en `MS1`–`MS5`:** `MS1` librería pura `remote/lib.sh`; `MS2` hardening `008` + auditoría de Issues `MSx`; `MS3` certificación controlada de `ADR-<NNN>`; `MS4` ejecutor primario `run:ingeniero` + `README.md`; `MS5` validación real en caliente con `opencode` headless sobre repo descartable.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.5` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar `MS5`.

<!-- Los registros incrementales ## 3.1 .. ## 3.5 serán anexados por @Revisor Técnico tras cada APROBADO para merge. -->

### 3.1. MS1 — Extensión de librería pura `remote/lib.sh` y suite sociable (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`2` archivos: `remote/lib.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.1.1 Construido:**

- `remote/lib.sh` (`1160` líneas): config atómica de 16 claves con rangos, `VERDICT:` unificado (`pr`/`order`/`engineer`), resolver de `ingeniero-sprint`, `ADR:` con `realpath`/anti-symlink, extracción de bloque ADR (N1), `ALLOWED_PATHS` + denylist/frontera (C1/I3/I4), saneo y secret-scan (C4), hash/marcadores/trust (C3) y prompts endurecidos (N1/I3/I4/I5). Pura (sin `gh`/`git`/`eval`/`source`/`jq`/`python3`).
- `tests/test_remote_poller.sh` (`1742` líneas, `100755`): `230` tests previos intactos + `161` nuevos (`391` totales) `GIVEN/WHEN/THEN/WHY`, cubriendo rangos, frontera, ADR symlink/escape, secretos, marcadores y neutralización.

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte de `@Ingeniero`: `bash -n` por archivo OK; `./tests/test_remote_poller.sh` `391/391`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; suites desde `/tmp` verdes; librería pura.
- Cruce estático: `352` sitios de `assert_*` + expansiones de loops + incrementos manuales ≈ `391`; `remote/lib.sh` sin `gh`/`git`/`eval`/`source`/`jq`/`python3` ejecutables; `worktree == index`; `0` untracked; `.minisprints/` ignorado; `docs/sprints/**`/`skills/**`/`install.sh`/`remote/poller.sh` intactos.
- Observaciones no bloqueantes para `MS2`/futuro: `AGENT_CONFIG_SEED` con `realpath` (symlinks), `.git-credentials`/`.netrc` en denylist y delimitación de un segundo `ALLOWED_PATHS:`.

**Estado tras MS1:** librería extendida y certificada; pendientes `MS2`–`MS5`. `ADR-009` permanece `en implementación`.

### 3.2. MS2 — Hardening `008` en `remote/poller.sh` y auditoría de Issues `MSx` (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS2 (`2` archivos: `remote/poller.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.2.1 Construido:**

- `remote/poller.sh` (`898` líneas, `100755`): preflight ampliado (`sha256sum`/`realpath`, `TRUSTED_ACTORS` vía `gh api user`), `fetch_comments_split` (`@base64` + `author.login`, trusted vs context), `prepare_agent_home` (`env -i` + `AGENT_HOME`/`XDG_*` efímero, seed con `realpath` y rechazo de symlinks/especiales), `run_agent_headless` (sandbox tokenizado, sin `eval`), `run_reviewer_with_retry` (reintento único acotado), saneo `C4`, auditoría de Issues `MSx` (`process_issue_revisor`) con idempotencia `issue_hash` solo en `GO`/`NO_GO` y cross-check defensivo PR.
- `tests/test_remote_poller.sh` (`2217` líneas, `100755`): mock `gh` (`author\x1fbody_b64`, `gh api user`, `gh issue list`, `gh pr view`) + `461` tests (`391` previos + `70`).

**3.2.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` por archivo OK; `./tests/test_remote_poller.sh` `461/461`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; suites desde `/tmp`; `worktree == index`; `0` untracked; `remote/lib.sh`/`docs/sprints/**`/`skills/**`/`install.sh`/`README.md` intactos.
- Verificación: `I1` (symlinks anidados fuera del `AGENT_HOME` rechazados), `I2` (cross-check PR), `I3` (grep literal del marcador de Issue), `I4` (`AGENT_SANDBOX_CMD` tokenizado, sin `eval`) y `M1`–`M7` integrados.
- Observaciones no bloqueantes: dry-run crea `TMP_WORK`/temp de comentarios; el cross-check PR podría preferir un set de PRs (error transitorio); el workdir del reviewer de orden es `TMP_WORK`; seed relativo; reintento de PR bloqueado en mismo head (heredado).

**Estado tras MS2:** hardening y auditoría de Issues certificados; pendientes `MS3`–`MS5`. `ADR-009` permanece `en implementación`.

### 3.3. MS3 — Certificación controlada de `ADR-<NNN>` en PRs aprobados (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS3 (`2` archivos: `remote/poller.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.3.1 Construido:**

- `remote/poller.sh` (`1237` líneas, `100755`): capa reutilizable `git_safe`/`git_snapshot_integrity`/`git_verify_integrity`/`ensure_clean_clone`/`capture_trusted_remote_url`/`git_push_trusted`; baseline persistente `$DATA_DIR/repos/<owner>__<repo>.integrity.sha256` verificado **antes** del fetch/checkout del PR head (fix de orden); `git_push_trusted` con `protocol.file.allow=never` condicional por esquema (sin ban en ruta local/`file://`); detección `ADR:` (`0` → comment-only, `>1` → blocked, `1` → `remote_validate_adr_path`) y `isCrossRepository=true` fail-closed; certificación `N1` (revisor read-only, `git status --porcelain` vacío, extracción del bloque, `strip_adr_block`, `only_adr_modified` con `status -z`, secret-scan, commit/push con `CERTIFIED_SHA`, dos marcadores de idempotencia, push rechazado → `state:blocked`).
- `tests/test_remote_poller.sh` (`2509` líneas): mock de 5 campos + flags de mutación del reviewer + `517` tests (`461` previos + `56`).

**3.3.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` por archivo OK; `./tests/test_remote_poller.sh` `517/517`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; suites desde `/tmp`; `worktree == index`; `0` untracked; `remote/lib.sh`/`docs/sprints/**`/`skills/**`/`install.sh`/`README.md` intactos.
- Verificación: `C1` (ban condicional por esquema; push local de test funciona), `I1` (baseline persistente verificado antes del fetch/checkout; tamper → descarte + re-clone), `I2` (`git_safe` acotado), `I3` (fork fail-closed), `I4`/`I5`/`M1`–`M5` integrados.
- Residual cerrado: `ensure_clean_clone` re-clona **antes** de fetchear `pull/N/head` y hacer checkout, de modo que el commit/push posterior opera sobre `HEAD_BEFORE`.

**Estado tras MS3:** certificación controlada de ADR certificada; pendientes `MS4`–`MS5`. `ADR-009` permanece `en implementación`.

### 3.4. MS4 — Ejecutor primario `run:ingeniero` (Issue y PR) y `README.md` (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS4 (`3` archivos: `remote/poller.sh`, `tests/test_remote_poller.sh` y `README.md`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.4.1 Construido:**

- `remote/poller.sh` (`2085` líneas, `100755`): ejecutor primario `run:ingeniero` con resolución perezosa de `ENGINEER_CMD`/skill (`C1`/`I2`, sin romper configuraciones solo-revisor de `ADR-008`); helpers `collect_engineer_touched_files` (diff `base..HEAD` + `status --porcelain -z --untracked-files=all`, ambos lados de `R*`/`C*`, `M5`), `validate_engineer_output_and_commit` (doble frontera `C1`/`I3`/`M-f`, anti-symlink `M1`, `Co-Authored-By` `M6`, secret-scan `C4`, commit con `COMMIT_MSG` opcional e identidad fallback `I5`) y `read_repo_governance_notes` (`I4`); `process_issue_engineer` (`state:go` → rama `ms/issue-<N>` + PR `Closes #<N>` con `ALLOWED_PATHS`/`ADR:`/marcador, `state:waiting-human` retirando `state:go` `I1`, rollback `N2`) y `process_pr_engineer` (`state:needs-changes` → push de corrección a `refs/heads/<headRefName>`, `HEAD_AFTER == HEAD_BEFORE`, presupuesto combinado PR+Issue `C3`, marcador `eng:pr=<N>:run=<K>`); loop principal ampliado con dedup por tick `M2` y cross-check PR↔Issue; `usage()` actualizado. Fallos de preparación del clon publican bloqueo **sin** marcador de presupuesto (`R1`) y `--dry-run` no muta ante precondiciones fallidas (`R2`).
- `tests/test_remote_poller.sh` (`3021` líneas, `100755`): mock `gh` ampliado (`pr list` por `--label`/`--head`, `pr create`, `repo view`, `issue view --json body`, `pr view` de 5 campos/`headRefOid`/`number`) + `engmock`, fixture *bare* offline con `refs/pull/12/head`, y `609` tests (`517` previos + `92`).
- `README.md` (`+9`): sección aditiva "Remote Runner (Opt-In)" documentando `run:revisor`/`run:ingeniero`, `ENGINEER_CMD`, `ALLOWED_PATHS:`/`END_ALLOWED_PATHS` y `MAX_ENGINEER_RUNS` (`1..2`), preservando los `7` tokens `T7` y los tokens de `#36`.

**3.4.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` por archivo OK; `./tests/test_remote_poller.sh` `609/609`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39` (T7 OK); `38/38`; suites desde `/tmp`; `worktree == index`; `0` untracked; `remote/lib.sh`/`docs/sprints/**`/`skills/**`/`install.sh` intactos.
- Verificación: `C1` (resolver con hub padre/`REPO_ROOT`; doble frontera con *untracked* y renombres), `C2`/`I1` (baseline antes de fetch/checkout; tamper → descarte), `C3` (presupuesto confiable `1..2`, PR+Issue, marcador de tercero ignorado), `C4` (secret-scan pre-push sobre trackeado/untracked), `I1` (`state:go` retirado en éxito), `I2` (`ENGINEER_CMD` sin comillas + primer token), `I3` (fetch de `origin/$base_ref`), `I5` (push rechazado → bloqueo), `M1`–`M6` y `N2` (rollback de rama) integrados; `R1`/`R2` cerrados.
- Observaciones no bloqueantes para `MS5`/futuro: el secret-scan cubre el árbol final pero no un histórico con secreto commiteado y luego revertido (conviene añadir `git diff "$base_sha" HEAD` al scan); el presupuesto asume que la identidad del poller está en `TRUSTED_ACTORS`; diagnóstico de frontera genérico; marcador `eng:issue` propagado en el cuerpo del PR.

**Estado tras MS4:** ejecutor primario `run:ingeniero` (Issue y PR) y `README.md` certificados; pendiente `MS5`. `ADR-009` permanece `en implementación`.

### 3.5. MS5 — Parte 1: hardening (secret-scan multi-commit, diagnóstico de frontera, labels); Parte 2 diferida (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS5 **Parte 1** (`2` archivos: `remote/poller.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds). **`ADR-009` NO se sella:** la Parte 2 (validación real en caliente) no completó.

**3.5.1 Construido (Parte 1):**

- `remote/poller.sh` (`+50/−7`): `validate_engineer_output_and_commit` anexa `git log --format= --patch "$base_sha..HEAD"` al `scan_file` para detectar secretos commiteados y luego revertidos en el worktree/commits (cierra el hallazgo `#1` de MS4; límite de merges documentado `M4`); captura el motivo saneado de `remote_check_write_boundary` (`DENIED:<p>`/`OUT_OF_SCOPE:<p>`) en `ENGINEER_VALIDATION_REASON`, lo publica con la ruta en *code span* y longitud acotada (`M3`), propagándolo como `detail` en ambas secuencias; la transición exitosa del Issue a `state:waiting-human` retira además `state:needs-changes` (`M1`).
- `tests/test_remote_poller.sh` (`+44/−3`): `MOCK_ENG_MULTICOMMIT` (secreto commiteado en commit 1, borrado sólo del secreto en commit 2 → diff neto no vacío, detección por scan multi-commit y no por “diff vacío”) + `ms4_issue_out_of_scope` (`OUT_OF_SCOPE:` + *code span*) + aserciones `DENIED:`/*code span* en `ms4_issue_forbidden`; `620` tests (`609` + `11`).

**3.5.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` OK; `./tests/test_remote_poller.sh` `620/620`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; suites desde `/tmp`; `worktree == index`; `0` untracked; `remote/lib.sh`/`README.md`/`docs/sprints/**`/`skills/**`/`install.sh` intactos; sin `git commit`.
- Verificación: `I1` (comando `opencode` fijado + `AGENT_CONFIG_SEED` absoluto + `REVIEWER_MAX_ATTEMPTS=2`, validado con prompt trivial → `VERDICT: APPROVED`), `I2` (no se fabricó éxito; el `Issue #2` del repo descartable quedó `state:blocked` con diagnóstico), `I3` (test multi-commit válido), `M1`/`M3`/`M4` aplicados.

**3.5.3 Parte 2 — bloqueo operativo (no es defecto de la Parte 1):**

- La corrida real (`sanahujadev/sanahuja-dev-web`, Issue `#2`) hizo `--once --dry-run` (`[DRY-RUN] AUDIT-ISSUE`, `rc=0`) y luego fail-closed sin `VERDICT:` dentro de `TURN_TIMEOUT_SEC`: el agente **`build` por defecto** de `opencode` entra en un loop de `Glob`/`Read` (el skill instruye leer en disco y las tools están disponibles) y no cierra veredicto; `external_directory: ask` se auto-rechaza en no-interactivo y el `*: allow` del built-in vence a los denies; `timeout` sin `-k` no escala a SIGKILL. Bug adicional: `prepare_agent_home` expande mal `${seed_abs#~/}` (el `~/` se tilde-expande antes de comparar), por lo que `AGENT_CONFIG_SEED=~/…` falla (con ruta absoluta funciona).
- **Decisión (retry):** ejecutor reviewer dedicado **sin herramientas** (`opencode run --agent <reviewer> --model …`, `steps: 1..2`, `permissions` deny `read/edit/glob/grep/list/bash/task/webfetch/websearch/external_directory`) + directiva en el prompt remoto “no uses tools; los datos están inline” (`remote/lib.sh`) + `timeout -k` en `run_agent_headless` (`remote/poller.sh`) + seed absoluto / fix `~/` (`remote/lib.sh`). Como toca `lib.sh`/`poller.sh`, se difiere a un **follow-up (MS5-bis/MS6)** bajo nueva orden; el sellado `implementado` queda condicionado a que ese ciclo real complete.

**Estado tras MS5 Parte 1:** hardening entregado y certificado; Parte 2 bloqueada por el executor reviewer; `ADR-009` permanece `en implementación` (pendiente reintento en caliente y sellado).

### 3.6. MS6 — Hardening del ejecutor headless + validación real en caliente y cierre (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS6 (`3` archivos: `remote/lib.sh`, `remote/poller.sh`, `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero` + corrida real en caliente, validada estáticamente (sin ejecutar suites ni builds). **Sellado final de `ADR-009` en `implementado`.**

**3.6.1 Construido:**

- `remote/lib.sh`: directiva explícita **no-tools / datos inline** en `remote_build_pr_prompt` y `remote_build_order_prompt` (skill/metadatos/comentarios/diff/ADR provistos inline; prohibición de `read/edit/glob/grep/list/bash/task/webfetch/websearch`); fix del strip `~/` con patrón escapado `${raw_seed#\~/}` usando `$HOME` (seguro bajo `set -u`). Pureza preservada (solo `printf` y el patrón).
- `remote/poller.sh`: mismo fix `~/` con `$REAL_HOME` en `prepare_agent_home`; `timeout -k 10s` en **ambas** ramas de `run_agent_headless` (con y sin `AGENT_SANDBOX_CMD`); `ENGINEER_VALIDATION_REASON` normaliza además `]`/`)`/`@` a `_`.
- `tests/test_remote_poller.sh` (`+18`, `638`): directiva no-tools en ambos prompts; matriz acepta/rechaza de `~/`; copia end-to-end del seed vía poller (`seed_marker`); spy de `timeout` acotado verificando `-k 10s` en ambas ramas.

**3.6.2 Validación real en caliente (auditada):**

- Perfil dedicado: `remote-revisor` (`permission {"*":"deny"}`, `steps: 2`) y `remote-engineer` (`read/edit/write/glob/grep/list/bash` allow, `external_directory` deny, `steps: 30`); `AGENT_CONFIG_SEED` con perfil de agente + `auth.json`.
- Ciclo en `sanahujadev/sanahuja-dev-web`: Etapa 1 `Issue #2` (`run:revisor`, `state:go`, hash `issue=2:hash=9342e48a2698`, idempotencia en re-disparo) → Etapa 2 `run:ingeniero` (rama `ms/issue-2`, PR `#3` con `Closes #2`, `ALLOWED_PATHS`, `ADR`, marcador `eng:issue=2:run=1`) → Etapa 3 `run:revisor` (`certified_sha=9fedef16…`, commit solo-ADR, checklist `Squash & Merge`) → Etapa 4 `Squash & Merge` humano (`head_sha == certified_sha`; squash `5e3cd12e…` con `adr-009-smoke.md` + `smoke.txt`; `Issue #2` cerrado; rama borrada).
- Honestidad `I2`: un `rc=137` transitorio de Etapa 1 se resolvió subiendo `TURN_TIMEOUT_SEC` a `480` (config), sin fabricar éxito.
- Observaciones no bloqueantes: `state:waiting-human`+`state:approved` coexisten tras la certificación (preexistente de MS3); `master` del repo descartable (el poller resuelve la rama); latencia de propagación de labels; el squash del repo descartable recibió un `Co-authored-by` humano (no atribución de IA; commits del PR limpios).

**Estado tras MS6:** ejecutor headless endurecido y ciclo completo validado en caliente; **`ADR-009` sellado `implementado`**.

---

## 4. Motivo y alternativas descartadas

- **Dar `GH_TOKEN` / `git push` a `@Ingeniero` o `@Revisor Técnico`:** descartado por violar mínimo privilegio (`I1`); `poller.sh` centraliza toda operación Git/GitHub.
- **Perfil write-capable para `@Revisor Técnico` al certificar ADR:** descartado frente a la opción (a) de `N1` (revisor read-only emitiendo bloque estructurado; `poller.sh` único escritor), que reutiliza el perfil ya validado en `ADR-008` y elimina superficie de escritura del revisor.
- **Exclusión silenciosa de archivos prohibidos:** descartada (`I3`); toda violación de frontera es fail-closed (`state:blocked`, sin push).
- **`agy` headless y `systemd --user` timers en `009`:** pospuestos; `opencode` ya está validado y `ENGINEER_CMD` queda desacoplado para futuros CLIs.

---

## 5. Consecuencias

**Positivas:**
- Completa el ciclo de mini-sprints 100% operable desde GitHub web/App sin copy/paste móvil y sin depender de Jules.
- Garantiza *1 commit MSX = implementación + ADR* en `main` mediante certificación controlada y `Squash & Merge` con `CERTIFIED_SHA`.
- Cierra los vectores de escalada de privilegios entre agente headless y poller (`C1`–`C4`, `N1`–`N3`).

**Restricciones y riesgos:**
- Cada orden `MSx` en Issue debe declarar explícitamente `ALLOWED_PATHS:`.
- Sin `AGENT_SANDBOX_CMD` (p. ej. `bwrap`), `AGENT_HOME` protege frente a lecturas implícitas de `$HOME` pero no aísla rutas absolutas legibles por el UID.
- `remote_scan_diff_secrets` es una defensa heurística de texto plano (no inspecciona binarios ni secretos partidos/codificados).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Implementado (`MS1` + `MS6`) — config, `VERDICT:`, `ADR:`, `ALLOWED_PATHS`, denylist/secret-scan, saneo, `issue_hash`, prompts endurecidos + directiva no-tools/inline y fix `~/` (`$HOME`) |
| `remote/poller.sh` | Implementado (`MS2`–`MS4` + `MS5 Parte 1` + `MS6`) — hardening, auditoría de Issues, certificación ADR, `run:ingeniero`, secret-scan multi-commit, `timeout -k`, fix `~/` (`$REAL_HOME`) y diagnóstico de frontera |
| `tests/test_remote_poller.sh` | Implementado (`MS1`–`MS4` + `MS5 Parte 1` + `MS6`, `638` tests) |
| `README.md` | Implementado (`MS4`) — flujo `run:ingeniero`, `ALLOWED_PATHS`, `ENGINEER_CMD` y certificación `ADR` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/lib.sh` pura ampliada y suite sociable verificadas en verde.
- [x] `MS2`: endurecimientos `008` (`@base64`, `TRUSTED_ACTORS`, `env -i`/`AGENT_HOME`, `REVIEWER_MAX_ATTEMPTS`) y auditoría de Issues `MSx` verificados en verde.
- [x] `MS3`: certificación controlada de `ADR-<NNN>` (revisor read-only `N1`, integridad `.git` `C2`, `realpath` `I8`, `CERTIFIED_SHA`) verificada en verde.
- [x] `MS4`: ejecutor primario `run:ingeniero` (Issue y PR, doble frontera `C1`, rollback `N2`, presupuesto `1..2`) y `README.md` verificados en verde.
- [x] `MS5`: validación real en caliente (`--once --strict` con `opencode` headless) del ciclo completo Issue → PR → certificación `ADR` → `Squash & Merge` sobre repo descartable + verificación de aislamiento. *(Parte 1 certificada en `## 3.5`; Parte 2 completada por `MS6`.)*
- [x] `MS6`: hardening del ejecutor headless (no-tools/inline, `timeout -k 10s`, fix `~/` con `set -u`, diagnóstico de frontera) + validación real en caliente y cierre verificados en verde (`638/638`).
- [x] Las 4 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) y `tests/test_remote_poller.sh` pasan al 100% desde la raíz y desde `/tmp`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Extensión de librería pura `remote/lib.sh` + suite sociable | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Hardening `008` (`@base64`, `TRUSTED_ACTORS`, `env -i`/`AGENT_HOME`, retry) + auditoría de Issues `MSx` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2` |
| MS3 | Certificación controlada de `ADR-<NNN>` (revisor read-only `N1`, integridad `.git`, `CERTIFIED_SHA`) | Implementado; auditado `APROBADO para merge`; registrado en `## 3.3` |
| MS4 | Ejecutor primario `run:ingeniero` (Issue y PR, doble frontera `C1`, rollback `N2`, presupuesto `1..2`) + `README.md` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.4` |
| MS5 | Validación real en caliente (`opencode` headless) sobre repo descartable + cierre | **Parte 1** registrada en `## 3.5`; **Parte 2** (validación en caliente) completada por `MS6` (agente sin tools) |
| MS6 | Hardening del ejecutor headless (no-tools/inline, `timeout -k`, fix `~/`) + validación real en caliente y cierre | Implementado; auditado `APROBADO para merge`; registrado en `## 3.6`; `ADR-009` sellado `implementado` |

---

## 9. Features resueltos en este incremento

*(Todos los mini-sprints (`MS1`–`MS4`, `MS5 Parte 1`, `MS6`) certificados por `@Revisor Técnico`.)*

**MS1 (registrado):**

- `remote/lib.sh` extendida: config atómica (16 claves + rangos), `VERDICT:` unificado (`pr`/`order`/`engineer`), resolver de `ingeniero-sprint`, `ADR:` con `realpath`/anti-symlink y extracción de bloque (N1), `ALLOWED_PATHS` + denylist/frontera (C1/I3/I4), saneo/secret-scan (C4), hash/marcadores/trust (C3) y prompts endurecidos; `391` tests sociables.

**MS2 (registrado):**

- `remote/poller.sh`: `fetch_comments_split` (`@base64`+`author.login`, trusted vs context), `env -i` + `AGENT_HOME` efímero con seed `realpath`/anti-symlink, `AGENT_SANDBOX_CMD` tokenizado, `run_reviewer_with_retry` acotado, saneo `C4` y auditoría de Issues `MSx` con idempotencia `issue_hash` (GO/NO_GO) + cross-check PR; `461` tests sociables.

**MS3 (registrado):**

- `remote/poller.sh`: capa de integridad `.git`/push confiable con baseline persistente y `ensure_clean_clone` antes del fetch/checkout; certificación controlada de `ADR-<NNN>` (`N1`) con revisor read-only, extracción del bloque, `only_adr_modified`, secret-scan, commit/push con `CERTIFIED_SHA` y doble marcador; `isCrossRepository`/`ADR:` fail-closed; `517` tests sociables.

**MS4 (registrado):**

- `remote/poller.sh`: ejecutor primario `run:ingeniero` sobre Issues (`state:go` → `ms/issue-<N>` + PR `Closes #<N>`) y PRs (`state:needs-changes` → push de corrección), con resolver perezoso `C1`/`I2`, doble frontera fail-closed (`C1`/`I3`/`M-f`) sobre índice/`untracked`/renombres, anti-symlink `M1`, rechazo `Co-Authored-By` `M6`, secret-scan `C4`, presupuesto confiable `1..2` combinado `C3`, integridad `.git` `C2`, rollback `N2` y `--dry-run` sin mutaciones (`R1`/`R2`); `609` tests sociables; `README.md` documenta el flujo opt-in preservando `T7`/`#36`.

**MS5 — Parte 1 (registrado):**

- `remote/poller.sh`: secret-scan sobre histórico `base..HEAD` (`git log --format= --patch`) para cerrar el vector commit-then-revert; `ENGINEER_VALIDATION_REASON` con el motivo saneado de frontera (`DENIED:`/`OUT_OF_SCOPE:` en *code span*, acotado); retiro de `state:needs-changes` en la transición exitosa del Issue. `tests/test_remote_poller.sh`: cobertura sociable del vector multi-commit (diff neto no vacío) y del diagnóstico de frontera; `620` tests. **Parte 2 (validación en caliente) pendiente** por el tool-loop del reviewer `opencode`; no se sella.

**MS6 (registrado):**

- `remote/lib.sh`: directiva no-tools/datos inline en los prompts de reviewer (pr/order) y fix `~/` con patrón escapado y `$HOME` (seguro bajo `set -u`), manteniendo pureza. `remote/poller.sh`: fix `~/` con `$REAL_HOME`, `timeout -k 10s` en ambas ramas de `run_agent_headless`, y normalización `]`/`)`/`@` en el diagnóstico de frontera. `tests/test_remote_poller.sh`: `+18` tests (`638`). Corrida real completa en repo descartable (Issue → PR → certificación `ADR` con `CERTIFIED_SHA` → `Squash & Merge` con 1 commit código+ADR), con agente reviewer sin tools; `ADR-009` sellado `implementado`.

---

## 10. Fuera del incremento actual

- Iteración remota de PDR/ADR vía `run:arquitecto` (`Sprint 010`).
- Operación multi-repo *opt-in* concurrente y `systemd --user` timers / integración con `install.sh` (`Sprint 010`/`011`).
- Notificaciones push ligeras e identidad bot separada (`Sprint 011`).

---

## Historial

- **2026-12-07 — `Arquitecto`**: inicialización de `ADR-009` tras aprobar `PDR-009` `v1.1` (con `C1`–`C4`, `I1`–`I9`, `N1`–`N3` y `M-a`–`M-f` integrados) y sellar `pdr-workflow-remoto.md` `v4.1` (`aprobado limpio`); estado `en implementación`.
- **2026-12-07 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `391/391` lib+poller, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked). Ajustes `I1`–`I7`/`M1`–`M8` verificados. Observaciones no bloqueantes para `MS2`: `realpath` del `AGENT_CONFIG_SEED` (symlinks) y `.git-credentials`/`.netrc` en denylist. `ADR-009` permanece `en implementación` (pendientes MS2–MS5).
- **2026-12-07 — `Revisor Técnico`**: certificación `## 3.2` de **MS2** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `461/461`, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked). Ajustes `I1`–`I4`/`M1`–`M7` verificados (symlinks anidados, cross-check PR, grep de idempotencia, sandbox tokenizado). Observaciones no bloqueantes para `MS3`/`MS5`: dry-run crea `TMP_WORK`, cross-check PR ante error transitorio, workdir del reviewer de orden, seed relativo, reintento de PR bloqueado en mismo head. `ADR-009` permanece `en implementación` (pendientes MS3–MS5).
- **2026-12-07 — `Revisor Técnico`**: certificación `## 3.3` de **MS3** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `517/517`, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked). Verificados `C1` (ban de `file` condicional; push local de test), `I1` (baseline persistente antes del fetch/checkout + re-clone), `I2`–`I5` y `M1`–`M5`. Observaciones no bloqueantes: diagnóstico de push genérico, `http://` sin helper, dry-run crea `TMP_WORK`, worktree reset por checkout forzado. `ADR-009` permanece `en implementación` (pendientes MS4–MS5).
- **2026-12-07 — `Revisor Técnico`**: certificación `## 3.4` de **MS4** tras `APROBADO para merge` del `git diff --cached` (`3` archivos; `609/609`, `43/43`, `39/39`, `38/38`, `3` paquetes; `worktree == index`; `0` untracked). Verificados `C1` (resolver hub padre/`REPO_ROOT`; doble frontera con untracked y renombres), `C2`/`I1` (baseline antes de fetch/checkout), `C3` (presupuesto combinado PR+Issue), `C4` (secret-scan pre-push), `I1`/`I2`/`I3`/`I5`, `M1`–`M6`, `N2` y `R1`/`R2`. Observaciones no bloqueantes para `MS5`: secret-scan ante histórico multi-commit (`git diff "$base_sha" HEAD`), `TRUSTED_ACTORS ⊇` identidad del poller, diagnóstico de frontera genérico, marcador `eng:issue` en cuerpo del PR. `ADR-009` permanece `en implementación` (pendiente MS5).
- **2026-12-07 — `Revisor Técnico`**: certificación **parcial** de `## 3.5` de **MS5 Parte 1** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `620/620`, `43/43`, `39/39`, `38/38`, `3` paquetes; `worktree == index`; `0` untracked). Verificados `I1` (comando `opencode` + seed absoluto + `REVIEWER_MAX_ATTEMPTS`), `I2` (no se fabricó éxito; `Issue #2` en `state:blocked`), `I3` (test multi-commit con diff neto no vacío), `M1`/`M3`/`M4`. **Parte 2 (validación en caliente) ABORTADA** por el tool-loop del agente `build` de `opencode` (sin `VERDICT:`), `timeout` sin `-k` y bug de expansión `~/` del seed; decisión: reintento con agente reviewer sin tools + `steps` + `timeout -k` en follow-up. **`ADR-009` NO se sella** (permanece `en implementación`).
- **2026-12-07 — `Revisor Técnico`**: certificación `## 3.6` de **MS6** tras `APROBADO para merge` del `git diff --cached` (`3` archivos; `638/638`, `43/43`, `39/39`, `38/38`, `3` paquetes; `worktree == index`; `0` untracked). Verificados `C1`/`I1'` (patrón `${raw_seed#\~/}` en ambos archivos; `$HOME` en `lib` y `$REAL_HOME` en `poller`, seguro bajo `set -u`), directiva no-tools/inline en ambos prompts, `timeout -k 10s` en ambas ramas y normalización `M3'`. Validación real en caliente auditada: `Issue #2` → `PR #3` (`certified_sha=9fedef16…`) → `Squash & Merge` (`5e3cd12e…`, 1 commit código+ADR), `Issue #2` cerrado, rama borrada; `head_sha == certified_sha` verificado; timeout transitorio manejado sin fabricar éxito. **`ADR-009` sellado `implementado`.**
