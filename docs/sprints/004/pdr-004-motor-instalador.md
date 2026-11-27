# PDR-004 — Motor del Instalador Multi-Herramienta (`install.sh`), Manifiesto Mínimo y Diagnóstico

> Propuesta de Decisión de Diseño. Documento previo al ADR-004.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-004)
> Fecha de propuesta: 2026-11-27
> Última iteración: 2026-11-27 (`v1`)
> Requerimientos relacionados: [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md), [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md)

---

## Resumen Ejecutivo (Ruta Rápida de Revisión — `v1`)

Este sprint construye el motor no interactivo y determinista de `./install.sh` (junto con su suite aislada `./tests/test_install.sh`) sobre Linux/Fedora usando exclusivamente Bash `5+` y utilidades estándar POSIX/GNU (cero `sudo`, cero red/`git pull`, cero dependencias externas forzadas como `jq` o `python3`). Resuelve con evidencia local reproducible los tres gates obligatorios de [`pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`§3.4`), materializa el paquete completo e indivisible de `skills/<slug>/` en el Hub central `~/.agents/skills/`, vincula únicamente las herramientas que requieren enlace simbólico evitando cargas duplicadas en las que leen el Hub de forma nativa (`opencode`, `pi`, `gemini-cli`), gobierna colisiones bajo semántica GNU Stow (`skip + warn` por defecto y reemplazo directo sin `.bak` bajo `--force`, incluyendo poda segura de symlinks redundantes heredados en herramientas `hub-native`), e incorpora `status`/`doctor` de solo lectura y `uninstall` con cero rastros del instalador. La interfaz TUI interactiva y el cierre definitivo de `README.md` quedan reservados para el Sprint `005`.

---

## Contexto

Con los Sprints `001` a `003` cerrados en `main` (`b07fc7e`, `ADR-001` y `ADR-003` en estado `implementado`, `43/43` pruebas estructurales en `tests/test_validate_skills.sh` y `38/38` pruebas de contratos en `tests/test_triad_skills.sh`), las tres skills (`arquitecto-sprint` `v4.0`, `arquitecto-revisor` `v4.0` e `ingeniero-sprint` `v2.0`) son 100 % portables. Sin embargo, el repositorio carece aún de `./install.sh` y la distribución local sigue siendo manual (`cp -r skills/* ~/.agents/skills/`), dejando sin resolver en producción la deriva entre herramientas, la poda de renombres, la detección de enlaces rotos y la desinstalación limpia.

Antes de sellar el diseño técnico del Sprint `004`, se verificaron empíricamente en Fedora Workstation 41 los **tres gates arquitectónicos obligatorios** fijados en `pdr-profesionalizacion-repo.md` (`§3.4`), incluyendo las rutas exactas en disco de las herramientas instaladas bajo NVM para auditoría reproducible en modo solo-lectura:

### Resolución Empírica Reproducible de Gates Previos al Diseño

| Gate obligatorio (`pdr-profesionalizacion-repo.md` §3.4) | Evidencia local reproducible en Fedora 41 (verificable en solo-lectura) | Decisión arquitectónica resultante |
|---|---|---|
| **Gate 1 — Matriz de lectura nativa del Hub (`~/.agents/skills`) y lecturas cruzadas** | • **`OpenCode`**: verificado en vivo en Fedora 41 cargando `~/.agents/skills/` sin enlaces en `~/.config/opencode/skills`.<br>• **`Pi` (`@mariozechner/pi-coding-agent` `0.72.1`)**: instalado localmente bajo NVM (`$HOME/.nvm/versions/node/v24.11.1/bin/pi`, fuera del `PATH` de shells no interactivas sin inicializar NVM). Su documentación empaquetada local (`$HOME/.nvm/versions/node/v24.11.1/lib/node_modules/@mariozechner/pi-coding-agent/docs/skills.md`, líneas `24–28`, y `README.md`, línea `336`) certifica: `Global: ~/.pi/agent/skills/, ~/.agents/skills/`.<br>• **`Gemini CLI` (`@google/gemini-cli` `0.42.0`)**: instalado localmente bajo NVM (`$HOME/.nvm/versions/node/v24.11.1/bin/gemini`). Su documentación empaquetada local (`$HOME/.nvm/versions/node/v24.11.1/lib/node_modules/@google/gemini-cli/bundle/docs/cli/skills.md`, líneas `44–56`) certifica: `3. User skills: Located in ~/.gemini/skills/ or the ~/.agents/skills/ alias` y `Within the same tier (user or workspace), the .agents/skills/ alias takes precedence over the .gemini/skills/ directory`. Además, `agy` escanea cruzadamente `~/.gemini/skills`, donde en Fedora 41 existe hoy un symlink manual heredado (`~/.gemini/skills/arquitecto-revisor -> ~/.agents/skills/arquitecto-revisor`).<br>• **`Antigravity App`** (`~/.gemini/antigravity/skills`), **`Antigravity IDE`** (`~/.gemini/antigravity-ide/skills`) y **`Antigravity CLI` (`agy`)** (`~/.gemini/antigravity-cli/skills`): requieren enlaces dedicados (para superficies de escritorio/IDE, *workspaces* fuera de `$HOME` e indexación global de `gentle-ai skill-registry`, que escanea `~/.gemini/antigravity-cli/skills`); verificado en vivo en `agy` que deduplica por `name` sin advertencias.<br>• **`Claude Code`**, **`Codex CLI`**, **`Cursor`** y **`Windsurf`**: utilizan sus directorios globales dedicados (`~/.claude/skills`, `~/.codex/skills`, `~/.cursor/skills`, `~/.codeium/windsurf/skills`). | Clasificar cada herramienta del catálogo en dos estrategias estáticas:<br>1. **`hub-native`** (`opencode`, `pi`, `gemini-cli`): se sirven directamente desde `~/.agents/skills/<slug>`; `install.sh` **nunca** crea `<tool_skills_dir>` ni symlinks redundantes allí, `status`/`doctor` reporta duplicados heredados (`exit 1`) e `install --force` poda automáticamente symlinks redundantes hacia el Hub/repo.<br>2. **`symlink`** (`antigravity-app`, `antigravity-ide`, `agy`, `claude-code`, `codex`, `cursor`, `windsurf` y `--custom-dir`): crean `<target_dir>/<slug> -> ~/.agents/skills/<slug>`. |
| **Gate 2 — Subruta efectiva de `Pi` y sintaxis exacta de `gentle-ai`** | • **`Pi`**: directorio base `~/.pi/agent/` presente en Fedora 41 y subruta global dedicada confirmada en `docs/skills.md:27` como `~/.pi/agent/skills` (`.pi/skills` es solo ámbito de proyecto y `~/.pi/gentle-ai` es interno de Gentle AI).<br>• **`gentle-ai` (`4.2.0`)**: verificado ejecutando en entorno temporal aislado (`HOME=/tmp/...`) el comando exacto `gentle-ai skill-registry refresh --force`, que retorna `exit 0` emitiendo `Skill registry refreshed (0 skills): /tmp/.../.agents/.atl/skill-registry.md` y documenta en su propia cabecera generada ``Run `gentle-ai skill-registry refresh --force` to regenerate`` (`skill-registry --help` falla porque solo acepta `refresh` o `list`, y fuera de una raíz reconocida omite el refresco con `no-project-marker`). | • Detectar `pi` vía `[ -d "$HOME/.pi/agent" ]` o `command -v pi`, aplicando estrategia `hub-native` (sin crear `~/.pi/agent/skills`) e inspeccionando `~/.pi/agent/skills/<slug>` en `status`/`doctor`.<br>• Ejecutar `(cd "$HOME/.agents" && gentle-ai skill-registry refresh --force)` de forma no fatal solo en `install`/`uninstall` reales (nunca en `--dry-run` ni `status`), rastreando si `$HOME/.agents/.atl` fue creado por el instalador para preservar `uninstall` con cero rastros propios. |
| **Gate 3 — Preservación de `.git` propio y terceros en `~/.agents/skills`** | En Fedora 41, `~/.agents/` contiene `.atl/` y `.gitignore`, mientras `~/.agents/skills/` opera como un repositorio Git independiente (`.git/`), conviviendo con skills de terceros (`graphify/`) y copias previas manuales (`arquitecto-sprint/`, `arquitecto-revisor/`). | Tratar toda entrada oculta ajena (`.*`, salvo el espacio efímero propio del instalador: `.skills-agents.json`, `.skills-agents.json.tmp.*` y `.staging-*`) y toda entrada ajena al conjunto `<repo>/skills/*` (como `graphify` o `.git`) como **territorio intocable** en `install`, poda, `status` y `uninstall` (incluso bajo `--force`). |

---

## Decisión propuesta

1. **Arquitectura Modular de `./install.sh` (Bash `5+` puro, Linux-only, Cero Dependencias Externas)**:
   - Implementar `./install.sh` en inglés en la raíz del repositorio (`chmod 0755`, `set -euo pipefail`, `LC_ALL=C` en ordenamientos y validaciones léxicas) estructurado en funciones internas desacopladas (resolución temprana de `--help`, preflight de entorno, gramática estricta de manifiesto JSON en `awk`/Bash, reconciliador de Hub, reconciliador de herramientas, diagnóstico `status`/`doctor` y `uninstall`) para que el Sprint `005` conecte la capa TUI interactiva sin reescribir el motor.
   - Prohibir cualquier uso de `sudo`, operaciones de red, invocación a `git pull` o dependencia obligatoria de `jq`/`python3`.
2. **Paquete Indivisible y Materialización Atómica Descartable en el Hub (`~/.agents/skills/<slug>`)**:
   - Descubrir dinámicamente todas las skills válidas en `<repo>/skills/<slug>/SKILL.md` (paquete completo indivisible; cero selección parcial de skills).
   - Soportar dos modos de Hub mutuamente excluyentes por ejecución:
     - **`copy` (por defecto)**: copia estable hacia directorio temporal en el mismo sistema de archivos (`~/.agents/skills/.staging-<slug>.XXXXXX`) seguida de reemplazo limpio y renombrado atómico (`mv`), evitando enlaces anidados (`ln -sfn` sobre directorios reales) y estados truncados.
     - **`--dev-link` (*opt-in*)**: enlace simbólico vivo `~/.agents/skills/<slug> -> <repo>/skills/<slug>`.
   - **Semántica explícita de descartabilidad en entradas poseídas**: toda entrada registrada en `manifest.hub_skills` es un artefacto materializado cuya única fuente de verdad es `<repo>/skills/<slug>` (para edición en vivo existe `--dev-link`). Por ello, en re-ejecuciones de `install` (`git pull && ./install.sh --all`) o al alternar `copy <-> --dev-link` sobre skills ya poseídas en `manifest.hub_skills`, si el directorio `copy` del Hub difiere de `<repo>/skills/<slug>` (`diff -rq != 0`), el instalador lo actualiza sin requerir `--force` emitiendo una nota explícita (`[UPDATE] ~/.agents/skills/<slug> (refreshed from repo; Hub copies are disposable)`). Por el contrario, si la entrada **no** figura en `manifest.hub_skills` y difiere de `<repo>/skills/<slug>`, se trata como colisión ajena (`skip + warn` salvo `--force`).
3. **Manifiesto Mínimo (`~/.agents/skills/.skills-agents.json`), Gramática JSON Estricta e Inferencia Conservadora**:
   - Persistir mediante escritura atómica en el mismo directorio (`mktemp "$HUB_DIR/.skills-agents.json.tmp.XXXXXX"` + `mv -f`) únicamente las 6 claves planas (`schema`, `hub_mode`, `hub_skills`, `tool_links`, `created_dirs`, `created_files`), con escapado RFC 8259 de `\` y `"` y rechazo de caracteres de control (`0x00`–`0x1F`, `0x7F`), sin versiones, sin hashes `git` y sin respaldos `.bak`.
   - Mantener el invariante estricto **`∀ link ∈ tool_links : basename(link) ∈ hub_skills`**: solo se enlazan hacia herramientas `symlink` las skills efectivamente materializadas y poseídas en el Hub; si una skill sufre colisión no gestionada en el Hub (`skip + warn`), tampoco se crea su enlace hacia herramientas hasta resolverla con `--force`.
   - Aplicar **reconciliación declarativa**: podar de `hub_skills` cualquier skill eliminada o renombrada en `<repo>/skills/`, y podar de `tool_links` cualquier enlace previo gestionado que ya no pertenezca al producto `(destinos_symlink_seleccionados × hub_skills_activas)`.
   - Si `.skills-agents.json` fue eliminado manualmente, activar **inferencia conservadora sin pérdida de datos**: reconocer como propios los symlinks del Hub que apunten a `<repo>/skills/<slug>`, los directorios del Hub idénticos byte a byte (`diff -rq == 0`) a `<repo>/skills/<slug>`, y los symlinks en herramientas `symlink` que apunten a `~/.agents/skills/<slug>`; cualquier directorio del Hub con contenido divergente sin manifiesto recibe `skip + warn` salvo `--force`.
4. **Política de Colisiones Estilo GNU Stow (`skip + warn` / `--force`, Cero `.bak`) y Remediación `hub-native`**:
   - Sin `--force`: cualquier entrada preexistente no gestionada (ni inferible sin divergencia) en el Hub o en una herramienta `symlink` no se toca; se emite `[WARN]` en `stderr` y continúa la ejecución con `exit 0`.
   - Con `--force`:
     - En el Hub y en destinos `symlink` seleccionados: reemplaza directamente la colisión sobre el `<slug>` del repositorio y la adopta en `.skills-agents.json` (**cero `.bak`**).
     - En herramientas `hub-native` detectadas o seleccionadas (`opencode`, `pi`, `gemini-cli`): al procesarse en `install` emiten `[INFO] <tool>: hub-native (served via ~/.agents/skills)` para dar visibilidad explícita; si existe un **enlace simbólico** `<tool_skills_dir>/<slug>` para un `<slug>` del repositorio que esté roto (`[ ! -e "$link" ]`) o cuyo `realpath` apunte a `$HUB_DIR/<slug>` o `$REPO_ROOT/skills/<slug>`, `--force` lo poda automáticamente (`[PRUNE-REDUNDANT]`) dejando el estado sano (`status` -> `0`). Cualquier symlink hacia otro destino ajeno existente, directorio o archivo regular en una herramienta `hub-native` nunca se borra automáticamente ni siquiera con `--force`, emitiendo `[WARN]` con el comando manual exacto (`rm -rf -- '<ruta>'`) para proteger activos ajenos del usuario.
     - En ningún caso `--force` toca entradas ocultas ajenas (`.git`, `.gitignore`, `.atl`) ni skills de terceros (`graphify`).
5. **Primitivas Operativas (`status`/`doctor`, `uninstall`, `--dry-run`) y Frontera Limpia con el Sprint `005`**:
   - `./install.sh --help` / `-h` se resuelve antes de validar `$HOME` o el entorno, garantizando salida `0` en cualquier contexto.
   - `./install.sh --dry-run` sin banderas de destino previsualiza por defecto el plan sobre `--all` (herramientas autodetectadas + Hub, `exit 0`, `0` escrituras), cumpliendo directamente la tabla de responsabilidades de `pdr-profesionalizacion-repo.md` (`§3.4`); mientras que invocar `./install.sh` en modo real sin subcomando ni banderas de destino (`--all`, `--tools`, `--custom-dir`) retorna `exit 2` indicando usar banderas CLI hasta la TUI del Sprint `005`.
   - `status` (y su alias idéntico `doctor`): inspección **100 % de solo lectura** (`0` escrituras) cubriendo todas las condiciones del contrato funcional (`not installed`, manifiesto ausente/corrupto, temporales `.staging-*`/`.tmp.*` huérfanos, enlaces rotos, copias desincronizadas, entradas ausentes, colisiones no gestionadas en Hub o herramientas `symlink`, duplicados redundantes en herramientas `hub-native`, e informe informativo `[INFO]` de herramientas `symlink` detectadas pero no enlazadas).
   - `uninstall`: subcomando CLI no interactivo (`--dry-run`, `--force`, `--yes`) que retira `tool_links` (solo si son symlinks), `hub_skills` propias, temporales propios (`.staging-*`, `.tmp.*`), `.skills-agents.json`, `created_files` y `created_dirs` vacíos (`rmdir`), dejando **cero rastros creados por el instalador**.
6. **Suite Aislada Sociable (`./tests/test_install.sh`) con `PATH` Saneado y Stubs de `gentle-ai`**:
   - Construir en 2 mini-sprints `./install.sh` y `./tests/test_install.sh` usando exclusivamente `$HOME` efímeros en `/tmp`, un `PATH` hermético (`$MOCK_BIN:/usr/bin:/bin`, excluyendo `~/.local/bin` y `~/.nvm` reales del host) con stubs ejecutables para probar las tres ramas de `gentle-ai` (ausente, éxito `rc=0` y fallo `rc=1`), tests sociables con comentarios **`GIVEN / WHEN / THEN / WHY`**, e independencia de `cwd` (raíz y `/tmp`).

---

## Especificaciones Técnicas

### 1. Configuración, Manifiesto y Catálogo Determinista

#### 1.1 Esquema y Gramática Estricta de `~/.agents/skills/.skills-agents.json`

Archivo JSON UTF-8 canónico (ordenado bajo `LC_ALL=C`), escrito en un temporal hermano `~/.agents/skills/.skills-agents.json.tmp.XXXXXX` (mismo directorio/filesystem para garantizar atomicidad de `mv -f`) y limpiado por `trap` ante salida anormal:

```json
{
  "schema": 1,
  "hub_mode": "copy",
  "hub_skills": [
    "arquitecto-revisor",
    "arquitecto-sprint",
    "ingeniero-sprint"
  ],
  "tool_links": [
    "/home/example/.gemini/antigravity-cli/skills/arquitecto-revisor",
    "/home/example/.gemini/antigravity-cli/skills/arquitecto-sprint",
    "/home/example/.gemini/antigravity-cli/skills/ingeniero-sprint"
  ],
  "created_dirs": [
    "/home/example/.agents",
    "/home/example/.agents/skills"
  ],
  "created_files": []
}
```

Reglas de serialización y parseo sin `jq`/`python3`:
- **Serializador (`awk`/Bash)**: escapa `\` como `\\` y `"` como `\"` en todo string emitido (los caracteres de control `0x00`–`0x1F` y `0x7F` ya están prohibidos en validación de entrada). Emite siempre las 6 claves en el orden exacto superior (`[]` en una línea cuando un arreglo está vacío, o un elemento `"..."` por línea con sangría de 4 espacios).
- **Parser estricto (`awk`)**: acepta **únicamente** la gramática canónica de 6 claves (`schema` entero `1`, `hub_mode` igual a `"copy"` o `"dev-link"`, y los 4 arreglos de strings `hub_skills`, `tool_links`, `created_dirs`, `created_files`), des-escapando `\"` y `\\` carácter por carácter. Cualquier clave faltante, clave desconocida, `schema != 1`, comilla sin cerrar, llave truncada o tipo distinto produce error de parseo (`rc != 0`): en tal caso `status`, `install` sin `--force` y `uninstall` sin `--force` abortan con `exit 1` y mensaje diagnóstico claro; con `--force` se reconstruye o limpia aplicando las reglas seguras de reemplazo/inferencia.
- **Alcance de `created_dirs` y `created_files`**: solo se registran en `created_dirs` directorios efectivamente creados por `install.sh` (como `~/.agents`, `~/.agents/skills`, directorios de destinos `symlink` creados con `mkdir -p`, o `~/.agents/.atl` si no existía antes del *hook* de `gentle-ai`). **Nunca** se crea `<tool_skills_dir>` ni se añade a `created_dirs` para destinos `hub-native` (`opencode`, `pi`, `gemini-cli`).

#### 1.2 Matriz Normativa del Catálogo de Herramientas

| Slug CLI (`--tools`) | Nombre legible | Marcador de autodetección (`--all`) | Ruta global de skills | Estrategia | Comportamiento en `install` y `status` |
|---|---|---|---|---|---|
| *(núcleo fijo)* | Agent Skills Hub | Siempre activo | `~/.agents/skills` | `hub` | Materializa `<slug>` vía `copy` o `--dev-link`; preserva `.git`, `.*` ajenos y skills de terceros. |
| `antigravity-app` | Antigravity App | `[ -d "$HOME/.gemini/antigravity" ]` | `~/.gemini/antigravity/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `antigravity-ide` | Antigravity IDE | `[ -d "$HOME/.gemini/antigravity-ide" ]` | `~/.gemini/antigravity-ide/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `agy` | Antigravity CLI | `[ -d "$HOME/.gemini/antigravity-cli" ] \|\| command -v agy` | `~/.gemini/antigravity-cli/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `gemini-cli` | Gemini CLI | `[ -d "$HOME/.gemini/skills" ] \|\| command -v gemini` | `~/.gemini/skills` | `hub-native` | No crea `<ruta>` ni symlinks; `status` falla (`1`) si hay `<ruta>/<slug>` redundante e `install --force` poda symlinks redundantes. |
| `opencode` | OpenCode | `[ -d "$HOME/.config/opencode" ] \|\| command -v opencode` | `~/.config/opencode/skills` | `hub-native` | No crea `<ruta>` ni symlinks; `status` falla (`1`) si hay `<ruta>/<slug>` redundante e `install --force` poda symlinks redundantes. |
| `pi` | Pi | `[ -d "$HOME/.pi/agent" ] \|\| command -v pi` | `~/.pi/agent/skills` | `hub-native` | No crea `<ruta>` ni symlinks; `status` falla (`1`) si hay `<ruta>/<slug>` redundante e `install --force` poda symlinks redundantes. |
| `claude-code` | Claude Code | `[ -d "$HOME/.claude" ] \|\| command -v claude` | `~/.claude/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `codex` | Codex CLI | `[ -d "$HOME/.codex" ] \|\| command -v codex` | `~/.codex/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `cursor` | Cursor | `[ -d "$HOME/.cursor" ] \|\| command -v cursor` | `~/.cursor/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `windsurf` | Windsurf | `[ -d "$HOME/.codeium/windsurf" ] \|\| command -v windsurf` | `~/.codeium/windsurf/skills` | `symlink` | Enlaza `<ruta>/<slug> -> ~/.agents/skills/<slug>`. |
| `--custom-dir <dir>` | Custom Directory | Explícito por bandera (repetible) | `<dir>` (normalizado con `realpath -m`) | `symlink` | Enlaza `<dir>/<slug> -> ~/.agents/skills/<slug>`. |

> **Nota sobre autodetección sin NVM en `PATH`**: dado que herramientas instaladas bajo gestores de versiones como NVM (`pi`, `gemini`) pueden no figurar en `PATH` en shells no interactivas, los marcadores primarios basados en directorio (`$HOME/.pi/agent`, `$HOME/.gemini/skills`, `$HOME/.config/opencode`, `$HOME/.gemini/antigravity*`, `$HOME/.codeium/windsurf`) garantizan su autodetección fiable con `--all`.

### 2. Dominio e Invariantes Operativos

1. **Orden de validación de CLI, entorno y fronteras de rutas**:
   - **Paso 0 (`--help` prioritario)**: si entre los argumentos aparece `-h` o `--help` (como primer argumento o bandera de ayuda), imprimir el texto de ayuda en inglés y salir con `0` **antes** de validar `$HOME`, SO o skills del repositorio.
   - **Paso 1 (entorno)**: exigir `uname -s == "Linux"` y `BASH_VERSINFO[0] >= 5` (`exit 1` si no se cumple).
   - **Paso 2 (`$HOME` seguro)**: exigir `$HOME` no vacío, absoluto (`/*`), distinto de `/` y libre de caracteres de control ASCII (`0x00`–`0x1F`, `0x7F`); normalizar `HOME_CANON="$(realpath -m -- "$HOME")"` (`exit 2` si falla o resuelve a `/`). Definir `AGENTS_DIR="$HOME_CANON/.agents"` y `HUB_DIR="$AGENTS_DIR/skills"`.
   - **Paso 3 (`REPO_ROOT` y `REPO_SKILLS`)**: resolver `REPO_ROOT` vía `realpath` sobre `${BASH_SOURCE[0]}` (`cwd`-independent). Descubrir en orden `LC_ALL=C` todos los subdirectorios inmediatos `<repo>/skills/<slug>` con `<slug>` acorde a `^[a-z0-9]+(-[a-z0-9]+)*$` que contengan `SKILL.md`; si hay `0` skills válidas, abortar con `exit 1` sin tocar `$HOME`.
   - **Paso 4 (fronteras de `--custom-dir <dir>`)**: rechazar con `exit 2` cualquier `<dir>` vacío o con caracteres de control (`0x00`–`0x1F`, `0x7F`), y tras resolver `CUSTOM_CANON="$(realpath -m -- "$dir")"` rechazar con `exit 2` si:
     - `CUSTOM_CANON == "/"` o `CUSTOM_CANON == "$HOME_CANON"`;
     - `CUSTOM_CANON` coincide con, es ancestro de, o está dentro del repositorio (`"$REPO_ROOT" == "$CUSTOM_CANON" || "$REPO_ROOT" == "$CUSTOM_CANON/"* || "$CUSTOM_CANON" == "$REPO_ROOT/"*`);
     - `CUSTOM_CANON` coincide con, es ancestro de, o desciende de `$AGENTS_DIR` (`"$AGENTS_DIR" == "$CUSTOM_CANON" || "$AGENTS_DIR" == "$CUSTOM_CANON/"* || "$CUSTOM_CANON" == "$AGENTS_DIR/"*`).
2. **Espacio efímero propio frente a territorio intocable (`.*` y terceros)**:
   - El instalador reserva en `$HUB_DIR` exclusivamente tres patrones ocultos propios: `.skills-agents.json`, `.skills-agents.json.tmp.*` y `.staging-*`.
   - Un `trap` sobre `EXIT INT TERM` limpia de inmediato cualquier `.skills-agents.json.tmp.*` y `.staging-*` creado por el proceso en curso. Si tras una caída abrupta previa (`SIGKILL`) quedaron temporales huérfanos `.skills-agents.json.tmp.*` o `.staging-*` en `$HUB_DIR`, `status`/`doctor` los reporta como residuos huérfanos (`exit 1`, cero escrituras) y la siguiente ejecución real de `install` o `uninstall` los barre de forma segura.
   - **Toda otra entrada oculta (`.*`)** en `$AGENTS_DIR` o `$HUB_DIR` (incluyendo `.git/`, `.gitignore` y `.atl/` preexistentes) y **toda entrada no oculta ajena** a `manifest.hub_skills` y a `REPO_SKILLS` (como `graphify/`) es territorio **100 % intocable** incluso bajo `--force`.
   - Al desinstalar o podar `tool_links`, comprobar `[ -L "$link_path" ]`: si el usuario reemplazó manualmente un symlink gestionado fuera del Hub por un directorio o archivo real, `uninstall`/poda **no ejecuta `rm -rf`** sobre él; emite `[WARN]` y lo retira del manifiesto.
3. **Semántica de reemplazo atómico sin enlaces anidados**:
   - En modo `copy`: crear `stage_dir="$(mktemp -d "$HUB_DIR/.staging-${slug}.XXXXXX")"`, copiar con `cp -a -- "$REPO_ROOT/skills/$slug/." "$stage_dir/"`, verificar `[ -f "$stage_dir/SKILL.md" ]`, borrar el destino previo validado (`rm -rf -- "$HUB_DIR/$slug"`) y mover atómicamente con `mv -T -- "$stage_dir" "$HUB_DIR/$slug"` (o `mv -- "$stage_dir" "$HUB_DIR/$slug"` tras confirmar ausencia del destino).
   - En modo `--dev-link` y en `tool_links`: nunca invocar `ln -sfn` sobre un directorio real existente; tras validar propiedad o `--force`, retirar primero el destino previo (`rm -rf -- "$target"` en Hub o `rm -f -- "$target"` / `rm -rf -- "$target"` bajo `--force` en destino `symlink`) y crear el enlace con `ln -s -- "$src" "$target"`.
4. **Reglas de *Fallback* por Inferencia (cuando `.skills-agents.json` no existe)**:
   - **En `install`**:
     - Si `~/.agents/skills/<slug>` es un symlink cuyo `realpath` coincide con `<repo>/skills/<slug>`, o un directorio regular idéntico byte a byte (`diff -rq "$REPO_ROOT/skills/$slug" "$HUB_DIR/$slug" >/dev/null 2>&1`), se adopta silenciosamente como propio.
     - Si `<tool_dir>/<slug>` en un destino `symlink` seleccionado es un symlink que resuelve a `~/.agents/skills/<slug>` (con `<slug>` activo en `hub_skills`), se adopta en `tool_links`.
     - Cualquier otra entrada preexistente se trata como colisión no gestionada (`skip + warn`, o reemplazo/adopción bajo `--force`).
   - **En `status` / `doctor`**:
     - Sin manifiesto ni rastros inferibles: informa `not installed` (`exit 1`).
     - Sin manifiesto pero con rastros inferibles: informa `manifest missing (inferred entries found; run ./install.sh to rebuild manifest)` (`exit 1`).
   - **En `uninstall`**:
     - Sin manifiesto, retira en las rutas `symlink` del catálogo cualquier symlink que apunte a `~/.agents/skills/<slug>` (para `<slug> ∈ REPO_SKILLS`; *trade-off* asumido y explícito: ante ausencia de manifiesto no es distinguible un symlink creado previamente por el instalador de uno manual idéntico apuntando al mismo `<slug>` del Hub), retira symlinks del Hub que apunten a `<repo>/skills/<slug>` y retira directorios del Hub con `diff -rq == 0` frente a `<repo>/skills/<slug>`; si halla un directorio `~/.agents/skills/<slug>` divergente sin manifiesto, aplica `skip + warn` salvo `./install.sh uninstall --force`.

### 3. Contrato de Interfaz CLI, Diagnóstico `status` y Códigos de Salida

| Invocación | Descripción y Reglas | Escritura en disco | Exit Code |
|---|---|---|---|
| `./install.sh --help` / `-h` | Muestra ayuda concisa en inglés (evaluado antes de validar `$HOME` o entorno). | No | `0` |
| `./install.sh [install] --all [flags]` | Materializa el Hub + todas las herramientas autodetectadas del catálogo (combinable con `--tools` y `--custom-dir`). | Sí (salvo `--dry-run`) | `0` / `1` / `2` |
| `./install.sh [install] --tools <csv> [flags]` | Materializa el Hub + los slugs del catálogo indicados (solo crea `<tool_skills_dir>` y lo anota en `created_dirs` para destinos `symlink`, nunca para `hub-native`). | Sí (salvo `--dry-run`) | `0` / `1` / `2` |
| `./install.sh [install] --custom-dir <dir> [flags]` | Bandera repetible validada contra las fronteras del Paso 4; enlaza `<dir>/<slug> -> ~/.agents/skills/<slug>`. | Sí (salvo `--dry-run`) | `0` / `1` / `2` |
| `./install.sh --dry-run [flags]` | Previsualiza sin escribir nada el plan exacto (`[DRY-RUN] COPY\|UPDATE\|LINK\|PRUNE\|PRUNE-REDUNDANT\|SKIP\|REMOVE`). Si no se indicaron `--all`/`--tools`/`--custom-dir`, previsualiza por defecto `--all` autodetectado. | **Jamás (`0` escrituras)** | `0` / `1` / `2` |
| `./install.sh status` / `./install.sh doctor` | Diagnóstico integral de salud **100 % de solo lectura** (rechaza `--force`, `--dev-link`, `--all`, `--tools`, `--custom-dir`, `--dry-run`, `--yes` con `exit 2`). | **Jamás (`0` escrituras)** | `0` sano; `1` degradado/no instalado; `2` uso inválido |
| `./install.sh uninstall [--dry-run] [--force] [--yes]` | Desinstalación CLI no interactiva de `tool_links`, `hub_skills` propias, temporales propios, manifiesto y `created_files`/`created_dirs` vacíos. (`--yes`/`-y` aceptado sin prompt en CLI y listo para suprimir confirmación en la TUI del Sprint `005`). | Sí (salvo `--dry-run`) | `0` limpio (idempotente); `1` error; `2` uso inválido |
| `./install.sh` *(sin subcomando ni banderas en Sprint `004`)* | Rechazo seguro antes de mutar disco indicando especificar `--all`, `--tools`, `--custom-dir`, `--dry-run`, `status` o `uninstall` hasta incorporar la TUI en el Sprint `005`. | No | `2` |

Matriz exhaustiva de condiciones evaluadas por `./install.sh status` (alias `doctor`):
1. **No instalado o manifiesto inválido (`exit 1`)**: Hub inexistente, `.skills-agents.json` ausente o gramática JSON corrupta.
2. **Temporales huérfanos en el Hub (`exit 1`)**: presencia de `.skills-agents.json.tmp.*` o `.staging-*` residuales.
3. **Salud de `REPO_SKILLS` en el Hub (`exit 1` ante fallo)**:
   - Falta `<slug>` en `manifest.hub_skills` o en disco (**colisión no gestionada en el Hub** si existe en disco fuera del manifiesto, o skill pendiente de instalar si falta).
   - En `dev-link`: symlink roto o apuntando fuera de `<repo>/skills/<slug>`.
   - En `copy`: falta `SKILL.md` o el directorio difiere de `<repo>/skills/<slug>` (`diff -rq != 0`, reportado como `stale/diverged copy`).
4. **Huérfanos en el manifiesto (`exit 1`)**: `manifest.hub_skills` contiene una skill ya eliminada de `<repo>/skills/`, o `manifest.tool_links` contiene un symlink roto, ausente o sustituido por directorio/archivo no-symlink.
5. **Colisiones en destinos `symlink` y duplicados en `hub-native` (`exit 1`)**:
   - Si en una herramienta `hub-native` detectada (`opencode`, `pi`, `gemini-cli`) existe `<tool_skills_dir>/<slug>` para un `<slug> ∈ REPO_SKILLS`, reporta duplicado redundante (`exit 1`) indicando remediación (`./install.sh --all --force` si es symlink, o `rm -rf -- '<ruta>'` si es directorio/archivo real).
6. **Visibilidad de herramientas `symlink` detectadas sin enlace (`[INFO]`, mantiene `exit 0` si todo lo gestionado está sano)**: si una herramienta `symlink` del catálogo se detecta en la máquina pero no fue seleccionada en `tool_links`, se lista explícitamente como `[INFO] detected (not linked): <slug> (<ruta>)` para responder qué herramientas están sin enlace sin romper el código `0` de instalaciones parciales con `--tools`.
7. **Preservación informativa de `.git` y terceros (`[INFO]`, `exit 0`)**: si `~/.agents/skills/.git` o skills de terceros existen en el Hub, se informan como preservados intactos.

Contrato del *hook* opcional de `gentle-ai`:
- Se evalúa únicamente al finalizar `install` o `uninstall` reales (`0` ejecuciones en `--dry-run` y en `status`/`doctor`).
- Si `command -v gentle-ai >/dev/null 2>&1`:
  - En `install`: comprueba antes si `$HOME/.agents/.atl` ya existía; ejecuta `(cd "$HOME/.agents" && gentle-ai skill-registry refresh --force >/dev/null 2>&1)`. Si antes no existía `$HOME/.agents/.atl` y el comando creó `$HOME/.agents/.atl` / `$HOME/.agents/.atl/skill-registry.md`, los registra en `created_dirs`/`created_files` antes de escribir `.skills-agents.json`. Si retorna `rc != 0`, emite `[WARN] gentle-ai skill-registry refresh failed (non-fatal)` en `stderr` manteniendo `exit 0`.
  - En `uninstall`: si `$HOME/.agents/.atl/skill-registry.md` o `$HOME/.agents/.atl` figuran en `created_files`/`created_dirs`, los elimina limpiamente; si `$HOME/.agents/.atl` era preexistente del usuario y `$HOME/.agents` permanece, ejecuta `(cd "$HOME/.agents" && gentle-ai skill-registry refresh --force >/dev/null 2>&1)` de forma no fatal para purgar las skills retiradas. Si `gentle-ai` no está en `PATH`, en `install` emite `[INFO]`/`[WARN]` no fatal y en `uninstall` continúa sin error.

### 4. Flujos Asíncronos

No aplica (ejecución síncrona local en terminal Linux sin red ni procesos en segundo plano).

### Secuencias Normativas

#### Caso de Uso 1: Instalación Idempotente, Actualización y Remediación (`./install.sh --all [--force]`)
1. Resolver `--help` si está presente; validar Linux, Bash `5+`, `$HOME_CANON`, `REPO_SKILLS` y cualquier `--custom-dir`.
2. En ejecuciones reales, limpiar cualquier temporal huérfano previo `.staging-*` / `.skills-agents.json.tmp.*` en `$HUB_DIR` y activar `trap` de limpieza.
3. Resolver los destinos seleccionados (`symlink` vs `hub-native`) y leer `.skills-agents.json` (con gramática estricta; si no existe, construir estado previo por inferencia conservadora).
4. **Fase de Poda Previa**:
   - Retirar de `manifest.tool_links` cualquier symlink propio fuera de `(destinos_symlink_seleccionados × REPO_SKILLS)`.
   - Retirar de `manifest.hub_skills` cualquier `<old_slug>` ausente en `REPO_SKILLS` (sin tocar `.git` ni skills ajenas).
5. **Fase de Materialización del Hub**:
   - Asegurar `~/.agents` y `~/.agents/skills` (registrándolos en `created_dirs` solo si no existían).
   - Para cada `<slug> ∈ REPO_SKILLS`: si no existe, figura en `manifest.hub_skills`/inferencia o se pasó `--force`, materializarlo atómicamente (`copy` con `.staging-*` o `--dev-link`; informando `[UPDATE]` si una copia previa propia divergía de `<repo>`) y añadirlo a `ACTIVE_HUB_SKILLS`. Si existe como entrada ajena sin `--force`, emitir `[WARN]` (`skip + warn`).
6. **Fase de Herramientas Destino**:
   - Para cada destino `hub-native` seleccionado/detectado: no crear directorios ni enlaces; si existe `<tool_skills_dir>/<slug>`, con `--force` y siendo symlink (`-L`) podarlo (`[PRUNE-REDUNDANT]`), y en cualquier otro caso emitir `[WARN]` con guía de remediación.
   - Para cada destino `symlink` seleccionado y cada `<slug> ∈ ACTIVE_HUB_SKILLS`: crear `<target_dir>` solo si falta (anotándolo en `created_dirs`), enlazar `<target_dir>/<slug> -> ~/.agents/skills/<slug>` si está libre, es propio o hay `--force`, o aplicar `skip + warn` ante colisión ajena.
7. Ejecutar el *hook* no fatal de `gentle-ai` (salvo `--dry-run`) y escribir atómicamente `.skills-agents.json` en `$HUB_DIR`.

#### Caso de Uso 2: Desinstalación con Cero Rastros del Instalador (`./install.sh uninstall`)
1. Cargar `.skills-agents.json` estricto (o estado inferido si no existe; si no hay estado ni rastros, salir con `0`).
2. Barrer temporales propios `.staging-*` / `.skills-agents.json.tmp.*` si existieran.
3. Retirar cada enlace en `tool_links` tras comprobar `[ -L "$link" ]` (advertir sin borrar si dejó de ser symlink).
4. Retirar cada `~/.agents/skills/<slug>` propia (protegiendo divergencias sin manifiesto salvo `--force`, y sin tocar `.git`, `.*` ajenos ni skills de terceros como `graphify`).
5. Eliminar `.skills-agents.json` y `created_files`; ejecutar `rmdir` silencioso en orden inverso de profundidad sobre `created_dirs` vacíos; y refrescar `.atl/skill-registry.md` si era preexistente.

### Gates de Migración y Dependencias

- **Inmutabilidad de `ADR-001` y `ADR-003`**: ningún archivo bajo `skills/**`, `tests/validate_skills.sh`, `tests/test_validate_skills.sh` ni `tests/test_triad_skills.sh` se modifica en el Sprint `004`. `README.md` mantiene deliberadamente su sección transitoria hasta el Sprint `005` (donde `pdr-profesionalizacion-repo.md` `§5` concentra la documentación definitiva en inglés de CLI + TUI en un único cambio).
- **Aislamiento hermético de `$HOME`, `PATH` y repositorios *fixture* en `./tests/test_install.sh`**:
  - Toda corrida de prueba fija `HOME="$FAKE_HOME"` en `/tmp` (limpiado vía `trap`), utiliza copias efímeras de `<repo>` en `/tmp` (con `install.sh` + árboles `skills/` sintéticos vacíos, inválidos o renombrados para ejercitar casos negativos de descubrimiento y poda sin tocar el repositorio real) y fija un **`PATH` saneado `$MOCK_BIN:/usr/bin:/bin`** que excluye explícitamente `~/.local/bin` y `~/.nvm` del host para no invocar nunca el binario real `gentle-ai` ni leer configuraciones reales del usuario.
  - Mediante stubs ejecutables en `$MOCK_BIN/gentle-ai`, la suite ejercita de forma determinista las tres ramas: (a) `gentle-ai` ausente (`$FAKE_HOME` queda con `0` entradas tras `install` + `uninstall`), (b) `gentle-ai` presente con `rc=0` (verificando tanto limpieza total cuando `.atl` fue creado por el instalador como preservación + refresco cuando `~/.agents/.atl` era preexistente) y (c) `gentle-ai` presente con `rc=1` (`[WARN]` no fatal, `install` retorna `0`).
- **Puerta de entrada al Sprint `005`**: en **MS1**, `status`/`doctor` y `uninstall` retornan un mensaje controlado (`exit 2`, pendiente de **MS2**); al cerrar **MS2**, toda la superficie CLI queda 100 % operativa.

### Criterios de Aceptación

- [ ] **Verificación automática de regresión (`ADR-001` + `ADR-003`)**: `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` (`43/43`) y `./tests/test_triad_skills.sh` (`38/38`) pasan en `0` sin cambios.
- [ ] **Materialización, catálogo, fronteras y JSON estricto (`MS1`)**: `--help` responde `0` incluso con `$HOME` inválido; `--custom-dir` rechaza rutas dentro de `<repo>`, `$HOME` raíz y ancestros/descendientes de `~/.agents` (`exit 2`); `.skills-agents.json` escapa `\`/`"` y rechaza JSON malformado; `install` materializa `copy` (con `.staging-*` atómico y nota `[UPDATE]` ante divergencia propia) y `--dev-link`, crea directorios/symlinks solo en destinos `symlink`, omite crear carpetas/enlaces en `hub-native` (`opencode`, `pi`, `gemini-cli`) y poda symlinks redundantes en `hub-native` bajo `--force`.
- [ ] **Poda, colisiones, preservación de `.git` y `--dry-run` (`MS1`)**: renombres/bajas en `<repo>/skills/` se podan automáticamente; colisiones ajenas aplican `skip + warn` (`exit 0`, cero `.bak`) y solo se reemplazan/adoptan bajo `--force`; `.git/`, `.gitignore`, `.atl/` preexistente y skills de terceros (`graphify`) permanecen 100 % intactos incluso con `--force`; y `./install.sh --dry-run` (con o sin `--all`) produce `0` escrituras con `exit 0`.
- [ ] **Diagnóstico `status`/`doctor`, `uninstall` cero-rastros e inferencia (`MS2`)**: `status` y `doctor` son 100 % *read-only* (`0` escrituras; `exit 0` sano incluso con herramientas no seleccionadas informadas como `[INFO]`; `exit 1` ante no instalado, manifiesto ausente/corrupto, `.staging-*` huérfano, copia desincronizada, symlink roto, colisión en Hub/herramienta o duplicado en `hub-native`); `uninstall` deja `$FAKE_HOME` completamente vacío cuando partió limpio y preserva `.git` + `graphify` en Hubs poblados; e inferencia recupera/desinstala sin pérdida de datos ante borrado manual del manifiesto.
- [ ] **Calidad de pruebas y `PATH` hermético (`MS1` + `MS2`)**: `./tests/test_install.sh` usa `PATH="$MOCK_BIN:/usr/bin:/bin"` con stubs de `gentle-ai` (ausente, `rc=0`, `rc=1`), pasa en `0` desde la raíz y desde `/tmp`, documenta cada test sociable con **`GIVEN / WHEN / THEN / WHY`** y cumple `bash -n install.sh tests/test_install.sh` en `0`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Creación de `./install.sh` (`--help` prioritario, preflight Linux/Bash `5+`, fronteras estrictas de `$HOME`/`--custom-dir`, parser CLI con `--dry-run` por defecto sobre `--all`, serializador/parser canónico estricto `.skills-agents.json` en Bash/`awk`, materialización atómica `copy`/`--dev-link` con `.staging-*` + `trap`, matriz `symlink` vs `hub-native` con poda `--force` de symlinks redundantes, poda declarativa, `skip + warn`/`--force` protegiendo `.git` y terceros, inferencia en `install` y *hook* de `gentle-ai`) + bloque inicial de `./tests/test_install.sh` con `PATH` saneado, stubs `gentle-ai` y tests sociables `GIVEN/WHEN/THEN/WHY`. | `PDR-004` (`v1`) sellado y `ADR-004` inicializado y confirmados en Git; suites `001` y `003` en verde. |
| **MS2** | Extensión de `./install.sh` con `status` y alias `doctor` (inspección estrictamente *read-only* de las 7 condiciones de salud del contrato), `uninstall` no interactivo con cero rastros del instalador (`--dry-run`, `--force`, `--yes`, barrido de temporales propios, limpieza de `created_files`/`created_dirs` vacíos y preservación de `.git`/`graphify`) e inferencia completa en `status`/`uninstall` + cierre integral de `./tests/test_install.sh` verificado desde raíz y `/tmp`. | MS1 completado, auditado con `APROBADO para merge`, certificado en `ADR-004` y confirmado en Git. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Reclasificar `gemini-cli` y `pi` a `symlink` o añadir detección dinámica `auto` en *runtime* | Rechazada | Verificados en disco en Fedora 41 los paquetes instalados bajo NVM (`@google/gemini-cli` `0.42.0` y `@mariozechner/pi-coding-agent` `0.72.1`), ambos documentan soporte global nativo de `~/.agents/skills/` (con precedencia sobre `~/.gemini/skills/` en Gemini CLI). La estrategia estática `hub-native` + poda de symlinks redundantes bajo `--force` evita duplicados sin añadir complejidad de sondas dinámicas en *runtime*. |
| Bloquear `install` sin `--force` cuando una copia propia en el Hub (`manifest.hub_skills`) difiera de `<repo>/skills/<slug>` | Rechazada | Dado que `.skills-agents.json` no almacena hashes ni versiones por contrato (`pdr-profesionalizacion-repo.md` `§3.4`), tras un `git pull` toda skill actualizada en `<repo>` difiere de la copia previa del Hub; exigir `--force` rompería `git pull && ./install.sh --all`. Declarar descartables las copias poseídas e informar `[UPDATE]` preserva la idempotencia mientras las entradas no poseídas mantienen `skip + warn`. |
| Exigir `jq` o `python3` para leer y escribir `.skills-agents.json` | Rechazada | En instalaciones mínimas o contenedores `jq` puede no existir; escapado RFC 8259 de `\`/`"`, rechazo de caracteres de control y una gramática canónica estricta de 6 claves en `awk` + Bash brindan seguridad total sin dependencias externas. |
| Ejecutar `gentle-ai skill-registry refresh --force` desde `<repo>` o usar el `PATH` real del host en `test_install.sh` | Rechazada | Ejecutarlo en `<repo>` ensuciaría `<repo>/.atl/` y usar el `PATH` del host acoplaría los tests al binario y configuración reales del usuario; ejecutarlo desde `$HOME/.agents` en producción y aislar `PATH="$MOCK_BIN:/usr/bin:/bin"` con stubs en tests garantiza determinismo y cero contaminación. |
| En `--all`, crear directorios para las 10 herramientas del catálogo o crear `<tool_skills_dir>` en `hub-native` | Rechazada | Ensuciaría `$HOME` con carpetas de herramientas inexistentes o carpetas `skills/` vacías innecesarias en `opencode`/`pi`/`gemini-cli`. |
| Entregar todo el motor y la suite completa en un solo mini-sprint monolítico | Rechazada | Dividir en **MS1** (materialización + manifiesto + colisiones) y **MS2** (`status`/`doctor` + `uninstall` + inferencia completa) acota el tamaño de revisión estática por incremento manteniendo commits atómicos y verdes. |

---

## Consecuencias

**Positivas:**
- Cierre verificable en solo-lectura de `C1` (con rutas exactas de los paquetes instalados bajo `$HOME/.nvm/...` en Fedora 41) y de `I1`–`I7` + `M1`–`M6`: validación de fronteras en `--custom-dir`, gramática JSON estricta con escapado, espacio efímero `.staging-*`/`.tmp.*` gobernado con `trap`, remediación automática con `--force` del symlink heredado `~/.gemini/skills/arquitecto-revisor`, `--dry-run` directo y suite hermética con `PATH` saneado.
- Arquitectura interna lista para conectar en el Sprint `005` el selector interactivo TUI sobre la misma función reconciliadora.

**Negativas o restricciones:**
- Hasta completar el Sprint `005`, ejecutar `./install.sh` en modo real sin argumentos requiere pasar explícitamente `--all`, `--tools <csv>`, `--custom-dir <dir>`, `status`/`doctor` o `uninstall` (`exit 2` con guía de uso; `./install.sh --dry-run` sí previsualiza `--all` directamente).
- Las copias en `~/.agents/skills/<slug>` bajo modo `copy` son artefactos descartables sobrescritos desde `<repo>/skills/<slug>` en cada `install`; para editar skills en caliente debe utilizarse `--dev-link`.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/004/pdr-004-motor-instalador.md` | Nuevo (`v1`, este documento) |
| `docs/sprints/004/adr-004-motor-instalador.md` | Nuevo (a inicializar al sellarse `PDR-004`) |
| `install.sh` | Nuevo en **MS1** (motor de instalación, manifiesto estricto, poda y colisiones) y completado en **MS2** (`status`/`doctor`, `uninstall` e inferencia completa) |
| `tests/test_install.sh` | Nuevo en **MS1** y completado en **MS2** (suite aislada con `$HOME` efímero, `PATH` saneado con stubs de `gentle-ai` y tests sociables `GIVEN / WHEN / THEN / WHY`) |

---

## Historial de revisión

- [2026-11-27] `Arquitecto`: v0 inicial sometida a revisión técnica tras cierre de `ADR-003` (`b07fc7e`) y verificación empírica en Fedora 41 de los tres gates obligatorios.
- [2026-11-27] `Revisor Técnico`: v0 — `Aprobado con condiciones` — Condición crítica C1 (aportar evidencia reproducible de lectura nativa en `gemini-cli` y `pi` o reclasificar a `symlink`), puntos importantes I1 (fronteras de `--custom-dir`), I2 (escapado y gramática estricta JSON en `awk`), I3 (gobierno de `.staging-*` frente a `.*` intocables), I4 (semántica de divergencia en copias del Hub), I5 (`PATH` saneado + stubs de `gentle-ai` en `test_install.sh`), I6 (trazabilidad de `--dry-run` sin destino y condiciones completas de `status`) e I7 (remediación de duplicados en `hub-native`), más observaciones menores M1–M7.
- [2026-11-27] `Arquitecto`: v1 — Resuelto C1 con evidencia local reproducible en disco en Fedora 41 (`@mariozechner/pi-coding-agent` `0.72.1` en `$HOME/.nvm/.../docs/skills.md:24-28` y `@google/gemini-cli` `0.42.0` en `$HOME/.nvm/.../bundle/docs/cli/skills.md:44-56`), verificado empíricamente `gentle-ai skill-registry refresh --force` (`M3`), e incorporados íntegramente I1–I7 y M1–M6 en las especificaciones y criterios de aceptación.
- [2026-11-27] `Revisor Técnico`: v1 — `Aprobado limpio` — C1 cerrado con evidencia reproducible bajo NVM; I1–I7 y M1–M6 verificados sin bloqueantes. Incorporadas al sellar las precisiones opcionales M-a (predicado exacto `realpath ∈ {$HUB_DIR/<slug>, $REPO_ROOT/skills/<slug>} || [ ! -e ]` en poda `hub-native`), M-b (repositorios *fixture* en `/tmp` para casos negativos de descubrimiento y poda), M-c (`[INFO] <tool>: hub-native`), M-d (rechazo simétrico de ancestros de `$REPO_ROOT` en `--custom-dir`) y M-f (nota de *trade-off* en inferencia sin manifiesto), manteniendo `./install.sh uninstall` directo sin exigir `--yes` conforme a `pdr-profesionalizacion-repo.md` (`§6`, M-e). Documento sellado en `aprobado` y pase a `ADR-004`.
