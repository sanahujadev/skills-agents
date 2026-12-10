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

## R-001: Post Sprint 010 — automatización local, notificaciones e identidad evolutiva

- **Estado**: `deferred`
- **Origen**: `docs/sprints/008-workflow-remoto/pdr-workflow-remoto.md` (`v4.3`); cierre de `ADR-010` (`0f6ce52`).
- **Resumen**: disparo periódico desatendido con `systemd --user` timers; aviso ligero al móvil al terminar un turno (p. ej. `ntfy`, sin estado fuera de GitHub); integración de timer+poller en `install.sh`; y, opcional, identidad bot separada (notificaciones nativas + `APPROVE` formal con branch protection).
- **Por qué se difirió**: la iniciativa `008-workflow-remoto` cerró completa y validada (`008`–`010`); `011` es pulido evolutivo/opcional que agrega superficie (unit de `systemd`, servicio externo + secreto, cuenta bot + branch protection) sin un dolor concreto todavía.
- **Disparador para retomar**: fricción real observable, p. ej. “me olvido de correr `--once`” (→ timers) o “me pierdo el aviso de que terminó el turno” (→ `ntfy`). Prioridad sugerida si se retoma: timers solos → notificaciones → `install.sh` → identidad bot.
- **Enlaces**: `docs/sprints/008-workflow-remoto/pdr-workflow-remoto.md`; `docs/sprints/008-workflow-remoto/010/adr-010-arquitecto-remoto-y-multirepo.md` (§10).

## R-002: Memoria MCP estructurada (knowledge graph sobre PDR/ADR/Git)

- **Estado**: `promoted` (`011-memoria-arquitectonica-mcp`, `011`–`013` implementados)
- **Origen**: sesión 2026-12-08 (*grill-me* `zitrojj` ↔ `Arquitecto`).
- **Resumen**: base de datos + MCP para la **capa blanda** que no va a PDR/ADR ni a Git: relaciones cross-repo, invariantes por archivo/módulo, gotchas de entorno/toolchain, contratos entre repos, alternativas descartadas, ideas diferidas e impacto/supersesión de decisiones. Ingesta automática de aristas desde trailers (`Implements: PDR/ADR`, `ADR:`, `Refs`) y almacenamiento tipado con procedencia; *flagship* `impact(node)` / `context_pack(target)`.
- **Por qué se difirió**: promovida a iniciativa formal e implementada en `ADR-011`–`ADR-013`.
- **Disparador para retomar**: N/A (implementada; evolución operativa en `014-memoria-portable`).
- **Enlaces**: `docs/sprints/011-memoria-arquitectonica-mcp/pdr-memoria-arquitectonica-mcp.md`; `docs/sprints/014-memoria-portable/pdr-memoria-portable.md`.

## R-003: Bootstrap de `remote.conf` y oferta *opt-in* `--with-remote` en `install.sh` (`RN-2`)

- **Estado**: `idea`
- **Origen**: auditoría `.minisprints/pdr-memoria-portable-review.md` (`I6` / `RN-2`, 2026-12-10), fuera de alcance de `014-memoria-portable` por pertenecer al ámbito de `008-workflow-remoto`.
- **Resumen**: crear un bootstrap (script o flujo interactivo) para generar y validar `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf` reutilizando el contrato de claves de `remote/lib.sh` (`REMOTE_REPOS` requerido; defaults de timeouts/límites) con soporte `--config <ruta>`; y ofrecer en `install.sh` una bandera `--with-remote` / oferta opcional en TUI con pre-check *fail-fast* no bloqueante de `gh` y `gh auth status` (degradando con aviso claro y `exit 0`, sin autoeditar configuraciones de agentes en silencio).
- **Por qué se difirió**: `008-workflow-remoto` cerró operativamente en `008`–`010` y no debe mezclarse con la iniciativa `014-memoria-portable`.
- **Disparador para retomar**: al desplegar `remote/poller.sh` en una segunda máquina o al detectar fricción recurrente creando `remote.conf` a mano.
- **Enlaces**: `docs/sprints/008-workflow-remoto/pdr-workflow-remoto.md`; `remote/lib.sh`; `remote/poller.sh`.
