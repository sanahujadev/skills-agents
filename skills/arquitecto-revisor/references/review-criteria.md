# Criterios de Auditoría y Traspaso de `arquitecto-revisor`

## 1. Heurísticas de Diseño

- **Conceptos > Código:** verificar que cada abstracción responda a un invariante del dominio y no a sobre-ingeniería.
- **Evitar abstracciones prematuras:** cuestionar interfaces o genéricos innecesarios cuando una función pura o tipo concreto resuelve el caso con menor acoplamiento.
- **Extensibilidad pragmática:** asegurar que los contratos actuales no bloqueen la evolución prevista sin adelantar complejidad especulativa.
- **SOLID y Arquitectura Hexagonal:** vigilar Responsabilidad Única (SRP), Inversión de Dependencias (DIP) y ausencia de *leaky abstractions* entre dominio e infraestructura.

## 2. Checklist Empírico por Superficie

1. **PDR Funcional (`pdr-<feature>.md`):**
   - Usar [adr-review-template.md](../assets/adr-review-template.md).
   - Confirmar identidad, métrica norte, alcance/fuera de alcance, riesgos, *kill criterion* y mapa de sprints consistente con `docs/sprints/`.
2. **PDR Técnico y ADR (`pdr-<NNN>-*.md`, `adr-<NNN>-*.md`):**
   - Usar [adr-review-template.md](../assets/adr-review-template.md).
   - Validar firmas, tipos, idempotencia, manejo de errores tipados y trazabilidad 1 a 1 entre PDR, ADR y mini-sprints.
3. **Orden de Mini-Sprint (`.minisprints/pdr-<NNN>-ms<X>.md`):**
   - Usar [adr-review-template.md](../assets/adr-review-template.md) con veredicto `GO` / `GO con ajustes` / `NO-GO`.
   - Verificar precondiciones Git (`docs/sprints/` limpio, `.minisprints/` ignorado), alcance acotado de archivos y ausencia de falsos positivos en aserciones (p. ej. `bash -n` por archivo, banderas explícitas de fallo en bucles y distinción `rc=0/1/2` en `grep`).
4. **Implementación (`git diff --cached`):**
   - Usar [diff-review-template.md](../assets/diff-review-template.md).
   - Leer `git diff --cached` real desde disco, ejecutar tests/linters aplicables y comprobar: `git diff --name-only` vacío (`worktree == index`), `git ls-files --others --exclude-standard` vacío y cero cambios no autorizados en `docs/sprints/**`.

## 3. Bloques de Traspaso `agy`-safe

Todo bloque de traspaso debe abrirse con ```` ```text ```` en columna 1, usar solo ASCII imprimible (`0x20`–`0x7E`), sin sangría inicial ni líneas mayores a 100 bytes, y referenciar la superficie auditada (`docs/sprints/`, `.minisprints/` o `git diff --cached`).

Handoff hacia `@Ingeniero` ante `REQUIERE AJUSTES` o `NO-GO`:

```text
@Ingeniero: resolver los hallazgos bloqueantes antes de continuar.
- Superficie: git diff --cached / .minisprints/pdr-002-ms1.md
- Accion: corregir puntos criticos, re-ejecutar tests y actualizar staging con git add -- ...
- Criterio: worktree igual al indice (git diff vacio) y sin archivos untracked.
```

Handoff hacia `@Arquitecto` tras `APROBADO para merge`:

```text
@Arquitecto: diff aprobado en git diff --cached para cierre incremental.
- Siguiente paso: registrar el incremento en docs/sprints/002/adr-002-workflow-triada-agentes.md.
- Commit: usar la propuesta Conventional Commits sin Co-Authored-By.
```
