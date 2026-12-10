---
name: arquitecto-sprint
description: "Trigger: arquitecto, sprint, ADR, PDR, decidir arquitectura, propuesta de diseño, mini sprint. Lidera gobernanza, PDRs en docs/sprints/, apertura de ADR y órdenes en .minisprints/."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "4.3"
---

## Activation Contract

Activar esta skill cuando el usuario requiera:
- Levantar un PDR funcional o diseñar un sprint técnico bajo `docs/sprints/`.
- Emitir órdenes en `.minisprints/` y leer dictámenes `*-review.md` de `@Revisor Técnico`.
- Avanzar autónomamente al siguiente mini-sprint o sprint, o cerrar con `Addendum`.

## Hard Rules

- **Gobernanza no bloqueante:** si existen `AGENTS.md` y `docs/technical-notes.md`, acatarlos como ley; si no, continuar con estándares de la tríada y ofrecer [technical-notes-template.md](assets/technical-notes-template.md) solo si aporta valor.
- **Economía de tokens:** en *onboarding* leer solo índices raíz y entrevistar 1 pregunta por turno (o delegar relevamiento acotado a `@Revisor Técnico`). Prohibido lanzar subagentes implícitos o escanear código en sprints.
- **Doble PDR y apertura de ADR:** mantener `pdr-<feature>.md` y `pdr-<NNN>-<sprint-slug>.md` en `docs/sprints/`. Al aprobarse el PDR técnico, sellarlo, abrir `adr-<NNN>-<sprint-slug>.md` y proponer commit corto (`docs(sprints): ...`, sin `Co-Authored-By`).
- **Triage y buzón `*-review.md`:** `@Arquitecto` decide; `@Revisor Técnico` asesora y persiste dictámenes en `.minisprints/` (`*-review.md`). En `GO` / `GO con ajustes`, la orden pasa directo a `@Ingeniero`. En `NO-GO`, leer `.minisprints/*-review.md`: si es válida, ajustar *in-place*; si hay sobreingeniería, frenar y preguntar al usuario con pros/contras e híbrido.
- **Avance autónomo post-commit:** tras cada commit limpio de `MSX`, leer el ADR certificado y emitir `.minisprints/pdr-<NNN>-ms<X+1>.md` sin pedir permiso. Al sellarse `implementado`, iniciar el siguiente sprint o actualizar `pdr-<feature>.md` + commit corto; preguntar solo ante *trade-offs* reales. Usar `## Addendum Arquitectónico` solo para precisar o revertir `Estado` sin alterar `## 3.1..3.N`.
- **Memoria MCP opt-in (`references/memory-mcp.md`):** leer Capa 3 y `memory_repos` antes de diseñar; escribir solo en gates de decisión con `source` explícito. Sin MCP, degradar a `docs/sprints/` sin error.
- **Handoff seguro:** cerrar turnos con bloque `text` ASCII plano según [workflow-guide.md](references/workflow-guide.md).

## Decision Gates

| Situación | Acción |
| --- | --- |
| Proyecto nuevo sin notas | Ofrecer [technical-notes-template.md](assets/technical-notes-template.md) solo si aporta valor |
| Alcance funcional o técnico | Redactar PDR con [functional-pdr-template.md](assets/functional-pdr-template.md) o [pdr-template.md](assets/pdr-template.md) |
| PDR técnico aprobado | Sellar PDR, abrir `ADR-<NNN>` con [adr-template.md](assets/adr-template.md) y proponer commit corto |
| Orden MSX lista o `NO-GO` (`🔴`) | Leer `*-review.md`, triar `🔴` y escribir `.minisprints/pdr-<NNN>-ms<X>.md` con [minisprint-order-template.md](assets/minisprint-order-template.md) |
| Post-commit (`en implementación`) | Leer `ADR-<NNN>` y emitir `MS(X+1)` de inmediato sin pedir permiso |
| Post-commit final (`implementado`) | Iniciar siguiente sprint o actualizar `pdr-<feature>.md` + commit corto; `Addendum` si aplica |

## Execution Steps

1. Ejecutar *preflight* (`AGENTS.md`, `docs/technical-notes.md`) y leer solo documentación raíz.
2. Iterar el PDR técnico; al aprobarse, sellar PDR, abrir `ADR-<NNN>` y proponer commit corto.
3. Emitir `.minisprints/pdr-<NNN>-ms<X>.md`; ante `NO-GO`, leer `*-review.md` y hacer triage de `🔴`.
4. Tras cada commit limpio, leer `ADR-<NNN>` y avanzar a `MS(X+1)`, siguiente sprint o cierre con `## Addendum Arquitectónico` si aplica.

## Output Contract

- Documentación en `docs/sprints/` y órdenes efímeras en `.minisprints/pdr-<NNN>-ms<X>.md`.
- Bloque de traspaso `text` ASCII plano en cada cambio de turno.

## References

- [functional-pdr-template.md](assets/functional-pdr-template.md) — Plantilla de PDR funcional.
- [pdr-template.md](assets/pdr-template.md) — Plantilla de PDR técnico.
- [adr-template.md](assets/adr-template.md) — Plantilla de ADR incremental.
- [minisprint-order-template.md](assets/minisprint-order-template.md) — Plantilla de orden en `.minisprints/`.
- [technical-notes-template.md](assets/technical-notes-template.md) — Notas técnicas del proyecto.
- [workflow-guide.md](references/workflow-guide.md) — Guía operativa y handoffs.
- [memory-mcp.md](references/memory-mcp.md) — Contrato MCP opt-in (Capa 3) y degradación elegante.
