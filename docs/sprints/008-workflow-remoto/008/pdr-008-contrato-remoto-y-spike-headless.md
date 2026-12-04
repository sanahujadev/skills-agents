# PDR-008 — Contrato Remoto GitHub-first y Spike Headless Mínimo

> Propuesta de Decisión de Diseño. Documento previo al ADR-008.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (v1 con condiciones `I1`–`I8` y `M1`–`M5` integradas; habilita `ADR-008` y `MS1`–`MS3`)
> Fecha de propuesta: 2026-12-04
> Última iteración: 2026-12-04
> Requerimientos relacionados: [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v3`, `aprobado limpio`)

---

## Contexto

El PDR Funcional [`pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v3`, `aprobado limpio`) define el contrato de producto de la extensión remota asíncrona de la tríada: 4 roles fijos, plano de coordinación en GitHub (Issues, PRs y labels `run:*`/`state:*`), cero encadenamiento automático, ejecutor intercambiable para `@Ingeniero` (Plan A = Jules / Plan B = `run:ingeniero` local) y `Squash & Merge` obligatorio con `head_sha` verificado.

Antes de invertir en el loop completo de mini-sprints (`Sprint 009`) o en la iteración remota de PDR/ADR (`Sprint 010`), existen dos incógnitas técnicas de alto riesgo que deben despejarse con el menor costo posible:
1. **Viabilidad headless real del CLI de revisión (`opencode` obligatorio; `agy` opcional):** confirmar que puede invocarse de forma desatendida (*one-shot*), sin colgarse esperando permisos interactivos, sin acceso a credenciales de GitHub, con timeout controlado y salida determinista.
2. **Cuota real de Google AI Pro / Jules (`M4`):** medir empíricamente los límites diarios/mensuales y de concurrencia de Jules para validar si permanece como Plan A o si Plan B (`run:ingeniero` local) debe ascender a Plan A en `Sprint 009`.

Este Sprint `008` cierra el **contrato técnico normativo** (taxonomía de labels, transición en Plan A, distinción de umbrales, convención de `Squash & Merge`, frontera de seguridad por capacidades, marcador máquina-legible de veredicto, idempotencia y aislamiento local) y entrega un **spike mínimo ejecutable** que valida **una sola transición desatendida** (`run:revisor` auditando un PR en modo solo-comentario) sobre 1 repositorio *opt-in*.

---

## Decisión propuesta

1. **Runner local ligero en Bash `5+` + `gh` CLI (cero dependencias externas adicionales):** el *poller* y su librería viven bajo `remote/` (sin acoplarse a `install.sh` en esta fase), usando `bash`, `git`, `gh` (con `--jq`/`--template` integrados; prohibido JSON artesanal en Bash), `flock` y utilidades POSIX/GNU estándar.
2. **Taxonomía cerrada de labels (`run:*` / `state:*`) y propiedad explícita en Plan A (`O2`):** solo el humano aplica labels `run:*`; el runner los consume y aplica `state:*`. En **Plan A (Jules manual)** no existe `run:ingeniero`: cuando `@Revisor Técnico` cierra el Issue `MSx` con `state:go`, espera el copy/paste humano a Jules; cuando Jules abre el PR, el humano aplica manualmente `run:revisor` en el PR.
3. **Contención de prompt injection por capacidades + delimitadores (`I1`):** `<untrusted_github_data>` es solo defensa en profundidad; la frontera real es de **mínimo privilegio**: `REVIEWER_CMD` se invoca sin `GH_TOKEN`/`GITHUB_TOKEN` en su entorno (`env -u`), con perfil de solo lectura sobre el clon aislado (sin escritura ni ejecución de comandos/red arbitraria) y recibiendo el prompt únicamente por `stdin` o archivo temporal — **jamás** interpolado en argumentos de shell ni evaluado con `eval`.
4. **Extracción determinista del veredicto por marcador estructurado (`I2`):** prohibido inferir `state:*` por substring en prosa libre. El adaptador exige un marcador final máquina-legible y único (`VERDICT: APPROVED`, `VERDICT: NEEDS_CHANGES`, `VERDICT: GO`, `VERDICT: NO_GO`) en las líneas finales no vacías de la salida. Si falta, aparece más de una vez o no coincide con el contrato del tipo de superficie → **`state:blocked`**, nunca `state:approved`.
5. **Aislamiento estricto por clon/worktree efímero + assert `FETCH_HEAD == HEAD_BEFORE` (`I4`):** cada repositorio *opt-in* se mantiene en `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-remote/repos/<owner>__<repo>` (fuera del checkout interactivo), protegido por `flock`. Para cada PR se hace fetch de `pull/<N>/head`, se verifica **`git rev-parse FETCH_HEAD == HEAD_BEFORE`** (abortando con `state:blocked` si difiere), se materializa un checkout limpio/efímero (`git checkout --detach --force FETCH_HEAD && git clean -fdx`) y se limpia al terminar.
6. **Idempotencia de comentarios, orden atómico de labels y recuperación de `state:running` (`I5`):** todo comentario incluye un marcador único `<!-- remote-triad:pr=<N>:sha=<head_sha> -->`. Antes de publicar, el runner verifica si ya existe ese marcador en los comentarios del PR para evitar duplicados tras crashes. Las transiciones de labels se aplican en un único `gh pr edit` (`--add-label state:<res> --remove-label run:revisor,state:running`). Si un PR llega con `run:revisor` + `state:running` huérfano, se transiciona a `state:blocked` sin re-invocar el LLM.
7. **Presupuesto de contexto UTF-8-safe (`I6`) y resolución reproducible de la skill (`I7`):** tanto comentarios como diff tienen presupuesto por líneas (UTF-8-safe; nunca truncado por bytes arbitrarios) acompañado de `git diff --stat` y lista de archivos; la skill `arquitecto-revisor` se resuelve desde `REVISOR_SKILL_DIR` → `~/.agents/skills/arquitecto-revisor` → repo `skills-agents`, **nunca** desde el repo destino.
8. **Formalización de umbrales (`O3`), mensaje de squash (`O4` + `M5`) y alcance de cierre remoto (`O5` + `I8`):** normados desde este PDR para garantizar continuidad hacia `Sprint 009`–`010`.

---

## Especificaciones Técnicas

### 1. Configuración y Almacenamiento Local

- **Archivo de configuración (*opt-in*):** `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf` (formato estricto `KEY=VALUE`, parseado línea a línea sin `source` ni `eval`).
  - `REMOTE_REPOS`: lista CSV de repositorios habilitados (`owner/repo`). En el spike `008` se prueba con 1 repositorio.
  - `REVIEWER_CMD`: comando headless del adaptador de `@Revisor Técnico` (ej. perfil de solo lectura de `opencode` sin prompts interactivos).
  - `REVISOR_SKILL_DIR` *(opcional)*: ruta explícita a `arquitecto-revisor`; si se omite, se resuelve en orden: `${XDG_DATA_HOME:-$HOME/.agents}/skills/arquitecto-revisor` (`~/.agents/skills/arquitecto-revisor`) → `<repo-skills-agents>/skills/arquitecto-revisor`. Si no existe `SKILL.md` en ninguna ruta → error fatal de entorno (`exit 1`). **Nunca** se lee desde el repo destino (`I7`).
  - `ARCHITECT_CMD` / `ENGINEER_CMD`: reservados en el esquema para `Sprint 009`–`010`.
  - `TURN_TIMEOUT_SEC`: timeout máximo por turno headless (por defecto `300`).
  - `MAX_COMMENTS_CONTEXT`: máximo de comentarios recientes incluidos en el prompt (por defecto `10`).
  - `MAX_DIFF_LINES`: máximo de líneas de diff incluidas en el prompt (por defecto `400`, truncado UTF-8-safe por líneas + `--stat` + lista de archivos modificados; `I6`).
- **Directorio de trabajo aislado:** `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-remote/`
  - `repos/<owner>__<repo>/`: clon exclusivo del runner (jamás el directorio interactivo del autor ni `.minisprints/`).
  - `locks/poller.lock`: archivo de lock exclusivo gestionado con `flock -n`.
  - `logs/poller.log`: bitácora operativa local (sin volcar secretos ni tokens).
- **Sin base de datos local de estado:** el estado de coordinación vive exclusivamente en GitHub.

### 2. Dominio e Invariantes

#### Taxonomía Normativa de Labels

| Categoría | Label | Quién lo aplica | Quién lo retira | Significado |
|---|---|---|---|---|
| **Activación** | `run:arquitecto` | Humano | Runner al terminar | Habilita 1 turno de `@Arquitecto` (`Sprint 010`) |
| **Activación** | `run:revisor` | Humano | Runner al terminar | Habilita 1 turno de `@Revisor Técnico` (`Sprint 008`) |
| **Activación** | `run:ingeniero` | Humano | Runner al terminar | Habilita 1 turno de `@Ingeniero` Plan B (`Sprint 009`) |
| **Estado** | `state:running` | Runner al iniciar | Runner al terminar | Turno en ejecución activa |
| **Estado** | `state:waiting-human` | Runner al terminar | Siguiente transición | Resultado publicado; espera decisión humana |
| **Estado** | `state:go` | Runner (`Revisor`) | Siguiente transición | Orden `MSx` aprobada (`GO` / `GO con ajustes`); en Plan A espera copy/paste humano a Jules (`O2`) |
| **Estado** | `state:needs-changes` | Runner (`Revisor`) | Siguiente transición | `NO-GO` en orden/PDR o `REQUIERE AJUSTES` en PR |
| **Estado** | `state:approved` | Runner (`Revisor`) | Merge humano | `APROBADO para merge` con `head_sha` certificado |
| **Estado** | `state:blocked` | Runner ante error | Humano / siguiente `run:*` | Fallo de contrato, colisión, marcador ausente/ambiguo, `head_sha` alterado, `state:running` huérfano, timeout o error CLI |

#### Reglas de Dominio e Invariantes (`O2`–`O5`, `I1`–`I8`)

- **Propiedad de `state:*` en Plan A (`O2`):** Jules no manipula labels. `@Revisor Técnico` cierra el Issue `MSx` con `state:go` → humano copia a Jules → Jules abre PR (`Closes #<N>`) → humano verifica tabla de evidencia y aplica `run:revisor` en el PR.
- **Exclusión mutua y recuperación de `state:running` (`I5`):**
  - Si un Issue/PR tiene **> 1 label `run:*`** simultáneo → retirar todos los `run:*`, aplicar `state:blocked` y comentar conflicto.
  - Si un Issue/PR tiene **`run:revisor` + `state:running`** al iniciar un tick (crash previo) → no re-invocar el LLM; retirar `run:revisor` y `state:running`, aplicar `state:blocked` y comentar recuperación de estado huérfano.
- **Marcador estructurado de veredicto (`I2`):**
  - El prompt del revisor exige cerrar la respuesta con una única línea máquina-legible al final: `VERDICT: APPROVED` o `VERDICT: NEEDS_CHANGES` (para PRs; y `VERDICT: GO` / `VERDICT: NO_GO` para órdenes/PDRs en sprints futuros).
  - `remote/lib.sh` valida que exista **exactamente 1** línea `^VERDICT: (APPROVED|NEEDS_CHANGES)$` en la salida y que sea la última línea no vacía (ignorando espacios finales).
  - Mapeo determinista en PR: `VERDICT: APPROVED` → `state:approved`; `VERDICT: NEEDS_CHANGES` → `state:needs-changes`; 0 ocurrencias, >1 ocurrencias, valor fuera de dominio o posición no final → `state:blocked`.
- **Idempotencia de comentarios (`I5`):** todo comentario publicado por el runner incluye el marcador oculto `<!-- remote-triad:pr=<N>:sha=<head_sha> -->`. Si el PR ya contiene ese marcador para el mismo `head_sha`, el runner omite la publicación duplicada y solo completa la limpieza/transición de labels.
- **Distinción explícita de umbrales (`O3`):**
  - **Umbral táctico de conmutación (Plan A → Plan B):** máximo **2 corridas de Jules por `MSx`** (1 implementación + 1 corrección). Superarlo en un `MSx` dispara conmutación a Plan B (`run:ingeniero`) o resolución local para ese `MSx`.
  - **Kill Criterion estratégico:** promedio **> 3 corridas de Jules por `MSx`** durante **2 semanas consecutivas** sin mejora vía Plan B (o > 15 min de fricción manual/ciclo, o ≥ 1 incidente de corrupción local).
- **Convención de mensaje de `Squash & Merge` (`O4` + `M5`):**
  - Título: `<type>(<scope>): <resumen imperativo> (MS<X> / ADR-<NNN>)` en Conventional Commits, **sin `Co-Authored-By`**.
  - Cuerpo: `Implements: PDR-<NNN> / ADR-<NNN> (MS<X>)`, `Closes #<issue-msx>` y `HEAD certificado: <short-sha>`.
- **Alcance de cierre de sprint remoto (`O5` + `I8`):** el cierre remoto vía `run:arquitecto` sobre el Issue padre es normativo a partir de `Sprint 009`/`010`. El cierre del propio `Sprint 008` se realiza de forma manual/local.
- **Encabezado normativo (`sanahujadev`):** todo comentario publicado inicia con `### [Revisor Técnico] — Auditoría Remota` e incluye `PR #<N>`, `head_sha: <sha>`, veredicto y el marcador de idempotencia.

### 3. Contrato de Interfaz CLI (`remote/`)

| Componente | Invocación | Responsabilidad |
|---|---|---|
| `remote/lib.sh` | sourced por `poller.sh` y tests | Parser seguro de `remote.conf` (sin `source`/`eval`), validación de exclusión mutua y `state:running` huérfano, resolución de `REVISOR_SKILL_DIR` (`I7`), extractor determinista de `VERDICT:` (`I2`), constructor de marcador de idempotencia (`I5`), truncado UTF-8-safe por líneas (`I6`), ensamblador de prompt `<untrusted_github_data>` (`I1`) y sanitización de trazas. |
| `remote/poller.sh` | `./remote/poller.sh [--once] [--dry-run] [--strict] [--config <path>]` | Adquiere `flock`, consulta PRs con `gh pr list --limit ... --jq ...` (`I3`), verifica idempotencia y labels, sincroniza clon aislado con assert `FETCH_HEAD == HEAD_BEFORE` (`I4`), ejecuta `REVIEWER_CMD` con `env -u GH_TOKEN -u GITHUB_TOKEN` y `timeout` recibiendo prompt por `stdin` (`I1`), revalida `head_sha`, publica comentario y transiciona labels en un solo `gh pr edit`. |

Códigos de salida de `remote/poller.sh` (`M4`):
- `0`: tick completado correctamente (o sin trabajo pendiente; en modo normal, un PR marcado `state:blocked` se registra claramente en log/stderr sin abortar la cola).
- `1`: error fatal de entorno (`gh` no autenticado, config/skill ausente o inválida, fallo global de red).
- `2`: uso CLI inválido.
- `3`: únicamente con `--strict`, si al menos un PR del tick terminó en `state:blocked` (útil para invocaciones manuales).

### 4. Flujo Asíncrono (Spike Sprint `008`)

> Nota (`M1`): la integración con `systemd --user` timers queda explícitamente **fuera de alcance en `008`** (se valida exclusivamente con `./remote/poller.sh --once` manual) y se evalúa como candidato en `Sprint 009`.

#### Secuencia Normativa: Transición `run:revisor` sobre PR (solo comentario en `008`)

1. El humano agrega `run:revisor` a un PR abierto en un repositorio de `REMOTE_REPOS`.
2. `./remote/poller.sh --once` adquiere `flock -n`; si otro tick está activo, sale con `0`.
3. Lista PRs abiertos con `run:revisor` usando `gh pr list --repo <owner/repo> --label run:revisor --state open --limit 50 --json number,headRefOid,labels --jq ...` (`I3`, sin JSON artesanal).
4. Valida exclusión mutua de `run:*` y ausencia de `state:running` huérfano (`I5`). Ante conflicto → retira `run:*`/`state:running`, aplica `state:blocked`, comenta diagnóstico y continúa.
5. Verifica idempotencia buscando `<!-- remote-triad:pr=<N>:sha=<HEAD_BEFORE> -->` en comentarios existentes del PR vía `gh pr view --json comments --jq ...`. Si ya existe → limpia `run:revisor` y `state:running` sin duplicar comentario.
6. Aplica `state:running`, actualiza el clon aislado (`git fetch --force origin pull/<N>/head`), verifica **`git rev-parse FETCH_HEAD == HEAD_BEFORE`** (`I4`; si difiere → `state:blocked`) y materializa checkout limpio (`git checkout --detach --force FETCH_HEAD && git clean -fdx`).
7. Resuelve la skill `arquitecto-revisor` desde `REVISOR_SKILL_DIR`/Hub (`I7`), obtiene título, cuerpo, últimos `MAX_COMMENTS_CONTEXT` comentarios (`gh --jq`), `git diff --stat` y diff truncado a `MAX_DIFF_LINES` UTF-8-safe (`I6`), y ensambla el prompt con `<untrusted_github_data>` + contrato de marcador final `VERDICT:`.
8. Ejecuta `env -u GH_TOKEN -u GITHUB_TOKEN timeout "$TURN_TIMEOUT_SEC" ...` sobre `REVIEWER_CMD` con el clon aislado como `cwd`, pasando el prompt únicamente por `stdin` (`I1`, nunca interpolado en argumentos).
9. Reconsulta `HEAD_AFTER` del PR en GitHub. Si `HEAD_AFTER != HEAD_BEFORE` → aborta publicación, aplica `state:blocked`, retira `run:revisor` y `state:running` y comenta el cambio concurrente.
10. Extrae el veredicto con el parser estricto de `VERDICT:` (`I2`). Si `REVIEWER_CMD` falló, excedió timeout o el marcador falta/es ambiguo → transiciona a `state:blocked` con traza sanitizada; si es válido → publica el comentario con encabezado + `head_sha` + marcador de idempotencia y ejecuta `gh pr edit --add-label state:<res> --remove-label run:revisor,state:running`.

### Gates de Validación y Dependencias

- **Precondición operativa:** `gh auth status` válido para `sanahujadev` en Linux/Fedora y `opencode` instalado con perfil de lectura no interactivo.
- **No regresión de la tríada y del instalador:** todas las suites previas (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) deben permanecer en verde (`0` fallos).
- **Gate de salida del Spike `008` hacia `Sprint 009`:**
  1. Al menos 1 ejecución real de `./remote/poller.sh --once` sobre un PR de prueba completada de punta a punta con `opencode` headless (y opcionalmente `agy`, `M2`) sin intervención interactiva.
  2. Medición empírica documentada en `ADR-008` de la cuota real de Google AI Pro / Jules (`M4`).

### Criterios de Aceptación

- [ ] `remote/lib.sh` y `remote/poller.sh` pasan `tests/test_remote_poller.sh` con comentarios `GIVEN / WHEN / THEN / WHY` cubriendo: parsing seguro de config (sin `eval`/`source`), exclusión mutua y `state:running` huérfano, extracción estricta de `VERDICT:` (frase embebida, doble veredicto, ausente, válido), encapsulación `<untrusted_github_data>` + **test de inyección** validando que `REVIEWER_CMD` no recibe `GH_TOKEN` ni interpola payload, truncado UTF-8-safe de diff, resolución de skill desde Hub, assert `FETCH_HEAD == HEAD_BEFORE`, idempotencia de comentario, cambio de `head_sha`, timeout/error (`state:blocked`), `--dry-run` y `--strict`.
- [ ] El runner opera exclusivamente en el clon aislado y nunca toca el checkout interactivo ni `.minisprints/`.
- [ ] Una corrida real (`--once`) atiende `run:revisor` en un PR de prueba, publica el dictamen con encabezado, `head_sha` y marcador de idempotencia, retira `run:revisor` y deja exactamente el label `state:*` correspondiente.
- [ ] `README.md` documenta `remote/` en *Repository Layout* y `tests/test_remote_poller.sh` en *Validation* (`M3`).
- [ ] Las 4 suites previas del repositorio permanecen en verde sin regresiones.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Librería pura `remote/lib.sh` (parser seguro de `remote.conf`, validación de labels/exclusión mutua/`state:running` huérfano, extractor estricto de `VERDICT:`, marcador de idempotencia, truncado UTF-8-safe por líneas, resolución de skill `arquitecto-revisor` desde Hub, ensamblador `<untrusted_github_data>` y sanitización) + suite sociable inicial en `tests/test_remote_poller.sh`. | Aprobación de `PDR-008` v1 y apertura de `ADR-008`. |
| **MS2** | Motor `remote/poller.sh` (`flock`, `gh --jq --limit`, idempotencia, clon aislado + assert `FETCH_HEAD == HEAD_BEFORE`, ejecución `env -u GH_TOKEN -u GITHUB_TOKEN` con `timeout` y prompt por `stdin`, revalidación de `head_sha`, `--once`/`--dry-run`/`--strict`, transición de labels) + tests sociables con dobles de frontera (`gh`/CLI) incluyendo **test de inyección** + actualización de `README.md` (`M3`). | `MS1` completado y certificado en `ADR-008`. |
| **MS3** | Spike real en caliente (`--once` manual sobre 1 PR real en 1 repo *opt-in* validando `opencode` headless obligatorio; `agy` opcional, `M2`) + medición empírica de cuota Google AI Pro / Jules (`M4`) + cierre manual/local de `ADR-008` (`I8`). | `MS2` completado; validación en entorno real del autor. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **GitHub Actions + API keys / VPS externo** | Rechazada | Agrega costo recurrente o infraestructura externa que contradice la economía real del autor. |
| **n8n + webhooks + túnel público** | Rechazada | Expone puertos/túneles y suma un orquestador cuando un *poller* saliente con `gh` logra lo mismo con menor superficie de ataque. |
| **Inferir veredicto por substring en texto libre** | Rechazada (`I2`) | Vulnerable a falsos positivos por citas/eco de texto no confiable; se reemplaza por marcador final único `VERDICT:`. |
| **Integrar `systemd --user` o `install.sh` en `008`** | Pospuesta (`M1`) | `008` es un spike con kill criterion activo; primero se valida `--once` manual antes de automatizar timers o acoplar el instalador. |

---

## Consecuencias

**Positivas:**
- Cierra desde el inicio la frontera real de seguridad (sin `GH_TOKEN`, sin interpolación de shell, veredicto determinista, `FETCH_HEAD == HEAD_BEFORE` e idempotencia).
- Despeja las dos incógnitas críticas (headless `opencode` + cuota Jules) con un spike reversible que no toca `install.sh` ni las skills actuales.
- Establece un contrato técnico único que desbloquea `Sprint 009` y `Sprint 010` sin deuda de diseño.

**Negativas o restricciones:**
- En `Sprint 008` el `@Revisor Técnico` remoto solo comenta el dictamen del PR (el push de `ADR-<NNN>` entra en `Sprint 009`).
- Requiere `gh` autenticado, `opencode` con perfil no interactivo y la PC local encendida para ejecutar los ticks manuales.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Nuevo (librería pura de contrato, config segura, `VERDICT:`, `<untrusted_github_data>`, idempotencia, truncado UTF-8-safe y resolución de skill) |
| `remote/poller.sh` | Nuevo (runner `--once`/`--dry-run`/`--strict`, `flock`, `gh --jq`, clon aislado + `FETCH_HEAD`, `env -u` + `timeout` + `stdin`) |
| `tests/test_remote_poller.sh` | Nuevo (suite sociable `GIVEN/WHEN/THEN/WHY` con dobles solo en frontera externa `gh`/CLI y test de inyección) |
| `README.md` | Modificado (`Repository Layout` y `Validation` incluyendo `remote/` y `tests/test_remote_poller.sh`, `M3`) |
| `docs/sprints/008-workflow-remoto/008/adr-008-contrato-remoto-y-spike-headless.md` | Nuevo (inicializado tras aprobación de `PDR-008` v1) |

---

## Historial de revisión

- **2026-12-04 — `Arquitecto` (v0)**: propuesta inicial a partir de `pdr-workflow-remoto.md` v3 (`aprobado limpio`) y `O2`–`O5`.
- **2026-12-04 — `Revisor Técnico` (v0)**: `Aprobado con condiciones` (`.minisprints/pdr-008-review.md`, sin `🔴`; `O1` verificado ✅). Condiciones `I1`–`I8` y observaciones `M1`–`M5` para cerrar antes de `MS2`.
- **2026-12-04 — `Arquitecto` (v1)**: integración completa de `I1`–`I8` y `M1`–`M5` (mínimo privilegio `env -u` + `stdin`, marcador único `VERDICT:`, `gh --jq --limit`, assert `FETCH_HEAD == HEAD_BEFORE`, idempotencia + recuperación de `state:running`, diff budget UTF-8-safe, resolución de skill desde Hub, `systemd` fuera de `008`, `MS3` foco en `opencode`, `README.md` y `--strict`). Sellado `aprobado`; se abre `ADR-008` y se emite `MS1`.
