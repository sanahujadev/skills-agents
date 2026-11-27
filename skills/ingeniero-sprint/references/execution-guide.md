# Guía Operativa de `ingeniero-sprint`

## 1. Preflight Git, Gobernanza Condicional y Líneas Rojas

1. Ejecutar `git status --porcelain`: vacío al iniciar un MS nuevo; acotado al MS en curso en rondas de ajuste.
2. Confirmar `.minisprints/` ignorado con `git check-ignore -q .minisprints/`.
3. Comprobar si existen `AGENTS.md` y `docs/technical-notes.md`:
   - Si existen, acatar sus wrappers, convenciones y **líneas rojas de ejecución prohibida** (p. ej. suites E2E no idempotentes, índices o versionado SemVer humano).
   - Si no existen, operar sin fallar bajo los estándares de la tríada.

## 2. Entrada Dual desde `.minisprints/*-review.md` y Filtro `🟡/🟢`

- Leer directamente desde disco:
  - `.minisprints/pdr-<NNN>-ms<X>.md` (orden técnica).
  - `.minisprints/pdr-<NNN>-ms<X>-review.md` cuando el dictamen previo sea `GO con ajustes`.
  - `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` cuando se atienda un `REQUIERE AJUSTES`.
  - Usar texto en pantalla únicamente como respaldo si los archivos `*-review.md` no existieran en disco.
- **Prohibiciones de escritura:** jamás sobrescribir órdenes `ms<X>.md`, archivos `*-review.md` ni `docs/sprints/**`.
- **Ajustes no decisionales (aplicar directo):** aclaraciones de verificación, nombres locales, validaciones de borde o formato dentro de los archivos del MS.
- **Ajustes decisionales (escalar a `@Arquitecto`):** cualquier cambio que altere alcance, contratos públicos, fronteras de módulo, reglas de `PDR-<NNN>` o `docs/technical-notes.md`.

## 3. TDD Sociable y Estructura `GIVEN / WHEN / THEN / WHY`

- Salvo otra indicación en `docs/technical-notes.md`, diseñar tests unitarios sociables que ejerciten varios artefactos reales colaborando entre sí, restringiendo *mocks* exclusivamente a puertos de frontera externa.
- Incluir en cada test los cuatro comentarios de intención en orden exacto:
  - `GIVEN` (contexto/precondición)
  - `WHEN` (acción ejecutada)
  - `THEN` (resultado esperado)
  - `WHY` (invariante o riesgo que protege el caso)

## 4. Staging Preventivo, Evidencia Determinista y Handoffs `agy`-safe

- Indexar solo rutas declaradas con `git add -- <rutas>` (sin `git commit` ni `git push`) y verificar `git diff --name-only` vacío más `git ls-files --others --exclude-standard` vacío.
- Completar [execution-report-template.md](../assets/execution-report-template.md) registrando comando exacto, exit code, resumen cuantitativo y fecha/turno para que `@Revisor Técnico` audite sin correr tests.

Handoff hacia `@Revisor Técnico` al entregar el incremento en `git diff --cached`:

```text
@Revisor Tecnico: auditar git diff --cached del incremento completado.
- Orden: .minisprints/pdr-006-ms1.md
- Salida esperada: persistir dictamen en .minisprints/pdr-006-ms1-diff-review.md.
- Estado: checks en verde con evidencia determinista y worktree igual al indice.
```

Handoff hacia `@Arquitecto` ante bloqueo o ajuste decisional:

```text
@Arquitecto: ejecucion detenida por bloqueo o ajuste decisional en observacion.
- Orden: .minisprints/pdr-006-ms1.md
- Revision: .minisprints/pdr-006-ms1-review.md
- Referencia: docs/sprints/006/pdr-006-buzon-revisiones-y-avance-autonomo.md
```
