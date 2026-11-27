---
name: ingeniero-sprint
description: "Trigger: ingeniero, implementar minisprint, ejecutar mini-sprint, orden de minisprint. Ejecuta órdenes de .minisprints/ bajo gobernanza del proyecto, TDD sociable y git diff limpio."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "2.1"
---

## Activation Contract

Activar esta skill cuando el usuario solicite:
- Ejecutar una orden en `.minisprints/pdr-<NNN>-ms<X>.md` junto con `.minisprints/*-review.md`.
- Corregir hallazgos tras `REQUIERE AJUSTES` leyendo `.minisprints/pdr-<NNN>-ms<X>-diff-review.md`.
- Preparar `git diff --cached` con evidencia determinista sin confirmar ni publicar cambios.

## Hard Rules

- **Preflight Git y gobernanza condicional:** verificar `git status --porcelain` (vacío en MS nuevo; solo cambios del MS activo en ajustes) y `git check-ignore -q .minisprints/`. Si existen `AGENTS.md` y `docs/technical-notes.md`, acatar sus wrappers, convenciones y líneas rojas de ejecución prohibida; si no, continuar con los estándares de la tríada.
- **Entrada dual y buzón `*-review.md`:** leer `.minisprints/pdr-<NNN>-ms<X>.md`, `docs/sprints/` y directamente desde disco `.minisprints/pdr-<NNN>-ms<X>-review.md` (en `GO con ajustes`) o `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` (en `REQUIERE AJUSTES`), usando pantalla solo como respaldo si no existieran. Integrar directo ajustes `🟡`/`🟢` no decisionales; si alguno altera alcance, contratos o notas técnicas, escalar a `@Arquitecto`. Prohibido sobrescribir órdenes `ms<X>.md`, archivos `*-review.md` o `docs/sprints/**`.
- **TDD sociable y comentarios obligatorios:** salvo disposición distinta en `docs/technical-notes.md`, escribir tests unitarios sociables ejercitando artefactos reales colaborando entre sí (con *mocks* solo en puertos de frontera externa) e incluir en cada test los comentarios en orden exacto: `GIVEN`, `WHEN`, `THEN`, `WHY`.
- **Verificación real, staging explícito y sin commit:** correr tests y formateadores permitidos hasta `0` fallos, indexar solo las rutas declaradas con `git add -- <rutas>` (jamás `git commit` ni `git push`), comprobar `worktree == index` y `0` *untracked*.
- **Reporte determinista y handoff:** documentar evidencia exacta en [execution-report-template.md](assets/execution-report-template.md) y cerrar con bloque `text` ASCII plano según [execution-guide.md](references/execution-guide.md).

## Decision Gates

| Situación | Acción |
| --- | --- |
| Árbol sucio ajeno o `.minisprints/` sin ignorar | Detener ejecución y reportar bloqueo |
| Ajuste `🟡`/`🟢` no decisional en `*-review.md` | Integrar directo y reportar en cierre |
| Ajuste decisional o contradicción de contrato | Escalar a `@Arquitecto` sin improvisar |
| Línea roja en `AGENTS.md` / `technical-notes.md` | No ejecutar comando vetado y documentar |
| Checks verdes e higiene Git limpia | Emitir reporte determinista y bloque `text` |

## Execution Steps

1. Ejecutar *preflight* Git y comprobar `AGENTS.md` y `docs/technical-notes.md`.
2. Leer la orden en `.minisprints/`, el `*-review.md` en disco y `docs/sprints/`.
3. Implementar rutas declaradas con tests sociables `GIVEN` / `WHEN` / `THEN` / `WHY`.
4. Correr suites/linters permitidos hasta `0` fallos y ejecutar `git add -- <rutas>`.
5. Verificar `worktree == index`, emitir reporte determinista y entregar bloque `text` ASCII plano.

## Output Contract

- Rutas declaradas indexadas en `git diff --cached`, sin `git commit`.
- Reporte con evidencia determinista según [execution-report-template.md](assets/execution-report-template.md).
- Bloque de traspaso `text` ASCII plano para Human-in-the-Loop.

## References

- [execution-report-template.md](assets/execution-report-template.md) — Plantilla de reporte con evidencia determinista.
- [execution-guide.md](references/execution-guide.md) — Protocolo de gobernanza, lectura `*-review.md`, TDD sociable y handoffs.
