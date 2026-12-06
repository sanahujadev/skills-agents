# PDR-009 — Loop Completo de Mini-Sprints (`run:ingeniero` Primario) y Certificación de ADR

> Propuesta de Decisión de Diseño. Documento previo al ADR-009.
> Creado por el agente `Arquitecto`.
> Estado: `en revisión`
> Fecha de propuesta: 2026-12-06
> Última iteración: 2026-12-06
> Requerimientos relacionados: [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4`, borrador en revisión junto a este PDR); [`../008/adr-008-contrato-remoto-y-spike-headless.md`](../008/adr-008-contrato-remoto-y-spike-headless.md) (`implementado`)

---

## Contexto

`ADR-008` (`implementado`, `bdbeb09`) validó los cimientos del flujo remoto GitHub-first (`remote/lib.sh`, `remote/poller.sh` y `230` pruebas sociables): aislamiento de clones, mínimo privilegio por entorno (`env -u GH_TOKEN -u GITHUB_TOKEN -u GH_HOST`, `GH_CONFIG_DIR` vacío, prompt por `stdin`), marcador determinista `VERDICT:`, idempotencia por `head_sha` y ejecución real en caliente de `opencode` headless sobre un PR descartable (`run:revisor` en modo solo-comentario).

La medición `M4` de `ADR-008` (`§3.3.3`) cerró además la decisión de producto para `@Ingeniero`: debido al cierre anunciado de Jules (solo lectura `2026-11-11`, apagado `2026-12-31`, reportado por el autor), **Plan B (`run:ingeniero` local)** asciende a **ejecutor primario** y **Plan A (Jules)** queda deprecado. El objetivo validado de `ENGINEER_CMD` en `Sprint 009` es **`opencode` headless** (ya probado en entorno restringido en `008`), manteniendo el adaptador agnóstico y configurable por `remote.conf`.

Al mismo tiempo, `ADR-008` dejó dos hallazgos técnicos concretos a integrar en `Sprint 009`:
1. **Veredicto inválido transitorio (`ADR-008` `§3.3.3`):** en la corrida 1 del spike real, el modelo devolvió una salida sin línea final `VERDICT:` válida; el *poller* falló cerrado correctamente (`state:blocked`), pero conviene endurecer el prompt y admitir un reintento único acotado cuando la invocación termina con `rc=0` y veredicto malformado.
2. **Separador US (`0x1f`) en cuerpos de comentarios (`ADR-008` `§3.2.2`):** el *slice* de últimos `N` comentarios en `remote/poller.sh` conviene blindarlo con `@base64` por comentario (igual que título y *body*) para impedir que un byte `0x1f` inyectado altere el recorte.

`Sprint 009` completa el **loop operativo completo de mini-sprints en GitHub** sobre 1 repositorio *opt-in* (sin auto-encadenamiento, manteniendo `--once` manual): auditoría de Issues `MSx` (`run:revisor`), ejecución desatendida de `@Ingeniero` (`run:ingeniero` en Issue y en PR tras `REQUIERE AJUSTES`) y certificación de `ADR-<NNN>` en la rama del PR al emitir `APROBADO para merge` para garantizar *1 commit MSX = código + ADR* tras `Squash & Merge` humano.

---

## Decisión propuesta

1. **Extender `remote/lib.sh` y `remote/poller.sh` sin romper compatibilidad con `ADR-008`:** todas las garantías de `ADR-008` (`I1`–`I7`, `--once`, `--dry-run`, `--strict`, `flock`, `230` pruebas existentes) se preservan intactas.
2. **Unificar el contrato de veredicto estructurado (`VERDICT:`) para las 3 superficies:**
   - `pr`: `APPROVED` → `state:approved`, `NEEDS_CHANGES` → `state:needs-changes`.
   - `order` (Issues `MSx`): `GO` / `GO_WITH_ADJUSTMENTS` → `state:go`, `NO_GO` → `state:needs-changes`.
   - `engineer`: `DONE` → `state:waiting-human`, `BLOCKED` → `state:blocked`.
   Cualquier otra salida, ausencia o duplicación de `VERDICT:` falla cerrado (`state:blocked`).
3. **Integrar los endurecimientos heredados de `ADR-008`:**
   - `@base64` por comentario en `gh --jq` (inmune a `0x1f`, tabs y saltos de línea).
   - Prompt endurecido + reintento único acotado (`REVIEWER_MAX_ATTEMPTS`, default `2`, rango `1..2`) **exclusivamente** cuando el revisor termina con `rc=0` y veredicto inválido transitorio (nunca ante *timeout*, error fatal de CLI o violación de frontera).
4. **Auditoría remota de Issues `MSx` (`run:revisor` en Issues):**
   - Idempotencia por digest `sha256` (12 hex chars) de `title + "\n" + body`: marcador `<!-- remote-triad:issue=<N>:hash=<hash12> -->`. Si `@Arquitecto` edita el Issue tras `NO_GO`, el hash cambia y habilita nueva auditoría; si no cambió, se retira `run:revisor` sin duplicar comentarios.
   - En `GO_WITH_ADJUSTMENTS`, `@Revisor Técnico` incluye un bloque estructurado `### Ajustes para @Ingeniero` (`🟡`/`🟢`) sin reescribir decisiones de `@Arquitecto`.
5. **Ejecutor primario `run:ingeniero` (`ENGINEER_CMD`, objetivo validado `opencode` headless) con mínimo privilegio estricto:**
   - **El agente nunca recibe credenciales GitHub ni hace `git push` ni ejecuta `gh`:** corre dentro del clon aislado con `env -u GH_TOKEN -u GITHUB_TOKEN -u GH_HOST`, `GH_CONFIG_DIR` vacío, `timeout "$ENGINEER_TIMEOUT_SEC"` y prompt por `stdin`.
   - **`poller.sh` es el único gatekeeper de Git/GitHub:** tras `VERDICT: DONE`, valida la frontera de escritura (diff no vacío, prohibición de modificar `docs/sprints/**/adr-*.md` o `.minisprints/`, prohibición de `Co-Authored-By`), realiza `git commit` (si el agente dejó cambios sin commitear) o valida los commits del agente, ejecuta `git push` y abre/actualiza el PR (`Closes #<N>`) con la tabla de evidencia determinista.
   - **Precondiciones y presupuesto (`[RF-07]`):** en Issue exige `state:go` y ausencia de PR abierto para `ms/issue-<N>`; en PR exige `state:needs-changes`; en ambos aplica un techo combinado de `MAX_ENGINEER_RUNS` (default `2`, rango `1..5`) contado mediante marcadores `<!-- remote-triad:eng:... -->`. Al alcanzar el tope, falla cerrado a `state:blocked`.
6. **Certificación controlada de `ADR-<NNN>` en `APROBADO para merge` (`[RF-09]`):**
   - Si el PR declara explícitamente un objetivo `ADR:` en su cuerpo (`^ADR:[[:space:]]*(docs/sprints/.*adr-[0-9]{3}.*\.md)[[:space:]]*$`, validado sin `..` y existente en el clon), `@Revisor Técnico` opera en modo **certificación controlada** sobre ese **único archivo**.
   - Tras `VERDICT: APPROVED`, `poller.sh` verifica: (a) `HEAD_AFTER == HEAD_BEFORE` en GitHub, (b) cero archivos *untracked*, y (c) `git diff --name-only` contiene **únicamente** la ruta `ADR:` declarada (si el archivo fue editado, `poller.sh` commitea solo ese archivo sin `Co-Authored-By`, hace `git push` a la rama del PR, obtiene `CERTIFIED_SHA` y publica el comentario de aprobación con `CERTIFIED_SHA` y checklist de `Squash & Merge`).
   - Si el revisor modifica cualquier otro archivo, deja *untracked*, cambia `HEAD_AFTER` o falla la validación → **fail-closed**: se descartan los cambios locales, no se hace `push` y se marca `state:blocked`.
   - En PRs sin declaración `ADR:` (como el spike de `008`), el revisor permanece en modo **solo-comentario estricto** (assert de `git status --porcelain` vacío).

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
| `TURN_TIMEOUT_SEC` | entero `30..3600` | `300` | Timeout por intento de `@Revisor Técnico` |
| `ENGINEER_TIMEOUT_SEC` | entero `60..3600` | `600` | Timeout de ejecución de `@Ingeniero` |
| `MAX_COMMENTS_CONTEXT` | entero `0..100` | `10` | Últimos `N` comentarios en contexto |
| `MAX_DIFF_LINES` | entero `50..5000` | `400` | Tope de líneas UTF-8-safe de diff |
| `MAX_ENGINEER_RUNS` | entero `1..5` | `2` | Presupuesto máximo de corridas `run:ingeniero` por `MSx` |
| `REVIEWER_MAX_ATTEMPTS` | entero `1..2` | `2` | Intentos máximos de `@Revisor Técnico` ante `VERDICT:` inválido con `rc=0` |

*\*Nota sobre `ENGINEER_CMD`:** si hay trabajo pendiente con `run:ingeniero` y `ENGINEER_CMD` no está configurado o no es ejecutable, el elemento pasa a `state:blocked` con mensaje explícito (no bloquea el procesamiento de `run:revisor` si solo se opera con revisor).

### 2. Dominio, Marcadores e Invariantes

- **Taxonomía de labels (sin cambios respecto a `ADR-008`):**
  - Activación: `run:revisor`, `run:ingeniero` (`run:arquitecto` reservado a `010`; si aparece en `009`, se ignora o solo se valida exclusión mutua).
  - Estado: `state:running`, `state:go`, `state:waiting-human`, `state:needs-changes`, `state:approved`, `state:blocked`.
- **Marcadores deterministas embebidos en comentarios:**
  - PR auditado: `<!-- remote-triad:pr=<N>:sha=<head_sha> -->` (heredado de `008`).
  - Issue auditado: `<!-- remote-triad:issue=<N>:hash=<hash12> -->` (`hash12` = primeros 12 hex chars de `sha256sum` sobre `title + "\n" + body`).
  - Corrida de `@Ingeniero` en Issue: `<!-- remote-triad:eng:issue=<N>:run=<K> -->`.
  - Corrida de `@Ingeniero` en PR: `<!-- remote-triad:eng:pr=<N>:run=<K> -->` (si el PR enlaza `Closes #<I>`, el contador de presupuesto suma corridas `eng:issue=<I>` + `eng:pr=<N>`).
- **Frontera de archivos por rol (aplicada por `poller.sh` en el clon aislado):**
  - `@Ingeniero` (`run:ingeniero`): puede crear/modificar código, tests y docs de proyecto; **prohibido** crear/modificar `docs/sprints/**/adr-*.md` y `.minisprints/**`; **prohibido** dejar `Co-Authored-By` en commits; **prohibido** entregar diff vacío.
  - `@Revisor Técnico` en PR con `ADR:` válido: solo puede modificar **exactamente** el archivo `ADR:` declarado y únicamente cuando emite `VERDICT: APPROVED`; cero archivos *untracked*; cero cambios en cualquier otra ruta.
  - `@Revisor Técnico` en PR sin `ADR:` o en Issue `MSx`: **cero** modificaciones en el árbol de trabajo (modo solo-lectura estricto).
- **Resolución de skills:**
  - `remote_resolve_revisor_skill`: `REVISOR_SKILL_DIR` > `~/.agents/skills/arquitecto-revisor` > `<repo>/skills/arquitecto-revisor`.
  - `remote_resolve_engineer_skill`: `ENGINEER_SKILL_DIR` > `~/.agents/skills/ingeniero-sprint` > `<repo>/skills/ingeniero-sprint`.

### 3. Contrato de Salida y Evidencia de `@Ingeniero`

El prompt `remote_build_engineer_prompt` exige que `@Ingeniero`:
1. Siga la skill `ingeniero-sprint` (TDD sociable, comentarios `GIVEN / WHEN / THEN / WHY`, sin `Co-Authored-By`, sin modificar `adr-*.md` ni `.minisprints/`).
2. No ejecute `git push` ni comandos `gh` (ni acceda a red/credenciales GitHub).
3. Emita en `stdout` un resumen estructurado con:
   - **Tabla de evidencia determinista** (comando exacto, exit code, resumen cuantitativo de pruebas/checks).
   - **Título/mensaje de commit sugerido** (Conventional Commit; si falta o es inválido, `poller.sh` usa fallback determinista `feat(ms): implement issue #<N>` / `fix(ms): apply review adjustments for PR #<N>`).
   - **Última línea no vacía exacta:** `VERDICT: DONE` o `VERDICT: BLOCKED`.

### 4. Secuencias Normativas

#### Secuencia A — Auditoría de Issue `MSx` (`run:revisor` en Issue)
1. `poller.sh` lista Issues abiertos con `run:revisor` (`gh issue list --label run:revisor --limit 50`).
2. Valida labels (`remote_validate_labels`); si hay conflicto → `state:blocked`.
3. Obtiene metadatos del Issue con separador US (`0x1f`) + `@base64` (título, cuerpo, comentarios individuales en base64).
4. Calcula `hash12` de `title + "\n" + body`. Si el marcador `<!-- remote-triad:issue=<N>:hash=<hash12> -->` ya existe en los comentarios → retira `run:revisor` y termina sin duplicar comentario.
5. En `--dry-run`, imprime `[DRY-RUN] AUDIT-ISSUE <repo>#<N>` y continúa.
6. Aplica `state:running`, construye `remote_build_order_prompt` (skill `arquitecto-revisor` + `<untrusted_github_data>` neutralizado) e invoca `REVIEWER_CMD` con mínimo privilegio (hasta `REVIEWER_MAX_ATTEMPTS` si `rc=0` y veredicto inválido).
7. Extrae `VERDICT:` (`order`):
   - `GO` / `GO_WITH_ADJUSTMENTS` → publica comentario con encabezado `### [Revisor Técnico]` + marcador `issue=<N>:hash=<hash12>`, transiciona a `state:go` y retira `run:revisor` + `state:running`.
   - `NO_GO` → publica comentario + marcador, transiciona a `state:needs-changes` y retira `run:revisor` + `state:running`.
   - Inválido/error → publica diagnóstico saneado y transiciona a `state:blocked`.

#### Secuencia B — Implementación inicial (`run:ingeniero` en Issue `MSx`)
1. `poller.sh` lista Issues abiertos con `run:ingeniero`.
2. Valida labels (`remote_validate_labels`), precondición `state:go`, existencia de `ENGINEER_CMD`, ausencia de PR abierto para `ms/issue-<N>` y presupuesto (`runs < MAX_ENGINEER_RUNS`). Si falla cualquier check → comentario diagnóstico + `state:blocked`.
3. En `--dry-run`, imprime `[DRY-RUN] ENGINEER-ISSUE <repo>#<N>` y continúa.
4. Aplica `state:running`; prepara clon aislado sobre `origin/<default_branch>` y crea/reinicia rama local `ms/issue-<N>`.
5. Construye `remote_build_engineer_prompt` (skill `ingeniero-sprint` + orden del Issue + último comentario `GO` / `Ajustes para @Ingeniero` de `@Revisor Técnico` en `<untrusted_github_data>`).
6. Invoca `ENGINEER_CMD` en el clon aislado (`env -u GH_TOKEN -u GITHUB_TOKEN -u GH_HOST`, `GH_CONFIG_DIR` vacío, `timeout "$ENGINEER_TIMEOUT_SEC"`, `stdin`).
7. Extrae `VERDICT:` (`engineer`). Ante `DONE`:
   - Verifica cambios no vacíos, ausencia de `docs/sprints/**/adr-*.md` y `.minisprints/**`, y ausencia de `Co-Authored-By` en commits si el agente commiteó.
   - Si quedaron cambios sin commitear, `poller.sh` ejecuta `git add -A` (excluyendo patrones prohibidos) y `git commit` con mensaje Conventional Commit limpio.
   - Ejecuta `git push -u origin ms/issue-<N>`, crea el PR con `gh pr create` incluyendo `Closes #<N>`, `ADR: <ruta>` (propagada desde el Issue si estaba declarada), tabla de evidencia y marcador `<!-- remote-triad:eng:issue=<N>:run=<K> -->`.
   - Comenta en el Issue con el enlace al PR y marcador de corrida, retira `run:ingeniero` + `state:running` y aplica `state:waiting-human` (en Issue y PR).
8. Ante `BLOCKED` o violación de frontera → no pushea, comenta diagnóstico saneado y marca `state:blocked`.

#### Secuencia C — Corrección tras `REQUIERE AJUSTES` (`run:ingeniero` en PR)
1. `poller.sh` lista PRs abiertos con `run:ingeniero`.
2. Valida labels, precondición `state:needs-changes`, `ENGINEER_CMD` y presupuesto combinado (`runs(issue) + runs(pr) < MAX_ENGINEER_RUNS`).
3. Prepara clon aislado: `fetch` de la rama del PR, assert `FETCH_HEAD == HEAD_BEFORE`, checkout de la rama local.
4. Construye `remote_build_engineer_prompt` en modo corrección (skill `ingeniero-sprint` + cuerpo del PR + último comentario `REQUIERE AJUSTES` + `git diff --stat`).
5. Invoca `ENGINEER_CMD` con mínimo privilegio; ante `DONE`, valida frontera (diff no vacío respecto a `HEAD_BEFORE`, cero `adr-*.md`/`.minisprints/`, cero `Co-Authored-By`), commitea si hace falta, verifica `HEAD_AFTER == HEAD_BEFORE` antes del push, pushea a la rama del PR, comenta con nuevo `head_sha` + evidencia + marcador `eng:pr=<N>:run=<K>`, retira `run:ingeniero` + `state:running` + `state:needs-changes` y aplica `state:waiting-human`.

#### Secuencia D — Auditoría de PR y Certificación de `ADR-<NNN>` (`run:revisor` en PR)
1. Ejecuta el flujo de `ADR-008` (con `@base64` por comentario y `REVIEWER_MAX_ATTEMPTS`).
2. Detecta si el PR declara `ADR: <ruta>` válida (`remote_validate_adr_path`).
3. Si `VERDICT: APPROVED`:
   - Revalida `HEAD_AFTER == HEAD_BEFORE` en GitHub.
   - **Con `ADR:` válido:** verifica `git status --porcelain` en el clon: si el único archivo modificado es la ruta `ADR:` declarada (0 *untracked*, 0 otros archivos), `poller.sh` hace `git add -- "$adr_path"`, `git commit -m "docs(adr): certify PR #<N> in $(basename "$adr_path")"` (sin `Co-Authored-By`), `git push` a la rama del PR, obtiene `CERTIFIED_SHA`, publica comentario de aprobación con `CERTIFIED_SHA` y recordatorio de `Squash & Merge` verificando `head_sha == CERTIFIED_SHA`, y transiciona a `state:approved`. Si el revisor no tocó el ADR o tocó cualquier otra ruta → fail-closed (`state:blocked`, sin `push`).
   - **Sin `ADR:`:** verifica `git status --porcelain` vacío (si el revisor escribió algo → fail-closed `state:blocked`), publica comentario con `HEAD_BEFORE` y transiciona a `state:approved`.
4. Si `VERDICT: NEEDS_CHANGES`: descarta cualquier modificación accidental del clon (`git reset --hard`, `git clean -fd`), publica comentario + marcador y transiciona a `state:needs-changes`.

### Gates de Validación y Criterios de Aceptación

- [ ] `remote/lib.sh` permanece pura (sin `eval`, `source`, `gh`, `git`, `jq`, `python3`) y cubre config ampliada, `VERDICT:` (`pr`/`order`/`engineer`), `remote_resolve_engineer_skill`, `remote_validate_adr_path`, `remote_issue_hash`, contadores de corridas y constructores de prompt.
- [ ] `remote/poller.sh` incorpora `@base64` por comentario, reintento único acotado en veredicto transitorio (`rc=0`), auditoría de Issues `MSx`, ejecución `run:ingeniero` (Issue y PR) con mínimo privilegio y certificación controlada de `ADR-<NNN>` con `CERTIFIED_SHA`.
- [ ] Tests sociables `GIVEN / WHEN / THEN / WHY` en `tests/test_remote_poller.sh` cubren todas las rutas felices, conflictos, presupuesto agotado, violación de frontera (`adr-*.md`, `.minisprints/`, `Co-Authored-By`, diff vacío), inyección de `0x1f` en comentarios, reintento transitorio y certificación `ADR` (válida, ruta con `..`, archivo extra modificado, concurrencia `HEAD_AFTER != HEAD_BEFORE`).
- [ ] Validación real en caliente (`MS4`) ejecutada con `opencode` headless sobre un repo descartable completando el ciclo Issue `MSx` (`run:revisor` → `state:go`) → `run:ingeniero` (rama + PR con evidencia) → `run:revisor` (`state:approved` + certificación `ADR` con `CERTIFIED_SHA`) → `Squash & Merge` humano (1 commit limpio en `main`).
- [ ] Las 4 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) y `tests/test_remote_poller.sh` pasan al 100% desde la raíz y desde `/tmp`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Extensión de `remote/lib.sh` (config, `VERDICT:` `order`/`engineer`, `remote_resolve_engineer_skill`, `remote_validate_adr_path`, `issue_hash`, contadores de presupuesto, prompts endurecidos) + suite sociable en `tests/test_remote_poller.sh`. | Sobre `ADR-008` (`bdbeb09`); `remote/lib.sh` pura sin efectos secundarios. |
| **MS2** | Extensión de `remote/poller.sh` para endurecimientos `008` (`@base64` por comentario + `REVIEWER_MAX_ATTEMPTS`), auditoría de Issues `MSx` (`run:revisor`) y certificación controlada de `ADR-<NNN>` en PRs aprobados + tests de frontera/inyección. | `MS1` certificado y commiteado. |
| **MS3** | Extensión de `remote/poller.sh` para `run:ingeniero` primario (Issue `MSx` → rama/PR y PR `REQUIERE AJUSTES` → push), validación de frontera de escritura/presupuesto + tests sociables completos + actualización de `README.md`. | `MS2` certificado y commiteado. |
| **MS4** | Validación real en caliente (`--once --strict` con `opencode` headless) del ciclo completo Issue → PR → certificación `ADR` → `Squash & Merge` sobre repo descartable + verificación de aislamiento y cierre de `ADR-009`. | `MS3` certificado y commiteado; operación humana en repo descartable. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Dar `GH_TOKEN` y permisos de `git push`/`gh pr create` al agente `@Ingeniero` | Rechazada | Rompe el principio de mínimo privilegio (`I1`); un *prompt injection* en un Issue o comentario podría pushear a `main`, abrir PRs arbitrarios o exfiltrar credenciales. Mantener `poller.sh` como único gatekeeper de Git/GitHub elimina esa superficie. |
| Permitir que `@Revisor Técnico` haga `git commit`/`git push` del ADR directamente | Rechazada | Mismo riesgo de credenciales y alcance de escritura; delegar el commit/push a `poller.sh` tras validar que solo se editó la ruta `ADR:` declarada garantiza integridad determinista. |
| Usar `agy` headless como objetivo validado inicial de `Sprint 009` | Pospuesta | `opencode` ya demostró operación estable en entorno restringido durante `ADR-008` `MS3`. Al mantenerse `ENGINEER_CMD` configurable, `agy` puede conectarse luego sin cambios de código. |
| Reintentar automáticamente cualquier fallo de `@Revisor Técnico` (incluidos timeouts) | Rechazada | Oculta fallos reales y duplica latencia; el reintento único acotado aplica solo ante fallo transitorio de formato `VERDICT:` con `rc=0`. |
| Incorporar `systemd --user` timers e integración con `install.sh` en `009` | Pospuesta | Aumenta el riesgo del sprint; primero se valida el loop completo con `--once` manual y luego se automatiza el disparo periódico. |

---

## Consecuencias

**Positivas:**
- Completa el ciclo de mini-sprints 100% operable desde GitHub web/App sin copy/paste móvil y sin depender de Jules.
- Preserva la invariante de *1 commit MSX = implementación + ADR* en `main` mediante certificación controlada en la rama del PR y `Squash & Merge` con `CERTIFIED_SHA`.
- Eleva la resiliencia operativa frente a fallos transitorios de formato y payloads hostiles en comentarios.

**Negativas o restricciones:**
- Requiere que el PC personal esté encendido y con `gh` autenticado para ejecutar ticks `--once` (timers automáticos diferidos).
- Los PRs que requieran certificación automática de `ADR` deben declarar explícitamente la línea `ADR: docs/sprints/.../adr-NNN-*.md` (si falta, opera en modo *comment-only* seguro).
- La calidad del código generado por `run:ingeniero` depende del modelo configurado en `opencode` y del presupuesto máximo de 2 corridas por `MSx`.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Modificado (`MS1`) — config ampliada, `VERDICT:` (`order`/`engineer`), validación `ADR:`, `issue_hash`, presupuesto y prompts |
| `remote/poller.sh` | Modificado (`MS2`–`MS3`) — `@base64` en comentarios, reintento acotado, Issues `run:revisor`, certificación `ADR` y `run:ingeniero` |
| `tests/test_remote_poller.sh` | Modificado (`MS1`–`MS3`) — cobertura sociable completa de librería, frontera, presupuesto, certificación `ADR` e inyección |
| `README.md` | Modificado (`MS3`) — documentación del flujo `run:ingeniero`, `ENGINEER_CMD` y certificación `ADR` |

---

## Historial de revisión

- **2026-12-06 — `Arquitecto`**: `v0` inicial alineado a `pdr-workflow-remoto.md` (`v4`) y `ADR-008` (`implementado`, `bdbeb09`), con `run:ingeniero` (`opencode` headless) como ejecutor primario y 4 mini-sprints (`MS1`–`MS4`).
