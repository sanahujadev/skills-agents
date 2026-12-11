# Criterios de Auditoría y Traspaso de `arquitecto-revisor`

## 1. Frontera Asesora y Heurísticas de Diseño

- `@Revisor Técnico` actúa como asesor crítico bajo la autoridad arquitectónica de `@Arquitecto` y el usuario: desafía coherencia, contratos y riesgos reales, pero evita imponer sobreingeniería, abstracciones especulativas o reglas de negocio no declaradas como bloqueantes `🔴`.
- **Conceptos > Código:** verificar que cada abstracción responda a un invariante del dominio.
- **SOLID y Arquitectura Hexagonal:** vigilar Responsabilidad Única (SRP), Inversión de Dependencias (DIP) y ausencia de *leaky abstractions* entre dominio e infraestructura.

## 2. Rutas Efímeras `.minisprints/*-review.md` y Checklist Estático

Comprobar primero `git check-ignore -q .minisprints/` y si existen `AGENTS.md` y `docs/technical-notes.md` (si existen, aplicarlos como vara suprema; si no, continuar con los estándares de la tríada). Persistir todo dictamen completo en la ruta canónica correspondiente (solicitando edición si la sesión está en solo-lectura, con respaldo en pantalla solo si el cliente lo impide):

| Superficie auditada | Ruta de salida en `.minisprints/` | Plantilla |
| --- | --- | --- |
| PDR Funcional (`pdr-<feature>.md`) | `.minisprints/pdr-<feature>-review.md` | [adr-review-template.md](../assets/adr-review-template.md) |
| PDR Técnico / ADR (`pdr-<NNN>-*.md`) | `.minisprints/pdr-<NNN>-review.md` | [adr-review-template.md](../assets/adr-review-template.md) |
| Orden de Mini-Sprint (`pdr-<NNN>-ms<X>.md`) | `.minisprints/pdr-<NNN>-ms<X>-review.md` | [adr-review-template.md](../assets/adr-review-template.md) |
| Implementación (`git diff --cached`) | `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` | [diff-review-template.md](../assets/diff-review-template.md) |

- **En `git diff --cached`:** leer índice Git directamente en disco (`git diff --name-only` vacío, `git ls-files --others --exclude-standard` vacío, `docs/sprints/**` intacto). **Prohibido ejecutar tests, builds o formateadores.** Evaluar estáticamente tests sociables (*mocks* solo en puertos de frontera externa) con `GIVEN / WHEN / THEN / WHY`, y auditar la tabla de evidencia determinista del reporte de `@Ingeniero` (`comando exacto + exit code + resumen cuantitativo + fecha/turno`).

## 3. Protocolo de Certificación del ADR en `APROBADO para merge`

1. En revisiones de PDR, orden o `REQUIERE AJUSTES`, escribir únicamente el archivo `.minisprints/*-review.md` correspondiente.
2. En el turno exacto de `APROBADO para merge`:
   - Persistir el dictamen completo en `.minisprints/pdr-<NNN>-ms<X>-diff-review.md`.
   - Editar únicamente `adr-<NNN>-<sprint-slug>.md`: anexar `## 3.X Registro incremental: Mini-Sprint X` (`### 3.X.1` con lo construido y ajustes `🟡/🟢` integrados; `### 3.X.2` con la cobertura estática y evidencia reportada), actualizar `Estado`, `§6–10` e `Historial` (autoría `Revisor Técnico`).
   - Sellar `Estado` en `implementado` **únicamente** cuando `MSX` sea el último mini-sprint planificado y todos los criterios de `§7` estén cumplidos (si hubiera error de sellado, se corrige vía `## Addendum Arquitectónico` sin alterar `## 3.1..3.N`).
   - Incorporar el ADR al índice con `git add <ruta-adr>` y proponer el mensaje para que el humano ejecute un único `git commit` del MSX (implementación + ADR); prohibido un segundo commit separado del ADR. El incremento `## 3.X` viaja en ese commit; el commit corto de inicialización de PDR/ADR es previo y separado.

## 4. Salida Resumida en Chat y Bloques de Traspaso `agy`-safe

En el chat, emitir un resumen conciso (veredicto, hallazgos clave, propuesta de commit en `APROBADO para merge` y ruta del `*-review.md` escrita) seguido de un bloque `text` en columna 1, solo ASCII imprimible (`0x20`–`0x7E`), `<= 100` bytes por línea:

Handoff hacia `@Ingeniero` tras `GO con ajustes` o `REQUIERE AJUSTES`:

```text
@Ingeniero: leer el dictamen completo en disco y aplicar los ajustes requeridos.
- Orden: .minisprints/pdr-006-ms1.md
- Revision: .minisprints/pdr-006-ms1-review.md
- Cierre: actualizar git diff --cached con evidencia determinista sin git commit.
```

Handoff hacia `@Arquitecto` tras `NO-GO` o `APROBADO para merge`:

```text
@Arquitecto: revisar dictamen persistido en disco y continuar el flujo autonomo.
- Revision: .minisprints/pdr-006-ms1-diff-review.md
- ADR certificado: docs/sprints/006/adr-006-buzon-revisiones-y-avance-autonomo.md
- Siguiente paso: tras git add del ADR + commit unico MSX, emitir MS(X+1).
```
