# ADR-018 — Integración *Opt-In* `--with-remote` en `install.sh` y Función Interactiva `zpoller`

| Campo | Valor |
|---|---|
| **ID** | ADR-018 |
| **Título** | Integración *Opt-In* `--with-remote` en `install.sh` y Función Interactiva `zpoller` |
| **Estado** | `en implementación — inicializado; pendiente de MS1` |
| **Fecha** | 2026-12-11 |
| **PDR de origen** | [`pdr-018-install-with-remote-y-zpoller-alias.md`](pdr-018-install-with-remote-y-zpoller-alias.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2.1`, `aprobado limpio`); [`../017/adr-017-zpoller-tui-y-systemd-user.md`](../017/adr-017-zpoller-tui-y-systemd-user.md) (`remote/zpoller.sh`); [`../../014-memoria-portable/016/adr-016-instalacion-opt-in-mcp-y-zmem.md`](../../014-memoria-portable/016/adr-016-instalacion-opt-in-mcp-y-zmem.md) (simetría `--with-memory`/`zmem`), sin cambios |

---

## 1. Contexto

El PDR Funcional [`pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2.1`, `aprobado limpio`) cierra la iniciativa `017-remote-ergonomia` con el `Sprint 018`: incorporar la función interactiva `zpoller` por `$SHELL` ligada a `<repo>/remote/zpoller.sh` y la integración *opt-in* no bloqueante (`--with-remote`, `--with-zpoller-alias`, prompt post-TUI canónico y limpieza en `uninstall`) en `install.sh`, preservando intacto el contrato zero-deps por defecto (`011 RF-08`).

---

## 2. Decisión

Se mantiene la simetría probada en `ADR-016` delegando la edición del shell rc en `remote/zpoller.sh alias` y dejando en `install.sh` únicamente el hook *opt-in* no bloqueante:

- **MS1:** subcomando `alias --install | --uninstall [--shell-rc <path>] [--dry-run]` en `remote/zpoller.sh` (bloque `# >>> skills-agents zpoller >>>`, ruta absoluta `<REPO_ROOT>/remote/zpoller.sh`, quoting spaces-safe en `bash`/`zsh`/`fish`, idempotente y sin requerir `gh`/`systemd`) + tests en `tests/test_zpoller.sh`.
- **MS2:** integración *opt-in* en `install.sh` (`--with-remote`, `--with-zpoller-alias`, call sites en `cmd_install` y `--dry-run`, instalación del alias independiente de `gh`, validación/oferta única de `zpoller config`, prompt post-TUI memoria→remoto, `cleanup_zpoller_alias` en `cmd_uninstall` preservando `remote.conf`/units y degradación `exit 0`) + tests con `MOCK_BIN` en `tests/test_install.sh` + actualización de `README.md`.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

<!-- Para mini-sprints certificados por @Revisor Técnico, añadir aquí:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

- **Duplicar la lógica de bloques delimitados de shell rc dentro de `install.sh`:** descartada en favor de `remote/zpoller.sh alias`, manteniendo `install.sh` liviano y simétrico a `ADR-016`.
- **Inventar `remote.conf` en modo no interactivo:** descartada (`I2`); se valida si existe o se informa `zpoller config` si falta.

---

## 5. Consecuencias

**Positivas:**
- Paridad completa entre `--with-memory` (`zmem`) y `--with-remote` (`zpoller`) en `install.sh`, 100% zero-deps por defecto.
- Limpieza automática del bloque `zpoller` en `uninstall` sin tocar `remote.conf` ni units `systemd --user`.

**Restricciones y riesgos:**
- La función `zpoller` apunta a la ruta absoluta del clon local `<repo>/remote/zpoller.sh`; si se mueve el clon, se re-ejecuta `remote/zpoller.sh alias --install`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/zpoller.sh` | Pendiente (`MS1`) — subcomando `alias --install/--uninstall` |
| `tests/test_zpoller.sh` | Pendiente (`MS1`) — tests de `alias` (`bash`/`zsh`/`fish`, espacios, `--dry-run`, idempotencia) |
| `install.sh` | Pendiente (`MS2`) — `--with-remote`, `--with-zpoller-alias`, prompt post-TUI y `cleanup_zpoller_alias` |
| `tests/test_install.sh` | Pendiente (`MS2`) — tests con `MOCK_BIN` (`gh`/`systemctl`), degradación y `uninstall` |
| `README.md` | Pendiente (`MS2`) — documentación de `--with-remote`, `--with-zpoller-alias` y `zpoller` |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `remote/zpoller.sh alias` y tests en `tests/test_zpoller.sh` verificados en verde.
- [ ] `MS2`: `install.sh` *opt-in*, `tests/test_install.sh` y `README.md` verificados en verde sin regresiones sobre el flujo por defecto zero-deps.
- [ ] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `test_zpoller.sh`, `memory/scripts/test_install_memory.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Subcomando `alias` (`--install`/`--uninstall`/`--shell-rc`/`--dry-run`) en `remote/zpoller.sh` + `tests/test_zpoller.sh` | Pendiente de implementación y registro |
| MS2 | `install.sh` (`--with-remote`, `--with-zpoller-alias`, prompt post-TUI, `cleanup_zpoller_alias`) + `tests/test_install.sh` + `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*Pendiente de registro en `MS1`–`MS2` por `@Revisor Técnico`.*

---

## 10. Fuera del incremento actual

- Notificaciones push (`ntfy`) e identidad bot separada (`docs/roadmap.md` `R-001`).
- Embeddings locales opcionales (`Sprint 019` opcional en `014-memoria-portable`).

---

## Historial

- **2026-12-11 — `Arquitecto`**: inicialización de `ADR-018` tras sellar `PDR-018` `v1` (`aprobado`, `O1`–`O4` integrados); estado `en implementación`.
