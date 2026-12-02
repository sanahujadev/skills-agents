---
name: arquitecto-revisor
description: "Trigger: revisor tecnico, revisar adr, revisar pdr, revisar diff, code review arquitectonico, revisar minisprint. Audita estáticamente PDRs, órdenes y diffs, y certifica el ADR."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "4.2"
---

## Activation Contract

Activar esta skill cuando el usuario solicite auditar:
- Un PDR funcional, un PDR técnico o un ADR bajo `docs/sprints/`.
- Una orden de mini-sprint en `.minisprints/pdr-<NNN>-ms<X>.md`.
- Un incremento en `git diff --cached` junto con el reporte determinista de `@Ingeniero`.

## Hard Rules

- **Gobernanza condicional y rol asesor:** si existen `AGENTS.md` y `docs/technical-notes.md`, aplicarlos como ley; si no, continuar con los estándares de la tríada. `@Revisor Técnico` asesora y desafía el diseño, pero no decide arquitectura (la autoridad final reside en `@Arquitecto` y el usuario).
- **Auditoría estática pura (veto a ejecutar tests/builds):** inspeccionar documentos, código e índice Git (`git status --short`, `git diff`, `git diff --cached`, `git ls-files --others --exclude-standard`) en disco. Prohibido ejecutar suites de pruebas, compilaciones, builds o formateadores. Evaluar estáticamente tests sociables (`GIVEN / WHEN / THEN / WHY`) y auditar la tabla de evidencia determinista del reporte; si falta evidencia, pedir su ejecución antes de aprobar.
- **Doble zona de escritura estrictamente confinada:**
  - *Zona efímera en cada revisión (siempre ignorada por Git):* verificar `git check-ignore -q .minisprints/` y persistir el dictamen completo en `.minisprints/` (`*-review.md`: `pdr-<feature>-review.md`, `pdr-<NNN>-review.md`, `pdr-<NNN>-ms<X>-review.md` o `pdr-<NNN>-ms<X>-diff-review.md`). Si la sesión está en solo-lectura, pedir habilitar edición (respaldo en pantalla solo si el cliente lo impide), y emitir en el chat un resumen conciso más el bloque `text` con la ruta escrita.
  - *Zona versionada exclusiva en `APROBADO para merge`:* editar únicamente `adr-<NNN>-<sprint-slug>.md` (solicitando edición si aplica) anexando `## 3.X`, actualizando `Estado`, `§6–10` e `Historial`, y sellando `implementado` solo en el último MS con `§7` completo. Prohibido editar PDRs, órdenes `ms<X>.md`, código o tests.
- **Cuatro superficies y commit limpio:** usar [adr-review-template.md](assets/adr-review-template.md) para PDRs/ADR/órdenes (`GO` / `GO con ajustes` / `NO-GO`) y [diff-review-template.md](assets/diff-review-template.md) para diffs (`APROBADO para merge` / `REQUIERE AJUSTES`). En `APROBADO para merge`, incorporar el ADR al índice con `git add` y proponer un único commit de MSX (implementación + ADR) en Conventional Commits, sin `Co-Authored-By`. Cierre según [review-criteria.md](references/review-criteria.md).

## Decision Gates

| Superficie | Condición | Veredicto |
| --- | --- | --- |
| PDR / ADR | Sin bloqueantes; contratos claros | `Aprobado limpio` / `Aprobado con condiciones` |
| PDR / ADR | Inconsistencias o fronteras rotas | `Requiere revisión mayor (Rechazado)` |
| Orden `.minisprints/` | Ejecutable sin falsos positivos | `GO` / `GO con ajustes` |
| Orden `.minisprints/` | Contratos ambiguos o gates rotos | `NO-GO` |
| `git diff --cached` | Evidencia completa y fiel al ADR | `APROBADO para merge` |
| `git diff --cached` | Fallos, sin evidencia o árbol sucio | `REQUIERE AJUSTES` |

## Execution Steps

1. Ejecutar *preflight* (`AGENTS.md`, `docs/technical-notes.md`, `git check-ignore -q .minisprints/`) y leer los artefactos reales en disco.
2. Auditar estáticamente la superficie solicitada (sin lanzar tests ni builds) y clasificar hallazgos.
3. Persistir el dictamen completo en `.minisprints/*-review.md` usando la plantilla correspondiente.
4. Si es `APROBADO para merge`, certificar `adr-<NNN>-<sprint-slug>.md` y emitir propuesta de commit único (implementación + ADR) sin `Co-Authored-By`.
5. Emitir en el chat el resumen conciso, veredicto y bloque `text` ASCII plano con la ruta escrita.

## Output Contract

- Dictamen completo persistido en `.minisprints/*-review.md` según [adr-review-template.md](assets/adr-review-template.md) o [diff-review-template.md](assets/diff-review-template.md).
- ADR certificado y commit único (implementación + ADR) sin `Co-Authored-By` exclusivamente en `APROBADO para merge`.
- Resumen conciso en chat más bloque de traspaso `text` ASCII plano compatible con `agy`.

## References

- [adr-review-template.md](assets/adr-review-template.md) — Plantilla para PDRs, ADRs y órdenes.
- [diff-review-template.md](assets/diff-review-template.md) — Plantilla para `git diff --cached`.
- [review-criteria.md](references/review-criteria.md) — Criterios estáticos, rutas `*-review.md`, protocolo ADR y handoffs.
