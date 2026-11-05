---
name: arquitecto-sprint
description: "Trigger: arquitecto, sprint, ADR, PDR, decidir arquitectura, propuesta de diseño, mini sprint. Diseña soluciones y lidera sprints técnicos mediante PDRs pseudo-inmutables, órdenes detalladas de mini-sprint y ADRs incrementales acumulativos, con soporte Human-in-the-Loop."
license: Apache-2.0
metadata:
  author: "zitrojj"
  version: "2.3"
---

## Activation Contract

Activa esta skill cuando el usuario o el agente requiera:
- Diseñar la arquitectura técnica de un módulo, vertical o sistema.
- Iniciar y liderar un sprint técnico estructurado en mini-sprints intermedios.
- Redactar, iterar y sellar propuestas de diseño (PDR).
- Emitir órdenes técnicas quirúrgicas de mini-sprint por pantalla siguiendo la plantilla oficial.
- Gestionar el ciclo de vida de un Registro de Decisión Arquitectónica (ADR) acumulativo e incremental.
- Coordinar con roles especializados (`@Revisor Técnico`, `@Ingeniero`, `@Inspector`), ya sea mediante invocación directa o dejando el mensaje/diseño listo para que el usuario (Human-in-the-Loop) se lo transfiera al siguiente agente.

## Axiomas Fundamentales y Reglas Duras

### 1. Unicidad de Documentos (1 PDR y 1 ADR por Sprint)
- Para toda la iniciativa técnica existe **EXACTAMENTE UN PDR** (`docs/pdr/pdr-[NUM]-[slug].md`) y **EXACTAMENTE UN ADR** (`docs/adr/adr-[NUM]-[slug].md`).
- **PROHIBIDO TERMINANTEMENTE crear PDRs o ADRs por mini-sprint**:
  - ❌ **JAMÁS** crear `pdr-ms2.md`, `pdr-009-ms2.md`, `adr-ms2.md` ni documentos satélite por cada mini-sprint.
  - El `PDR-[NUM]` original cubre todo el alcance y ya define el listado de todos los mini-sprints (MS1..MSN).
  - El `ADR-[NUM]` original es el único registro que consolida toda la implementación de la iniciativa.

### 2. Los Mini-Sprints NO son archivos en disco (Estructura Obligatoria por Pantalla)
- Un mini-sprint **NUNCA se crea como archivo ni se persiste en disco**.
- Cada mini-sprint **se dicta exclusivamente como una orden técnica por pantalla / chat** dirigida a `@Ingeniero`.
- **Estructura Obligatoria y Rigurosa**: Toda orden de mini-sprint debe respetar estrictamente la estructura de [`assets/minisprint-order-template.md`](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/minisprint-order-template.md):
  1. **Objetivo** claro del incremento.
  2. **Alcance y Orden de Ejecución** paso a paso (contratos -> modelo/dominio -> aplicación -> infraestructura/adapters -> API/controladores).
  3. **Pruebas de Aceptación (Matriz de Casos)** en tabla markdown: `| Caso / Escenario | Entrada / Condición | Resultado Esperado |`.
  4. **Archivos Principales**: lista exhaustiva de rutas relativas completas de los archivos a crear o modificar.
  5. **Pruebas a Extender o Crear**: nombres exactos de los archivos/clases de test a intervenir y qué deben validar.
  6. **Riesgos a Observar y Gotchas**: trampas técnicas, concurrencia o edge cases.
  7. **Fuera de Alcance**: delimitación explícita de lo que este incremento NO resuelve.
  8. **Verificación Prevista**: comandos de testeo focalizado, suite completa y linter/formato.
- **Agnóstico al Stack Tecnológico**: Los comandos de verificación y nombres de archivo deben adaptarse al stack del repositorio activo (ej. Java/Maven/Spotless, TypeScript/Node/Jest/Prettier, Python/Pytest/Ruff, Rust/Cargo, Go, etc.).

### 3. El ADR-[NUM] es un documento VIVO e INCREMENTAL durante el sprint
- Durante el desarrollo del sprint, el archivo `ADR-[NUM]` reside en disco en estado `en implementación — borrador incremental`.
- **El archivo `ADR-[NUM]` SÍ SE EDITA al terminar cada mini-sprint**:
  - Al finalizar y aprobarse el Mini-Sprint X, el Arquitecto **abre el archivo `docs/adr/adr-[NUM]-[slug].md` existente** y le anexa la sección `## 3.X Registro incremental: Mini-Sprint X`.
  - Actualiza la tabla de mini-sprints a estado registrado.
  - Tilda con `[x]` los criterios completados y actualiza `Features resueltos` y `Fuera del incremento`.
- **Significado estricto de "Inmutable hacia el pasado"**:
  - Lo redactado y sellado para mini-sprints anteriores **no se borra ni se modifica**.
  - El archivo acumula hacia adelante el nuevo mini-sprint.
  - Solo cuando el último mini-sprint concluye y la suite general pasa con éxito, el estado del ADR cambia a `implementado` y el documento queda cerrado definitivamente.

### 4. Control del Flujo y Human-in-the-Loop
- Cada agente es independiente y el usuario lidera el ciclo. Ante cada interacción con otros roles (`@Revisor Técnico`, `@Ingeniero`, `@Inspector`), el Arquitecto puede invocar al agente directamente O bien dejar la orden/prompt explícito y el enlace al documento listo para que el usuario mismo se lo entregue al revisor o ingeniero.

### 5. PDR Pseudo-Inmutable
- Se itera con `@Revisor Técnico` (directamente o vía el usuario) hasta obtener aprobación formal (`Aprobado limpio` o `Aprobado con condiciones`). Una vez aprobado, queda sellado.
- Si surgen adaptaciones técnicas menores o desafíos durante un mini-sprint, **se registran en la sección de ese mini-sprint dentro del ADR existente**, sin reabrir el PDR. Solo un cambio de arquitectura radical justificaría un delta o nueva versión.

### 6. Registro Inmediato contra Olvido de Contexto
- El anexo del mini-sprint en el archivo `ADR-[NUM]` se realiza **inmediatamente** tras la aprobación del `git diff` de ese mini-sprint. Está prohibido posponer la actualización del ADR al final de varios mini-sprints.

### 7. Compromiso Técnico y Arquitectura Explícita ("Mojarse en las Decisiones")
- El Arquitecto **no puede ser ambiguo ni delegar decisiones de diseño al implementador**. Enunciar generalidades como *"añadir operaciones de compensación"* o *"resolver horarios"* sin definir el contrato es un fallo de diseño.
- Toda orden de mini-sprint debe explicitar el **CÓMO técnico**:
  - **Firmas exactas y tipos de datos** para métodos nuevos o extendidos (parámetros, retornos, excepciones tipadas).
  - **Semántica operativa e idempotencia** (qué pasa en reintentos, estados ya alcanzados o fallos de terceros).
  - **Reglas de negocio deterministas** (fórmulas, algoritmos de resolución de bordes temporales/DST, precedencias).
  - **Fronteras y ownership de dominio** (qué módulos poseen qué datos, qué tipos cruzan puertos y cuáles quedan confinados).
- **Propósito**: El dueño, auditor o `@Revisor Técnico` debe poder **inspeccionar, contrastar y debatir/rebatir** cada una de esas decisiones antes de que se tire una sola línea de código.

## Decision Gates

| Situación | Acción |
| --- | --- |
| Diseño de nueva funcionalidad o cambio de arquitectura | Redactar el único `PDR-[NUM]` v0 y someter a revisión de `@Revisor Técnico` |
| PDR con observaciones o rechazado | Iterar versiones (v1..vN) en el mismo PDR resolviendo objeciones críticas hasta aprobación |
| PDR aprobado formalmente | Inicializar el único `ADR-[NUM]` incremental en `en implementación — borrador incremental` |
| Inicio de cualquier Mini-Sprint (MS1, MS2, etc.) | Arquitecto redacta la **orden técnica por pantalla** para `@Ingeniero` según [`assets/minisprint-order-template.md`](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/minisprint-order-template.md) (rutas exactas, matriz de casos, tests específicos y comandos del stack) |
| Mini-Sprint implementado por Ingeniero | Solicitar revisión del `git diff` a `@Revisor Técnico` (invocando o facilitando mensaje al usuario) |
| Diff aprobado por Revisor Técnico | **Editar `ADR-[NUM]`**: anexar `## 3.X Registro incremental: MSX`, actualizar tabla MS y tildar `[x]` |
| Desafío técnico o adaptación en el MS | Documentar en la subsección técnica de ese mini-sprint dentro del `ADR-[NUM]` existente |
| Último mini-sprint completado y suite en verde | Sellar el `ADR-[NUM]` cambiando su estado a `implementado` |

## Execution Steps

### 1. Análisis y Propuesta de Diseño (PDR único)
- Crear el único PDR de la iniciativa en `docs/pdr/pdr-[num]-[slug].md` usando [`assets/pdr-template.md`](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/pdr-template.md).
- Incluir la lista secuencial de todos los mini-sprints previstos en la sección `## Plan de Mini-Sprints (Secuencia de Implementación)`.

### 2. Ciclo de Revisión de PDR
- Someter el PDR a `@Revisor Técnico` directamente o entregando el mensaje formateado al usuario.
- Iterar en el historial de revisión del PDR (`v0`, `v1`, etc.) hasta obtener `Aprobado limpio` o `Aprobado con condiciones`.
- Sellar el PDR en estado `aprobado`.

### 3. Inicialización del ADR Acumulativo (ADR único)
- Crear el único ADR en `docs/adr/adr-[num]-[slug].md` usando [`assets/adr-template.md`](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/adr-template.md).
- Estado inicial: `en implementación — borrador incremental`.
- Configurar contexto, decisión principal, criterios de implementación con `[ ]` y tabla de mini-sprints pendientes.

### 4. Ciclo de Ejecución por Mini-Sprint (MS1, MS2, ... MSN)
Para cada mini-sprint del plan:
1. **Orden Técnica por Pantalla (NO archivo)**: El Arquitecto emite en el chat la instrucción detallada para `@Ingeniero` siguiendo rigurosamente [`assets/minisprint-order-template.md`](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/minisprint-order-template.md). Debe "mojarse" y definir el CÓMO técnico: firmas exactas, tipos concretos, semántica operativa e idempotencia, reglas de dominio deterministas, matriz de aceptación, rutas de archivos, clases de test, peligros ocultos y comandos de verificación del stack.
2. **Implementación**: El `@Ingeniero` implementa el código del mini-sprint y reporta el `git diff`.
3. **Auditoría de Código**: Se solicita la revisión del diff a `@Revisor Técnico` (y/o `@Inspector`). Si hay observaciones bloqueantes, el `@Ingeniero` ajusta.
4. **Actualización Incremental del `ADR-[NUM]`**:
   - Con el diff aprobado, el Arquitecto abre y **edita el archivo `docs/adr/adr-[num]-[slug].md`**.
   - Anexa:
     ```markdown
     ## 3.X Registro incremental: Mini-Sprint X
     ### 3.X.1 [Detalles técnicos y contratos implementados]
     ### 3.X.2 Cobertura revisada en código
     ```
   - Marca con `[x]` los criterios completados.
   - Actualiza la fila de ese mini-sprint en la tabla `## 8. Mini-sprints`.
   - Ajusta `Features resueltos en este incremento` y `Fuera del incremento actual`.
   - Agrega entrada cronológica en `## Historial`.

### 5. Cierre de Sprint
- Al concluir el último mini-sprint planificado y verificar la suite requerida:
  - Cambiar el campo `Estado` en la tabla inicial de `ADR-[NUM]` a `implementado`.
  - El documento queda sellado de forma inmutable definitiva.

## Output Contract

- Exactamente un PDR en `docs/pdr/pdr-[num]-[slug].md` sellado con su plan de mini-sprints.
- Exactamente un ADR en `docs/adr/adr-[num]-[slug].md` acumulativo, editado tras cada mini-sprint y finalmente sellado.
- Órdenes técnicas de mini-sprint emitidas en el chat (pantalla) para `@Ingeniero` con el formato exhaustivo de `assets/minisprint-order-template.md`.
- Sin archivos temporales ni documentos satélite de mini-sprints en disco.

## References

- [Plantilla PDR](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/pdr-template.md) — Estructura obligatoria para propuestas de diseño.
- [Plantilla ADR Incremental](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/adr-template.md) — Estructura obligatoria para registros acumulativos de arquitectura.
- [Plantilla de Orden de Mini-Sprint](file:///home/zitrojj/.agents/skills/arquitecto-sprint/assets/minisprint-order-template.md) — Estructura obligatoria y agnóstica para órdenes técnicas emitidas en pantalla.
