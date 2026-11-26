---
name: arquitecto-revisor
description: "Trigger: revisor tecnico, revisar adr, revisar pdr, revisar diff, code review arquitectonico, revisar minisprint. Audita PDRs, ADRs, órdenes de mini-sprint y git diffs."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "3.0"
---

## Activation Contract

Activar esta skill cuando el usuario solicite auditar:
- Un PDR funcional (`pdr-<feature>.md`), un PDR técnico (`pdr-<NNN>-*.md`) o un ADR (`adr-<NNN>-*.md`).
- Una orden de mini-sprint en `.minisprints/pdr-<NNN>-ms<X>.md`.
- Un cambio de código en `git diff --cached` y su árbol de trabajo antes del commit.

## Hard Rules

- **Lectura empírica en disco:** leer documentos (`docs/sprints/`, `.minisprints/`) e índice Git (`git status --short`, `git diff`, `git diff --cached`, `git ls-files --others --exclude-standard`) directamente del repositorio. Prohibido confiar en extractos pegados en chat o aceptar afirmaciones sin verificarlas en el entorno real.
- **Cuatro superficies auditables y veredictos estrictos:**
  1. PDR Funcional: identidad, alcance, invariantes, riesgos, *kill criterion* y mapa de sprints (`Aprobado limpio` / `Aprobado con condiciones` / `Requiere revisión mayor (Rechazado)`).
  2. PDR Técnico y ADR: contratos, SOLID, arquitectura hexagonal, idempotencia y trazabilidad con [adr-review-template.md](assets/adr-review-template.md).
  3. Orden de Mini-Sprint: firmas exactas, confinamiento de archivos, precondición Git y ausencia de falsos positivos en aserciones (`GO` / `GO con ajustes` / `NO-GO`).
  4. Implementación (`git diff --cached`): fidelidad a PDR/ADR/orden, ejecución real de tests y linters, coincidencia entre árbol de trabajo e índice (`git diff` vacío), cero archivos *untracked* residuales y cero cambios en `docs/sprints/**` con [diff-review-template.md](assets/diff-review-template.md) (`APROBADO para merge` / `REQUIERE AJUSTES`).
- **Propuesta de commit condicional y limpia:** emitir mensaje Conventional Commits exhaustivo (cuerpo técnico, bloque `Tests:` y `Implements: PDR-<NNN> / ADR-<NNN> Mini-Sprint <X>`) **únicamente** si el veredicto es `APROBADO para merge`; omitirla por completo en `REQUIERE AJUSTES`. Prohibido incluir `Co-Authored-By` o cualquier atribución de IA.
- **Criterios y handoff:** aplicar las heurísticas y bloques `text` ASCII planos de [review-criteria.md](references/review-criteria.md).

## Decision Gates

| Superficie | Condición | Veredicto |
| --- | --- | --- |
| PDR Funcional / Técnico / ADR | Sin bloqueantes; contratos claros | `Aprobado limpio` / `Aprobado con condiciones` |
| PDR Funcional / Técnico / ADR | Inconsistencias o fronteras rotas | `Requiere revisión mayor (Rechazado)` |
| Orden `.minisprints/` | Ejecutable y sin falsos positivos | `GO` / `GO con ajustes` |
| Orden `.minisprints/` | Contratos ambiguos o gates inválidos | `NO-GO` |
| `git diff --cached` | Tests verdes, árbol limpio, fiel al ADR | `APROBADO para merge` |
| `git diff --cached` | Fallos, *untracked* o `worktree != index` | `REQUIERE AJUSTES` |

## Execution Steps

1. Identificar la superficie solicitada y leer los artefactos reales en disco (`docs/sprints/`, `.minisprints/` o `git diff --cached`).
2. Ejecutar empíricamente las comprobaciones, tests o comandos necesarios para validar cada afirmación técnica.
3. Estructurar el hallazgo por severidad (`Crítico`, `Importante`, `Menor`) usando la plantilla correspondiente.
4. Emitir el veredicto formal y, solo si es `APROBADO para merge`, adjuntar la propuesta de commit sin `Co-Authored-By`.
5. Cerrar con un bloque `text` ASCII plano cuando corresponda devolver el turno Human-in-the-Loop.

## Output Contract

- Dictamen estructurado según [adr-review-template.md](assets/adr-review-template.md) o [diff-review-template.md](assets/diff-review-template.md).
- Propuesta de commit presente exclusivamente ante `APROBADO para merge`.
- Bloque de traspaso `text` ASCII plano compatible con `agy`.

## References

- [adr-review-template.md](assets/adr-review-template.md) — Plantilla para revisión de PDRs, ADRs y órdenes.
- [diff-review-template.md](assets/diff-review-template.md) — Plantilla para revisión de `git diff --cached`.
- [review-criteria.md](references/review-criteria.md) — Heurísticas, checklist empírico y bloques de traspaso.
