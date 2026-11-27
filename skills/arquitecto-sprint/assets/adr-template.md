# ADR-[NUM] — [Nombre de la decisión]

| Campo | Valor |
|---|---|
| **ID** | ADR-[NUM] |
| **Título** | [Título de la decisión] |
| **Estado** | `en implementación — borrador incremental; MS[X] registrado` \| `implementado` \| `superado por [adr-nuevo.md]` |
| **Fecha** | [YYYY-MM-DD] |
| **PDR de origen** | [`pdr-<NNN>-<sprint-slug>.md`](pdr-<NNN>-<sprint-slug>.md), aprobado tras revisión [vX] |
| **Decisiones relacionadas** | [`../<prev>/adr-<prev>-<slug>.md`](../<prev>/adr-<prev>-<slug>.md), sin cambios / superado |

---

## 1. Contexto

[Resumen del contexto que motiva este ADR, referenciando el PDR aprobado de origen. Se explica el alcance general de la arquitectura y la estrategia de partición en mini-sprints.]

---

## 2. Decisión

[Enunciado principal de la decisión arquitectónica. Describe el estado actual del ADR, qué abarca el incremento en curso y qué queda reservado para mini-sprints subsiguientes sin reabrir el PDR aprobado.]

---

## 3.1 Registro incremental: Mini-Sprint 1

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

### 3.1.1 [Detalles técnicos y contratos implementados en MS1]
- [Decisiones de implementación, contratos de interfaz, DTOs y persistencia.]
- [Manejo de casos de error, excepciones y estados del ciclo de vida.]
- [Desafíos técnicos encontrados y cómo se resolvieron sobre la marcha.]

### 3.1.2 Cobertura revisada en código
[Detalle de la auditoría estática o ejecución de pruebas que validan este incremento:]
- [Casos de prueba cubiertos, escenarios de borde y verificaciones de invariantes.]
- [Nota sobre ejecución de suites o revisión estática realizada.]

---

<!-- Para mini-sprints posteriores, añadir aquí:
## 3.X Registro incremental: Mini-Sprint X
### 3.X.1 [Detalles técnicos...]
### 3.X.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

[Justificación técnica de las decisiones tomadas durante los mini-sprints frente a alternativas descartadas o adaptaciones realizadas durante la construcción.]

---

## 5. Consecuencias

**Positivas:**
- [Garantía técnica o desacoplamiento obtenido]
- [Robustez o flexibilidad introducida]

**Restricciones y riesgos:**
- [Restricciones operativas, limitaciones intencionales para esta versión (V0/V1) o puntos que requieren monitoreo]

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `[modulo.paquete]` | [Detalle del cambio en código o persistencia] |

---

## 7. Criterio de implementación completa

- [x] [Criterio completado en MS previo — verificable]
- [ ] [Criterio pendiente de MS futuros — verificable]
- [ ] Verificación de la suite y aceptación final antes de cerrar el ADR a `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | [Alcance del MS1] | Código revisado; registrado en ADR |
| MS2 | [Alcance del MS2] | Pendiente de implementación y registro |
| MS[N] | [Alcance del MS[N]] | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

[Resumen conciso y de alto nivel de lo que este incremento aportó y cerró definitivamente en el sistema.]

---

## 10. Fuera del incremento actual

[Delimitación estricta de lo que explícitamente NO está implementado aún en este punto del ADR para evitar falsas asunciones de completitud.]

---

## Historial

- [[YYYY-MM-DD]] `Arquitecto`: inicialización de ADR-[NUM] tras sellar PDR-[NUM]; estado `en implementación`.
- [[YYYY-MM-DD]] `Revisor Técnico`: registro de MS1 tras `APROBADO para merge` en `git diff --cached`.

---

<!-- Bloque opcional post-cierre (uso exclusivo de @Arquitecto o Humano sin alterar ## 3.1..3.N;
     puede precisar matices o corregir/revertir un Estado 'implementado' prematuro):
## Addendum Arquitectónico

- [[YYYY-MM-DD]] `Arquitecto`: [Matiz arquitectónico o corrección de estado posterior al cierre.]
-->

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*

**Estado:** `superado`  
**Superado por:** [`adr-[nuevo].md`](adr-[nuevo].md)  
**Fecha:** [YYYY-MM-DD]  
**Motivo:** [Motivo técnico conciso de por qué esta decisión quedó superada]
