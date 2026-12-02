# 📋 Code Review: [Fase/Feature] — [Título del Cambio]

> Archivo efímero local (no versionar en Git): `.minisprints/<superficie>-diff-review.md`

**Veredicto:** [⚠️ **REQUIERE AJUSTES** / ✅ **APROBADO para merge**]

[Breve introducción de diagnóstico. Contexto general del cambio, su correspondencia con el ADR activo y alineación general].

---

## 🚨 Problemas Críticos (deben arreglarse antes del merge)

### 1️⃣ **[Título del problema crítico]**
* **Problema:** [Descripción detallada de la violación de reglas del ADR, bug de concurrencia, fuga de abstracción o error lógico].
```[lenguaje]
// ❌ Antes / Código con error
```
* **Fix:** [Explicación de la solución propuesta].
```[lenguaje]
// ✅ Después / Código corregido
```
* **Aplica a:** `[archivo]`

---

## ⚠️ Problemas Importantes (deberían arreglarse)

### 2️⃣ **[Título del problema importante]**
* **Problema:** [Deuda técnica no deseada, falta de modularidad, tests débiles, etc.].
* **Fix:** [Solución recomendada].
```[lenguaje]
// ✅ Solución propuesta
```
* **Aplica a:** `[archivo]`

---

## ✅ Lo que está BIEN

| Aspecto | Evaluación |
|---------|-----------|
| **[Aspecto analizado]** | ✅ [Por qué es correcto y se alinea con el PDR/ADR] |
| **Gobernanza (`AGENTS.md` / `technical-notes.md`)** | ✅ [Cumplimiento verificado o no aplicable si el repositorio no los define] |
| **Tests sociables (`GIVEN / WHEN / THEN / WHY`)** | ✅ [Mocks limitados a puertos externos e intención documentada estáticamente] |
| **Evidencia determinista de `@Ingeniero`** | ✅ [Comandos exactos, exit code `0`, resumen cuantitativo y fecha/turno auditados] |
| **Higiene Git (`worktree == index`, cero *untracked*, frontera intacta)** | ✅ [`git diff --name-only` vacío, cero residuales y `docs/sprints/**` sin cambios no autorizados] |

---

## 🟢 Ajustes menores (opcionales pero recomendados)

### 3️⃣ **[Título del ajuste menor]**
* **Detalle:** [Optimizaciones menores, formato, nombres, labels o alternativas no bloqueantes].

---

## 📊 Resumen de acciones

| # | Acción | Severidad | Archivo |
|---|--------|-----------|---------|
| 1 | [Acción 1] | 🔴 Crítico | `[archivo]` |
| 2 | [Acción 2] | ⚠️ Importante | `[archivo]` |
| 3 | [Acción 3] | 🟢 Menor | `[archivo]` |

---

## 📝 Certificación en ADR (Únicamente si el veredicto es APROBADO para merge)

> *Nota: En `REQUIERE AJUSTES`, omitir esta sección. Si la sesión está en solo-lectura, solicitar habilitar edición antes de certificar.*

- **ADR actualizado en disco:** `docs/sprints/<NNN>/adr-<NNN>-<sprint-slug>.md`
- **Incremento registrado:** `## 3.X Registro incremental: Mini-Sprint X`
- **Nuevo estado del ADR:** `[en implementación — borrador incremental; MSX registrado | implementado]`
- **Acción previa al commit único del MSX:** ejecutar `git add docs/sprints/<NNN>/adr-<NNN>-<sprint-slug>.md` para incorporar el ADR al índice ya *staged* y ejecutar un solo `git commit` (implementación + ADR). Prohibido crear un segundo commit separado para el ADR.

---

## 🎯 Commit message propuesto (Únicamente si el veredicto es APROBADO para merge)

> *Nota: Si el veredicto es `REQUIERE AJUSTES`, omitir esta sección por completo. El commit debe ser único: agrupa la implementación del MSX y el ADR certificado. Prohibido incluir `Co-Authored-By` o cualquier atribución de IA.*

```text
[type]([scope]): [Summary description in conventional commits format]

- [Detailed point 1: cambio técnico específico y componentes intervenidos]
- [Detailed point 2: contratos, DTOs o persistencia actualizada]
- [Detailed point 3: invariantes preservados y reglas de negocio]
- [Detailed point 4: excepciones tipadas, sanitización o manejo de errores]
- [Detailed point 5: adapters, puertos o configuración modificada]

Tests:
- [X] focused tests passed.
- [Y] non-integration / suite tests passed.
- 0 failures.
- 0 errors.
- [Z] skipped.
- [Formatting / linting applied].

Implements: PDR-<NNN> / ADR-<NNN> Mini-Sprint <X>
ADR: certificación `## 3.X` incluida en este commit.
Notas: [Opcional: referencia a hallazgos o adaptaciones registradas en ADR]
```

---

## 🚀 Próximos pasos: [Siguiente Fase/Feature]

[Breve resumen de la siguiente fase lógica de desarrollo].

### [Nombre de la Fase]
- [ ] [Paso 1]
- [ ] [Paso 2]

### Dependencias críticas
- **[Dependencia 1]**: [Detalle de decisiones pendientes, migraciones o integraciones necesarias].

---

## ✅ Veredicto final

**Status: [⚠️ REQUIERE AJUSTES / ✅ APROBADO para merge]**

[Explicación concisa final de por qué se aprueba o por qué es mandatorio resolver los puntos críticos antes de integrar el código].
