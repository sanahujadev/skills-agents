# PDR-009 — Loop Completo de Mini-Sprints (`run:ingeniero` Primario) y Certificación de ADR

> Propuesta de Decisión de Diseño. Documento previo al ADR-009.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1.1` — integrados `N1`–`N3` y `M-b`–`M-f` de la Re-auditoría en `.minisprints/pdr-009-review.md`)
> Fecha de propuesta: 2026-12-06
> Última iteración: 2026-12-07
> Requerimientos relacionados: [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.1`, `aprobado limpio`); [`../008/adr-008-contrato-remoto-y-spike-headless.md`](../008/adr-008-contrato-remoto-y-spike-headless.md) (`implementado`)

---

## Contexto

`ADR-008` (`implementado`, `bdbeb09`) validó los cimientos del flujo remoto GitHub-first (`remote/lib.sh`, `remote/poller.sh` y `230` pruebas sociables): aislamiento de clones, mínimo privilegio por entorno, marcador determinista `VERDICT:`, idempotencia por `head_sha` y ejecución real en caliente de `opencode` headless sobre un PR descartable (`run:revisor` en modo solo-comentario).

La medición `M4` de `ADR-008` (`§3.3.3`) cerró la decisión de producto para `@Ingeniero`: debido al cierre anunciado de Jules (solo lectura `2026-11-11`, apagado `2026-12-31`, reportado por el autor), **Plan B (`run:ingeniero` local)** asciende a **ejecutor primario** y **Plan A (Jules)** queda deprecado. El objetivo validado de `ENGINEER_CMD` en `Sprint 009` es **`opencode` headless**, manteniendo el adaptador agnóstico y configurable por `remote.conf`.

Además, `ADR-008` dejó dos hallazgos técnicos a integrar en `Sprint 009`:
1. **Veredicto inválido transitorio (`ADR-008` `§3.3.3`):** en la corrida 1 del spike real, el modelo devolvió una salida sin línea final `VERDICT:` válida; el *poller* falló cerrado correctamente (`state:blocked`), pero conviene endurecer el prompt y admitir un reintento único acotado ante `rc=0` con veredicto malformado.
2. **Separador US (`0x1f`) en cuerpos de comentarios (`ADR-008` `§3.2.2`):** blindar cada comentario con `@base64` en `gh --jq` (igual que título y *body*) para impedir corrupción del recorte de últimos `N` comentarios.

`Sprint 009` completa el **loop operativo completo de mini-sprints en GitHub** sobre 1 repositorio *opt-in* (sin auto-encadenamiento, manteniendo `--once` manual): auditoría de Issues `MSx` (`run:revisor`), ejecución desatendida de `@Ingeniero` (`run:ingeniero` en Issue y en PR tras `REQUIERE AJUSTES`) y certificación controlada de `ADR-<NNN>` en la rama del PR al emitir `APROBADO para merge`, cerrando todos los vectores de escalada de privilegios entre el agente headless y el *poller* gatekeeper (`C1`–`C4`).

---

## Decisión propuesta

1. **Extender `remote/lib.sh` y `remote/poller.sh` preservando compatibilidad con `ADR-008`:** todas las garantías de `ADR-008` (`I1`–`I7`, `--once`, `--dry-run`, `--strict`, `flock`, `230` pruebas previas) se mantienen intactas.
2. **Unificar el contrato de veredicto estructurado (`VERDICT:`) para las 3 superficies:**
   - `pr`: `APPROVED` → `state:approved`, `NEEDS_CHANGES` → `state:needs-changes`.
   - `order` (Issues `MSx`): `GO` / `GO_WITH_ADJUSTMENTS` → `state:go` (la distinción entre `GO` limpio y con ajustes vive en el comentario/bloque `### Ajustes para @Ingeniero` y en la línea `VERDICT:`, no en el label), `NO_GO` → `state:needs-changes`.
   - `engineer`: `DONE` → `state:waiting-human`, `BLOCKED` → `state:blocked`.
   Cualquier otra salida, ausencia o duplicación de `VERDICT:` falla cerrado (`state:blocked`).
3. **Endurecimientos heredados de `ADR-008` e identidad confiable en marcadores (`C3`):**
   - `@base64` por comentario junto a `author.login` en `gh --jq`.
   - **Identidad confiable (`C3`):** todos los marcadores de control (`remote-triad:pr=...`, `remote-triad:issue=...`, `remote-triad:eng:...`) se reconocen **únicamente** en comentarios cuyo `author.login` pertenezca a `TRUSTED_ACTORS` (default: el login autenticado de `gh api user --jq '.login'`). Los comentarios de terceros nunca pueden forjar `IDEMPOTENT-SKIP` ni alterar contadores de presupuesto.
   - Prompt endurecido + reintento único acotado (`REVIEWER_MAX_ATTEMPTS`, default `2`, rango `1..2`) **exclusivamente** cuando el revisor termina con `rc=0` y veredicto inválido transitorio (nunca ante *timeout*, error fatal o violación de frontera).
4. **Auditoría remota de Issues `MSx` (`run:revisor` en Issues):**
   - Idempotencia por digest `sha256` (12 hex chars) de `title + "\n" + body`: marcador `<!-- remote-triad:issue=<N>:hash=<hash12> -->`.
   - **Solo en dictámenes válidos (`I6`):** el marcador `issue=<N>:hash=<hash12>` se publica únicamente en `GO`, `GO_WITH_ADJUSTMENTS` o `NO_GO`; **nunca** en `state:blocked`, permitiendo re-activar `run:revisor` sobre el mismo hash tras un fallo transitorio.
5. **Ejecutor primario `run:ingeniero` (`ENGINEER_CMD`, objetivo validado `opencode` headless) con frontera de privilegios endurecida (`C1`–`C4`):**
   - **Entorno mínimo explícito, sandbox `HOME`/`XDG_*` y saneo de salida (`C4`, `N3`):** `REVIEWER_CMD` y `ENGINEER_CMD` se invocan con `env -i` + whitelist mínima (`PATH`, `TERM`, `LANG`, `LC_ALL` y variables explícitamente listadas en `AGENT_ENV_ALLOWLIST` si el CLI las requiere; jamás `GH_TOKEN`, `GITHUB_TOKEN`, `GH_HOST`, `SSH_AUTH_SOCK` ni credenciales ajenas), `GH_CONFIG_DIR` vacío, y un **`HOME`/`XDG_*` efímero aislado por corrida (`AGENT_HOME`)** que recibe únicamente la semilla mínima de config del CLI (`AGENT_CONFIG_SEED`, p. ej. config de `opencode`, nunca `~/.ssh` ni `~/.config/gh`). Se admite opcionalmente `AGENT_SANDBOX_CMD` (p. ej. `bwrap`) y se documenta que, sin contenedor/namespace del SO, `HOME` aislado protege frente a lecturas implícitas de `$HOME` pero no restringe rutas absolutas legibles por el UID. Toda salida publicada en GitHub pasa por `remote_sanitize_output` (`gh[pousr]_`, `github_pat_`, claves API/privadas) y todo diff pasa un **secret-scan** pre-push.
   - **Doble frontera de escritura fail-closed (`C1`, `I3`, `M-f`):**
     1. **Denylist dura (fail-closed):** cualquier archivo creado, modificado, eliminado, *untracked* o renombrado (evaluando ambos lados del renombre) que coincida con `.git/**`, `.github/**`, `.gitattributes`, `.gitmodules`, `docs/sprints/**/adr-*.md`, `.minisprints/**`, `remote/**`, `install.sh`, `tests/validate_skills.sh`, `tests/test_validate_skills.sh`, `tests/test_triad_skills.sh`, `tests/test_install.sh`, o patrones de secretos (`.env`, `.env.*`, `*.pem`, `*.key`, `id_rsa*`, `id_ed25519*`) aborta de inmediato a `state:blocked` sin commit ni push (nunca exclusión silenciosa).
     2. **Allowlist explícita por orden (fail-closed):** cada Issue `MSx` debe declarar un bloque delimitado `ALLOWED_PATHS:` (rutas/prefijos relativos sin `..` ni comodines raíz; termina en línea vacía, encabezado `#` o `END_ALLOWED_PATHS`). `poller.sh` exige `touched_files ⊆ allowed_paths` (incluyendo *untracked* y ambos extremos de renombres); sin declaración válida o ante cualquier archivo fuera de la lista → `state:blocked` sin push.
   - **Integridad de `.git`, push confiable y rollback de PR (`C2`, `M-e`, `N2`):** antes de invocar al agente, `poller.sh` toma snapshot `sha256` de `.git/config`, `.gitattributes` (si existe) y listado de `.git/hooks/*`, y construye la URL remota confiable (`TRUSTED_REMOTE_URL`). Tras la ejecución, si `.git/config`, `.gitattributes` o `.git/hooks/*` fueron alterados → `state:blocked`. Todos los comandos `git` post-agente se ejecutan con `-c core.hooksPath=/dev/null -c core.fsmonitor=false -c core.autocrlf=false -c protocol.file.allow=never`, `commit --no-verify` y `git -c credential.helper='!gh auth git-credential' push --no-verify "$TRUSTED_REMOTE_URL" "HEAD:refs/heads/$branch"`. Si `gh pr create` falla tras un `push` exitoso (`N2`), `poller.sh` ejecuta rollback *best-effort* borrando `ms/issue-<N>` en remoto y transiciona a `state:blocked` con diagnóstico explícito (evitando la trampa `M6`).
   - **Precondiciones, presupuesto y gobernanza (`I1`, `I4`, `M3`, `M6`, `M7`):** techo `MAX_ENGINEER_RUNS` en rango `1..2` (default `2`, alineado a `RF-07`); toolchain preinstalado sin instalación arbitraria de dependencias de red; inclusión de `AGENTS.md`/`docs/technical-notes.md` del repo destino si existen; si `origin/ms/issue-<N>` ya existe al ejecutar en Issue → fail-closed (`state:blocked`); si `ADR:` está en el Issue, se valida con `remote_validate_adr_path` antes de propagarlo al PR.
6. **Certificación controlada de `ADR-<NNN>` con revisor 100% solo-lectura (`RF-09`, `N1`, `C2`, `I5`, `I8`):**
   - **Opción (a) (`N1`): `REVIEWER_CMD` permanece 100% solo-lectura** (el mismo perfil validado en `ADR-008`, sin permisos de escritura en el clon). Si el PR declara `ADR: <ruta>` válida (`remote_validate_adr_path`: ruta relativa, sin `..`, sin symlinks, regex `^docs/sprints/.*adr-[0-9]{3}.*\.md$`, archivo regular existente y `realpath` contenido estrictamente dentro de `realpath(repo_root)/`), `remote_build_pr_prompt` incluye el contenido vigente del ADR y exige que, si y solo si emite `VERDICT: APPROVED`, el revisor emita el contenido final completo del ADR delimitado exactamente una vez entre `<<<ADR_CONTENT_START>>>` y `<<<ADR_CONTENT_END>>>`.
   - Tras `VERDICT: APPROVED`, `poller.sh` verifica integridad `.git` (`C2`), `git status --porcelain` **vacío** (el revisor no mutó el clon), `HEAD_AFTER == HEAD_BEFORE`, extrae el bloque (`remote_extract_adr_content`, no vacío y distinto al contenido previo), lo escribe en la ruta `ADR:` validada, ejecuta `remote_scan_diff_secrets`, commitea solo ese archivo (`--no-verify`, sin `Co-Authored-By`), pushea a `$TRUSTED_REMOTE_URL` (`--no-verify` con helper de `gh`), captura `CERTIFIED_SHA`, publica comentario saneado con `CERTIFIED_SHA` y checklist `Squash & Merge`, y transiciona a `state:approved`.
   - Si el push es rechazado (non-fast-forward `I5`), el bloque `ADR_CONTENT` falta/está vacío/duplicado, no introduce cambios, falla el secret-scan o el revisor mutó el clon → **fail-closed** (`state:blocked`, sin `push`, sin reintento automático). En PRs sin `ADR:`, modo solo-comentario estricto (`git status --porcelain` vacío).

---

## Especificaciones Técnicas

### 1. Configuración (`remote.conf` y `remote_load_config`)

Claves soportadas en la whitelist de `remote_load_config` (sin `source`/`eval`, parseo atómico `locals → globals`):

| Clave | Tipo / Rango | Default | Uso en Sprint `009` |
|---|---|---|---|
| `REMOTE_REPOS` | CSV `owner/repo` | obligatorio | Lista *opt-in* (1 repo validado en `009`) |
| `REVIEWER_CMD` | ruta/comando | obligatorio | Ejecutor headless de `@Revisor Técnico` (`opencode`) |
| `REVISOR_SKILL_DIR` | ruta opcional | auto (hub > repo) | Override de skill `arquitecto-revisor` |
| `ENGINEER_CMD` | ruta/comando | opcional* | Ejecutor headless de `@Ingeniero` (`opencode`) |
| `ENGINEER_SKILL_DIR` | ruta opcional | auto (hub > repo) | Override de skill `ingeniero-sprint` |
| `ARCHITECT_CMD` | ruta opcional | reservado | Reservado para `Sprint 010` |
| `TRUSTED_ACTORS` | CSV logins GitHub | login `gh` autenticado | Identidades confiables para marcadores de control (`C3`; si no está configurado y `gh api user --jq '.login'` falla o retorna vacío → `exit 1` fatal, `M-d`) |
| `AGENT_ENV_ALLOWLIST` | CSV nombres de env | vacío | Variables adicionales permitidas en `env -i` para el CLI (`C4`; prohíbe `GH_TOKEN`/`GITHUB_TOKEN`/`GH_HOST`/`SSH_AUTH_SOCK`) |
| `AGENT_CONFIG_SEED` | CSV rutas opcionales | vacío | Rutas de config mínima del CLI copiadas al `AGENT_HOME` efímero (`N3`, p. ej. `~/.config/opencode`; prohíbe `.ssh`/`.config/gh`) |
| `AGENT_SANDBOX_CMD` | ruta/comando opcional | vacío | Wrapper opcional de aislamiento de SO (p. ej. `bwrap`) si el operador decide activarlo (`N3`) |
| `TURN_TIMEOUT_SEC` | entero `30..3600` | `300` | Timeout por intento de `@Revisor Técnico` |
| `ENGINEER_TIMEOUT_SEC` | entero `60..3600` | `600` | Timeout de ejecución de `@Ingeniero` |
| `MAX_COMMENTS_CONTEXT` | entero `1..100` | `10` | Últimos `N` comentarios en contexto (`I7`, consistente con validador positivo) |
| `MAX_DIFF_LINES` | entero `50..5000` | `400` | Tope de líneas UTF-8-safe de diff |
| `MAX_ENGINEER_RUNS` | entero `1..2` | `2` | Presupuesto máximo de corridas `run:ingeniero` por `MSx` (`I1` = `RF-07`) |
| `REVIEWER_MAX_ATTEMPTS` | entero `1..2` | `2` | Intentos máximos de `@Revisor Técnico` ante `VERDICT:` inválido con `rc=0` |

*\*Nota sobre `ENGINEER_CMD`:** si hay trabajo pendiente con `run:ingeniero` y `ENGINEER_CMD` no está configurado o no es ejecutable, el elemento pasa a `state:blocked` con mensaje explícito sin bloquear `run:revisor`.

### 2. Dominio, Marcadores, Preflight e Invariantes

- **Preflight de herramientas y credenciales (`M4`, `M-d`, `M-e`):** `poller.sh` verifica `gh`, `git`, `flock`, `timeout`, `base64`, `sha256sum` y `realpath`, `gh auth status`, y resuelve `TRUSTED_ACTORS` vía `gh api user --jq '.login'` si no está en config (cualquier fallo → `exit 1` fatal). Todo `git push` usa `-c credential.helper='!gh auth git-credential'`.
- **Formato declarativo de allowlist en orden `MSx` (`C1`, `M-f`):**
  - El cuerpo del Issue incluye un bloque que comienza en `ALLOWED_PATHS:` y termina en la primera línea vacía, encabezado Markdown (`#`) o `END_ALLOWED_PATHS`. Cada línea del bloque es una ruta o prefijo de directorio relativo (con o sin `- ` inicial, p. ej. `- src/foo.sh`, sin `..`, sin `/` inicial, sin comodines globales `*` ni `.`).
  - `remote_parse_allowed_paths` extrae y valida la lista; `remote_check_write_boundary` comprueba **todos** los archivos tocados (modificados, añadidos, eliminados, *untracked* y ambos lados de cualquier renombre `git diff --name-status -M`) verificando que: (a) ninguno coincide con la denylist dura, y (b) cada uno coincide con una ruta exacta o prefijo declarado en `ALLOWED_PATHS`.
- **Contención real de `ADR:` y extracción de contenido (`I8`, `M7`, `N1`):**
  - `remote_validate_adr_path <repo_root> <adr_path>`: exige formato relativo `^docs/sprints/.*adr-[0-9]{3}.*\.md$`, rechaza `..`, rechaza `/` inicial, rechaza symlinks (`! -L`), exige archivo regular existente (`-f`), y verifica que `realpath -- "$full"` comience por `$(realpath -- "$repo_root")/`.
  - `remote_extract_adr_content`: extrae exactamente 1 bloque `<<<ADR_CONTENT_START>>>`..`<<<ADR_CONTENT_END>>>` de la salida del revisor (falla si falta, está vacío o aparece más de una vez).
- **Secret-scan pre-push y saneo de salida (`C4`, `M-b`, `M-c`):**
  - `remote_sanitize_output`: redacta `gh[pousr]_[0-9A-Za-z_]+`, `github_pat_[0-9A-Za-z_]+`, `AIza[0-9A-Za-z_-]{20,}`, `sk-[0-9A-Za-z_-]{20,}`, `AKIA[0-9A-Z]{16}`, encabezados `Authorization: Bearer ...` y bloques `-----BEGIN .* PRIVATE KEY-----`.
  - `remote_scan_diff_secrets`: busca esos mismos patrones en líneas añadidas (`+`) del diff antes de cualquier `git commit`/`git push`; ante cualquier coincidencia → fail-closed (`state:blocked`, sin push). *Límites documentados (`M-c`):* defensa heurística sobre diffs de texto plano; no detecta secretos embebidos en blobs binarios, codificados (base64/hex) ni partidos en múltiples líneas.

### 3. Contrato de Salida, Toolchain y Gobernanza de `@Ingeniero` (`I4`)

El prompt `remote_build_engineer_prompt` inyecta:
1. La skill resuelta `ingeniero-sprint` (`ENGINEER_SKILL_DIR` > `~/.agents/skills/ingeniero-sprint` > `<repo>/skills/ingeniero-sprint`).
2. Referencia y lectura obligatoria de `AGENTS.md` y `docs/technical-notes.md` del repo destino si existen en el clon (`I4`).
3. Guardrails explícitos:
   - Usar únicamente el toolchain preinstalado localmente (sin instalar paquetes/dependencias arbitrarias desde red).
   - Modificar únicamente rutas dentro de `ALLOWED_PATHS` (nunca `adr-*.md`, `.minisprints/`, `.github/`, `.gitattributes`, `remote/`, `install.sh` ni secretos).
   - Escribir tests sociables `GIVEN / WHEN / THEN / WHY`, sin `Co-Authored-By`, sin ejecutar `git push` ni `gh`.
   - Emitir en `stdout` una **tabla de evidencia determinista** (comando exacto, exit code, resumen cuantitativo de pruebas/checks), una línea opcional `COMMIT_MSG: <conventional commit>` (fallback determinista en `poller.sh` si falta o es inválida) y como **última línea no vacía exacta**: `VERDICT: DONE` o `VERDICT: BLOCKED`.

### 4. Secuencias Normativas

#### Secuencia A — Auditoría de Issue `MSx` (`run:revisor` en Issue)
1. `poller.sh` lista Issues abiertos con `run:revisor` (`gh issue list --label run:revisor --limit 50`).
2. Valida labels (`remote_validate_labels`); conflicto → `state:blocked`.
3. Obtiene metadatos con separador US (`0x1f`) + `@base64` (título, cuerpo, y cada comentario con `author.login` + `body@base64`).
4. Calcula `hash12` de `title + "\n" + body`. Si un comentario de `TRUSTED_ACTORS` (`C3`) contiene `<!-- remote-triad:issue=<N>:hash=<hash12> -->` → retira `run:revisor` sin duplicar comentario.
5. En `--dry-run`, imprime `[DRY-RUN] AUDIT-ISSUE <repo>#<N>` y continúa.
6. Aplica `state:running`, construye `remote_build_order_prompt` e invoca `REVIEWER_CMD` con `env -i` (`C4`) y hasta `REVIEWER_MAX_ATTEMPTS` si `rc=0` y veredicto inválido.
7. Extrae `VERDICT:` (`order`) y sanea la salida (`remote_sanitize_output`):
   - `GO` / `GO_WITH_ADJUSTMENTS` → publica comentario + marcador `issue=<N>:hash=<hash12>`, transiciona a `state:go` (`M5`), retira `run:revisor` + `state:running`.
   - `NO_GO` → publica comentario + marcador `issue=<N>:hash=<hash12>`, transiciona a `state:needs-changes`, retira `run:revisor` + `state:running`.
   - Inválido/error → publica diagnóstico saneado **sin** marcador de idempotencia (`I6`), transiciona a `state:blocked`.

#### Secuencia B — Implementación inicial (`run:ingeniero` en Issue `MSx`)
1. `poller.sh` lista Issues abiertos con `run:ingeniero`.
2. Valida labels, precondición `state:go`, `ENGINEER_CMD` ejecutable, existencia y validez de `ALLOWED_PATHS:` (`C1`), presupuesto (`runs < MAX_ENGINEER_RUNS` contando solo marcadores de `TRUSTED_ACTORS`, `C3`), ausencia de PR abierto y ausencia de rama remota `origin/ms/issue-<N>` (`M6`). Si falla cualquier check → comentario diagnóstico saneado + `state:blocked` (sin consumir presupuesto).
3. En `--dry-run`, imprime `[DRY-RUN] ENGINEER-ISSUE <repo>#<N>` y continúa.
4. Aplica `state:running`; prepara clon aislado sobre `origin/<default_branch>`, crea rama local `ms/issue-<N>`, valida `ADR:` si fue declarado en el Issue (`M7`), y toma snapshot de integridad `.git` + `TRUSTED_REMOTE_URL` (`C2`).
5. Invoca `ENGINEER_CMD` con `env -i` (`C4`), `GH_CONFIG_DIR` vacío, `timeout "$ENGINEER_TIMEOUT_SEC"` y prompt por `stdin`.
6. Verifica integridad `.git` (`C2`), extrae `VERDICT:` (`engineer`) y sanea la salida (`C4`). Ante `DONE`:
   - Valida diff no vacío, doble frontera `remote_check_write_boundary` (denylist + `ALLOWED_PATHS`, fail-closed `C1`/`I3`), `remote_scan_diff_secrets` (`C4`) y ausencia de `Co-Authored-By` en commits si el agente commiteó.
   - Si quedaron cambios sin commitear, `poller.sh` hace `git -c core.hooksPath=/dev/null ... add -A` y `commit --no-verify` con mensaje limpio (cero `Co-Authored-By`).
   - Ejecuta `git -c core.hooksPath=/dev/null ... -c credential.helper='!gh auth git-credential' push --no-verify "$TRUSTED_REMOTE_URL" "HEAD:refs/heads/ms/issue-<N>"` (si falla → `state:blocked`, `I5`).
   - Crea el PR con `gh pr create` incluyendo `Closes #<N>`, `ALLOWED_PATHS:` validado, `ADR:` validado (`M7`), tabla de evidencia saneada y marcador `<!-- remote-triad:eng:issue=<N>:run=<K> -->`. Si `gh pr create` falla tras el push (`N2`), `poller.sh` ejecuta rollback *best-effort* (`git push --no-verify --delete "$TRUSTED_REMOTE_URL" "ms/issue-<N>"`), comenta diagnóstico saneado + marcador de corrida y marca `state:blocked`.
   - Comenta en el Issue con enlace al PR + marcador `eng:issue=<N>:run=<K>`, retira `run:ingeniero` + `state:running` y aplica `state:waiting-human`.
7. Ante `BLOCKED`, timeout o violación de frontera → no pushea, comenta diagnóstico saneado + marcador `eng:issue=<N>:run=<K>` (`M3`) y transiciona a `state:blocked`.

#### Secuencia C — Corrección tras `REQUIERE AJUSTES` (`run:ingeniero` en PR)
1. `poller.sh` lista PRs abiertos con `run:ingeniero`.
2. Valida labels, precondición `state:needs-changes`, `ENGINEER_CMD`, `ALLOWED_PATHS:` válido y presupuesto combinado confiable (`runs(issue) + runs(pr) < MAX_ENGINEER_RUNS`, `C3`).
3. Prepara clon aislado: `fetch` de la rama del PR, assert `FETCH_HEAD == HEAD_BEFORE`, checkout local y snapshot de integridad `.git` + `TRUSTED_REMOTE_URL` (`C2`).
4. Invoca `ENGINEER_CMD` con `env -i` (`C4`) y feedback del último comentario `REQUIERE AJUSTES` de `TRUSTED_ACTORS`.
5. Ante `DONE`: verifica integridad `.git` (`C2`), diff no vacío respecto a `HEAD_BEFORE`, doble frontera (`C1`/`I3`), `remote_scan_diff_secrets` (`C4`), cero `Co-Authored-By`, revalida `HEAD_AFTER == HEAD_BEFORE`, commitea si hace falta (`--no-verify`) y pushea a `$TRUSTED_REMOTE_URL` (`--no-verify`; si el push es rechazado → `state:blocked`, `I5`). Comenta con nuevo `head_sha`, evidencia saneada y marcador `eng:pr=<N>:run=<K>`, retirando `run:ingeniero` + `state:running` + `state:needs-changes` y aplicando `state:waiting-human`.

#### Secuencia D — Auditoría de PR y Certificación de `ADR-<NNN>` (`run:revisor` en PR)
1. Ejecuta el flujo de `ADR-008` con `@base64` por comentario, filtro `TRUSTED_ACTORS` (`C3`), `env -i` (`C4`), snapshot `.git` (`C2`) y `REVIEWER_MAX_ATTEMPTS`.
2. Detecta si el PR declara `ADR: <ruta>` válida (`remote_validate_adr_path`, `I8`).
3. Si `VERDICT: APPROVED`:
   - Verifica integridad `.git` (`C2`) y revalida `HEAD_AFTER == HEAD_BEFORE` en GitHub.
   - **Con `ADR:` válido (`N1`):** verifica `git status --porcelain` **vacío** (revisor read-only), extrae el bloque `<<<ADR_CONTENT_START>>>`..`<<<ADR_CONTENT_END>>>` (`remote_extract_adr_content`, no vacío y con cambio efectivo), escribe el archivo `ADR:` validado, ejecuta `remote_scan_diff_secrets`, hace `git -c core.hooksPath=/dev/null ... add -- "$adr_path"`, `commit --no-verify -m "docs(adr): certify PR #<N> in $(basename "$adr_path")"` (sin `Co-Authored-By`) y `git -c credential.helper='!gh auth git-credential' push --no-verify "$TRUSTED_REMOTE_URL" "HEAD:refs/heads/$pr_branch"`. Si el push es rechazado (`I5`) → `state:blocked`. Si triunfa, obtiene `CERTIFIED_SHA`, publica comentario saneado con `CERTIFIED_SHA` y checklist `Squash & Merge` (`head_sha == CERTIFIED_SHA`), y transiciona a `state:approved`. Si el bloque falta/no cambia/falla secret-scan o el revisor mutó el clon → **fail-closed** (`state:blocked`, sin `push`).
   - **Sin `ADR:`:** verifica `git status --porcelain` vacío (si el revisor escribió algo → fail-closed `state:blocked`), publica comentario saneado con `HEAD_BEFORE` y transiciona a `state:approved`.
4. Si `VERDICT: NEEDS_CHANGES`: descarta cualquier modificación accidental del clon, publica comentario saneado + marcador y transiciona a `state:needs-changes`.

### Gates de Validación y Criterios de Aceptación

- [ ] `remote/lib.sh` permanece pura (sin `eval`, `source`, `gh`, `git`, `jq`, `python3`) y cubre config ampliada (`MAX_ENGINEER_RUNS` `1..2`, `MAX_COMMENTS_CONTEXT` `1..100`, `TRUSTED_ACTORS`, `AGENT_ENV_ALLOWLIST`), `VERDICT:` (`pr`/`order`/`engineer`), `remote_resolve_engineer_skill`, `remote_validate_adr_path` (`realpath` + anti-symlink), `remote_parse_allowed_paths`, `remote_check_write_boundary`, `remote_sanitize_output`, `remote_scan_diff_secrets`, `remote_issue_hash` y constructores de prompt.
- [ ] `remote/poller.sh` implementa preflight ampliado (`sha256sum`, `realpath`), `@base64` por comentario con `author.login`, filtro `TRUSTED_ACTORS`, `env -i`, integridad `.git` + `TRUSTED_REMOTE_URL`, reintento único acotado (`rc=0`), auditoría de Issues `MSx`, certificación controlada de `ADR-<NNN>` y `run:ingeniero` (Issue y PR).
- [ ] Tests sociables `GIVEN / WHEN / THEN / WHY` en `tests/test_remote_poller.sh` cubren: rutas felices, conflictos, `run:arquitecto` `NOOP`/conflicto, marcador forjado por tercero ignorado (`C3`), mutación de `.git/config`/`.git/hooks` bloqueada (`C2`), fuga de secreto en stdout saneada y secreto en diff bloqueado (`C4`), violación de denylist y fuera de `ALLOWED_PATHS` (`C1`/`I3`), symlink/escape en `ADR:` (`I8`), push rechazado → `state:blocked` (`I5`), marcador de Issue ausente en `state:blocked` (`I6`), `origin/ms/issue-<N>` preexistente bloqueada (`M6`), presupuesto agotado (`1..2`) y reintento transitorio.
- [ ] Validación real en caliente (`MS5`) ejecutada con `opencode` headless sobre un repo descartable completando Issue `MSx` (`run:revisor` → `state:go`) → `run:ingeniero` (rama + PR con evidencia) → `run:revisor` (`state:approved` + certificación `ADR` con `CERTIFIED_SHA`) → `Squash & Merge` humano (1 commit limpio en `main`).
- [ ] Las 4 suites previas del repositorio y `tests/test_remote_poller.sh` pasan al 100% desde la raíz y desde `/tmp`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

> `MS2` del borrador `v0` se dividió en `MS2` y `MS3` (`I9`) para aislar cada superficie de seguridad y proteger el foco de revisión.

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Extensión de `remote/lib.sh` (config ampliada, `VERDICT:` `order`/`engineer`, `remote_resolve_engineer_skill`, `remote_validate_adr_path` con `realpath`, `remote_parse_allowed_paths`, `remote_check_write_boundary`, `remote_sanitize_output`, `remote_scan_diff_secrets`, `issue_hash`, presupuesto y prompts endurecidos) + suite sociable en `tests/test_remote_poller.sh`. | Sobre `ADR-008` (`bdbeb09`); `remote/lib.sh` pura. |
| **MS2** | Endurecimientos `008` en `remote/poller.sh` (`sha256sum`/`realpath` preflight, `@base64` por comentario + `author.login`, filtro `TRUSTED_ACTORS` `C3`, `env -i` + saneo `C4`, `REVIEWER_MAX_ATTEMPTS`) + auditoría de Issues `MSx` (`run:revisor`, `issue_hash` solo en `GO`/`NO_GO` `I6`) + tests de frontera/inyección. | `MS1` certificado y commiteado. |
| **MS3** | Certificación controlada de `ADR-<NNN>` en PRs aprobados en `remote/poller.sh`: snapshot/integridad `.git` + `TRUSTED_REMOTE_URL` + `--no-verify` (`C2`), contención `realpath` (`I8`), `secret-scan` pre-push (`C4`), push rechazado → `state:blocked` (`I5`), modo solo-comentario sin `ADR:` + tests de frontera. | `MS2` certificado y commiteado. |
| **MS4** | Ejecutor primario `run:ingeniero` en `remote/poller.sh` (Issue `MSx` → rama/PR y PR `REQUIERE AJUSTES` → push), doble frontera `C1`/`I3`, integridad `.git` `C2`, presupuesto confiable `1..2` (`C3`/`I1`/`M3`), `origin/ms/issue-<N>` fail-closed (`M6`), `ADR:` validado (`M7`), tests completos + `README.md`. | `MS3` certificado y commiteado. |
| **MS5** | Validación real en caliente (`--once --strict` con `opencode` headless) del ciclo completo Issue → PR → certificación `ADR` → `Squash & Merge` sobre repo descartable + verificación de aislamiento y cierre de `ADR-009`. | `MS4` certificado y commiteado; operación humana en repo descartable. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Dar `GH_TOKEN` y permisos de `git push`/`gh pr create` al agente `@Ingeniero` o `@Revisor Técnico` | Rechazada | Rompe el principio de mínimo privilegio (`I1`); un *prompt injection* podría pushear a `main` o exfiltrar credenciales. |
| Excluir silenciosamente archivos prohibidos antes de `git add` | Rechazada (`I3`) | Oculta violaciones de frontera; el modelo correcto es fail-closed (`state:blocked`, sin push). |
| Confiar en marcadores de comentarios de cualquier autor o sin `env -i` | Rechazada (`C3`, `C4`) | Permite forjar `IDEMPOTENT-SKIP`/presupuesto por terceros y exfiltrar variables de entorno vía stdout. |
| Ejecutar `git commit`/`git push` sin neutralizar hooks/config del clon | Rechazada (`C2`) | Permite escalada de privilegios si el agente headless altera `.git/config`, `.git/hooks/*` o `.gitattributes`. |
| Usar `agy` headless o `systemd --user` timers en `Sprint 009` | Pospuesta | `opencode` ya está validado en `008` y `ENGINEER_CMD` queda desacoplado; los timers se añaden tras validar el loop completo en `--once`. |

---

## Consecuencias

**Positivas:**
- Completa el ciclo de mini-sprints 100% operable desde GitHub web/App con defensa en profundidad real (`C1`–`C4`) entre el agente headless y el *poller* gatekeeper.
- Preserva la invariante de *1 commit MSX = implementación + ADR* en `main` mediante certificación controlada y `Squash & Merge` con `CERTIFIED_SHA`.
- Slices `MS1`–`MS5` acotados y revisables de forma independiente.

**Negativas o restricciones:**
- Cada orden `MSx` en Issue debe declarar explícitamente `ALLOWED_PATHS:` (costo mínimo para `@Arquitecto`, indispensable para la doble frontera `C1`).
- Requiere PC personal encendida con toolchain preinstalado y `gh` autenticado para ticks `--once`.
- La calidad de `run:ingeniero` depende del modelo configurado en `opencode` dentro del techo de 2 corridas por `MSx`.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Modificado (`MS1`) — config ampliada, `VERDICT:`, `ADR:` `realpath`, `ALLOWED_PATHS`, denylist/secret-scan, saneo, `issue_hash` y prompts |
| `remote/poller.sh` | Modificado (`MS2`–`MS4`) — `@base64` + `TRUSTED_ACTORS`, `env -i`, integridad `.git`, Issues `run:revisor`, certificación `ADR` y `run:ingeniero` |
| `tests/test_remote_poller.sh` | Modificado (`MS1`–`MS4`) — cobertura sociable completa de seguridad, frontera, presupuesto, certificación `ADR` e inyección |
| `README.md` | Modificado (`MS4`) — documentación del flujo `run:ingeniero`, `ALLOWED_PATHS`, `ENGINEER_CMD` y certificación `ADR` |

---

## Historial de revisión

- **2026-12-06 — `Arquitecto`**: `v0` inicial alineado a `pdr-workflow-remoto.md` (`v4`) y `ADR-008` (`implementado`, `bdbeb09`), con `run:ingeniero` (`opencode` headless) como ejecutor primario y 4 mini-sprints (`MS1`–`MS4`).
- **2026-12-07 — `Revisor Técnico`**: `v0` — `Aprobado con condiciones` (`.minisprints/pdr-009-review.md`): `C1`–`C4` bloqueantes de frontera de privilegios, `I1`–`I9` importantes y `M1`–`M7` menores.
- **2026-12-07 — `Arquitecto`**: `v1` — integración completa de `C1`–`C4` (doble frontera denylist + `ALLOWED_PATHS`, integridad `.git` + `--no-verify` + `TRUSTED_REMOTE_URL`, `TRUSTED_ACTORS` en marcadores, `env -i` + saneo + `secret-scan`), `I1`–`I9` (techo `1..2`, fail-closed, toolchain/gobernanza, push rechazado, marcador Issue solo en `GO`/`NO_GO`, `MAX_COMMENTS_CONTEXT` `1..100`, contención `realpath` de `ADR:`, partición en `MS1`–`MS5`) y `M2`–`M7`.
- **2026-12-07 — `Revisor Técnico`**: re-auditoría `v1` — `Aprobado con condiciones` (`.minisprints/pdr-009-review.md`): `C1`–`C4` e `I1`–`I9` verificados; 3 condiciones residuales `N1`–`N3` + menores `M-a`–`M-f` a integrar en `v1.1` antes de `MS3`/`MS4`.
- **2026-12-07 — `Arquitecto`**: `v1.1` (`aprobado`) — integración de `N1` (revisor 100% read-only emitiendo bloque `<<<ADR_CONTENT_START>>>`..`<<<ADR_CONTENT_END>>>`; `poller.sh` único escritor), `N2` (rollback *best-effort* de `origin/ms/issue-<N>` si `gh pr create` falla tras push), `N3` (`AGENT_HOME`/`XDG_*` efímero + `AGENT_CONFIG_SEED` + `AGENT_SANDBOX_CMD` opcional con límites documentados) y `M-b`–`M-f` (`gh[pousr]_`, límites de secret-scan, preflight `gh api user`/`gh auth git-credential`, delimitación de `ALLOWED_PATHS:` + *untracked* y renombres). Listo para abrir `ADR-009` y emitir `MS1`.
