# ADR-016 — Integración *Opt-In* en `install.sh`, DX de Go, Conexión MCP Asistida y Alias `zmem`

| Campo | Valor |
|---|---|
| **ID** | ADR-016 |
| **Título** | Integración *Opt-In* en `install.sh`, DX de Go, Conexión MCP Asistida y Alias `zmem` |
| **Estado** | `en implementación — inicializado; pendiente de MS1` |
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

<!-- Para mini-sprints certificados por @Revisor Técnico, añadir aquí:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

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
| `memory/scripts/install-memory.sh` | Pendiente (`MS1`) — DX Go `RN-1` y alias `zmem` |
| `memory/scripts/test_install_memory.sh` | Pendiente (`MS1`) — tests Go ausente/versión baja/alias `zmem` |
| `memory/internal/setupmcp/setupmcp.go` | Pendiente (`MS2`) — merge JSON seguro para OpenCode/Antigravity |
| `memory/internal/setupmcp/setupmcp_test.go` | Pendiente (`MS2`) — suite sociable `setupmcp` |
| `memory/cmd/skills-memory/main.go` | Pendiente (`MS2`) — subcomando `setup-mcp` (`--role human` `exit 2`) |
| `memory/cmd/skills-memory/main_test.go` | Pendiente (`MS2`) — tests CLI `setup-mcp` |
| `memory/README.md` | Pendiente (`MS2`) — documentación `setup-mcp` y `zmem` |
| `install.sh` | Pendiente (`MS3`) — `--with-memory`, `--configure-mcp`, `--with-zmem-alias`, prompt post-TUI y `uninstall` |
| `tests/test_install.sh` | Pendiente (`MS3`) — tests con `go` mock, degradación y `uninstall` |
| `README.md` | Pendiente (`MS3`) — documentación de instalación *opt-in* |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `install-memory.sh` (`RN-1` + alias `zmem`) y `test_install_memory.sh` verificados en verde.
- [ ] `MS2`: `memory/internal/setupmcp`, `skills-memory --role human setup-mcp`, tests y `memory/README.md` verificados en verde.
- [ ] `MS3`: `install.sh` *opt-in*, `tests/test_install.sh` y `README.md` verificados en verde sin regresiones sobre el flujo por defecto zero-deps.
- [ ] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `memory/scripts/test_install_memory.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `install-memory.sh` (DX Go `RN-1` + alias `zmem` por `$SHELL`) + `test_install_memory.sh` | Pendiente de implementación y registro |
| MS2 | `memory/internal/setupmcp` + CLI `setup-mcp` + tests + `memory/README.md` | Pendiente de implementación y registro |
| MS3 | `install.sh` (`--with-memory`, `--configure-mcp`, `--with-zmem-alias`, post-TUI, `uninstall`) + `tests/test_install.sh` + `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*Pendiente de registro en `MS1`–`MS3` por `@Revisor Técnico`.*

---

## 10. Fuera del incremento actual

- Embeddings / búsqueda vectorial (`Sprint 017` opcional).
- Bootstrap de `remote.conf` e integración `--with-remote` (`docs/roadmap.md` `R-003`).

---

## Historial

- **2026-12-10 — `Arquitecto`**: inicialización de `ADR-016` tras sellar `PDR-016` `v1` (`aprobado`); estado `en implementación`.
