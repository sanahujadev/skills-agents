# PDR-016 — Integración *Opt-In* en `install.sh`, DX de Go, Conexión MCP Asistida y Alias `zmem`

> Propuesta de Decisión de Diseño. Documento previo al ADR-016.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — `I1`–`I4` y `M1`–`M6` de `.minisprints/pdr-016-review.md` integrados; habilita `ADR-016` y `MS1`–`MS3`)
> Fecha de propuesta: 2026-12-10
> Última iteración: 2026-12-10
> Requerimientos relacionados: [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.3`, `aprobado limpio`)

---

## Contexto

Con `Sprint 014` (`ADR-014`, `c0e886d`) y `Sprint 015` (`ADR-015`, `1780d7d`) implementados, `skills-memory` ya ofrece portabilidad JSON y Dashboard web solo lectura. Queda cerrar el tercer bloque de [`pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`RF-05`–`RF-08`, `RN-1` y observaciones `O1`–`O4`):

1. **DX de `memory/scripts/install-memory.sh` (`RN-1`):** hoy si falta `go` solo imprime `error: go is not installed or not in PATH` (`exit 1`) sin sugerir el comando del gestor de paquetes ni validar versión mínima (`go >= 1.24.0` según `memory/go.mod`) ni permisos de escritura.
2. **Conexión MCP asistida (`014 RF-08`, `O1`–`O3`):** tras instalar `skills-memory`, OpenCode y Antigravity siguen sin ver `skills-memory-architect` ni `skills-memory-reviewer` hasta editar manualmente sus JSON; pero editar JSON en Bash sin `jq` es frágil y nunca se debe editar ninguna config en silencio.
3. **Alias ergonómico `zmem` (`RF-07`, `I2`, `O4`):** el binario `skills-memory` permanece **fuera de `$PATH` (`C1`)**, por lo que `zmem` se configura como alias/función de shell interactiva (bloque delimitado en el rc según `$SHELL`), invisible a subprocesos no interactivos (`run:ingeniero`), con remoción limpia al desinstalar.
4. **Integración *opt-in* en `install.sh` (`RF-05`, `RF-06`, `011 RF-08`):** el flujo por defecto de `install.sh` debe seguir siendo 100% Bash puro / zero-deps; solo bajo `--with-memory` o aceptación explícita en un prompt post-TUI (modo canónico) delega en `memory/scripts/install-memory.sh`, degradando con explicación clara y **`exit 0`** ante fallos de entorno/compilación.

---

## Decisión propuesta

1. **Separación limpia de responsabilidades (Bash en scripts, JSON en Go — cero `jq` externo):**
   - `memory/scripts/install-memory.sh` gestiona: pre-checks de `go` (sugerencia por gestor de paquetes sin `sudo`, validación de versión `>= 1.24.0` y permisos de escritura), compilación estática `CGO_ENABLED=0` fuera de `$PATH`, y gestión opt-in del alias interactivo `zmem` (`--install-alias` / `--uninstall-alias` / `--shell-rc`, `O4`).
   - El merge JSON de MCP (`O1`, `O2`, `I4`) vive en Go dentro del binario recién compilado: nuevo paquete `memory/internal/setupmcp` expuesto como `skills-memory --role human setup-mcp` (`encoding/json` de stdlib Go, cero `jq`/`python3`, cero dependencias nuevas en `go.mod`).
   - `install.sh` añade los flags *opt-in* `--with-memory`, `--configure-mcp` y `--with-zmem-alias` (más prompt opcional post-TUI en modo canónico, `M1`), comparte `BIN_DIR` con `install-memory.sh` pasando `--bin-path <BIN_DIR>/skills-memory` (`I3`), maneja `--dry-run` + `--configure-mcp` sin fallar (`I1`), invoca `--uninstall-alias` en `uninstall` (`I2`), mantiene el flujo por defecto 100% intacto y degrada no bloqueante (`exit 0`) ante fallos de memoria.
2. **Contrato exacto de DX de Go (`RN-1`):** si falta `go`, `install-memory.sh` conserva la línea `error: go is not installed or not in PATH` y **`exit 1`**, detecta gestor vía `command -v` en orden determinista (`dnf`, `apt-get`, `pacman`, `zypper`, `apk`, `yum`, `brew`) sin ejecutar `sudo` ni instalar nada, sugiere el comando o fallback `https://go.dev/dl/` y advierte `go >= 1.24.0`. Si `go` existe pero su versión es `< 1.24.0`, informa la versión detectada vs `1.24.0` + enlace oficial y sale `1`.
3. **Merge JSON seguro, semánticamente idempotente, atómico y *fail-closed* (`O1`, `O2`, `I4`, `M5`):** `setup-mcp` opera sobre OpenCode (`~/.config/opencode/opencode.json`, contenedor `"mcp"`) y Antigravity (`~/.gemini/config/mcp_config.json`, contenedor `"mcpServers"`). Preserva los **valores** JSON de todas las claves ajenas (`context7`, `engram`, etc.) mediante `map[string]json.RawMessage` (re-indentando el archivo a 2 espacios al escribir, siempre tras backup `.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` `0600`), evalúa idempotencia por **comparación semántica** de las dos entradas gestionadas (`unchanged` → 0 escritura y 0 backup), falla cerrado (**fail-closed**) si el archivo es JSON inválido/`.jsonc` o si `"mcp"`/`"mcpServers"` existe y **no es un objeto JSON**, escribe atómicamente en el mismo directorio y soporta `--dry-run`.
4. **Alias interactivo `zmem` por `$SHELL` (`O4`, `I2`, `M2`, preservando `C1`):** bloque delimitado e idempotente (`# >>> skills-agents zmem >>>` ... `# <<< skills-agents zmem <<<`) con quoting POSIX seguro de la ruta absoluta (`'` escapado como `'\''` para rutas con espacios) en `bash`/`zsh` (`alias zmem='...'`) y `fish` (`function zmem; '...' $argv; end`), solo con `--install-alias`, y removido limpiamente por `--uninstall-alias` (invocado de forma idempotente y no bloqueante por `install.sh uninstall`).

---

## Especificaciones Técnicas

### 1. Contrato de `memory/scripts/install-memory.sh` (`RN-1`, `O4`, `M2`)

- **Flags soportados:** `[--bin-dir <dir>] [--dry-run] [--install-alias] [--uninstall-alias] [--shell-rc <path>] [--help]` (conserva 100% compatibilidad con flags previos).
- **`BIN_DIR` compartido (`I3`):** default `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin` (override por variable `BIN_DIR` o `--bin-dir <dir>`).
- **Pre-check de Go (`RN-1`, omitido en `--uninstall-alias` para que la limpieza del alias funcione incluso sin Go):**
  1. Si `! command -v go >/dev/null 2>&1`:
     - Imprime por `stderr`: `error: go is not installed or not in PATH` (línea exacta preservada).
     - Detecta gestor en orden determinista (`dnf` → `sudo dnf install golang`, `apt-get` → `sudo apt-get install golang-go`, `pacman` → `sudo pacman -S go`, `zypper` → `sudo zypper install go`, `apk` → `sudo apk add go`, `yum` → `sudo yum install golang`, `brew` → `brew install go`; ninguno → `https://go.dev/dl/`), **sin ejecutar `sudo` ni instalar nada**.
     - Advierte explícitamente el requisito mínimo **`go >= 1.24.0`** (leído de `memory/go.mod`, fallback `1.24.0`) y nota de usar `https://go.dev/dl/` si la distro ofrece una versión inferior.
     - Retorna **`exit 1`**.
  2. Si `go` existe: parsea `go version` (p. ej. `go1.24.2` → `1.24.2`) y compara semver `major.minor.patch >= min_version` (`1.24.0`). Si es inferior → error claro + `https://go.dev/dl/` y **`exit 1`**.
  3. Permisos de escritura: verifica que `BIN_DIR` (o su ancestro existente más cercano si aún no existe) sea escribible (`-w`); si no → error claro por `stderr` y **`exit 1`**.
- **Gestión del alias `zmem` (`--install-alias` / `--uninstall-alias`, `O4`, `M2`):**
  - Detección de archivo rc si no se pasa `--shell-rc`:
    - `zsh` → `${ZDOTDIR:-$HOME}/.zshrc`
    - `bash` → `$HOME/.bashrc`
    - `fish` → `${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish`
    - Otro shell → imprime snippet por `stdout` con aviso sin tocar archivos (`exit 0`).
  - Quoting seguro de ruta absoluta (`'` → `'\''`, soporta rutas con espacios):
    - `bash`/`zsh`: `alias zmem='<escaped-abs-bin-path>'`
    - `fish`: `function zmem; '<escaped-abs-bin-path>' $argv; end`
  - Bloque delimitado idempotente (`# >>> skills-agents zmem >>>` ... `# <<< skills-agents zmem <<<`): reemplaza si ya existe, anexa si no existe; `--uninstall-alias` elimina solo el bloque entre delimitadores preservando el resto del archivo intacto (no-op idempotente con `exit 0` si el archivo o bloque no existen).
  - Con `--dry-run`: muestra el bloque/acción y ruta destino sin modificar el rc.

### 2. Contrato de `memory/internal/setupmcp` y `skills-memory --role human setup-mcp` (`O1`, `O2`, `I4`, `M4`, `M5`)

- **Rol obligatorio (`ADR-012 C5`):** `--role human` únicamente (ausente o cualquier otro rol → **`exit 2`** antes de leer o tocar archivos).
- **Flags CLI:** `--role human`, `--client <all|opencode|antigravity>` (default `all`), `--opencode-config <path>`, `--antigravity-config <path>`, `--bin-path <path>` (default `os.Executable()` resuelto con `filepath.EvalSymlinks` si aplica, `M4`), `--dry-run`, `--json`.
- **Reglas del merge por cliente (`I4`, `M5`):**
  1. Rutas default: OpenCode `${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json` (contenedor `"mcp"`, entradas exactas de `memory/examples/opencode-mcp.json`: `enabled: true`, `type: "local"`, `command: ["<bin-path>", "mcp", "--role", "<role>"]`); Antigravity `$HOME/.gemini/config/mcp_config.json` (contenedor `"mcpServers"`, entradas exactas de `memory/examples/antigravity-mcp.json`: `command: "<bin-path>"`, `args: ["mcp", "--role", "<role>"]`).
  2. Si el archivo config no existe: no crea configs de herramientas no instaladas; reporta `status: "skipped_missing"` e imprime el snippet renderizado listo para copiar.
  3. Si el archivo existe: decodifica en `map[string]json.RawMessage`. Si falla (JSON corrupto o `.jsonc`) → **fail-closed** (`status: "error_invalid_json"`, sin modificar disco, aviso explícito + snippet renderizado, retorno `exit 1`).
  4. Si la clave contenedora (`"mcp"` o `"mcpServers"`) existe y **no es un objeto JSON** (p. ej. array, string, null, number) → **fail-closed** (`status: "error_invalid_container"`, sin modificar disco, retorno `exit 1`, `I4`). Si no existe, se inicializa como objeto `{}`.
  5. Preserva los **valores** JSON de todas las claves raíz y de todas las entradas ajenas del contenedor (`context7`, `engram`, etc.) mediante `json.RawMessage`; inyecta/actualiza únicamente `skills-memory-architect` y `skills-memory-reviewer`.
  6. **Idempotencia semántica (`I4`):** decodifica las entradas existentes `skills-memory-architect` y `skills-memory-reviewer` y las compara semánticamente contra el objeto objetivo; si ambas coinciden exactamente → `status: "unchanged"` (cero escritura, cero backup).
  7. Si hay cambios y `--dry-run` → `status: "would_update"` y preview sin modificar disco.
  8. Si hay cambios y sin `--dry-run`: crea backup `<config>.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` (`0600`, `crypto/rand` para evitar colisión en el mismo segundo, `M5`), escribe JSON indentado a 2 espacios + `\n` vía `os.CreateTemp(filepath.Dir(cfg), ".setup-mcp-*.tmp")` + `Sync` + `Close` + `os.Rename` atómico, y reporta `status: "updated"` + ruta del backup.

### 3. Contrato de Integración *Opt-In* en `install.sh` (`RF-05`, `RF-06`, `I1`–`I3`, `M1`, `M3`)

- **Flujo por defecto (sin `--with-memory` en modo no interactivo):** 0 cambios de comportamiento, 0 dependencias de Go, 100% compatible con `011 RF-08` y los 38 tests existentes de `tests/test_install.sh`.
- **`BIN_DIR` compartido (`I3`):** `MEMORY_BIN_DIR="${BIN_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin}"`, pasado explícitamente como `--bin-dir "$MEMORY_BIN_DIR"` a `install-memory.sh` y usado como `"$MEMORY_BIN_DIR/skills-memory"` al invocar `setup-mcp --bin-path "$MEMORY_BIN_DIR/skills-memory"`.
- **Nuevas banderas CLI:**
  - `--with-memory`: tras instalar skills, ejecuta pre-checks *fail-fast* no bloqueantes y delega en `<repo>/memory/scripts/install-memory.sh --bin-dir "$MEMORY_BIN_DIR"` (propagando `--dry-run` y `--install-alias` si se pidió `--with-zmem-alias`).
  - `--configure-mcp`: habilita la invocación de `"$MEMORY_BIN_DIR/skills-memory" --role human setup-mcp --bin-path "$MEMORY_BIN_DIR/skills-memory"`. Requiere `--with-memory` (si se pasa solo → **`exit 2`**; para reconectar MCPs sin recompilar se documenta el uso directo de `<bin>/skills-memory --role human setup-mcp`, `M3`).
  - `--with-zmem-alias`: propaga `--install-alias` a `install-memory.sh`. Requiere `--with-memory` (si se pasa solo → **`exit 2`**).
- **Comportamiento `--with-memory --dry-run --configure-mcp` (`I1`):**
  - Si `"$MEMORY_BIN_DIR/skills-memory"` **ya existe y es ejecutable**: invoca `"$MEMORY_BIN_DIR/skills-memory" --role human setup-mcp --bin-path "$MEMORY_BIN_DIR/skills-memory" --dry-run`.
  - Si **no existe** (porque `--dry-run` no compila): **no** intenta ejecutarlo; imprime aviso `[DRY-RUN]` indicando que `setup-mcp` se ejecutará tras una instalación real, muestra el comando previsto + rutas de plantillas `memory/examples/*.json`, y termina con **`exit 0`**.
- **Prompt opcional post-TUI (`M1`):** al finalizar la instalación de skills en modo interactivo TTY (tras restaurar `stty` a modo canónico, nunca dentro de la pantalla raw-mode, y omitido si se pasó `--yes`), pregunta con `read -r`:
  1. `Install optional skills-memory binary (requires Go >= 1.24.0)? [y/N]`
  2. Solo si el paso 1 se aceptó y el binario quedó instalado: `Configure MCP entries in OpenCode/Antigravity (backup + idempotent merge)? [y/N]` y `Add interactive shell alias 'zmem' to your shell rc? [y/N]`.
- **Degradación no bloqueante (`RF-06`):** si falta `memory/scripts/install-memory.sh`, falla Go/versión/permisos, falla la compilación o falla `setup-mcp` (p. ej. `.jsonc`), `install.sh` imprime claramente el motivo por `stderr` y **termina con `exit 0`** (las skills instaladas quedan sanas).
- **Lifecycle en `install.sh uninstall` (`I2`):** tras remover los symlinks/Hub de skills, invoca `<repo>/memory/scripts/install-memory.sh --uninstall-alias` (propagando `--dry-run`) de forma **idempotente y no bloqueante** (si el script o el bloque no existen, no-op; si falla, avisa sin abortar `uninstall`; nunca borra datos SQLite).

### Gates de Migración y Dependencias

- **Cero dependencias nuevas en `memory/go.mod`** y **cero dependencias externas nuevas en `install.sh`** (sin `jq`, `python3` ni `sudo`).
- **Aislamiento `C1` intacto:** `skills-memory` fuera de `$PATH` y `zmem` únicamente como alias/función de shell interactiva.
- **No regresión:** las 7 suites (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `memory/scripts/test_install_memory.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde.

### Criterios de Aceptación

- [ ] `memory/scripts/install-memory.sh` ante Go ausente conserva `error: go is not installed or not in PATH` + `exit 1`, sugiere gestor de paquetes sin `sudo` (o `https://go.dev/dl/`), advierte `go >= 1.24.0`; rechaza Go `< 1.24.0` y destino no escribible; `--install-alias`/`--uninstall-alias` gestionan el bloque `zmem` por `$SHELL` (`bash`/`zsh`/`fish`, rutas con espacios) de forma idempotente; cubierto en `memory/scripts/test_install_memory.sh`.
- [ ] `skills-memory --role human setup-mcp` realiza merge JSON semánticamente idempotente y atómico con backup `.bak.<ts>.<4hex>` en OpenCode (`mcp`) y Antigravity (`mcpServers`), preserva `context7`/`engram`, soporta `--dry-run`, es fail-closed ante JSON inválido/`.jsonc` y contenedor no-objeto, y rechaza roles distintos de `human` con `exit 2`; cubierto en `setupmcp_test.go` y `main_test.go`.
- [ ] `./install.sh` sin `--with-memory` conserva comportamiento idéntico zero-deps; con `--with-memory` (testeado con `go` mock en `MOCK_BIN`, `M6`) instala y delega `--configure-mcp` con `--bin-path`, maneja `--dry-run --configure-mcp` sin binario (`exit 0`, `I1`), degrada limpiamente (`exit 0`) si falta Go, rechaza `--configure-mcp`/`--with-zmem-alias` solos con `exit 2`, y `uninstall` remueve el bloque `zmem` (`I2`); cubierto en `tests/test_install.sh`.
- [ ] `README.md` y `memory/README.md` documentan `--with-memory`, `--configure-mcp`, `--with-zmem-alias`, `setup-mcp` (incluyendo reconexión directa y `--dry-run`) y el alias `zmem`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | DX de Go (`RN-1`: gestores sin `sudo`, `go >= 1.24.0`, permisos, conservación de `error:`/`exit 1`) y gestión de alias interactivo `zmem` (`--install-alias`/`--uninstall-alias`/`--shell-rc` por `$SHELL`, quoting rutas con espacios, `O4`/`M2`) en `memory/scripts/install-memory.sh` + extensión de `memory/scripts/test_install_memory.sh`. | Aprobación de `PDR-016` `v1` y apertura de `ADR-016`. |
| **MS2** | Paquete `memory/internal/setupmcp` + subcomando `skills-memory --role human setup-mcp` (`O1`, `O2`, `I4`, `M4`, `M5`: OpenCode/Antigravity, preservación `context7`/`engram`, idempotencia semántica, contenedor no-objeto fail-closed, backup `<ts>.<4hex>` + escritura atómica, `--dry-run`, `--json`) + tests en `setupmcp_test.go` y `main_test.go` + `memory/README.md`. | `MS1` completado y certificado en `ADR-016`. |
| **MS3** | Integración *opt-in* en `install.sh` (`--with-memory`, `--configure-mcp`, `--with-zmem-alias`, `BIN_DIR` compartido `I3`, `--dry-run` `I1`, prompt post-TUI canónico `M1`, `uninstall` limpiando `zmem` `I2` y degradación `exit 0`) + tests en `tests/test_install.sh` (con `go` mock, `M6`) + actualización de `README.md`. | `MS2` completado y certificado en `ADR-016`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **Editar `opencode.json` / `mcp_config.json` en Bash con `sed`/`awk`** | Rechazada | Frágil y propenso a corromper configuraciones del usuario (`context7`/`engram`); usar `encoding/json` en Go dentro de `skills-memory` es seguro, atómico y zero-deps. |
| **Symlink `zmem` en `~/.local/bin/`** | Rechazada (`I2`) | Expondría el binario en `$PATH` rompiendo el aislamiento `C1`; el alias de shell interactiva logra la misma ergonomía sin exponerse a subprocesos no interactivos. |
| **Autoeditar MCPs en silencio dentro de `install-memory.sh`** | Rechazada | Viola el principio de no mutar configs externas sin consentimiento explícito; `--configure-mcp` / prompt post-TUI mantiene control humano total. |

---

## Consecuencias

**Positivas:**
- Flujo completo de instalación *opt-in* desde `install.sh` sin sacrificar el contrato zero-deps (`011 RF-08`) ni el aislamiento `C1`.
- DX clara si falta Go (o si es `< 1.24.0`), conexión MCP segura e idempotente para OpenCode y Antigravity sin tocar `context7`/`engram`, y comando corto `zmem` con limpieza en `uninstall`.
- Cero dependencias externas nuevas en `install.sh` y en `memory/go.mod`.

**Negativas o restricciones:**
- Si una config del usuario usa `.jsonc` con comentarios/trailing commas o un contenedor no-objeto, `setup-mcp` falla cerrado y entrega el snippet listo para pegar manualmente.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/scripts/install-memory.sh` | Modificado (`MS1` — DX Go `RN-1`, versión `>= 1.24.0`, permisos y alias `zmem` `O4`) |
| `memory/scripts/test_install_memory.sh` | Modificado (`MS1` — tests de Go ausente con gestor simulado/fallback, versión baja y alias `zmem`) |
| `memory/internal/setupmcp/setupmcp.go` | Nuevo (`MS2` — merge JSON seguro, atómico, semánticamente idempotente con backup y fail-closed) |
| `memory/internal/setupmcp/setupmcp_test.go` | Nuevo (`MS2` — tests sociables de preservación `context7`/`engram`, idempotencia, `.jsonc`/no-objeto, `--dry-run`) |
| `memory/cmd/skills-memory/main.go` | Modificado (`MS2` — subcomando `setup-mcp`, `--role human` `exit 2` y `--help`) |
| `memory/cmd/skills-memory/main_test.go` | Modificado (`MS2` — tests CLI de `setup-mcp`) |
| `memory/README.md` | Modificado (`MS2` — documentación de `setup-mcp` y alias `zmem`) |
| `install.sh` | Modificado (`MS3` — `--with-memory`, `--configure-mcp`, `--with-zmem-alias`, prompt post-TUI, `uninstall` `zmem` y degradación `exit 0`) |
| `tests/test_install.sh` | Modificado (`MS3` — cobertura con `go` mock, degradación sin Go, flags inválidos y `uninstall` `zmem`) |
| `README.md` | Modificado (`MS3` — documentación de instalación *opt-in* de memoria y `zmem`) |
| `docs/sprints/014-memoria-portable/016/adr-016-instalacion-opt-in-mcp-y-zmem.md` | Nuevo (inicializado tras aprobación de `PDR-016` `v1`) |

---

## Historial de revisión

- **2026-12-10 — `Arquitecto` (v0)**: propuesta técnica inicial a partir de `pdr-memoria-portable.md` (`v2.3`, `aprobado limpio`), `RN-1`, `014 RF-08`, `O1`–`O4` y el código real de `memory/scripts/install-memory.sh` + `memory/examples/*.json`.
- **2026-12-10 — `Revisor Técnico` (v0)**: `Aprobado con condiciones` (`.minisprints/pdr-016-review.md`, sin `🔴`). Condiciones `I1`–`I4` y observaciones `M1`–`M6`.
- **2026-12-10 — `Arquitecto` (v1)**: integración completa de `I1` (`--dry-run` + `--configure-mcp`), `I2` (`install.sh uninstall` → `--uninstall-alias`), `I3` (`BIN_DIR` compartido + `--bin-path`), `I4` (preservación de valores `RawMessage` + idempotencia semántica + contenedor no-objeto fail-closed) y `M1`–`M6`. Sellado `aprobado`; se abre `ADR-016` y se emite orden `MS1`.
