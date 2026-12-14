# ADR-016 — Integración *Opt-In* en `install.sh`, DX de Go, Conexión MCP Asistida y Alias `zmem`

| Campo | Valor |
|---|---|
| **ID** | ADR-016 |
| **Título** | Integración *Opt-In* en `install.sh`, DX de Go, Conexión MCP Asistida y Alias `zmem` |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-10 |
| **PDR de origen** | [`pdr-016-instalacion-opt-in-mcp-y-zmem.md`](pdr-016-instalacion-opt-in-mcp-y-zmem.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.3`, `aprobado limpio`); [`../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion-humana.md`](../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion-humana.md) (`C1`, `C5`), sin cambios |

---

## 1. Contexto

El PDR Funcional [`pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.3`, `aprobado limpio`) cierra la iniciativa `014-memoria-portable` con el Sprint `016`: DX de Go en `install-memory.sh` (`RN-1`), conexión MCP asistida e idempotente para OpenCode/Antigravity (`014 RF-08`), alias interactivo `zmem` preservando el aislamiento `C1` fuera de `$PATH`, e integración *opt-in* no bloqueante en `install.sh` respetando el flujo base zero-deps (`011 RF-08`).

---

## 2. Decisión

Se separa limpiamente la automatización Bash de la manipulación JSON en Go (cero `jq`, cero dependencias nuevas en `go.mod` ni en `install.sh`) en 3 mini-sprints:

- **MS1:** `memory/scripts/install-memory.sh` + `memory/scripts/test_install_memory.sh` — DX de Go (`RN-1`: gestores `dnf`/`apt-get`/`pacman`/`zypper`/`apk`/`yum`/`brew` sin `sudo`, `go >= 1.24.0`, permisos, conservación de `error:`/`exit 1`) y gestión de alias interactivo `zmem` (`--install-alias`/`--uninstall-alias`/`--shell-rc` por `$SHELL`, quoting seguro).
- **MS2:** `memory/internal/setupmcp` + `skills-memory --role human setup-mcp` — merge JSON seguro, atómico y semánticamente idempotente para OpenCode (`mcp`) y Antigravity (`mcpServers`), preservando `context7`/`engram`, backup `.bak.<ts>.<4hex>`, fail-closed en `.jsonc`/corrupto/no-objeto y `--dry-run`, más `memory/README.md`.
- **MS3:** `install.sh` + `tests/test_install.sh` + `README.md` — banderas opt-in `--with-memory`, `--configure-mcp`, `--with-zmem-alias`, `BIN_DIR` compartido, manejo `--dry-run` sin binario, prompt post-TUI canónico, limpieza de `zmem` en `uninstall` y degradación no bloqueante (`exit 0`).

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- `install-memory.sh` conserva `--bin-dir`/`--dry-run`/`--help` y añade `--install-alias`/`--uninstall-alias`/`--shell-rc`; `--install-alias`+`--uninstall-alias` → `exit 2`; `--shell-rc` sin valor → `exit 2`; `BIN_DIR` se normaliza a ruta absoluta.
- DX Go (`RN-1`): conserva `error: go is not installed or not in PATH` + `exit 1`; detecta gestor (`dnf`/`apt-get`/`pacman`/`zypper`/`apk`/`yum`/`brew`) sin `sudo` y sugiere comando o `https://go.dev/dl/`; exige `go >= 1.24.0` (leído de `go.mod`, fallback), parsea `X.Y[.Z]` y metadata de build, y rechaza pre-release (`rc`/`beta`/`alpha`); valida permisos `-w` sobre el ancestro existente (`exit 1` real, informativo en `--dry-run`).
- Alias `zmem` (`O4`/`M2`/`I1`): detección por `$SHELL` (`zsh`→`.zshrc`, `bash`→`.bashrc`, `fish`→`config.fish`) u override `--shell-rc`; bloque delimitado idempotente con **función** (`zmem() { '<abs>' "$@" ; }` posix / `function zmem; '<abs>' $argv; end` fish), quoting single-quote-safe para rutas con espacios/apóstrofos; reinstala reemplazando el bloque; `--uninstall-alias` remueve solo el bloque (idempotente, sin Go); `--dry-run` solo previsualiza.
- `--uninstall-alias` se resuelve antes de `need_go`/`check_permissions`, por lo que limpia el alias incluso sin Go.

### 3.1.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS1-016): `bash -n` OK; `./memory/scripts/test_install_memory.sh` **83/83**; suites repo verdes (`validate` 3 skills, `test_validate` 43/43, `test_triad` 40/40, `test_install.sh` 38/38 vía overlay de `script`, `test_remote_poller` 840/840); `cd memory && go test ./...` 8/8 y `go vet` OK.
- Tests sociables: Go ausente con `dnf` simulado (no se ejecuta) y fallback; versión `< 1.24.0` y pre-release; permisos `0555`; alias `bash`/`zsh`/`fish` con `--bin-dir` con espacios (bloque único, contenido previo preservado, `source rc && zmem --help` real); `--dry-run` sin mutar rc/BIN_DIR; `--uninstall-alias` sin Go idempotente; flags contradictorios/`--shell-rc` vacío → `exit 2`.
- `MS2`/`MS3` pendientes; `Estado` permanece `en implementación — MS1 registrado` (sin sellar `implementado`).

---

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- Nuevo paquete `memory/internal/setupmcp`: `Run(Options)` mergea `skills-memory-architect`/`skills-memory-reviewer` en OpenCode (`~/.config/opencode/opencode.json`, contenedor `mcp`) y Antigravity (`~/.gemini/config/mcp_config.json`, contenedor `mcpServers`), preservando claves raíz y entradas ajenas (`context7`, `engram`, …) como `json.RawMessage`; `RenderSnippet`/`Default*Config`/`ResolveBinPath` (default `os.Executable`+`EvalSymlinks`).
- Idempotencia **semántica** (`json.Unmarshal`→`any` + `reflect.DeepEqual`): sin cambios → `unchanged` (0 escritura, 0 backup). `--dry-run` → `would_update`; config ausente → `skipped_missing` + snippet (no la crea).
- `fail-closed`: root `null`/array/no-objeto, `.jsonc`/comentarios/truncado y contenedor `null`/array/string → `error_invalid_json`/`error_invalid_container`, sin escribir ni backup, con snippet; `Run` devuelve reporte + error → `exit 1`.
- Escritura: backup `<cfg>.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` `0600` (crypto/rand, `O_EXCL`) + `os.CreateTemp(Dir(cfg))`/`Sync`/`Close`/`Rename` atómico preservando permisos, solo con cambios.
- CLI: `setup-mcp` en `runWithContext` **antes de `store.Open`** (no abre ni crea SQLite; funciona en máquina nueva), `--role human` obligatorio (`exit 2`), `--client`/`--opencode-config`/`--antigravity-config`/`--bin-path`/`--dry-run`/`--json`; `ErrInvalidClient`→`exit 2`; reporte JSON/legible y una sola línea de `stderr` en error.

### 3.2.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS2-016): `go test ./internal/setupmcp/...` 8 tests + 7 subtests PASS; `go test ./cmd/skills-memory/...` 11 tests; `go test ./...` 9/9; `go vet` OK; `-race` setupmcp+cmd OK; suites repo verdes (`test_install.sh` 38/38 vía overlay de `script`, `test_install_memory.sh` 83/83, `test_remote_poller` 840/840).
- Tests sociables sobre archivos reales (`t.TempDir()`): preservación `context7`/`engram` + claves raíz, backup (patrón/modo/contenido), idempotencia semántica (incl. campos extra), `--dry-run`, `skipped_missing`, fail-closed (`root null`, array, `.jsonc`, truncado, `container null/array/string`), esquema Antigravity, `--client` inválido, `ResolveBinPath`/snippet; CLI guards (`exit 2`) y `--json` end-to-end sin DB.
- `MS3` pendiente; `Estado` permanece `en implementación — MS1–MS2 registrados` (sin sellar `implementado`).

---

## 3.3 Registro incremental: Mini-Sprint 3

### 3.3.1 Detalles técnicos y contratos implementados en MS3
- `install.sh` gana los flags opt-in `--with-memory`, `--configure-mcp`, `--with-zmem-alias` (globals a `0`; `--configure-mcp`/`--with-zmem-alias` sin `--with-memory` → `exit 2`); `usage()` actualizado. Flujo por defecto zero-deps intacto.
- `run_optional_memory_install`: `MEMORY_BIN_DIR="${BIN_DIR:-…/skills-agents-memory/bin}"`, invoca `memory/scripts/install-memory.sh --bin-dir …` (+`--dry-run`/`--install-alias`); cualquier fallo → `[WARN]` a `stderr` y retorno `0` (degradación no bloqueante). Con `--configure-mcp`: `<bin> --role human setup-mcp --bin-path <bin>` (real), `--dry-run` si el binario existe, o `[DRY-RUN]` + plantillas si no. Se invoca en `cmd_install` (final y exit de `--dry-run`) solo con `WITH_MEMORY==1`.
- Prompt post-TUI canónico en `main()` tras `cmd_install`: condición `OPT_TUI==1 && OPT_DRY_RUN==0 && OPT_YES==0 && WITH_MEMORY==0`; `ask_yes` con `read -r || ans=""` (EOF/vacío = `N`); encadena memoria → MCP → alias y llama `run_optional_memory_install`.
- `cleanup_zmem_alias` (idempotente, propaga `--dry-run`, `|| [WARN]` no bloqueante) se ejecuta en `cmd_uninstall` **antes** del early-return “Nothing to uninstall”, en el return de `--dry-run` y al final del camino normal.
- `README.md` documenta flags, `BIN_DIR`, reconexión `setup-mcp`, `--dry-run`, alias `zmem`, `memory/` en layout y `memory/scripts/test_install_memory.sh` + `go test` en validación.

### 3.3.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS3-016): `bash -n install.sh && bash -n tests/test_install.sh` OK; `./tests/test_install.sh` **44/44** (38 previos + 6 nuevos, vía overlay de `script`); `test_validate_skills` 43/43; `test_triad` 40/40; `test_remote_poller` 840/840; `test_install_memory` 83/83; `go test ./...` 9/9; `go vet` OK.
- Tests sociables: flags requieren `--with-memory` (`exit 2`) y no hay prompt en no-TUI; degradación sin Go (`exit 0` + aviso + skills sanas); éxito con `go` mock (stub en `BIN_DIR`, `setup-mcp --bin-path` invocado, bloque `zmem` en `.bashrc`); `--dry-run` sin binario (preview + plantillas, sin build/rc); `uninstall` limpia `zmem` antes del early-return preservando contenido; prompt PTY real (EOF canónico) degrada a `0`.
- `MS3` es el último mini-sprint de `Sprint 016` y cierra la base de `014-memoria-portable`: `§7` completo al cerrar; `ADR-016` sellado `implementado`.

---

## 4. Motivo y alternativas descartadas

- **Merge JSON en Bash (`sed`/`awk`):** descartado por fragilidad y riesgo de corromper `opencode.json`/`mcp_config.json`; `encoding/json` en Go es determinista, atómico y zero-deps.
- **Symlink `zmem` en `~/.local/bin/`:** descartado (`I2`) por romper el aislamiento `C1` fuera de `$PATH`.
- **Autoedición silenciosa de configs MCP:** descartada por seguridad; exige `--configure-mcp` o confirmación explícita post-TUI.

---

## 5. Consecuencias

**Positivas:**
- Instalación *opt-in* completa desde `install.sh` manteniendo el 100% del contrato zero-deps por defecto y el aislamiento `C1`.
- Merge MCP seguro con backup y degradación clara en entornos sin Go.

**Restricciones y riesgos:**
- Configs `.jsonc` con comentarios/trailing commas o contenedores no-objeto requieren pegado manual usando el snippet impreso por `setup-mcp`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/scripts/install-memory.sh` | Modificado (`MS1` registrado) — DX Go `RN-1` y alias `zmem` |
| `memory/scripts/test_install_memory.sh` | Modificado (`MS1` registrado) — tests Go ausente/versión baja/alias `zmem` |
| `memory/internal/setupmcp/setupmcp.go` | Nuevo (`MS2` registrado) — merge JSON seguro para OpenCode/Antigravity |
| `memory/internal/setupmcp/setupmcp_test.go` | Nuevo (`MS2` registrado) — suite sociable `setupmcp` |
| `memory/cmd/skills-memory/main.go` | Modificado (`MS2` registrado) — subcomando `setup-mcp` antes de `store.Open` (`--role human` `exit 2`) |
| `memory/cmd/skills-memory/main_test.go` | Modificado (`MS2` registrado) — tests CLI `setup-mcp` |
| `memory/README.md` | Modificado (`MS2` registrado) — documentación `setup-mcp` y `zmem` |
| `install.sh` | Modificado (`MS3` registrado) — `--with-memory`, `--configure-mcp`, `--with-zmem-alias`, prompt post-TUI y `uninstall` |
| `tests/test_install.sh` | Modificado (`MS3` registrado) — tests con `go` mock, degradación y `uninstall` |
| `README.md` | Modificado (`MS3` registrado) — documentación de instalación *opt-in* |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `install-memory.sh` (`RN-1` + alias `zmem`) y `test_install_memory.sh` verificados en verde — registrado en `## 3.1`.
- [x] `MS2`: `memory/internal/setupmcp`, `skills-memory --role human setup-mcp`, tests y `memory/README.md` verificados en verde — registrado en `## 3.2`.
- [x] `MS3`: `install.sh` *opt-in*, `tests/test_install.sh` y `README.md` verificados en verde sin regresiones sobre el flujo por defecto zero-deps — registrado en `## 3.3`.
- [x] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `memory/scripts/test_install_memory.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde (`MS1`+`MS2`+`MS3`; `test_install.sh` 44/44 vía overlay de `script`).

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `install-memory.sh` (DX Go `RN-1` + alias `zmem` por `$SHELL`) + `test_install_memory.sh` | Código revisado; registrado en ADR (`MS1`) |
| MS2 | `memory/internal/setupmcp` + CLI `setup-mcp` + tests + `memory/README.md` | Código revisado; registrado en ADR (`MS2`) |
| MS3 | `install.sh` (`--with-memory`, `--configure-mcp`, `--with-zmem-alias`, post-TUI, `uninstall`) + `tests/test_install.sh` + `README.md` | Código revisado; registrado en ADR (`MS3`) |

---

## 9. Features resueltos en este incremento

`Sprint 016` completa la instalación *opt-in* y cierra la base de `014-memoria-portable`: `install.sh` ofrece `--with-memory`/`--configure-mcp`/`--with-zmem-alias` con `BIN_DIR` compartido y pre-checks fail-fast no bloqueantes (degradación `exit 0` sin Go/build/setup-mcp), prompt post-TUI canónico (EOF→`N`) tras instalación real, y `uninstall` limpia el bloque `zmem` (incluso en el early-return). El binario `skills-memory` sigue fuera de `$PATH` (`C1`), la conexión MCP es segura/atómica/idempotente con backup (`setup-mcp`), y el flujo por defecto sigue 100% Bash zero-deps (`011 RF-08`).

---

## 10. Fuera del incremento actual

- Embeddings / búsqueda vectorial (`Sprint 017` opcional).
- Bootstrap de `remote.conf` e integración `--with-remote` (`docs/roadmap.md` `R-003`).

---

## Historial

- **2026-12-10 — `Arquitecto`**: inicialización de `ADR-016` tras sellar `PDR-016` `v1` (`aprobado`); estado `en implementación`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (`install-memory.sh`, `test_install_memory.sh`); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–9` e `Historial`. Evidencia: `bash -n` OK, `test_install_memory.sh` 83/83, suites repo verdes, `go test ./...` 8/8. I1 (alias como función spaces-safe) y M1–M6 integrados. `MS2`/`MS3` pendientes; sin sellar `implementado`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS2` tras `APROBADO para merge` en `git diff --cached` (`setupmcp.go`/`setupmcp_test.go`, `main.go`/`main_test.go`, `memory/README.md`); anexado `## 3.2`, actualizados `Estado` (`en implementación — MS1–MS2 registrados`), `§6–9` e `Historial`. Evidencia: setupmcp 8 tests+7 subtests, CLI 11 tests, `go test ./...` 9/9, `go vet`/`-race` OK, suites repo verdes. `setup-mcp` antes de `store.Open`; fail-closed root/contenedor `null` integrado (M1–M6). `MS3` pendiente; sin sellar `implementado`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS3` tras `APROBADO para merge` en `git diff --cached` (`install.sh`, `tests/test_install.sh`, `README.md`); anexado `## 3.3`, `§6–9` e `Historial` actualizados y `Estado` sellado `implementado` (último mini-sprint de `Sprint 016` y cierre de la base `014-memoria-portable`, `§7` completo). Evidencia: `bash -n` OK, `test_install.sh` 44/44 (38+6), `test_install_memory` 83/83, triad/validate/remote verdes, `go test ./...` 9/9. I1 (`OPT_TUI/OPT_DRY_RUN/OPT_YES`+`WITH_MEMORY`) e I2 (`cleanup_zmem_alias` antes del early-return) integrados; prompt post-TUI EOF→`N` y degradación `exit 0` verificados.

---

## Addendum Arquitectónico

- **[2026-12-14] `Arquitecto` — Corrección post-cierre (`ISSUE-004`).** `setup-mcp` fallaba cerrado (`error_invalid_json`) cuando el `~/.gemini/config/mcp_config.json` de Antigravity existía **vacío (0 bytes)** —estado típico de una instalación nueva—, de modo que las entradas MCP no se configuraban (OpenCode sí, por tener un objeto válido). Se ajusta `memory/internal/setupmcp/setupmcp.go`: un archivo **vacío/whitespace** se trata como objeto raíz `{}` y se inicializa+mergea (con backup `.bak.<ts>.<4hex>`), mientras que el *fail-closed* se mantiene para `.jsonc`/comentarios, `null`, arrays y JSON corrupto (`trimmed[0] != '{'`). Test nuevo `TestRunEmptyConfigInitializes` (vacío → `updated` + backup + segunda corrida `unchanged`); `TestRunFailClosed` sigue cubriendo `.jsonc`/`null`/array/truncado. No se altera `## 3.1–3.3`; `Estado` permanece `implementado` (amplía el caso “sin config”, no cambia el contrato).
  - Archivos: `memory/internal/setupmcp/setupmcp.go`, `memory/internal/setupmcp/setupmcp_test.go`.
  - Verificación: `cd memory && CGO_ENABLED=0 go test ./...` (9/9) + `go vet ./...` OK (2026-12-14).

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*
