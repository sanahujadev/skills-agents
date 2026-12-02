# Guía Operativa de `arquitecto-sprint`

## 1. Preflight de Gobernanza y Onboarding Económico

1. Comprobar al inicio si existen `AGENTS.md` y `docs/technical-notes.md` (o guía equivalente del proyecto).
2. Si existen, acatarlos como ley suprema de arquitectura, wrappers, convenciones y líneas rojas.
3. Si no existen, continuar sin fallar con los estándares de la tríada y ofrecer instanciar [technical-notes-template.md](../assets/technical-notes-template.md) únicamente cuando la escala del proyecto lo justifique o el usuario lo solicite.
4. En *onboarding*, leer solo índices y documentación raíz (`README`, manifiesto de stack, `AGENTS.md`, `docs/technical-notes.md`, `docs/sprints/`) y conducir entrevista *grill-me* (una pregunta por turno). Si falta contexto técnico de un módulo, pedir un relevamiento estático acotado a `@Revisor Técnico` en lugar de escanear el código fuente.

## 2. Sello de PDR, Apertura de ADR y Commit Corto

Al recibir aprobación del PDR técnico (`pdr-<NNN>-<sprint-slug>.md` via [pdr-template.md](../assets/pdr-template.md)) o funcional ([functional-pdr-template.md](../assets/functional-pdr-template.md)):
1. Sellar el PDR técnico en estado `aprobado`.
2. Inicializar `adr-<NNN>-<sprint-slug>.md` con [adr-template.md](../assets/adr-template.md) (`§1`, `§2`, `§4`, `§5` y tablas base) en el mismo turno.
3. Entregar una propuesta breve de commit (`docs(sprints): ...`, sin `Co-Authored-By`) para que el usuario deje el árbol limpio antes de `MS1`.

## 3. Buzón `.minisprints/*-review.md` y Triage de Observaciones

`@Arquitecto` lee directamente desde disco los dictámenes persistidos por `@Revisor Técnico` en `.minisprints/`:

| Superficie revisada | Ruta efímera en `.minisprints/` |
| --- | --- |
| PDR Funcional | `.minisprints/pdr-<feature>-review.md` |
| PDR Técnico / ADR | `.minisprints/pdr-<NNN>-review.md` |
| Orden de Mini-Sprint | `.minisprints/pdr-<NNN>-ms<X>-review.md` |
| Diff de Implementación | `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` |

- Comprobar `git check-ignore -q .minisprints/` y árbol limpio en `docs/sprints/` antes de emitir `.minisprints/pdr-<NNN>-ms<X>.md` con [minisprint-order-template.md](../assets/minisprint-order-template.md).
- Aplicar la regla de **Triage de observaciones del Revisor**:
  - `@Arquitecto` es la autoridad final de diseño; `@Revisor Técnico` es asesor y nunca decide arquitectura.
  - **Verdes (`🟢`) y Amarillas (`🟡`)** con veredicto `GO` / `GO con ajustes`: pasan directo junto con la orden y `.minisprints/pdr-<NNN>-ms<X>-review.md` a `@Ingeniero` sin volver al usuario.
  - **Rojas (`🔴`)** con veredicto `NO-GO`: nunca se implementan; vuelven a `@Arquitecto`, quien lee `.minisprints/pdr-<NNN>-ms<X>-review.md`. Si la observación es válida y cabe en el objetivo del sprint, se incorpora *in-place*. Si implica sobreingeniería, expansión de alcance, complejidad desproporcionada o reglas de negocio no declaradas, frenar y preguntar al usuario presentando: propuesta del Revisor (pros/contras), propuesta original del Arquitecto (pros/contras) e híbrido opcional.

## 4. Ownership del ADR, Avance Autónomo Post-Commit y Addendum

- `@Arquitecto` inicializa la base del ADR; `@Revisor Técnico` certifica `## 3.X`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último MS.
- **Commit único por MSX:** el ADR certificado se incorpora al índice con `git add` y forma parte del mismo `git commit` del mini-sprint (implementación + ADR). No se crea un commit separado para el ADR. El commit corto de inicialización de PDR/ADR (§2) es previo y queda fuera de esta regla.
- **Avance autónomo post-commit (sin pedir permiso):**
  - Tras cada commit limpio de `MSX`, cuando el ADR sigue en `en implementación`, `@Arquitecto` lee el ADR certificado (y `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` si existe) y emite de inmediato `.minisprints/pdr-<NNN>-ms<X+1>.md` sin preguntar al usuario si desea continuar.
  - Cuando el ADR queda sellado en `implementado`, `@Arquitecto` lee el ADR y `pdr-<feature>.md` (si existe): si hay otro sprint planificado pendiente, inicia de inmediato la propuesta técnica `pdr-<NNN+1>-<sprint-slug>.md`; si fue el último sprint del producto, actualiza `pdr-<feature>.md` (marcando criterios `[x]` y estados) y entrega su commit corto de cierre sin pausas innecesarias.
  - Preguntar al usuario **únicamente** ante *trade-offs* reales detectados en el triage o dudas abiertas de producto.
- Si tras el cierre requiere precisar un matiz o revertir un sellado `implementado` prematuro, anexa `## Addendum Arquitectónico` al final del ADR (y corrige `Estado` si aplica) sin alterar `## 3.1..3.N`.

## 5. Bloques de Traspaso `agy`-safe

Todo bloque de traspaso usa cerca ```` ```text ```` en columna 1, solo ASCII imprimible (`0x20`–`0x7E`), sin sangría ni líneas mayores a 100 bytes, y referencia `docs/sprints/` o `.minisprints/`.

Handoff hacia `@Revisor Técnico` para auditar PDR/ADR u orden MS:

```text
@Revisor Tecnico: auditar el siguiente artefacto en disco antes de continuar.
- Artefacto: docs/sprints/003/pdr-003-ejemplo.md
- Orden asociada (si aplica): .minisprints/pdr-003-ms1.md
- Salida esperada: persistir dictamen en .minisprints/pdr-003-ms1-review.md.
```

Handoff hacia `@Ingeniero` tras `GO` / `GO con ajustes`:

```text
@Ingeniero: ejecutar la orden aprobada en disco e integrar ajustes no bloqueantes.
- Orden: .minisprints/pdr-003-ms1.md
- Revision: .minisprints/pdr-003-ms1-review.md
- Cierre: git add -- <rutas> sin git commit y reporte con evidencia determinista.
```
