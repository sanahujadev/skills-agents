# PDR-005 — Interfaz TUI Interactiva (`install.sh`), Validación `< 2 min` y Cierre Documental (`README.md`)

> Propuesta de Decisión de Diseño. Documento previo al ADR-005.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-005)
> Fecha de propuesta: 2026-11-27
> Última iteración: 2026-11-27 (`v1`)
> Requerimientos relacionados: [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md), [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md), [`../004/adr-004-motor-instalador.md`](../004/adr-004-motor-instalador.md)

---

## Resumen Ejecutivo (Ruta Rápida de Revisión — `v1`)

Este quinto y último sprint del roadmap cierra la iniciativa [`pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.3`) acoplando sobre el motor del Sprint `004` (`ADR-004`, commit `e0c959e`) una **interfaz TUI interactiva en Bash `5+` sin dependencias externas** al ejecutar `./install.sh` en una terminal interactiva (`TTY` con `TERM` no vacío y distinto de `dumb`), absorbiendo las tres mejoras menores opcionales `M1`–`M3` detectadas al cerrar `ADR-004`, verificando de extremo a extremo sobre un pseudo-terminal real (`script` de `util-linux`) y un *snapshot* Git del *working tree* la **métrica norte `< 2 minutos`** (`git clone <repo> && cd skills-agents && ./install.sh`), y publicando el **`README.md` definitivo en inglés** sincronizado con `T7` (`ADR-003`) y con `./install.sh --help`.

---

## Contexto

Con el Sprint `004` cerrado en `main` (`e0c959e`, `ADR-004` en estado `implementado` y `107/107` pruebas automatizadas en verde: `43` estructurales + `38` de tríada + `26` del motor instalador), `./install.sh` resuelve de forma determinista toda la operación no interactiva (`--all`, `--tools`, `--custom-dir`, `--dev-link`, `--force`, `--dry-run`, `--yes`, `status`/`doctor` y `uninstall`). Resta completar tres brechas finales previstas por diseño para el Sprint `005`:

1. **Activación interactiva pendiente al invocar `./install.sh` sin objetivos**: hoy `install.sh` (`líneas 275–282`) rechaza con `exit 2` la ejecución sin `--all`/`--tools`/`--custom-dir` indicando `interactive TUI arrives in Sprint 005`. Falta el selector interactivo que autodetecte herramientas presentes, preseleccione el estado adecuado y solicite confirmación expresa ante colisiones sin romper el rechazo `exit 2` cuando no hay `TTY` (`stdin`/`stdout` redirigidos o `TERM` vacío/`dumb`).
2. **Documentación transitoria en `README.md`**: `README.md` (`líneas 25–31`) conserva aún la sección `## Manual Installation (Interim)` (`cp -r skills/* ~/.agents/skills/`) y no documenta la arquitectura del Hub, el catálogo `hub-native` vs `symlink`, las banderas de `./install.sh` ni la suite `./tests/test_install.sh`.
3. **Verificación automatizada de la métrica norte (`< 2 min`) y limpieza menor de `ADR-004`**: falta una prueba sociable E2E que ejecute `git clone` de un *snapshot* del árbol actual + `./install.sh` interactivo sobre un PTY real midiendo tiempo total `< 120` segundos, además de limpiar los detalles menores `M1` (`CASE_SEQ` residual en `tests/test_install.sh`), `M2` (conteo de trazas inferidas en `STATUS DEGRADED: N`) y `M3` (acotar condición `5a` en `cmd_status` a skills presentes en `PREV_HUB_SKILLS`).

---

## Decisión propuesta

1. **TUI Interactiva en Línea en Bash `5+` Puro (Cero Dependencias Externas, `OPT_TUI=1`, Guardas `set -e` y Restauración `stty`/Señales)**:
   - En `parse_cli_args()`, cuando `CMD == "install"` sin objetivos explícitos (`OPT_ALL == 0 && ${#OPT_TOOLS[@]} == 0 && ${#OPT_CUSTOM_DIRS_RAW[@]} == 0`), sin `--dry-run` y sin `--yes`: si `[[ -t 0 && -t 1 && -n "${TERM:-}" && "${TERM}" != "dumb" ]]`, activar **`OPT_TUI=1`** sin lanzar aún la TUI (`I2`, `M1`). En `main()`, ejecutar primero `validate_environment_and_paths` (dejando disponibles `HOME_CANON`, `HUB_DIR`, `REPO_ROOT`, `REPO_SKILLS`, etc.) y, si `OPT_TUI == 1`, invocar `run_interactive_tui` justo antes de `cmd_install` (`I2`), actualizando también `usage()` para documentar el arranque interactivo sin argumentos en `TTY` frente al requisito de banderas fuera de `TTY` (`M5`).
   - Bajo `set -euo pipefail`, envolver **toda** lectura `read` (tanto el `IFS= read -rsn1` principal como el `IFS= read -rsn1 -t 0.05` para desambiguar `ESC` frente a secuencias `\033[A`/`\033OA`) dentro de condicionales `if IFS= read ...; then ... else ... fi` (`I1`), impidiendo que un *timeout* (`rc > 128` / `rc != 0`) o `EOF` aborte el script por `set -e`.
   - Capturar `TUI_SAVED_STTY="$(stty -g 2>/dev/null || true)"` y activar `TUI_ACTIVE=1` antes de ocultar el cursor (`\033[?25l`) o alterar el modo de terminal; extender `cleanup_ephemeral` (en `EXIT`) para restaurar siempre `\033[?25h` y `stty "$TUI_SAVED_STTY"` cuando `TUI_ACTIVE == 1`, y registrar un manejador `handle_tui_signal` en **`INT TERM HUP QUIT`** que invoque la limpieza y termine explícitamente con **`exit 130`** (`I3`).
2. **Modelo de Selección Honesto Frente a `hub-native`, Reuso de Validación y Carga Única de Estado**:
   - Respetar estrictamente el invariante de **paquete completo indivisible** (`pdr-profesionalizacion-repo.md` `§3.4.2`): jamás mostrar casillas por skill individual.
   - Extraer la lógica de validación de `--custom-dir` desde `validate_environment_and_paths` hacia una función reutilizable `validate_custom_dir_path "$raw"` (que imprima la ruta canónica validada o retorne `!= 0` sin abortar el subshell cuando se invoque desde la tecla `c` de la TUI, deduplicando al insertar en `CUSTOM_DIRS`, `M2`).
   - Cargar el estado previo (`read_manifest` o `infer_previous_state`, marcando `TUI_MANIFEST_CORRUPT=1` si el manifiesto existe pero es inválido) **una sola vez** al iniciar `run_interactive_tui` y reutilizarlo en `detect_tui_collisions` sin mutar el disco (`M3`).
   - Separar visualmente en la Pantalla 1 de la TUI:
     - **Cabecera fija del Hub y herramientas `hub-native`**: muestra `~/.agents/skills` (`mode: copy|dev-link`, `dry-run: off|on`) y lista `opencode`, `pi` y `gemini-cli` como **`[auto: hub-native] (detected|not detected)`** (`M6`). Al confirmar la TUI, los slugs `hub-native` detectados se agregan a `OPT_TOOLS` para que `cmd_install` emita `[INFO] <tool>: hub-native` y audite duplicados sin crear enlaces (`M6`).
     - **Lista interactiva multi-selección de los `7` destinos `symlink` del catálogo** más directorios personalizados (`c`): preselecciona `[x]` los `symlink` autodetectados en instalaciones nuevas, o precarga `PREV_HUB_MODE`, herramientas `symlink` activas y rutas personalizadas previas de `PREV_TOOL_LINKS` en reinstalaciones. Confirmar con `0` destinos `symlink` marcados es válido (materializa el Hub + audita `hub-native` + poda enlaces previos si existían).
3. **Pantalla 2 Condicional de Confirmación de Colisiones y Semántica de `d` (`dry-run`)**:
   - Si en la Pantalla 1 el usuario activó `dry-run: on` con la tecla `d` y pulsa `Enter`, la TUI omite la Pantalla 2 de colisiones, activa `OPT_DRY_RUN=1` y ejecuta `cmd_install` en modo previsualización (`0` escrituras, `exit 0`, `M4`).
   - Si `OPT_DRY_RUN == 0` y `OPT_FORCE == 0`, ejecutar la inspección estrictamente *read-only* `detect_tui_collisions` (`M3`). Con `0` conflictos sustituibles, pasar directo a `cmd_install`; si existen conflictos (incluyendo manifiesto corrupto, colisiones en Hub/destinos `symlink` o symlinks redundantes/rotos `M-a` en `hub-native`), mostrar las rutas exactas y pedir `[s]` / `Enter` (`skip + warn`, `OPT_FORCE=0`), `[r]` (`--force`, reemplazo directo sin `.bak`) o `[q]` / `ESC` (`exit 130`, `0` escrituras).
4. **Absorción de Mejoras Menores `M1`–`M3` de `ADR-004`**:
   - `ADR-004 M1`: eliminar `CASE_SEQ` residual en `tests/test_install.sh` usando `mktemp -d` uniforme.
   - `ADR-004 M2`: incrementar `issues` por cada traza `[ISSUE] Inferred managed entry` en `cmd_status` cuando falta `.skills-agents.json`.
   - `ADR-004 M3`: en la condición `5a` de `cmd_status`, reportar `Missing link in active target dir` solo cuando `<slug>` pertenezca a `PREV_HUB_SKILLS`.
5. **`README.md` Definitivo en Inglés y Verificación E2E `< 2 min` Sobre *Snapshot* del *Working Tree***:
   - En **MS2**, reescribir `README.md` en inglés claro y escaneable eliminando la nota manual interina, preservando los `7` tokens `T7` de `tests/test_triad_skills.sh` y respetando el *ownership* de `ADR-003` (`@Ingeniero` no edita `docs/sprints/**`).
   - En **MS2**, el test E2E `< 2 min` en `tests/test_install.sh` construye primero en `/tmp` un **repositorio Git *snapshot* temporal a partir de los archivos actuales del *working tree*** (`cp` + `git init` + `git add` + `git -c user.name=... -c user.email=... commit`, **nunca clonando `HEAD` pre-commit**, `I4`), y mide el flujo real `git clone <snapshot_repo> skills-agents && cd skills-agents && ./install.sh` sobre PTY (`script -qefc`) seguido de `./install.sh status` en `< 120` segundos.

---

## Especificaciones Técnicas

### 1. Contrato de Activación, Señales y Máquina de Estados de la TUI

#### 1.1 Secuencia de Inicialización (`parse_cli_args` -> `main` -> `run_interactive_tui`) y Señales (`I2`, `I3`, `M1`)

1. `parse_help_first "$@"` resuelve `-h`/`--help` antes de validar entorno (`exit 0`).
2. `parse_cli_args "$@"`:
   - Cuando `CMD == "install"` y `OPT_ALL == 0 && ${#OPT_TOOLS[@]} == 0 && ${#OPT_CUSTOM_DIRS_RAW[@]} == 0`:
     - Si `OPT_DRY_RUN == 1`: fija `OPT_ALL=1` y previsualiza `--all` directamente (`exit 0`, `0` escrituras, tanto en `TTY` como en `no-TTY`).
     - Si `OPT_DRY_RUN == 0 && OPT_YES == 0 && [[ -t 0 && -t 1 && -n "${TERM:-}" && "${TERM}" != "dumb" ]]`: fija **`OPT_TUI=1`**.
     - En cualquier otro caso (`no-TTY`, `TERM` vacío o `dumb`, o `--yes` sin objetivos): imprime error accionable en `stderr` y termina con **`exit 2`**.
3. `main()`:
   - Ejecuta `validate_environment_and_paths` (reutilizando `validate_custom_dir_path "$raw"` para cada `--custom-dir` CLI).
   - Registra `trap cleanup_ephemeral EXIT` y `trap handle_tui_signal INT TERM HUP QUIT`, donde `handle_tui_signal()` llama `cleanup_ephemeral` y ejecuta `exit 130` (`I3`).
   - Si `CMD == "install"` y `OPT_TUI == 1`, ejecuta `run_interactive_tui` (que configura `OPT_DEV_LINK`, `OPT_DRY_RUN`, `OPT_FORCE`, `OPT_TOOLS` y `CUSTOM_DIRS`) y a continuación ejecuta `cmd_install`.

| Invocación (`CMD == "install"`) | Condición de terminal | Acción resultante | Exit Code |
|---|---|---|---|
| Con `--all`, `--tools <csv>` o `--custom-dir <dir>` | Cualquiera (`TTY` o `no-TTY`) | Ejecución CLI directa sin abrir TUI (`ADR-004` intacto). | `0` / `1` / `2` |
| `./install.sh --dry-run` *(sin objetivos)* | Cualquiera (`TTY` o `no-TTY`) | Previsualiza `--all` autodetectado sin escribir en disco (`M4`). | `0` |
| `./install.sh [--dev-link] [--force]` *(sin objetivos ni `--dry-run` ni `--yes`)* | `[[ -t 0 && -t 1 && -n "${TERM:-}" && "${TERM}" != "dumb" ]]` | `OPT_TUI=1` -> `validate_environment_and_paths` -> `run_interactive_tui` -> `cmd_install`. | `0` éxito; `130` cancelado (`q`/`ESC`/señal); `1`/`2` error |
| `./install.sh [--dev-link] [--force] [--yes]` *(sin objetivos fuera de TUI)* | `no-TTY`, `TERM` vacío/`dumb`, o `--yes` sin objetivos | Rechazo rápido sin tocar disco indicando pasar `--all`, `--tools <csv>` o `--custom-dir <dir>`. | `2` |

#### 1.2 Lectura Segura Bajo `set -e` y Controles de Pantalla 1 (`I1`, `M2`, `M4`, `M6`)

Función lectora de tecla a prueba de `set -euo pipefail` (`I1`):
- `read_tui_key()`: ejecuta `if ! IFS= read -rsn1 KEY_OUT; then KEY_OUT="EOF"; return 0; fi`. Si `KEY_OUT == $'\033'`, encadena `local seq1="" seq2=""; if IFS= read -rsn1 -t 0.05 seq1; then if [[ "$seq1" == "[" || "$seq1" == "O" ]]; then if IFS= read -rsn1 -t 0.05 seq2; then ... fi; fi; fi`, traduciendo `\033[A`/`\033OA` -> `"UP"`, `\033[B`/`\033OB` -> `"DOWN"`, `\033` aislado -> `"ESC"` y `EOF` -> cancelación controlada (`exit 130`), sin disparar jamás `set -e`.

| Tecla(s) | Acción determinista en Pantalla 1 |
|---|---|
| `Flecha Arriba` (`UP`) o `k` | Mueve el cursor `>` al destino `symlink` anterior (con *wrap-around*). |
| `Flecha Abajo` (`DOWN`) o `j` | Mueve el cursor `>` al siguiente destino `symlink` (con *wrap-around*). |
| `Espacio` (`" "` con `IFS=`) o dígitos `1`..`7` | Conmuta `[x]` / `[ ]` en la fila actual (o directamente en el destino `symlink` `1`..`7`). |
| `a` | Si algún destino `symlink` está desmarcado, marca los `7`; si los `7` están marcados, desmarca todos (`0` marcados). |
| `m` | Alterna el modo de Hub entre `copy` y `dev-link`. |
| `d` | Alterna `dry-run` (`off` <-> `on`); si queda en `on`, al pulsar `Enter` previsualiza el plan sin mutar el disco ni abrir Pantalla 2 (`M4`). |
| `c` | Restaura temporalmente eco/cursor, lee una línea con `if IFS= read -r raw_cdir; then ... fi` y valida con `validate_custom_dir_path "$raw_cdir"` (`M2`). Si es vacía cancela sin error; si es inválida muestra aviso en línea sin cerrar la TUI; si es válida la inserta sin duplicados en `CUSTOM_DIRS`. |
| `Enter` (`""` en `IFS= read -rsn1` o `$'\r'`) | Fija `OPT_DEV_LINK`, `OPT_DRY_RUN`, `CUSTOM_DIRS` y construye `OPT_TOOLS` uniendo los destinos `symlink` marcados `[x]` **más** los destinos `hub-native` detectados (`M6`). |
| `q`, `ESC` aislado o `EOF` | Restaura terminal/cursor, imprime `[INFO] Installation cancelled.` y sale con **`exit 130`** (`0` escrituras). |

#### 1.3 Inspección *Read-Only* y Pantalla 2 de Colisiones (`detect_tui_collisions`, `M3`)

Reutilizando en memoria el estado previo cargado una sola vez al arrancar `run_interactive_tui` (`TUI_MANIFEST_CORRUPT`, `PREV_HUB_SKILLS`, `PREV_TOOL_LINKS`, `0` escrituras en disco):
1. Si `OPT_DRY_RUN == 1` o `OPT_FORCE == 1`: salta directamente a `cmd_install` (`M4`).
2. En caso contrario (`OPT_DRY_RUN == 0 && OPT_FORCE == 0`), acumula en `TUI_CONFLICTS=()`:
   - Manifiesto corrupto existente (`$MANIFEST_PATH` inválido cuando `TUI_MANIFEST_CORRUPT == 1`).
   - Entradas `$HUB_DIR/<slug>` existentes no incluidas en `PREV_HUB_SKILLS`.
   - Entradas `<target_dir>/<slug>` existentes en los destinos `symlink` seleccionados que no figuren como symlink válido hacia `$HUB_DIR/<slug>` ni en `PREV_TOOL_LINKS`.
   - Symlinks redundantes/rotos en herramientas `hub-native` detectadas que cumplan el predicado seguro `M-a`.
3. Si `${#TUI_CONFLICTS[@]} -eq 0`: ejecuta `cmd_install` inmediatamente.
4. Si `${#TUI_CONFLICTS[@]} -gt 0`: muestra la lista y lee con `read_tui_key` la elección `[s] Skip collisions (default) / [r] Replace & adopt (no .bak) / [q] Cancel`:
   - `s` o `Enter`: mantiene `OPT_FORCE=0` y ejecuta `cmd_install`.
   - `r`: activa `OPT_FORCE=1` y ejecuta `cmd_install`.
   - `q`, `ESC` o `EOF`: restaura terminal y sale con `exit 130` (`0` escrituras).

### 2. Especificación del `README.md` Definitivo en Inglés y Regla `T7`

`README.md` se reescribe íntegramente en inglés claro y escaneable con las secciones:
1. `# skills-agents` + resumen de valor en 1 párrafo.
2. `## Quick Start (< 2 min)`: bloque `git clone <repo-url> && cd skills-agents && ./install.sh` + verificación `./install.sh status`.
3. `## Product Posture & Support`: *Personal-first*, *Linux-only by design* (Fedora Workstation prioritario, Bash `5+`, cero `sudo`, cero dependencias externas) y *No-support SLA*.
4. `## Available Skills`: tabla de `arquitecto-sprint`, `arquitecto-revisor` e `ingeniero-sprint`.
5. `## Installer Usage & Tool Matrix`: TUI interactiva, subcomandos (`install`, `status`/`doctor`, `uninstall`), banderas CLI (`--all`, `--tools`, `--custom-dir`, `--dev-link`, `--force`, `--dry-run`, `--yes`, `--help`), arquitectura del Hub `~/.agents/skills` (`copy` descartable vs `--dev-link`), matriz de los `10` slugs (`symlink` vs `hub-native`), política GNU Stow (`skip + warn` / `--force` sin `.bak`, preservando `.git` y terceros) y *hook* opcional de `gentle-ai`.
6. `## Repository Layout`, `## Validation` (`4` scripts ejecutables) y `## License` (Apache-2.0).

**Invariante duro `T7` (`tests/test_triad_skills.sh` líneas `360–368`):** `README.md` conserva literalmente `` `arquitecto-sprint` ``, `` `arquitecto-revisor` ``, `` `ingeniero-sprint` ``, `` `references/` ``, `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh`, añade `./tests/test_install.sh` e `./install.sh`, y elimina toda mención a `Manual Installation (Interim)` o `Sprints 004–005`.

### 3. Estrategia de Pruebas PTY y *Snapshot* Git E2E (`I4`)

- **Helper PTY (`run_in_pty`)**: ejecuta `TERM=xterm-256color HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" script -qefc "<cmd>" /dev/null` alimentando pulsaciones de teclado deterministas por `stdin` y capturando código de retorno real (`-e`) y salida combinada.
- **Snapshot del *working tree* para el test E2E `< 2 min` (`I4`)**: dado que `./tests/test_install.sh` se ejecuta antes de confirmar el commit en Git, **está prohibido clonar `$REPO_ROOT` (`HEAD`) esperando observar los cambios de MS2**. El test construye primero un repositorio origen efímero en `/tmp` copiando desde `$REPO_ROOT` los artefactos actuales del *working tree* (`install.sh`, `skills/`, `README.md`, `LICENSE`, `.gitignore`, `tests/`), inicializándolo con `git init -q && git add . && git -c user.name=test -c user.email=test@local commit -qm snapshot`, y cronometra (`SECONDS=0`) el flujo real `git clone -q "$SNAPSHOT_ORIGIN" "$WORK_CLONE" && cd "$WORK_CLONE" && ./install.sh` sobre PTY seguido de `./install.sh status`, verificando `exit 0` y tiempo total `< 120` segundos.

### 4. Flujos Asíncronos

No aplica (interacción local síncrona sobre TTY).

### Secuencias Normativas

#### Caso de Uso 1: Onboarding en Máquina Limpia en `< 2 minutos` (`git clone && cd skills-agents && ./install.sh`)
1. El usuario clona el repositorio y ejecuta `./install.sh` en su terminal Linux (`TTY` con `TERM` válido).
2. `parse_cli_args` activa `OPT_TUI=1`; `main` ejecuta `validate_environment_and_paths`, registra `trap` de restauración `stty`/cursor/`exit 130` e invoca `run_interactive_tui`.
3. `run_interactive_tui` carga el estado previo una sola vez, detecta herramientas instaladas y muestra `~/.agents/skills (mode: copy)`, herramientas `hub-native` con estado `(detected|not detected)` y casillas `[x]` premarcadas en los destinos `symlink` detectados.
4. El usuario pulsa `Enter`; con `0` colisiones en la máquina limpia, `detect_tui_collisions` da paso inmediato a `cmd_install`.
5. Se materializa el Hub, se crean los enlaces seleccionados, se escribe `.skills-agents.json` y se restaura el cursor/terminal en pocos segundos (`<< 120s`).

### Gates de Migración y Dependencias

- **Inmutabilidad de `ADR-001` y `ADR-003` y *ownership* documental**: `skills/**`, `tests/validate_skills.sh`, `tests/test_validate_skills.sh` y `tests/test_triad_skills.sh` no se tocan. `@Ingeniero` no modifica ningún archivo bajo `docs/sprints/**`; tras quedar `ADR-005` sellado en `implementado`, `@Arquitecto` tildará el cierre final en `docs/sprints/pdr-profesionalizacion-repo.md`.
- **Compatibilidad total con `ADR-004`**: los `26` tests CLI existentes de `tests/test_install.sh` continúan en verde sin regresiones.

### Criterios de Aceptación

- [ ] **Regresión cero en suites previas (`ADR-001`, `ADR-003`, `ADR-004`)**: `./tests/validate_skills.sh` (`3` paquetes), `./tests/test_validate_skills.sh` (`43/43`), `./tests/test_triad_skills.sh` (`38/38`) y los `26` casos CLI de `./tests/test_install.sh` pasan en `0` desde raíz y `/tmp`.
- [ ] **TUI segura bajo `set -e`, señales `stty`/cursor, colisiones y limpieza `ADR-004 M1–M3` (`MS1`)**: sobre PTY real (`script -qefc`), `./install.sh` lanza la TUI vía `OPT_TUI=1` tras `validate_environment_and_paths`; ningún *timeout* de `read -t 0.05` aborta por `set -e` (`I1`); restaura `stty`/cursor en `EXIT` y sale con `130` ante `q`/`ESC`/`INT`/`TERM` (`I3`); soporta `j`/`k`/flechas, `Espacio`/`1`–`7`, `a`, `m`, `d` (`dry-run` sin escribir ni pedir Pantalla 2), `c` reutilizando `validate_custom_dir_path` y `Enter` incluyendo `hub-native` detectadas en `OPT_TOOLS`; precarga estado previo en reinstalaciones; presenta Pantalla 2 ante colisiones (`[s]` skip vs `[r]` replace sin `.bak` vs `[q]` `130`); rechaza `no-TTY`, `TERM=""` y `TERM=dumb` con `exit 2`; actualiza `usage()`; y deja cerrados `ADR-004 M1–M3`.
- [ ] **Documentación definitiva en inglés y métrica norte `< 2 min` sobre *snapshot* del *working tree* (`MS2`)**: `README.md` retira toda nota interina manual, documenta en inglés TUI + CLI + matriz `hub-native`/`symlink` + `uninstall` cero-rastros conservando los `7` tokens `T7` y coincidiendo con las banderas/slugs de `./install.sh --help`; y una prueba E2E sociable crea un *snapshot* Git temporal del *working tree* (`I4`), ejecuta `git clone` + `./install.sh` interactivo en PTY + `./install.sh status` y completa en `< 120` segundos con `exit 0`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Implementación de la TUI interactiva en `./install.sh` (`OPT_TUI=1`, `read_tui_key` seguro bajo `set -e`, `validate_custom_dir_path`, `run_interactive_tui`, `detect_tui_collisions` *read-only*, restauración `stty`/cursor y `exit 130` en señales, actualización de `usage()` y mejoras `ADR-004 M2–M3`) + retiro de `CASE_SEQ` (`ADR-004 M1`) y nuevas pruebas sociables PTY en `./tests/test_install.sh` (`GIVEN/WHEN/THEN/WHY`). | `PDR-005` (`v1`) sellado y `ADR-005` inicializado y confirmados en Git; `107/107` tests previos en verde. |
| **MS2** | Reescritura definitiva en inglés de `README.md` (Quick Start `< 2 min`, TUI, CLI, matriz `hub-native`/`symlink`, colisiones, `uninstall` y suites, cumpliendo `T7`) + pruebas sociables finales en `./tests/test_install.sh` verificando la métrica norte E2E (`< 120s`) sobre un *snapshot* Git temporal del *working tree* (`I4`) y la coherencia entre `README.md` e `./install.sh --help`. | MS1 completado, auditado con `APROBADO para merge`, certificado en `ADR-005` y confirmado en Git. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Depender de `gum`, `fzf`, `whiptail` o `dialog` para la interfaz interactiva | Rechazada | No están instalados en Fedora 41 limpia; Bash `5+` con `read_tui_key`, `stty` y ANSI *inline* cumple el invariante de cero paquetes externos. |
| Invocar `run_interactive_tui` dentro de `parse_cli_args` antes de `validate_environment_and_paths` | Rechazada | En ese punto aún no existen `HOME_CANON`, `HUB_DIR` ni `REPO_SKILLS` (`I2`); enrutar con `OPT_TUI=1` en `main()` tras validar el entorno garantiza todas las precondiciones bajo `set -u`. |
| Mostrar casillas seleccionables `[x]` también para `opencode`, `pi` y `gemini-cli` (`hub-native`) | Rechazada | Sería engañoso porque `~/.agents/skills` siempre se materializa; mostrarlas como `[auto: hub-native] (detected|not detected)` e incluir las detectadas en `OPT_TOOLS` es fiel a la arquitectura. |
| Clonar directamente `$REPO_ROOT` (`HEAD`) en la prueba E2E pre-commit de **MS2** | Rechazada | `git clone "$REPO_ROOT"` clonaría el commit previo sin los cambios de **MS2** (`I4`); generar un *snapshot* Git temporal del *working tree* en `/tmp` prueba exactamente el código actual antes de commitear. |
| Incluir la edición final de `docs/sprints/pdr-profesionalizacion-repo.md` en la orden de `@Ingeniero` | Rechazada | Violaría la matriz de *ownership* de `ADR-003` (`@Ingeniero` no toca `docs/sprints/**`); `@Arquitecto` sincroniza el contrato funcional tras el cierre de `ADR-005`. |

---

## Consecuencias

**Positivas:**
- Cumplimiento integral y automatizado de la métrica norte (`< 2 min` con `git clone && cd skills-agents && ./install.sh`) probado sobre PTY real y *snapshot* del *working tree*, con seguridad total frente a `set -e`, `SIGINT` y terminales no interactivas.
- Cierre limpio de las observaciones `M1`–`M3` heredadas del Sprint `004` y `README.md` definitivo en inglés listo para publicación abierta.

**Negativas o restricciones:**
- Las pruebas automatizadas de TUI requieren `script` (`util-linux`, estándar en distribuciones Linux/Fedora junto con `stty`).
- En entornos sin `TTY`, con `TERM` vacío o `TERM=dumb`, se requieren explícitamente banderas CLI (`--all`, `--tools` o `--custom-dir`).

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/005/pdr-005-tui-interactiva-y-cierre-documental.md` | Nuevo (`v1`, sellado en `aprobado`) |
| `docs/sprints/005/adr-005-tui-interactiva-y-cierre-documental.md` | Nuevo (inicializado en `en implementación — borrador incremental; pendiente de MS1`) |
| `install.sh` | Modificado en **MS1** (`OPT_TUI`, `read_tui_key`, `validate_custom_dir_path`, `run_interactive_tui`, `detect_tui_collisions`, restauración `stty`/señales, `usage()` y mejoras `ADR-004 M2–M3`) |
| `tests/test_install.sh` | Modificado en **MS1** y **MS2** (`ADR-004 M1`, pruebas PTY de TUI, prueba E2E `< 120s` sobre *snapshot* Git y consistencia `README.md` vs `--help`) |
| `README.md` | Modificado en **MS2** (documentación definitiva en inglés sustituyendo la guía interina y preservando `T7`) |
| `docs/sprints/pdr-profesionalizacion-repo.md` | Sincronización final de cierre por `@Arquitecto` tras sellarse `ADR-005` en `implementado` |

---

## Historial de revisión

- [2026-11-27] `Arquitecto`: v0 inicial sometida a revisión técnica tras cierre de `ADR-004` (`e0c959e`, `107/107` tests en verde).
- [2026-11-27] `Revisor Técnico`: v0 — `Aprobado con condiciones` — Cero puntos críticos; condiciones técnicas I1 (proteger todo `read` con `-t` bajo `set -e`), I2 (enrutar con `OPT_TUI=1` tras `validate_environment_and_paths`), I3 (capturar/restaurar `stty`, cursor y `exit 130` en señales) e I4 (construir *snapshot* Git temporal del *working tree* en `/tmp` para el test E2E en lugar de clonar `HEAD`), más observaciones menores M1–M6.
- [2026-11-27] `Arquitecto`: v1 — Incorporados íntegramente I1–I4 y M1–M6 (`TERM` no vacío, `validate_custom_dir_path` extraída, carga única de estado previo, semántica de `d` + `Enter`, actualización de `usage()` e inclusión de `hub-native` detectadas en `OPT_TOOLS`); `PDR-005` sellado en estado `aprobado` e inicializado `ADR-005`.
