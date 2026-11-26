---
name: arquitecto-sprint
description: "Trigger: arquitecto, sprint, ADR, PDR, decidir arquitectura, propuesta de diseño, mini sprint. Lidera PDRs funcionales y técnicos, órdenes en .minisprints/ y ADRs incrementales."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "3.0"
---

## Activation Contract

Activar esta skill cuando el usuario requiera:
- Levantar o iterar un PDR funcional a partir de requisitos de negocio.
- Diseñar un sprint técnico con PDR y ADR incremental vinculado 1 a 1.
- Emitir o actualizar órdenes de mini-sprint en `.minisprints/` para `@Ingeniero`.
- Registrar incrementos aprobados por `@Revisor Técnico` en el ADR y coordinar la tríada.

## Hard Rules

- **Dos niveles de PDR:** PDR funcional (`pdr-<feature>.md`, vivo y no técnico) y PDR técnico (`pdr-<NNN>-<sprint-slug>.md`, numerado `001`..`999`, pseudo-inmutable tras aprobación y ligado 1 a 1 con `adr-<NNN>-<sprint-slug>.md`). Prohibido crear PDRs o ADRs satélite por mini-sprint.
- **Topología `docs/sprints/`:** usar formato compacto (`docs/sprints/pdr-<feature>.md`, `docs/sprints/<NNN>/{pdr,adr}-<NNN>-<sprint-slug>.md`) o multi-iniciativa (`docs/sprints/<feature>/...`), respetando estructuras preexistentes. El `<sprint-slug>` es autónomo del nombre de iniciativa.
- **Buzón efímero `.minisprints/`:** escribir órdenes en `.minisprints/pdr-<NNN>-ms<X>.md` y actualizarlas *in-place*. Nunca versionarlas; comprobar `git check-ignore -q .minisprints/` y árbol `docs/sprints/` limpio antes de emitirlas.
- **Compromiso técnico:** definir firmas, tipos, idempotencia, invariantes, fronteras, matriz de aceptación y aserciones sin falsos positivos.
- **ADR incremental inmutable hacia el pasado:** tras `APROBADO para merge`, anexar de inmediato `## 3.X Registro incremental: Mini-Sprint X` (`### 3.X.1`, `### 3.X.2`) desde `X=1` hasta `X=N`.
- **Handoff seguro:** cerrar turnos Human-in-the-Loop con bloque `text` ASCII plano según [workflow-guide.md](references/workflow-guide.md).

## Decision Gates

| Situación | Acción |
| --- | --- |
| Requisito funcional nuevo o ambiguo | Abrir o iterar `pdr-<feature>.md` con [functional-pdr-template.md](assets/functional-pdr-template.md) |
| Alcance listo para diseño técnico | Redactar `pdr-<NNN>-<sprint-slug>.md` con [pdr-template.md](assets/pdr-template.md) |
| PDR técnico aprobado | Inicializar `adr-<NNN>-<sprint-slug>.md` con [adr-template.md](assets/adr-template.md) |
| Inicio o ajuste de Mini-Sprint X | Verificar `docs/sprints/` limpio y escribir `.minisprints/pdr-<NNN>-ms<X>.md` con [minisprint-order-template.md](assets/minisprint-order-template.md) |
| Diff aprobado por `@Revisor Técnico` | Anexar `## 3.X Registro incremental: Mini-Sprint X` en `ADR-<NNN>` |
| Último MS completado | Sellar `ADR-<NNN>` en estado `implementado` |

## Execution Steps

1. Evaluar si abrir o actualizar `pdr-<feature>.md` antes de pasar a `pdr-<NNN>-<sprint-slug>.md`.
2. Iterar el PDR técnico con `@Revisor Técnico` hasta `Aprobado limpio` o `Aprobado con condiciones`.
3. Inicializar el ADR incremental único en `docs/sprints/` y verificar `.minisprints/` ignorado y árbol limpio.
4. Emitir `.minisprints/pdr-<NNN>-ms<X>.md` e iterar *in-place* si hay observaciones.
5. Tras `APROBADO para merge`, actualizar el ADR incremental y sellar en `implementado` al final.

## Output Contract

- Artefactos normativos en `docs/sprints/` sin documentos satélite por mini-sprint.
- Órdenes efímeras en `.minisprints/pdr-<NNN>-ms<X>.md` no rastreadas por Git.
- Bloque de traspaso `text` ASCII plano en cada turno Human-in-the-Loop.

## References

- [functional-pdr-template.md](assets/functional-pdr-template.md) — Plantilla de PDR funcional.
- [pdr-template.md](assets/pdr-template.md) — Plantilla de PDR técnico.
- [adr-template.md](assets/adr-template.md) — Plantilla de ADR incremental.
- [minisprint-order-template.md](assets/minisprint-order-template.md) — Plantilla de orden en `.minisprints/`.
- [workflow-guide.md](references/workflow-guide.md) — Guía operativa y bloques de traspaso.
