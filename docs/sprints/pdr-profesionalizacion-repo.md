# PDR Funcional — Profesionalización del Repositorio e Instalador Multi-Herramienta

> **Tipo de documento:** PDR Funcional / Contrato de Producto (No Técnico — Documento Vivo e Iterativo)
> **Estado:** `aprobado limpio — contrato de producto activo (v3.2)`
> **Fecha de creación:** 2026-11-26
> **Última actualización:** 2026-11-26
> **Cliente / Product Owner:** `zitrojj`
> **Facilitador:** `Arquitecto` (auditado por `Revisor Técnico`)

---

## Identidad del Producto

Este repositorio constituye el conjunto de *dotfiles* de skills de IA del autor. Tiene una postura **personal-first**: se diseña para resolver sin fricción el flujo de trabajo de un único usuario en sus máquinas Linux y se publica de forma abierta para que otros desarrolladores puedan leerlo, hacer *fork* y adaptarlo a sus propios entornos. No existe contrato ni acuerdo de soporte: los *issues* se atienden según interés del autor y las mejoras se reciben vía *Pull Request*.

- **Métrica norte:** una máquina Linux limpia alcanza el flujo de trabajo exacto ejecutando `git clone <repo> && cd skills-agents && ./install.sh` (incluida la selección en interfaz interactiva) en **menos de 2 minutos**.

---

## 1. Resumen Ejecutivo

Esta iniciativa transforma `skills-agents` de una carpeta inicial acoplada al entorno local en un repositorio de *dotfiles* de skills portable, reproducible y publicable bajo dos ejes:

1. **Tríada de agentes completa y portable**: formalizar y estandarizar `arquitecto-sprint`, `ingeniero-sprint` y `arquitecto-revisor`, erradicar rutas absolutas de usuario, adoptar una organización cohesiva en `docs/sprints/` y blindar los traspasos entre agentes frente a recortes de texto al copiar y pegar en terminal.
2. **Materializador local para Linux y Fedora (`install.sh`)**: proveer un instalador interactivo sin dependencias externas forzadas que materialice el paquete completo de skills en un Hub central (`~/.agents/skills`) y lo vincule mediante enlaces simbólicos en el ecosistema Antigravity, OpenCode, Pi y herramientas afines.

---

## 2. Contexto y Problemática Actual

Tras auditar el repositorio actual y las rutas reales en Fedora Linux (`~/.gemini`, `~/.agents`, `~/.config/opencode`, `~/.pi`), se identificaron seis problemas de base:

| Problema detectado | Impacto práctico |
|---|---|
| **Acoplamiento a rutas locales** (`file:///home/zitrojj/...`) y skills en la raíz | Rompe la portabilidad entre máquinas o *forks* e impide ordenar documentación, pruebas e instalador. |
| **Ausencia del PDR funcional vivo en `arquitecto-sprint`** | El flujo solo contemplaba PDRs técnicos de sprint (`pdr-[NUM]`), dejando sin contrato la captura iterativa de requerimientos de alto nivel con el cliente. |
| **División rígida entre `docs/pdr/` y `docs/adr/`** | Dispersa por tipo de archivo documentos que pertenecen al mismo sprint. |
| **Tríada incompleta y frágil al copy/paste en `agy`** | Falta el rol ejecutor (`@Ingeniero`), quedan menciones huérfanas a `@Inspector`, y el recorte de margen izquierdo al copiar desde `agy` induce falsos errores en las revisiones. |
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

- **Proyectos compactos** (aplicado en este repositorio):
  - `docs/sprints/pdr-<feature>.md` en la raíz de sprints.
  - Subcarpetas secuenciales de 3 dígitos: `docs/sprints/001/` con `pdr-001-<sprint-slug>.md` y `adr-001-<sprint-slug>.md`.
- **Proyectos amplios o multi-iniciativa**:
  - `docs/sprints/<feature>/pdr-<feature>.md`.
  - Subcarpetas `docs/sprints/<feature>/<NNN>/` con `pdr-<NNN>-<sprint-slug>.md` y `adr-<NNN>-<sprint-slug>.md`, donde `<NNN>` mantiene numeración secuencial única global en todo el proyecto (`001`..`999`, ampliable a 4 o 5 dígitos solo al superar ese límite).
- **Diferenciación semántica y regla de slugs**:
  - **`pdr-<feature>.md` (sin número)**: PDR funcional / no técnico. Define el **qué** a nivel producto o cliente; es vivo e iterativo.
  - **`pdr-<NNN>-<sprint-slug>.md` (con número)**: PDR técnico de sprint. Define el **qué** y el **cómo** arquitectónico de ese sprint (contratos, decisiones e invariantes, sin implementación completa salvo breves fragmentos ilustrativos), es pseudo-inmutable tras aprobación y se vincula 1 a 1 con `adr-<NNN>-<sprint-slug>.md`.
  - **Autonomía del slug de sprint**: el prefijo numérico `<NNN>-` elimina toda ambigüedad frente a `pdr-<feature>.md`. Por ello, cada sprint utiliza siempre un `<sprint-slug>` fiel al alcance específico que construye (ej. `pdr-001-cimientos-portabilidad.md`), coincidiendo con `<feature>` únicamente cuando toda la iniciativa se resuelve en un solo sprint.
- **Adaptabilidad**: `arquitecto-sprint` sugiere esta convención por defecto, respetando cualquier estructura previa si el repositorio destino ya define otra.

### 3.3 Flujo de Trabajo y Tríada de Agentes

- **Axioma de sincronización**: **`git` sincroniza y versiona el contenido entre máquinas; el instalador únicamente materializa el estado local del repositorio en las herramientas de la máquina actual.**
- **Portabilidad interna**: reemplazo de toda ruta absoluta local por referencias relativas (`assets/...`).
- **`arquitecto-sprint`**: soporte formal para ambos niveles de PDR (`pdr-<feature>.md` vivo desde volcados de entrevistas con el cliente y `pdr-<NNN>-<sprint-slug>.md` técnico de sprint), nueva convención `docs/sprints/` y retiro de referencias a `@Inspector`.
- **`arquitecto-revisor`**: normalización al contrato LLM-first (`Activation Contract`, `Hard Rules`, `Decision Gates`, `Execution Steps`, `Output Contract`, `References`), preservando su rigor de auditoría y la propuesta de Conventional Commits al aprobar código.
- **`ingeniero-sprint` (`@Ingeniero`)**: nueva skill ejecutora de órdenes técnicas de mini-sprint desde el buzón efímero `.minisprints/pdr-<NNN>-ms<X>.md` (con *fallback* en pantalla), enfocada en cumplimiento estricto de contratos, pruebas, linters y entrega limpia en índice para revisión.
- **Salidas, buzón efímero de mini-sprints y bloques de traspaso (handoff) inmunes a recortes en `agy`**:
  - Las órdenes técnicas de mini-sprint no se versionan en Git como documentos permanentes del proyecto, pero se emiten en un buzón local efímero ignorado por Git (`.minisprints/pdr-<NNN>-ms<X>.md`) para evitar copiar órdenes extensas desde la terminal mientras exista el defecto de recorte de margen izquierdo en `agy`.
  - Estandarización del cierre de cada turno con bloques planos cortos apoyados en rutas en disco (`.minisprints/`, `docs/sprints/`) e inspección directa de `git diff` desde el repositorio.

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
- **Enlaces simbólicos por herramienta**: cada herramienta elegida enlaza sus skills hacia `~/.agents/skills/<skill>`, sujeto a la matriz de lectura nativa del Hub que se auditará en el Sprint `003` para evitar registros duplicados.
- **Manifiesto mínimo de propiedad**: archivo `~/.agents/skills/.skills-agents.json` que persiste únicamente la lista de entradas del Hub y enlaces simbólicos creados por este instalador (sin versiones, ni hashes de `git`, ni historial de respaldos). Permite podar con precisión skills renombradas o eliminadas sin tocar skills de terceros presentes en `~/.agents/skills/` (como `graphify`), e incluye *fallback* por inferencia si el manifiesto se eliminó manualmente.
- **Manejo de colisiones no gestionadas (estilo GNU Stow, cero respaldos)**:
  - **Por defecto (`skip + warn`)**: si en el Hub o en una herramienta destino ya existe un directorio, archivo o enlace no gestionado por el instalador, no se toca ni se sobrescribe; se emite una advertencia clara y continúa con el resto de operaciones.
  - **Reemplazo explícito (`--force` o confirmación expresa en TUI)**: solo cuando el usuario autoriza explícitamente sustituir la entrada en conflicto, el instalador la reemplaza directamente y la incorpora al manifiesto como propiedad suya, **sin generar carpetas `.bak`** (evitando tanto rastros huérfanos en disco como cargas duplicadas en agentes que escanean `skills/*/SKILL.md`).
- **`uninstall` como primitiva de confianza**: retira todos los enlaces gestionados, elimina del Hub exclusivamente las skills propias y borra `.skills-agents.json`, dejando la máquina con **cero rastros** del instalador y sin tocar skills ajenas.
- **Interfaz dual (TUI + banderas CLI)**: ejecución interactiva guiada con autodetección de herramientas presentes al invocar `./install.sh`, y banderas no interactivas (`--all`, `--tools`, `--dev-link`, `--force`, `--dry-run`, `--yes`, `status`/`doctor`, `uninstall`) para automatización y pruebas.
- **Refresco opcional de Gentle AI**: si `gentle-ai` está instalado y responde, ejecuta el subcomando de refresco de registro (sintaxis exacta a verificar como gate en el Sprint `003`, hoy `gentle-ai skill-registry refresh`); si no existe o falla, emite una advertencia no fatal sin abortar la operación.

#### Catálogo de Herramientas Destino

| Herramienta / Superficie | Ruta de destino en Linux | Categoría | Nivel de verificación |
|---|---|---|---|
| **Hub Estándar Agent Skills** | `~/.agents/skills` | Núcleo / Hub central | Verificada en Fedora 41 |
| **Antigravity App** | `~/.gemini/antigravity/skills` | Ecosistema Antigravity | Verificada en Fedora 41 |
| **Antigravity IDE** | `~/.gemini/antigravity-ide/skills` | Ecosistema Antigravity | Verificada en Fedora 41 |
| **Antigravity CLI (`agy`)** | `~/.gemini/antigravity-cli/skills` | Ecosistema Antigravity | Verificada en Fedora 41 |
| **Gemini CLI** | `~/.gemini/skills` | Ecosistema Google / Gemini | Verificada en Fedora 41 |
| **OpenCode** | `~/.config/opencode/skills` | Favorita principal | Verificada en Fedora 41 |
| **Pi** | `~/.pi/agent/skills` | Favorita principal | Base `~/.pi/agent` verificada; subruta `skills` a validar en `003` |
| **Claude Code** | `~/.claude/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Codex CLI** | `~/.codex/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Cursor** | `~/.cursor/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Windsurf** | `~/.codeium/windsurf/skills` | Pack agnóstico | Best-effort (detección en runtime) |
| **Ruta personalizada** | Definida por el usuario | Extensibilidad | Definida en ejecución |

#### Gates Arquitectónicos Obligatorios para el Diseño Técnico del Sprint `003`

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
- **Rol `@Inspector` independiente** e **instalación dedicada por workspace local** (cubierta puntualmente vía ruta personalizada).

---

## 5. Mapa de Sprints Planificados

| Sprint | Ruta prevista | Alcance técnico principal | Valor de producto entregado | Dependencias |
|---|---|---|---|---|
| **`001`** | `docs/sprints/001/` | Migración a `skills/<nombre>/`, rutas relativas `assets/...`, `LICENSE` (Apache-2.0), `.gitignore` (incluyendo exclusión de `.atl/`), base de `README.md` y validador estructural de skills. | El repositorio deja de ser una carpeta local acoplada y pasa a ser un paquete de *dotfiles* portable y publicable. | Aprobación limpia de este PDR `v3` |
| **`002`** | `docs/sprints/002/` | Evolución de `arquitecto-sprint` (PDR funcional vivo + `docs/sprints/`), `arquitecto-revisor` LLM-first, creación de `ingeniero-sprint` y bloques de handoff inmunes al copy/paste en `agy`. | El activo principal (la tríada de agentes) queda completo, coherente y sin fricciones de uso diario. | Sprint `001` |
| **`003`** | `docs/sprints/003/` | Motor del instalador (resolviendo gates de lectura nativa del Hub, `Pi` y `gentle-ai`): Hub en `~/.agents/skills`, manifiesto mínimo, política `skip + warn` / `--force` sin respaldos, enlaces al catálogo, `status`/`doctor`, `uninstall` sin rastros, banderas CLI y pruebas aisladas en Linux/Fedora. | Una máquina Linux limpia pasa de cero al flujo de trabajo exacto con un comando seguro, idempotente y con desinstalación sin rastros. | Sprint `001` |
| **`004`** | `docs/sprints/004/` | Interfaz TUI interactiva sobre el motor del Sprint `003`, validación integral en Fedora y `README.md` definitivo en inglés. | Instalar es ágil y agradable en menos de 2 minutos, y cualquier *forker* entiende y usa el proyecto sin asistencia. | Sprints `002` y `003` |

---

## 6. Criterios de Éxito

- [ ] Una máquina Linux limpia alcanza el flujo de trabajo completo mediante `git clone && cd skills-agents && ./install.sh` en menos de 2 minutos.
- [ ] El conjunto de skills instalado es idéntico en todas las máquinas (paquete completo indivisible), variando únicamente qué herramientas destino selecciona el usuario en cada entorno.
- [ ] Ejecutar `git pull && ./install.sh` actualiza la materialización de forma idempotente, podando renombres propios y aplicando `skip + warn` ante colisiones ajenas sin afectar skills de terceros en `~/.agents/skills/`.
- [ ] `./install.sh status` (y su alias `doctor`) detecta enlaces rotos, ausencias y entradas no gestionadas sin realizar escrituras en disco.
- [ ] `./install.sh uninstall` retira enlaces propios, entradas del Hub y `.skills-agents.json` dejando **cero rastros** del instalador en el sistema.
- [ ] Ninguna skill contiene rutas acopladas a un usuario o máquina particular, y los handoffs funcionan sin falsos errores al copiarse desde `agy`.
- [ ] `README.md` en inglés explicita la postura *personal-first*, soporte exclusivo Linux y ausencia de SLA de soporte.

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgo principal**: que las herramientas del ecosistema (Antigravity, OpenCode, Claude Code, etc.) incorporen sincronización nativa de skills en la nube o converjan en una única carpeta universal sin enlaces intermedios, volviendo redundante al instalador.
- **Kill criterion**: si el costo de mantener los adaptadores de rutas de herramientas supera el esfuerzo de copiar manualmente, o si el propio ecosistema resuelve la distribución local/nube de forma nativa, este repositorio abandonará el instalador (`install.sh`) y se mantendrá exclusivamente como fuente canónica de las skills.

---

## 8. Preguntas Abiertas para el Cliente

*(Sin bloqueantes abiertos tras el cierre de la iteración `v3`. Sección activa para registrar futuras consultas durante los Sprints `001` a `004`.)*

---

## 9. Historial de Iteraciones

- **2026-11-26 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial por entrevista, verificación de directorios reales en Fedora 41, diseño de arquitectura Hub y partición en 4 sprints.
- **2026-11-26 — v2 (`Revisor Técnico` + `zitrojj` + adjudicación `Arquitecto`)**: incorporación de identidad *personal-first dotfiles* y métrica norte `< 2 min`; separación estricta entre sincronización/versionado (`git`) y materialización/salud de enlaces (`install.sh` / `status`); paquete indivisible de skills sin perfiles; copia estable por defecto; manifiesto mínimo de propiedad en el Hub (`~/.agents/skills/.skills-agents.json`); descarte de `git pull` dentro del instalador; ratificación de slugs autónomos por sprint (`pdr-<NNN>-<sprint-slug>.md`); adición de *kill criterion*.
- **2026-11-26 — v3 (`Arquitecto` tras auditoría formal de `Revisor Técnico`)**: resolución del punto crítico C1 adoptando política estilo GNU Stow sin sistema de respaldos (`skip + warn` por defecto y sustitución directa solo bajo `--force` o confirmación explícita en TUI, garantizando manifiesto mínimo, cero carpetas `.bak` duplicadas en escaneos de `SKILL.md` y `uninstall` con cero rastros); incorporación de gates obligatorios del Sprint `003` (matriz de lectura nativa del Hub, subruta de `Pi` y comando `gentle-ai`), columna de verificación real vs *best-effort* en el catálogo, unificación de naming `Antigravity App`, exclusión explícita de `.atl/` en `.gitignore` del Sprint `001` y precisión de redacción en §6.
- **2026-11-26 — Cierre v3 (`Revisor Técnico`)**: `Aprobado limpio`. Ajuste menor aplicado en §5 reemplazando mención de reversibilidad por desinstalación sin rastros. Documento sellado como contrato de producto para abrir el Sprint `001`.
- **2026-11-26 — v3.1 (`Arquitecto` + `zitrojj`)**: registro iterativo del buzón efímero ignorado por Git (`.minisprints/pdr-<NNN>-ms<X>.md`) para órdenes de mini-sprint (§3.3) y del gate de preservación de `.git` propio en `~/.agents/skills` para el Sprint `003` (§3.4).
- **2026-11-26 — v3.2 (`Arquitecto` tras observación `I4` de `Revisor Técnico` en `PDR-002`)**: reconciliación de la descripción de `ingeniero-sprint` en §3.3 para explicitar la lectura desde `.minisprints/pdr-<NNN>-ms<X>.md` con *fallback* en pantalla y entrega limpia en índice.
