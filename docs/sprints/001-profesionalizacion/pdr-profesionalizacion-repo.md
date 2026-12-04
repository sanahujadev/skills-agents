# PDR Funcional — Profesionalización del Repositorio e Instalador Multi-Herramienta

> **Tipo de documento:** PDR Funcional / Contrato de Producto (No Técnico — Documento Vivo e Iterativo)
> **Estado:** `implementado — iniciativa completada (Sprints 001–007 cerrados, v3.5)`
> **Fecha de creación:** 2026-11-26
> **Última actualización:** 2026-12-02
> **Cliente / Product Owner:** `zitrojj`
> **Facilitador:** `Arquitecto` (auditado por `Revisor Técnico`)

---

## Identidad del Producto

Este repositorio constituye el conjunto de *dotfiles* de skills de IA del autor. Tiene una postura **personal-first**: se diseña para resolver sin fricción el flujo de trabajo de un único usuario en sus máquinas Linux y se publica de forma abierta para que otros desarrolladores puedan leerlo, hacer *fork* y adaptarlo a sus propios entornos. No existe contrato ni acuerdo de soporte: los *issues* se atienden según interés del autor y las mejoras se reciben vía *Pull Request*.

- **Métrica norte:** una máquina Linux limpia alcanza el flujo de trabajo exacto ejecutando `git clone <repo> && cd skills-agents && ./install.sh` (incluida la selección en interfaz interactiva) en **menos de 2 minutos**.

---

## 1. Resumen Ejecutivo

Esta iniciativa transforma `skills-agents` de una carpeta inicial acoplada al entorno local en un repositorio de *dotfiles* de skills portable, reproducible y publicable bajo dos ejes:

1. **Tríada de agentes completa, gobernada y portable**: formalizar y estandarizar `arquitecto-sprint`, `ingeniero-sprint` y `arquitecto-revisor` alineados a la economía real de modelos del autor, integrar una capa transversal de gobernanza de proyecto (`AGENTS.md` + `docs/technical-notes.md`), eliminar viajes redundantes en la certificación de ADRs, erradicar rutas absolutas de usuario, adoptar `docs/sprints/` y blindar los traspasos frente a recortes al copiar desde terminal.
2. **Materializador local para Linux y Fedora (`install.sh`)**: proveer un instalador interactivo sin dependencias externas forzadas que materialice el paquete completo de skills en un Hub central (`~/.agents/skills`) y lo vincule mediante enlaces simbólicos en el ecosistema Antigravity, OpenCode, Pi y herramientas afines.

---

## 2. Contexto y Problemática Actual

Tras auditar el repositorio inicial, las rutas reales en Fedora Linux (`~/.gemini`, `~/.agents`, `~/.config/opencode`, `~/.pi`) y la operación práctica de los primeros sprints, se identificaron siete problemas estructurales:

| Problema detectado | Impacto práctico |
|---|---|
| **Acoplamiento a rutas locales** (`file:///home/zitrojj/...`) y skills en la raíz | Rompe la portabilidad entre máquinas o *forks* e impide ordenar documentación, pruebas e instalador. |
| **Ausencia del PDR funcional vivo y de plantilla de notas técnicas de proyecto** | El flujo inicial carecía tanto de contrato funcional iterativo (`pdr-<feature>.md`) como de una constitución técnica estandarizada (`docs/technical-notes.md`) para alinear infraestructura, costos, BBDD, seguridad y líneas rojas del autor. |
| **División rígida entre `docs/pdr/` y `docs/adr/`** | Dispersa por tipo de archivo documentos que pertenecen al mismo sprint. |
| **Tríada incompleta y frágil al copy/paste en `agy`** | Faltaba el rol ejecutor (`@Ingeniero`), quedaban menciones huérfanas a `@Inspector`, y el recorte de margen izquierdo al copiar desde `agy` inducía falsos errores en las revisiones. |
| **Fricción de *ownership* en el ADR y desajuste con la economía de modelos** | Exigir que `@Arquitecto` (modelo costoso de razonamiento) actualice `## 3.X` del ADR tras cada mini-sprint introduce un peaje humano redundante sin contexto del diff, mientras pedirle a `@Revisor Técnico` (sabueso estático en OpenCode) que ejecute suites/builds contradice su modo operativo. |
| **Distribución manual propensa a deriva** | Conviven múltiples superficies locales sin una fuente única que materialice y verifique los enlaces simbólicos. |
| **Mezcla conceptual entre versión de contenido y salud de enlaces** | Sin separar responsabilidades entre `git` (contenido) y el instalador (enlaces en disco), cualquier intento de rastrear versiones en el instalador genera estado redundante y desincronizable. |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Estructura del Repositorio y Política de Idiomas

- **Layout canónico**: todas las skills viven en `skills/<nombre-skill>/`, dejando la raíz limpia para `install.sh`, `docs/sprints/`, `tests/`, `README.md`, `.gitignore` (excluyendo explícitamente artefactos locales como `.atl/`) y `LICENSE` (Apache-2.0).
- **Política de idiomas**:
  - **Español neutro profesional**: contenido de las skills (`skills/**`) y documentos de sprints (`docs/sprints/**`).
  - **Inglés**: `README.md` (declarando explícitamente la postura *personal-first / Linux-only / no-support*), código fuente, pruebas e interfaz de `install.sh`.

### 3.2 Organización Cohesiva de Sprints y Convención de Nombres (`docs/sprints/`)

La documentación agrupa cada sprint por cohesión manteniendo nombres de archivo únicos para búsqueda rápida en editores:

- **Proyectos compactos** (una sola iniciativa):
  - `docs/sprints/pdr-<feature>.md` en la raíz de sprints.
  - Subcarpetas secuenciales de 3 dígitos: `docs/sprints/001/` con `pdr-001-<sprint-slug>.md` y `adr-001-<sprint-slug>.md`.
- **Proyectos amplios o multi-iniciativa** (aplicado en este repositorio desde commit `a23f9f0`):
  - `docs/sprints/<NNN-inicial>-<iniciativa>/pdr-<iniciativa>.md` (ej. `docs/sprints/001-profesionalizacion/pdr-profesionalizacion-repo.md`, `docs/sprints/008-workflow-remoto/pdr-workflow-remoto.md`), donde `<NNN-inicial>` ordena cronológicamente las iniciativas.
  - Subcarpetas `docs/sprints/<NNN-inicial>-<iniciativa>/<NNN>/` con `pdr-<NNN>-<sprint-slug>.md` y `adr-<NNN>-<sprint-slug>.md`, donde `<NNN>` mantiene numeración secuencial única global en todo el proyecto (`001`..`999`, ampliable a 4 o 5 dígitos solo al superar ese límite).
- **Diferenciación semántica y regla de slugs**:
  - **`pdr-<feature>.md` (sin número)**: PDR funcional / no técnico. Define el **qué** a nivel producto o cliente; es vivo e iterativo.
  - **`pdr-<NNN>-<sprint-slug>.md` (con número)**: PDR técnico de sprint. Define el **qué** y el **cómo** arquitectónico de ese sprint (contratos, decisiones e invariantes, sin implementación completa salvo breves fragmentos ilustrativos), es pseudo-inmutable tras aprobación y se vincula 1 a 1 con `adr-<NNN>-<sprint-slug>.md`.
  - **Autonomía del slug de sprint**: el prefijo numérico `<NNN>-` elimina toda ambigüedad frente a `pdr-<feature>.md`. Por ello, cada sprint utiliza siempre un `<sprint-slug>` fiel al alcance específico que construye (ej. `pdr-001-cimientos-portabilidad.md`), coincidiendo con `<feature>` únicamente cuando toda la iniciativa se resuelve en un solo sprint.
- **Adaptabilidad**: `arquitecto-sprint` sugiere esta convención por defecto, respetando cualquier estructura o jerarquía documental previa declarada en el repositorio destino (`AGENTS.md` / `docs/technical-notes.md`).

### 3.3 Flujo de Trabajo, Gobernanza de Proyecto y Tríada de Agentes

- **Axioma de sincronización**: **`git` sincroniza y versiona el contenido entre máquinas; el instalador únicamente materializa el estado local del repositorio en las herramientas de la máquina actual.**
- **Portabilidad interna**: reemplazo de toda ruta absoluta local por referencias relativas confinadas al propio paquete (`assets/...`, `references/...`).
- **Gobernanza global del proyecto destino (`AGENTS.md` + `docs/technical-notes.md`)**:
  - Los tres roles ejecutan un *preflight* no bloqueante comprobando si existen `AGENTS.md` (índice ligero de enrutamiento) y `docs/technical-notes.md` (o guía técnica equivalente del proyecto): **si existen, se acatan como Ley Suprema del Repositorio** (filosofía de infraestructura/costos, pureza arquitectónica, reutilización transversal, reglas de base de datos/índices, escudos de seguridad/recursos, disparadores de observabilidad/alarmas, tags/wrappers de tests, líneas rojas prohibidas a agentes y documentos vivos a sincronizar); **si no existen** (p. ej. repositorios en fase fundacional como `skills-agents`), **los agentes continúan sin fallar aplicando los estándares por defecto de la tríada**.
  - `arquitecto-sprint` únicamente sugiere instanciar `assets/technical-notes-template.md` cuando la complejidad del proyecto lo amerite durante el *onboarding* o el usuario lo solicite expresamente, jamás creándola por iniciativa unilateral.
- **Economía de modelos y fronteras estrictas de responsabilidad**:
  - **`arquitecto-sprint` (`@Arquitecto` — modelo de alto razonamiento, economía estricta de tokens)**:
    - *Onboarding* liviano mediante lectura exclusiva de índices/documentación (`README`, manifiesto raíz, `AGENTS.md`, `docs/technical-notes.md`, `docs/sprints/`) y entrevista interactiva (*grill-me*), sin subagentes implícitos ni escaneo masivo del árbol de código. En ciclo de sprint no escanea el proyecto (inspecciona como máximo 1–2 archivos puntuales si `@Revisor Técnico` le reporta un bug o colisión con ruta exacta) y edita únicamente documentación del proyecto (`docs/sprints/**`, `.minisprints/**` y documentación viva declarada).
    - Dueño de los PDRs (`pdr-<feature>.md` y `pdr-<NNN>-<sprint-slug>.md`). Al obtener aprobación del PDR técnico, lo sella, inicializa `adr-<NNN>-<sprint-slug>.md` (cabecera, contexto, decisión, alternativas, consecuencias y tabla de mini-sprints) **y entrega una propuesta de commit corto de documentación** para limpiar el árbol antes de `MS1`.
    - Al concluir un mini-sprint o el sprint completo con árbol limpio, lee el `ADR` certificado y el dictamen en `.minisprints/` **y avanza de forma autónoma sin pedir permiso**: emite directamente `MS(X+1)` si restan mini-sprints en el plan, o pasa directamente al siguiente sprint planificado / cierre documental de `pdr-<feature>.md` cuando el sprint concluyó (frenando a consultar únicamente ante *trade-offs* reales detectados en triage `A1` o dudas abiertas de producto). Si requiere precisar algún matiz posterior al cierre, anexa un bloque inmutable `## Addendum Arquitectónico` en el ADR.
  - **`arquitecto-revisor` (`@Revisor Técnico` — modelo económico a esfuerzo máximo, auditor estático)**:
    - Escudriña en profundidad el código fuente, dependencias, `git diff --cached`, PDRs, ADRs, órdenes de `.minisprints/` y cumplimiento de `docs/technical-notes.md`.
    - **Prohibición estricta de ejecutar tests, builds, linters o formateadores**: evalúa estáticamente la calidad y cobertura de los tests y valida el reporte de ejecución entregado por `@Ingeniero`; si detecta que falta correr algún test o bandera requerida, solicita explícitamente al usuario o a `@Ingeniero` que lo ejecute.
    - **Persistencia sistemática de dictámenes en `.minisprints/` (resiliencia frente a fallos de renderizado Markdown en terminal)**: tras verificar `git check-ignore -q .minisprints/`, persiste toda revisión en `.minisprints/` bajo nombres deterministas (`pdr-<feature>-review.md`, `pdr-<NNN>-review.md`, `pdr-<NNN>-ms<X>-review.md` o `pdr-<NNN>-ms<X>-diff-review.md`), entregando en pantalla un resumen breve y el bloque `text` con la ruta exacta. Al auditar `.minisprints/pdr-<NNN>-ms<X>.md`, si hay `🔴 Críticos` (`NO-GO`) vuelve a `@Arquitecto`; si es `GO` o `GO con ajustes` (`🟡/🟢`), el usuario transfiere directamente a `@Ingeniero` las rutas de la orden y de `pdr-<NNN>-ms<X>-review.md`.
    - **Escritura en archivos versionados confinada exclusivamente a `adr-<NNN>-<sprint-slug>.md`**: fuera del buzón efímero ignorado `.minisprints/*-review.md`, únicamente al dictaminar `APROBADO para merge` sobre `git diff --cached` actualiza `adr-<NNN>-<sprint-slug>.md` (anexando `## 3.X` con lo construido y los ajustes `🟡/🟢` incorporados, actualizando las tablas de avance y, en el último mini-sprint, sellando `Estado: implementado`) junto con la propuesta exhaustiva de Conventional Commits sin `Co-Authored-By`. Nunca edita PDRs, órdenes `ms<X>.md`, código ni otros documentos.
  - **`ingeniero-sprint` (`@Ingeniero` — modelo de esfuerzo medio, ejecutor disciplinado)**:
    - Ejecuta la orden `.minisprints/pdr-<NNN>-ms<X>.md` leyendo directamente desde disco `.minisprints/pdr-<NNN>-ms<X>-review.md` (o `pdr-<NNN>-ms<X>-diff-review.md` en rondas de ajuste, con *fallback* en pantalla) bajo las reglas de `AGENTS.md` y `docs/technical-notes.md` (respetando líneas rojas como no ejecutar suites E2E reservadas al autor).
    - Aplica por defecto **tests unitarios sociables** (múltiples artefactos reales colaborando y **mocks permitidos únicamente en puertos de frontera externa**) y documenta cada test con los cuatro comentarios obligatorios **`GIVEN / WHEN / THEN / WHY`**.
    - Ejecuta las suites/formateadores requeridos, realiza staging explícito preventivo (`git add -- <rutas declaradas>`, cero `git commit`) y entrega su reporte detallando comandos ejecutados y ajustes `🟡/🟢` aplicados.
- **Buzón efímero `.minisprints/` (órdenes y revisiones) y bloques de traspaso (`handoff`) inmunes a recortes en `agy`**:
  - Tanto las órdenes de mini-sprint (`pdr-<NNN>-ms<X>.md`) como los dictámenes del Revisor (`*-review.md`) viven en `.minisprints/` (ignorado por Git, jamás versionado) con *fallback* en pantalla.
  - Cierre estandarizado de turnos con bloques ```` ```text ```` en columna 1, ASCII puro y referencias a rutas en disco.

### 3.4 Instalador Multi-Herramienta (`install.sh`)

#### Principios de Producto e Invariantes

1. **Linux-only deliberado**: diseñado exclusivamente para Linux con garantía prioritaria en Fedora Workstation, usando utilidades base del sistema sin permisos de superusuario ni instalación forzada de paquetes externos.
2. **Workflow idéntico y paquete indivisible**: el repositorio declara el conjunto completo de skills; no existen perfiles por máquina ni selección parcial de skills. La interfaz interactiva elige únicamente **en qué herramientas** materializar el conjunto completo.
3. **Fork-friendly**: resolución basada estrictamente en `$HOME` y rutas relativas al repositorio clonado, sin ningún identificador de usuario codificado.
4. **Separación de responsabilidades operativas**:

| Pregunta del usuario | Herramienta responsable | Qué responde |
|---|---|---|
| ¿Mi contenido está actualizado? | `git status` / `git log` | Estado de rama, commits y cambios locales en el repositorio. |
| ¿Mis enlaces materializados están sanos? | `./install.sh status` (alias `doctor`) | Enlaces rotos, objetivos ausentes, colisiones no gestionadas o herramientas sin enlace, sin modificar el disco. |
| ¿Qué haría una instalación ahora? | `./install.sh --dry-run` | Plan exacto de acciones sobre el Hub y las herramientas sin escribir nada. |

`install.sh` **nunca ejecuta `git pull`** ni operaciones de red implícitas ni por bandera: actualizar el código fuente corresponde siempre a `git` (`git pull && ./install.sh`).

#### Arquitectura Hub, Propiedad, Colisiones y Ciclo de Vida

- **Hub central en `~/.agents/skills/<skill>`**:
  - **Modo por defecto (`copy` — copia estable)**: copia el conjunto de skills al Hub, garantizando estabilidad aunque el repositorio clonado se mueva.
  - **Modo autoría (*opt-in*, enlace vivo)**: enlaza las entradas del Hub directamente a `<repo>/skills/<skill>` para reflejar ediciones y `git pull` al instante en la máquina de desarrollo.
- **Enlaces simbólicos por herramienta**: cada herramienta elegida enlaza sus skills hacia `~/.agents/skills/<skill>`, sujeto a la matriz de lectura nativa del Hub que se auditará en el Sprint `004` para evitar registros duplicados.
- **Manifiesto mínimo de propiedad**: archivo `~/.agents/skills/.skills-agents.json` que persiste únicamente la lista de entradas del Hub y enlaces simbólicos creados por este instalador (sin versiones, ni hashes de `git`, ni historial de respaldos). Permite podar con precisión skills renombradas o eliminadas sin tocar skills de terceros presentes en `~/.agents/skills/` (como `graphify`), e incluye *fallback* por inferencia si el manifiesto se eliminó manualmente.
- **Manejo de colisiones no gestionadas (estilo GNU Stow, cero respaldos)**:
  - **Por defecto (`skip + warn`)**: si en el Hub o en una herramienta destino ya existe un directorio, archivo o enlace no gestionado por el instalador, no se toca ni se sobrescribe; se emite una advertencia clara y continúa con el resto de operaciones.
  - **Reemplazo explícito (`--force` o confirmación expresa en TUI)**: solo cuando el usuario autoriza explícitamente sustituir la entrada en conflicto, el instalador la reemplaza directamente y la incorpora al manifiesto como propiedad suya, **sin generar carpetas `.bak`** (evitando tanto rastros huérfanos en disco como cargas duplicadas en agentes que escanean `skills/*/SKILL.md`).
- **`uninstall` como primitiva de confianza**: retira todos los enlaces gestionados, elimina del Hub exclusivamente las skills propias y borra `.skills-agents.json`, dejando la máquina con **cero rastros** del instalador y sin tocar skills ajenas.
- **Interfaz dual (TUI + banderas CLI)**: ejecución interactiva guiada con autodetección de herramientas presentes al invocar `./install.sh`, y banderas no interactivas (`--all`, `--tools`, `--dev-link`, `--force`, `--dry-run`, `--yes`, `status`/`doctor`, `uninstall`) para automatización y pruebas.
- **Refresco opcional de Gentle AI**: si `gentle-ai` está instalado y responde, ejecuta el subcomando de refresco de registro (sintaxis exacta a verificar como gate en el Sprint `004`, hoy `gentle-ai skill-registry refresh`); si no existe o falla, emite una advertencia no fatal sin abortar la operación.

#### Catálogo de Herramientas Destino

| Herramienta / Superficie | Ruta de destino en Linux | Categoría | Nivel de verificación |
|---|---|---|---|
| **Hub Estándar Agent Skills** | `~/.agents/skills` | Núcleo / Hub central | Verificada en Fedora 41 |
| **Antigravity App** | `~/.gemini/antigravity/skills` | Ecosistema Antigravity | Verificada en Fedora 41 |
| **Antigravity IDE** | `~/.gemini/antigravity-ide/skills` | Ecosistema Antigravity | Verificada en Fedora 41 |
| **Antigravity CLI (`agy`)** | `~/.gemini/antigravity-cli/skills` | Ecosistema Antigravity | Verificada en Fedora 41 |
| **Gemini CLI** | `~/.gemini/skills` | Ecosistema Google / Gemini | Verificada en Fedora 41 |
| **OpenCode** | `~/.config/opencode/skills` | Favorita principal | Verificada en Fedora 41 |
| **Pi** | `~/.pi/agent/skills` | Favorita principal | Base `~/.pi/agent` verificada; subruta `skills` a validar en `004` |
| **Claude Code** | `~/.claude/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Codex CLI** | `~/.codex/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Cursor** | `~/.cursor/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Windsurf** | `~/.codeium/windsurf/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Ruta personalizada** | Definida por el usuario | Extensibilidad | Definida en ejecución |

#### Gates Arquitectónicos Obligatorios para el Diseño Técnico del Sprint `004`

1. **Matriz de lectura nativa del Hub**: verificar qué herramientas del catálogo ya escanean `~/.agents/skills` de forma nativa (o comparten lectura cruzada, como `agy` con `~/.gemini/skills`) para omitir o consolidar enlaces redundantes y evitar carga duplicada de skills.
2. **Validación de subrutas y CLI de terceros**: confirmar la subruta efectiva de skills en `Pi` (`~/.pi/agent/skills`) y la firma exacta del subcomando `gentle-ai skill-registry refresh`.
3. **Preservación de metadatos de repositorio propios en el Hub (`~/.agents/skills/.git`)**: verificado que `~/.agents/skills` puede operar como un repositorio Git independiente del usuario (con `.git/`, `.gitignore`, `.atl/`), el motor, el manifiesto y `uninstall` deben tratar cualquier archivo oculto o metadato Git ajeno dentro del Hub como territorio intocable.

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Windows**: fuera de alcance por decisión de producto (uso eventual solo mediante copia manual).
- **Sincronización multi-máquina desde el instalador**: responsabilidad exclusiva de `git`.
- **Perfiles por máquina o instalación de subconjuntos de skills**: contradicen el invariante de flujo de trabajo idéntico.
- **Sistema de respaldos (`.bak`) y restauración**: descartado deliberadamente en favor de `skip + warn` por defecto y reemplazo explícito con `--force` para garantizar `uninstall` sin rastros y evitar lecturas duplicadas de `SKILL.md`.
- **Versionado semántico (SemVer) de skills**: el historial de commits de `git` es suficiente.
- **Binario compilado con auto-actualización remota** (estilo `gentle-ai`).
- **Rol `@Inspector` independiente**, **subagentes implícitos en `@Arquitecto`** e **instalación dedicada por workspace local** (cubierta puntualmente vía ruta personalizada).

---

## 5. Mapa de Sprints Planificados

| Sprint | Ruta prevista | Alcance técnico principal | Valor de producto entregado | Dependencias |
|---|---|---|---|---|
| **`001`** | `docs/sprints/001-profesionalizacion/001/` | Migración a `skills/<nombre>/`, rutas relativas `assets/...`, `LICENSE` (Apache-2.0), `.gitignore` (incluyendo exclusión de `.atl/`), base de `README.md` y validador estructural de skills. | El repositorio deja de ser una carpeta local acoplada y pasa a ser un paquete de *dotfiles* portable y publicable. | Aprobación limpia de este PDR `v3` |
| **`002`** | `docs/sprints/001-profesionalizacion/002/` | Evolución de `arquitecto-sprint` (PDR funcional vivo + `docs/sprints/`), `arquitecto-revisor` LLM-first, creación de `ingeniero-sprint`, suite `T1`–`T7` y bloques de handoff inmunes al copy/paste en `agy`. | La tríada de agentes queda estructurada bajo contrato LLM-first verificable automáticamente. | Sprint `001` |
| **`003`** | `docs/sprints/001-profesionalizacion/003/` | Gobernanza transversal (`AGENTS.md` + `docs/technical-notes.md` + plantilla oficial `technical-notes-template.md`), economía de modelos por rol, prohibición de ejecución de tests en `@Revisor Técnico`, certificación/cierre directo del `ADR` por el Revisor al aprobar diffs (con `Addendum` opcional del Arquitecto) y TDD sociable `GIVEN/WHEN/THEN/WHY` en `@Ingeniero`. | Flujo de trabajo alineado a la operación real del autor, sin peajes redundantes entre agentes ni fugas de tokens en modelos costosos, probado en caliente durante los Sprints `004` y `005`. | Sprint `002` |
| **`004`** | `docs/sprints/001-profesionalizacion/004/` | Motor del instalador (resolviendo gates de lectura nativa del Hub, `Pi`, `gentle-ai` y `.git` del Hub): Hub en `~/.agents/skills`, manifiesto mínimo, política `skip + warn` / `--force` sin respaldos, enlaces al catálogo, `status`/`doctor`, `uninstall` sin rastros, banderas CLI y pruebas aisladas en Linux/Fedora. | Una máquina Linux limpia pasa de cero al flujo de trabajo exacto con un comando seguro, idempotente y con desinstalación sin rastros. | Sprints `001` y `003` |
| **`005`** | `docs/sprints/001-profesionalizacion/005/` | Interfaz TUI interactiva sobre el motor del Sprint `004`, validación integral en Fedora y `README.md` definitivo en inglés. | Instalar es ágil y agradable en menos de 2 minutos, y cualquier *forker* entiende y usa el proyecto sin asistencia. | Sprint `004` |
| **`006`** | `docs/sprints/001-profesionalizacion/006/` | Buzón efímero de revisiones en `.minisprints/*-review.md` en la tríada (`v4.1`/`v4.1`/`v2.1`), avance autónomo sin pedir permiso entre mini-sprints/sprints en `arquitecto-sprint`, limpieza menor `M1`–`M3` en `install.sh` y cierre de `README.md` + `test_triad_skills.sh`. | Elimina copiar/pegar Markdown roto desde clientes como OpenCode, suprime pausas innecesarias de autorización entre etapas cerradas y pule deuda menor de TUI. | Sprints `003` y `005` |
| **`007`** | `docs/sprints/001-profesionalizacion/007/` | Migración de rutas globales de `antigravity-app` y `agy` en `install.sh` a `~/.gemini/config/skills` con deduplicación normativa en `status`/`uninstall` (resolución de `ISSUE-001`). | Descubrimiento global funcional de las skills en Antigravity App y CLI sin workarounds manuales. | Sprint `006` |

---

## 6. Criterios de Éxito

- [x] Una máquina Linux limpia alcanza el flujo de trabajo completo mediante `git clone && cd skills-agents && ./install.sh` en menos de 2 minutos.
- [x] El conjunto de skills instalado es idéntico en todas las máquinas (paquete completo indivisible), variando únicamente qué herramientas destino selecciona el usuario en cada entorno.
- [x] La tríada obedece la gobernanza declarada del proyecto (`AGENTS.md` + `docs/technical-notes.md`), respeta la economía de cada rol (cero escaneo masivo en `@Arquitecto`, cero ejecución de tests/builds en `@Revisor Técnico`, tests sociables `GIVEN/WHEN/THEN/WHY` en `@Ingeniero`) y permite commitear cada mini-sprint directamente tras el `APROBADO para merge` y actualización de `ADR` por el Revisor.
- [x] `@Revisor Técnico` persiste sus dictámenes en `.minisprints/*-review.md` (evitando copiar bloques desde clientes con fallos de renderizado Markdown), `@Ingeniero` y `@Arquitecto` los consumen desde disco, y `@Arquitecto` avanza automáticamente a `MS(X+1)` o al siguiente sprint/cierre documental sin pedir permiso tras cada commit limpio.
- [x] Ejecutar `git pull && ./install.sh` actualiza la materialización de forma idempotente, podando renombres propios y aplicando `skip + warn` ante colisiones ajenas sin afectar skills de terceros en `~/.agents/skills/`.
- [x] `./install.sh status` (y su alias `doctor`) detecta enlaces rotos, ausencias y entradas no gestionadas sin realizar escrituras en disco.
- [x] `./install.sh uninstall` retira enlaces propios, entradas del Hub y `.skills-agents.json` dejando **cero rastros** del instalador en el sistema.
- [x] Ninguna skill contiene rutas acopladas a un usuario o máquina particular, y los handoffs funcionan sin falsos errores al copiarse desde `agy`.
- [x] `README.md` en inglés explicita la postura *personal-first*, soporte exclusivo Linux y ausencia de SLA de soporte.

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgo principal**: que las herramientas del ecosistema (Antigravity, OpenCode, Claude Code, etc.) incorporen sincronización nativa de skills en la nube o converjan en una única carpeta universal sin enlaces intermedios, volviendo redundante al instalador.
- **Kill criterion**: si el costo de mantener los adaptadores de rutas de herramientas supera el esfuerzo de copiar manualmente, o si el propio ecosistema resuelve la distribución local/nube de forma nativa, este repositorio abandonará el instalador (`install.sh`) y se mantendrá exclusivamente como fuente canónica de las skills.

---

## 8. Preguntas Abiertas para el Cliente

*(Sin bloqueantes ni pendientes abiertos: los Sprints `001` a `007` han quedado implementados y auditados en `main`.)*

---

## 9. Historial de Iteraciones

- **2026-11-26 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial por entrevista, verificación de directorios reales en Fedora 41, diseño de arquitectura Hub y partición en 4 sprints.
- **2026-11-26 — v2 (`Revisor Técnico` + `zitrojj` + adjudicación `Arquitecto`)**: incorporación de identidad *personal-first dotfiles* y métrica norte `< 2 min`; separación estricta entre sincronización/versionado (`git`) y materialización/salud de enlaces (`install.sh` / `status`); paquete indivisible de skills sin perfiles; copia estable por defecto; manifiesto mínimo de propiedad en el Hub (`~/.agents/skills/.skills-agents.json`); descarte de `git pull` dentro del instalador; ratificación de slugs autónomos por sprint (`pdr-<NNN>-<sprint-slug>.md`); adición de *kill criterion*.
- **2026-11-26 — v3 (`Arquitecto` tras auditoría formal de `Revisor Técnico`)**: resolución del punto crítico C1 adoptando política estilo GNU Stow sin sistema de respaldos (`skip + warn` por defecto y sustitución directa solo bajo `--force` o confirmación explícita en TUI, garantizando manifiesto mínimo, cero carpetas `.bak` duplicadas en escaneos de `SKILL.md` y `uninstall` con cero rastros); incorporación de gates obligatorios del Sprint `003` (matriz de lectura nativa del Hub, subruta de `Pi` y comando `gentle-ai`), columna de verificación real vs *best-effort* en el catálogo, unificación de naming `Antigravity App`, exclusión explícita de `.atl/` en `.gitignore` del Sprint `001` y precisión de redacción en §6.
- **2026-11-26 — Cierre v3 (`Revisor Técnico`)**: `Aprobado limpio`. Ajuste menor aplicado en §5 reemplazando mención de reversibilidad por desinstalación sin rastros. Documento sellado como contrato de producto para abrir el Sprint `001`.
- **2026-11-26 — v3.1 (`Arquitecto` + `zitrojj`)**: registro iterativo del buzón efímero ignorado por Git (`.minisprints/pdr-<NNN>-ms<X>.md`) para órdenes de mini-sprint (§3.3) y del gate de preservación de `.git` propio en `~/.agents/skills` para el Sprint `003` (§3.4).
- **2026-11-26 — v3.2 (`Arquitecto` tras observación `I4` de `Revisor Técnico` en `PDR-002`)**: reconciliación de la descripción de `ingeniero-sprint` en §3.3 para explicitar la lectura desde `.minisprints/pdr-<NNN>-ms<X>.md` con *fallback* en pantalla y entrega limpia en índice.
- **2026-11-27 — v3.3 (`Arquitecto` + `zitrojj` tras sesión de diseño *grill-me*)**: inserción del Sprint `003` dedicado a gobernanza transversal de proyecto (`AGENTS.md` + `docs/technical-notes.md` con plantilla `assets/technical-notes-template.md`), economía diferenciada de modelos, prohibición de ejecución de tests/builds en `@Revisor Técnico`, certificación y cierre directo de `adr-<NNN>-<sprint-slug>.md` por el Revisor al aprobar diffs (con `Addendum` opcional del Arquitecto) y estándar de tests sociables `GIVEN/WHEN/THEN/WHY` en `@Ingeniero`; renumeración correlativa del motor `install.sh` al Sprint `004` y la TUI interactiva al Sprint `005` para validar el nuevo flujo en caliente.
- **2026-11-27 — v3.4 (`Arquitecto` + `zitrojj` tras completar Sprints `004` y `005` en combate real, auditado por `Revisor Técnico`)**: tildado de los criterios completados en los Sprints `001`–`005` (`117/117` tests en verde) e inserción aprobada del Sprint `006` para incorporar persistencia sistemática de revisiones en `.minisprints/*-review.md` (mitigando fallos de renderizado Markdown en OpenCode y eliminando copiado manual de dictámenes largos), avance autónomo sin pedir permiso entre mini-sprints y cierre de sprints en `arquitecto-sprint`, y limpieza menor `M1`–`M3` en `install.sh`.
- **2026-11-27 — Cierre definitivo (`Arquitecto` tras `ADR-006` en `05e7567`)**: los 9 criterios de éxito de §6 quedan cumplidos (`[x]`) con los Sprints `001` a `006` en estado `implementado` y `118/118` pruebas automatizadas en verde (`43` estructurales + `39` de tríada + `36` del instalador CLI/TUI/E2E).
- **2026-12-02 — v3.5 (`Arquitecto` tras `ADR-007` en `0bfbc9e`)**: cierre de `ISSUE-001`; `install.sh` migra `antigravity-app` y `agy` al *customization root* global `~/.gemini/config/skills` (destino compartido deduplicado) y difiere `antigravity-ide` hasta validar su ruta. Sprint `007` implementado; evidencia `38/38` instalador + `43/43` estructurales + `39/39` tríada en verde.
