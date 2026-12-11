# Roadmap — Ideas No Aprobadas

> **Documento vivo y no normativo.** Captura ideas, sprints diferidos y propuestas que **no** fueron aprobadas, para no contaminar los PDR/ADR sellados. Un PDR/ADR cerrado no se toca: si una idea nace de él, se registra acá con su origen.

## Leyenda de estado

- `idea` — capturada, sin decisión.
- `deferred` — evaluada y pospuesta a propósito (con disparador para retomarla).
- `rejected` — evaluada y descartada (con motivo).
- `promoted` — aprobada y movida a un PDR/sprint (se deja el puntero).

## Cómo registrar una idea

Cada entrada usa `## R-<NNN>: <título corto>` con: **Estado**, **Origen**, **Resumen**, **Por qué se difirió / descartó**, **Disparador para retomar** y **Enlaces**.

---

## R-001: Post Sprint 010 — notificaciones e identidad evolutiva *(timers promovidos → `017-remote-ergonomia`)*

- **Estado**: `deferred` *(parte de timers `systemd --user` + `install.sh` promovida a `017-remote-ergonomia` `017`–`018`; resto diferido)*
- **Origen**: `docs/sprints/008-workflow-remoto/pdr-workflow-remoto.md` (`v4.3`); cierre de `ADR-010` (`0f6ce52`).
- **Resumen**: ~~disparo periódico desatendido con `systemd --user` timers e integración en `install.sh`~~ (promovido a `017-remote-ergonomia`); permanecen diferidos el aviso ligero al móvil al terminar un turno (p. ej. `ntfy`, sin estado fuera de GitHub) y, opcional, la identidad bot separada (notificaciones nativas + `APPROVE` formal con branch protection).
- **Por qué se difirió**: la automatización por timers (`zpoller`) pasó a `017-remote-ergonomia`; notificaciones externas e identidad bot siguen sin un dolor concreto que justifique servicio externo/secreto o cuenta bot.
- **Disparador para retomar**: fricción real observable (“me pierdo el aviso de que terminó el turno” → `ntfy`; necesidad de `APPROVE` formal → identidad bot).
- **Enlaces**: `docs/sprints/008-workflow-remoto/pdr-workflow-remoto.md`; `docs/sprints/017-remote-ergonomia/pdr-remote-ergonomia.md`.

## R-002: Memoria MCP estructurada (knowledge graph sobre PDR/ADR/Git)

- **Estado**: `promoted` (`011-memoria-arquitectonica-mcp`, `011`–`013` implementados)
- **Origen**: sesión 2026-12-08 (*grill-me* `zitrojj` ↔ `Arquitecto`).
- **Resumen**: base de datos + MCP para la **capa blanda** que no va a PDR/ADR ni a Git: relaciones cross-repo, invariantes por archivo/módulo, gotchas de entorno/toolchain, contratos entre repos, alternativas descartadas, ideas diferidas e impacto/supersesión de decisiones. Ingesta automática de aristas desde trailers (`Implements: PDR/ADR`, `ADR:`, `Refs`) y almacenamiento tipado con procedencia; *flagship* `impact(node)` / `context_pack(target)`.
- **Por qué se difirió**: promovida a iniciativa formal e implementada en `ADR-011`–`ADR-013`.
- **Disparador para retomar**: N/A (implementada; evolución operativa en `014-memoria-portable`).
- **Enlaces**: `docs/sprints/011-memoria-arquitectonica-mcp/pdr-memoria-arquitectonica-mcp.md`; `docs/sprints/014-memoria-portable/pdr-memoria-portable.md`.

## R-003: Bootstrap de `remote.conf` y oferta *opt-in* `--with-remote` en `install.sh` (`RN-2`)

- **Estado**: `promoted` (`017-remote-ergonomia`, Sprints `017`–`018`)
- **Origen**: auditoría `.minisprints/pdr-memoria-portable-review.md` (`I6` / `RN-2`, 2026-12-10), fuera de alcance de `014-memoria-portable` por pertenecer al ámbito de `008-workflow-remoto`.
- **Resumen**: crear un bootstrap guiado (`zpoller config`) para generar y validar `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf` reutilizando el contrato de claves de `remote/lib.sh` (`REMOTE_REPOS` requerido; defaults de timeouts/límites) con soporte `--config <ruta>`; y ofrecer en `install.sh` una bandera `--with-remote` / oferta opcional post-TUI con pre-check *fail-fast* no bloqueante de `gh` y `gh auth status` (degradando con aviso claro y `exit 0`, sin autoeditar configuraciones de agentes en silencio).
- **Por qué se difirió**: promovida a iniciativa formal `017-remote-ergonomia` junto con la fachada `zpoller` sobre `systemd --user` + `journald`.
- **Disparador para retomar**: N/A (promovida a `Sprints 017`–`018`).
- **Enlaces**: `docs/sprints/017-remote-ergonomia/pdr-remote-ergonomia.md`; `remote/lib.sh`; `remote/poller.sh`.
