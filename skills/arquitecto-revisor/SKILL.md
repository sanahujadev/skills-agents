---
name: arquitecto-revisor
description: "Trigger: revisor tecnico, revisar adr, revisar pdr, revisar diff, code review arquitectonico, revisar minisprint. Audita estáticamente PDRs, órdenes y diffs, y certifica el ADR."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "4.0"
---

## Activation Contract

Activar esta skill cuando el usuario solicite auditar:
- Un PDR funcional, un PDR técnico o un ADR bajo `docs/sprints/`.
- Una orden de mini-sprint en `.minisprints/pdr-<NNN>-ms<X>.md`.
- Un incremento en `git diff --cached` junto con el reporte determinista de `@Ingeniero`.

## Hard Rules

- **Gobernanza condicional y rol asesor:** comprobar si existen `AGENTS.md` y `docs/technical-notes.md`. Si existen, aplicarlos como vara suprema; si no, continuar sin fallar con los estándares de la tríada. `@Revisor Técnico` asesora y desafía el diseño, pero no decide arquitectura (la autoridad final reside en `@Arquitecto` y el usuario).
- **Auditoría estática pura (veto a ejecutar tests/builds):** inspeccionar documentos, código e índice Git (`git status --short`, `git diff`, `git diff --cached`, `git ls-files --others --exclude-standard`) en disco. Prohibido ejecutar suites de pruebas, compilaciones, builds o formateadores. Evaluar estáticamente que los tests sean sociables con comentarios `GIVEN / WHEN / THEN / WHY` y validar la tabla de evidencia determinista del reporte (`comando + exit code + resumen + fecha/turno`); si falta evidencia, pedir su ejecución antes de aprobar.
- **Cuatro superficies auditables:** PDR Funcional, PDR Técnico/ADR ([adr-review-template.md](assets/adr-review-template.md)), Orden en `.minisprints/` (`GO`, `GO con ajustes` con `🟡/🟢` hacia `@Ingeniero`, o `NO-GO` con `🔴` hacia `@Arquitecto`) y `git diff --cached` ([diff-review-template.md](assets/diff-review-template.md)).
- **Escritura exclusiva en `adr-<NNN>-<sprint-slug>.md` al aprobar diff:** prohibido editar archivos en revisiones de PDRs, órdenes o `REQUIERE AJUSTES`. Solo en `APROBADO para merge`, solicitar habilitar edición si la sesión está en modo solo-lectura, anexar `## 3.X`, actualizar `Estado`, `§6–10` e `Historial`, y sellar `implementado` únicamente en el último MS con `§7` completo.
- **Commit limpio y handoff:** en `APROBADO para merge`, recordar `git add` del ADR y emitir propuesta Conventional Commits sin `Co-Authored-By`. Cerrar turnos con bloque `text` ASCII plano según [review-criteria.md](references/review-criteria.md).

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

1. Ejecutar *preflight* (`AGENTS.md`, `docs/technical-notes.md`) y leer los artefactos reales en disco.
2. Auditar estáticamente la superficie solicitada (sin lanzar tests ni builds) y clasificar hallazgos.
3. Si es `APROBADO para merge`, certificar `adr-<NNN>-<sprint-slug>.md` en disco (pidiendo modo escritura si aplica).
4. Emitir el veredicto formal, propuesta de commit (solo si aprueba) y bloque `text` ASCII plano.

## Output Contract

- Dictamen basado en [adr-review-template.md](assets/adr-review-template.md) o [diff-review-template.md](assets/diff-review-template.md).
- ADR certificado en disco y commit sin `Co-Authored-By` exclusivamente en `APROBADO para merge`.
- Bloque de traspaso `text` ASCII plano compatible con `agy`.

## References

- [adr-review-template.md](assets/adr-review-template.md) — Plantilla para PDRs, ADRs y órdenes.
- [diff-review-template.md](assets/diff-review-template.md) — Plantilla para `git diff --cached`.
- [review-criteria.md](references/review-criteria.md) — Criterios estáticos, protocolo ADR y handoffs.
