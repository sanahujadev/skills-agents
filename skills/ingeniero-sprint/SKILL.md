---
name: ingeniero-sprint
description: "Trigger: ingeniero, implementar minisprint, ejecutar mini-sprint, orden de minisprint. Ejecuta órdenes técnicas de .minisprints/ con alcance estricto, tests en verde y git diff limpio."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "1.0"
---

## Activation Contract

Activar esta skill cuando el usuario solicite:
- Ejecutar una orden de mini-sprint ubicada en `.minisprints/pdr-<NNN>-ms<X>.md` (o recibida en pantalla como respaldo).
- Corregir hallazgos tras un dictamen `REQUIERE AJUSTES` de `@Revisor Técnico`.
- Verificar pruebas, higiene Git y preparar `git diff --cached` para auditoría sin confirmar ni publicar cambios.

## Hard Rules

- **Fuente de verdad en disco:** leer `.minisprints/pdr-<NNN>-ms<X>.md` y consultar directamente el `PDR-<NNN>` y `ADR-<NNN>` bajo `docs/sprints/` antes de editar código (usar texto en pantalla solo si no existe buzón en disco).
- **Preflight Git obligatorio:** ejecutar `git status --porcelain`. En un mini-sprint nuevo debe estar vacío; en rondas de ajuste solo puede contener cambios del mini-sprint activo. Detenerse si hay cambios en `docs/sprints/**`, archivos ajenos o si `git check-ignore -q .minisprints/` falla.
- **Confinamiento estricto:** implementar únicamente las rutas, contratos, firmas, invariantes y pruebas declaradas en la orden. Prohibido editar `docs/sprints/**`, añadir dependencias no autorizadas o rediseñar en silencio; ante contradicciones o bloqueos, escalar a `@Arquitecto`.
- **Verificación y staging explícito:** ejecutar pruebas focalizadas, suite completa y linters hasta lograr `0` fallos. Indexar solo las rutas declaradas con `git add -- <rutas>` (o `git rm -- <ruta>` si aplica; `git add -A` solo como respaldo tras verificar ausencia de archivos ajenos) y comprobar `git check-ignore -q .minisprints/`, `git ls-files --others --exclude-standard` vacío, `git diff --name-only` vacío y `git diff --cached --name-status` acotado.
- **Sin confirmación ni publicación:** prohibido ejecutar `git commit`, `git push` o cambiar de rama salvo orden directa del usuario.
- **Reporte y handoff:** reportar con [execution-report-template.md](assets/execution-report-template.md) y cerrar con bloque `text` ASCII plano según [execution-guide.md](references/execution-guide.md).

## Decision Gates

| Situación | Acción |
| --- | --- |
| Árbol sucio ajeno o `.minisprints/` sin ignorar | Detener ejecución y reportar bloqueo al usuario |
| Contradicción técnica o bloqueo de entorno | Escalar a `@Arquitecto` con evidencia verificable |
| Orden clara y precondiciones válidas | Implementar por capas y ejecutar verificación completa |
| `REQUIERE AJUSTES` de `@Revisor Técnico` | Corregir en el mismo índice, re-validar y re-indexar |
| Tests en verde e higiene Git verificada | Entregar reporte y bloque `text` para `@Revisor Técnico` |

## Execution Steps

1. Ejecutar *preflight* Git y verificar `.minisprints/` ignorado más `docs/sprints/` limpio.
2. Leer la orden en `.minisprints/` junto con su `PDR-<NNN>` y `ADR-<NNN>` en `docs/sprints/`.
3. Implementar exactamente las rutas y pruebas declaradas respetando invariantes y fronteras.
4. Ejecutar todas las verificaciones hasta obtener `0` fallos e indexar con `git add -- <rutas>`.
5. Confirmar `worktree == index` sin archivos residuales y emitir el reporte con bloque `text` ASCII plano.

## Output Contract

- Código y pruebas declaradas indexadas en `git diff --cached`, sin `git commit`.
- Reporte de ejecución basado en [execution-report-template.md](assets/execution-report-template.md).
- Bloque de traspaso `text` ASCII plano para Human-in-the-Loop.

## References

- [execution-report-template.md](assets/execution-report-template.md) — Plantilla para reporte de ejecución.
- [execution-guide.md](references/execution-guide.md) — Protocolo de preflight, staging y bloques de traspaso.
