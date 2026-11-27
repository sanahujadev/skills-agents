# Criterios de Auditoría y Traspaso de `arquitecto-revisor`

## 1. Frontera Asesora y Heurísticas de Diseño

- `@Revisor Técnico` actúa como asesor crítico bajo la autoridad arquitectónica de `@Arquitecto` y el usuario: desafía coherencia, contratos y riesgos reales, pero evita imponer sobreingeniería, abstracciones especulativas o reglas de negocio no declaradas como bloqueantes `🔴`.
- **Conceptos > Código:** verificar que cada abstracción responda a un invariante del dominio.
- **SOLID y Arquitectura Hexagonal:** vigilar Responsabilidad Única (SRP), Inversión de Dependencias (DIP) y ausencia de *leaky abstractions* entre dominio e infraestructura.

## 2. Checklist Estático por Superficie (Sin Ejecutar Tests ni Builds)

Comprobar primero si existen `AGENTS.md` y `docs/technical-notes.md`: si existen, aplicarlos como vara suprema; si no, continuar con los estándares de la tríada.

1. **PDR Funcional (`pdr-<feature>.md`):** usar [adr-review-template.md](../assets/adr-review-template.md); verificar identidad, métrica norte, alcance/fuera de alcance, *kill criterion* y mapa de sprints bajo `docs/sprints/`.
2. **PDR Técnico y ADR (`pdr-<NNN>-*.md`, `adr-<NNN>-*.md`):** usar [adr-review-template.md](../assets/adr-review-template.md); validar firmas, tipos, idempotencia, errores tipados y trazabilidad 1 a 1.
3. **Orden de Mini-Sprint (`.minisprints/pdr-<NNN>-ms<X>.md`):** usar [adr-review-template.md](../assets/adr-review-template.md) (`GO` / `GO con ajustes` / `NO-GO`); auditar precondiciones Git, alcance confinado y gates sin falsos positivos.
4. **Implementación (`git diff --cached`):** usar [diff-review-template.md](../assets/diff-review-template.md):
   - Leer `git diff --cached` e índice Git directamente en disco (`git diff --name-only` vacío, `git ls-files --others --exclude-standard` vacío, `docs/sprints/**` intacto).
   - **Prohibido ejecutar tests, builds o formateadores.** Evaluar estáticamente que los tests sean sociables (*mocks* solo en puertos de frontera externa) con comentarios `GIVEN / WHEN / THEN / WHY`, y auditar la tabla de evidencia determinista del reporte de `@Ingeniero` (`comando exacto + exit code + resumen cuantitativo + fecha/turno`). Si falta evidencia, devolver `REQUIERE AJUSTES` solicitando su ejecución.

## 3. Protocolo de Certificación del ADR en `APROBADO para merge`

1. En revisiones de PDR, orden o `REQUIERE AJUSTES`, no editar ningún archivo.
2. En el turno exacto de `APROBADO para merge`:
   - Si el entorno está en modo solo-lectura (`Plan`), pedir explícitamente al usuario habilitar la edición en ese turno.
   - Editar únicamente `adr-<NNN>-<sprint-slug>.md`: anexar `## 3.X Registro incremental: Mini-Sprint X` (`### 3.X.1` con lo construido y ajustes `🟡/🟢` integrados; `### 3.X.2` con la cobertura estática y evidencia reportada), actualizar `Estado`, `§6–10` e `Historial` (autoría `Revisor Técnico`).
   - Sellar `Estado` en `implementado` **únicamente** cuando `MSX` sea el último mini-sprint planificado y todos los criterios de `§7` estén cumplidos (si hubiera error de sellado, se corrige vía `## Addendum Arquitectónico` sin alterar `## 3.1..3.N`).
   - Recordar `git add <ruta-adr>` antes de ejecutar `git commit`.

## 4. Bloques de Traspaso `agy`-safe

Todo bloque `text` abre en columna 1, usa solo ASCII imprimible (`0x20`–`0x7E`), sin sangría ni líneas mayores a 100 bytes, y referencia `docs/sprints/`, `.minisprints/` o `git diff --cached`.

Handoff hacia `@Ingeniero` tras `REQUIERE AJUSTES` o `NO-GO`:

```text
@Ingeniero: resolver los hallazgos bloqueantes antes de continuar.
- Superficie: git diff --cached / .minisprints/pdr-003-ms2.md
- Accion: corregir puntos criticos, re-ejecutar checks y actualizar staging con git add -- ...
- Criterio: worktree igual al indice y tabla de evidencia determinista completa.
```

Handoff hacia `@Arquitecto` tras `APROBADO para merge` y certificación del ADR:

```text
@Arquitecto: diff aprobado y ADR certificado en disco para continuar o cerrar.
- ADR certificado: docs/sprints/003/adr-003-gobernanza-flujo-triada.md
- Siguiente paso: usuario hace git add del ADR + commit y pasa el turno para MS(X+1) o cierre.
```
