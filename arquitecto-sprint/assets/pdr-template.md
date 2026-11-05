# PDR-[NUM] — [Nombre de la propuesta]

> Propuesta de Decisión de Diseño. Documento previo al ADR-[NUM].
> Creado por el agente `Arquitecto`.
> Estado: `propuesto` | `en revisión` | `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-[NUM]) | `rechazado`
> Fecha de propuesta: [YYYY-MM-DD]
> Última iteración: [YYYY-MM-DD]
> PDR relacionado: [`pdr-[NUM]-[slug].md`](pdr-[NUM]-[slug].md)
> Requerimientos relacionados: [`[ruta-o-doc].md`](ruta-o-doc.md)

---

## Contexto

[Descripción detallada de la situación, antecedentes del sistema, limitaciones actuales y necesidad de negocio o técnica que motiva el cambio.]

---

## Decisión propuesta

[Listado numerado con las decisiones arquitectónicas concretas, invariantes a respetar y contratos establecidos.]
1. [Decisión 1]
2. [Decisión 2]
3. [Decisión 3]

---

## Especificaciones Técnicas (preliminares)

### 1. Base de Datos y Configuración
- [Modelado de datos, tablas, índices, variables de entorno o configuraciones necesarias.]
- [Estrategia de migración o backfill si aplica.]

### 2. Dominio e Invariantes
- [Entidades, agregados, objetos de valor y reglas de negocio inmutables.]
- [Políticas de aplicación y manejo de casos borde.]

### 3. Contrato de API
- [Rutas, verbos HTTP, DTOs de entrada y salida, códigos de estado y errores esperados.]
| Operación | Ruta | Descripción / Regla |
|---|---|---|
| [Operación] | `[VERBO] /api/v1/...` | [Detalle del contrato] |

### 4. Flujos Asíncronos
- [Eventos de dominio, colas, webhooks, idempotencia y workers si aplica.]

### Secuencias Normativas
[Flujos ordenados paso a paso para los casos de uso críticos.]
#### [Caso de Uso 1]
1. [Paso 1]
2. [Paso 2]
3. [Paso 3]

### Gates de Migración y Dependencias
[Condiciones que deben cumplirse antes de desplegar o retirar código previo (ej. inventario de callers, feature flags, coordinación de clientes).]

### Criterios de Aceptación
- [ ] [Criterio 1 — verificable]
- [ ] [Criterio 2 — verificable]
- [ ] [Criterio 3 — verificable]

---

## Plan de Mini-Sprints (Secuencia de Implementación)

[Listado secuencial y breve de los mini-sprints planificados para ejecutar este diseño. Define los pasos incrementales del sprint.]

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | [Objetivo conciso del primer incremento] | [Entregable clave o precondición] |
| **MS2** | [Objetivo conciso del segundo incremento] | [MS1 completado] |
| **MS[N]** | [Objetivo conciso del incremento final y verificación] | [MS[N-1] completado] |

---

## Motivo y alternativas

[Justificación técnica de por qué se adopta este diseño frente a otras opciones consideradas.]

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| [Alternativa 1] | Rechazada / Pospuesta | [Explicación técnica del trade-off o riesgo] |
| [Alternativa 2] | Rechazada | [Explicación técnica] |

---

## Consecuencias

**Positivas:**
- [Beneficio técnico o de negocio 1]
- [Beneficio técnico o de negocio 2]

**Negativas o restricciones:**
- [Compromiso técnico, deuda conocida o limitación asumida]
- [Riesgo operativo o de integración]

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `[modulo.paquete]` | [Nuevo / Modificado / Deprecado / Contrato] |

---

## Historial de revisión

- [[YYYY-MM-DD]] `Arquitecto`: v0 inicial.
- [[YYYY-MM-DD]] `Revisor Técnico`: v1 — `Requiere revisión mayor (Rechazado)` / `Aprobado con condiciones` / `Aprobado limpio` — [Resumen de objeciones y puntos críticos].
- [[YYYY-MM-DD]] `Arquitecto`: v2 — [Ajustes realizados en base a la revisión].
- [[YYYY-MM-DD]] `Revisor Técnico`: v2 — `Aprobado limpio`. [Cierre del PDR y pase a ADR].
