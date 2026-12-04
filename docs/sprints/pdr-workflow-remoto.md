# PDR Funcional — Flujo de Trabajo Remoto Asíncrono (GitHub-first)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `en revisión` — pendiente de auditoría por `@Revisor Técnico`
> **Fecha de creación:** 2026-12-04
> **Última actualización:** 2026-12-04
> **Cliente / Product Owner:** `zitrojj`
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** una variante **remota y asíncrona** de la tríada local (`arquitecto-sprint`, `arquitecto-revisor`, `ingeniero-sprint`) que mueve el **plano de coordinación** desde el disco local hacia GitHub (issues, labels, PRs), manteniendo el **plano de ejecución** intercambiable (agente local, Jules o GitHub Actions).
- **Para quién es:** para el autor, que a veces no tiene acceso a su PC ni a los repositorios locales, pero sí tiene GitHub y Jules desde cualquier dispositivo.
- **Métrica norte:** poder avanzar **un paso completo del flujo** (orden → implementación → revisión de diff) estando fuera de la PC, aprobando cada paso desde GitHub o email, sin que ningún agente avance solo.

---

## 1. Resumen Ejecutivo

El flujo local actual funciona muy bien cuando el autor está frente a su máquina: los agentes leen y escriben en el repositorio local y se retroalimentan a través de un buzón efímero (`.minisprints/`). El punto de quiebre es simple y contundente: **cuando la PC está apagada, el buzón y la sesión de agente desaparecen**. Ni el autor ni Jules pueden continuar, porque el estado de coordinación vive en un disco que no está disponible.

Esta iniciativa propone una variante que **no reemplaza** el flujo local, sino que lo extiende: el **estado de coordinación** (órdenes, revisiones, veredictos y gates del flujo) se persiste en GitHub; el **humano sigue siendo el único que habilita cada paso**; y **quien ejecuta** cada paso es un detalle reemplazable (el agente local cuando la PC está encendida, Jules cuando no, o un runner para tareas deterministas).

La decisión central del producto es **separar activación de resultado**: el humano "empuja" el siguiente paso con una señal explícita; los agentes ejecutan exactamente un paso, reportan y **se detienen**. Así el flujo puede correr en remoto sin perder el control humano ni encadenarse por accidente.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **El buzón de coordinación (`.minisprints/`) es local y efímero** | Si la PC está apagada, nadie puede leer órdenes ni dejar dictámenes. El flujo remoto no arranca. |
| **El estado normativo (`docs/sprints/`) requiere `push`** | La tríada local prohíbe a los agentes hacer `push`; sin un paso de publicación, los PDR/ADR y los avances no son visibles desde GitHub. |
| **La sesión de chat "es" el rol** | No hay identidad persistente de rol fuera de la máquina; sin sesión no hay arquitecto ni revisor que responda. |
| **Dependencia de un ejecutor único (la PC)** | Jules no puede tomar la posta de un flujo cuyo estado está en un disco inaccesible. |
| **Riesgo de auto-encadenamiento no deseado** | Cualquier automatización ingenua podría disparar el siguiente paso sin que el humano lo pida, violando el control del autor. |
| **Transporte actual acoplado al cliente** | El handoff por bloques de texto asume copiar/pegar en una terminal; en remoto debe ser consumible por máquina. |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Principios Rectores (invariantes de producto)

1. **El flujo local sigue siendo la experiencia principal** cuando el autor está en su PC. Esta iniciativa es **aditiva**, no sustitutiva.
2. **El humano es el único que habilita el avance.** No existe encadenamiento automático entre pasos.
3. **Un paso por activación.** Un agente ejecuta exactamente el paso habilitado, reporta y se detiene.
4. **El estado nunca vive en el email.** El email es solo una superficie de notificación y aprobación.
5. **El contrato de la tríada se preserva**: roles, gates (`GO`/`NO-GO`, `APROBADO`/`REQUIERE AJUSTES`), separación evidencia/juicio y trazabilidad PDR/ADR.

### 3.2 Plano de Coordinación en GitHub

- **[RF-01] Estado de coordinación alcanzable desde cualquier lugar:** las órdenes, revisiones y veredictos del flujo remoto se persisten en **GitHub** (issue del sprint, comentarios, labels y PR), reemplazando el rol de `.minisprints/` como transporte.
- **[RF-02] `docs/sprints/` como fuente normativa publicada:** los PDR/ADR siguen siendo la verdad del diseño. Su publicación se hace vía **rama + PR + merge humano**, nunca `push` directo a `main`.
- **[RF-03] Unidad de trabajo:** cada sprint tiene un **issue-tablero** (contexto + log + labels) y cada incremento de código vive en un **PR** enlazado. El issue y el PR son la unidad de coordinación remota.

### 3.3 Activación y STOP (Human-in-the-Loop)

- **[RF-04] Activación por señal explícita del humano:** el siguiente paso se habilita únicamente cuando el humano marca la intención de activación (por ejemplo, un label de activación o un comando equivalente). Sin esa señal, **nada se ejecuta**.
- **[RF-05] Ausencia de activación = flujo detenido:** "no hay señal activa" es el mecanismo de `stop`. El autor puede frenar el flujo simplemente no habilitando el siguiente paso.
- **[RF-06] Los agentes consumen, no crean, activaciones:** un agente nunca habilita el paso siguiente; solo consume la activación recibida, ejecuta y deja un estado de resultado (p. ej. "esperando humano", "aprobado", "rechazado", "bloqueado").
- **[RF-07] Un solo paso activo a la vez:** no puede haber dos activaciones simultáneas que disparen trabajo en paralelo no intencional.

### 3.4 Ejecutor Intercambiable (Plano de Ejecución)

- **[RF-08] Independencia estado/ejecutor:** el mismo estado de coordinación debe poder ser atendido por un agente local (PC encendida), por Jules o por un runner, sin cambiar el contrato del flujo.
- **[RF-09] Honestidad de disponibilidad:** cuando la PC está apagada, el ejecutor local no puede ser despertado; el sistema debe recurrir a un ejecutor cloud o esperar. La experiencia debe hacer explícita esa restricción.
- **[RF-10] Tareas deterministas delegables:** los pasos que no requieren juicio (verificación de formato, tests, transición de estado) pueden delegarse a automatización determinista.

### 3.5 Superficie de Notificación y Aprobación (Email / n8n)

- **[RF-11] Email como superficie, no como estado:** se admite un orquestador (p. ej. n8n) que notifique por correo "paso listo" y reciba la aprobación del humano, traduciéndola a la señal de activación en GitHub. El email **no guarda** el estado del flujo.
- **[RF-12] Control-plane siempre disponible:** el orquestador de notificación/aprobación puede operar de forma continua (nube), aun cuando el ejecutor esté inactivo.

### 3.6 Identidad y Gates Duros (evolutivo)

- **[RF-13] Identidad trazable por rol:** cada acción relevante debe poder atribuirse a un rol o identidad, para auditoría de "quién decidió qué".
- **[RF-14] Gates formales opcionales:** se admite que, en una etapa madura, el rol de revisión actúe con **identidad separada** para emitir un veredicto formal que GitHub pueda exigir como condición de merge (review aprobatoria / check requerido).

### 3.7 Compatibilidad con el Flujo Local

- **[RF-15] Doble transporte, mismo contrato:** la versión remota y la local comparten roles, gates y trazabilidad; solo cambia el transporte de coordinación y el ejecutor.
- **[RF-16] Reversibilidad:** pasar al modo remoto no debe degradar ni romper el flujo local existente.

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Reemplazar el flujo local:** esta iniciativa no retira `.minisprints/` ni la operación en la PC.
- **Auto-encadenamiento autónomo de pasos sin humano:** explícitamente descartado; contradice el principio de control humano.
- **Guardar el estado del flujo en email o en bases externas:** el estado de coordinación vive en GitHub.
- **Colaboración multi-usuario / equipos:** la iniciativa sigue siendo *personal-first*.
- **LLM dentro de CI en la primera etapa:** se prefiere un ejecutor cloud ya existente (Jules) antes que construir inteligencia dentro de Actions.
- **Windows / plataformas no Linux:** fuera de alcance, igual que el repositorio actual.
- **Identidad separada obligatoria y checks duros desde el día uno:** se confinan a una etapa evolutiva.

---

## 5. Mapa de Sprints Planificados

| Sprint | Ruta prevista | Objetivo funcional | Estado |
|---|---|---|---|
| **`008`** | `docs/sprints/008/` | **Contrato remoto + spike mínimo:** máquina de estados, taxonomía de activaciones/estados y un poller local que atienda **una sola transición** (revisión de diff) de punta a punta. | `planificado` |
| **`009`** | `docs/sprints/009/` | **Adaptación de la tríada al transporte GitHub:** leer issue/PR en vez de `.minisprints/`, reportar por comentarios y publicar vía rama + PR. | `pendiente` |
| **`010`** | `docs/sprints/010/` | **Comandos humanos por comentario:** habilitar/`stop`/aprobar desde GitHub (usable desde el celular). | `pendiente` |
| **`011`** | `docs/sprints/011/` | **Notificación y aprobación por email (n8n)** como control-plane, sin mover el estado fuera de GitHub. | `pendiente` |
| **`012`** | `docs/sprints/012/` | **Gates duros e identidad separada:** veredicto formal del revisor y endurecimiento del `stop`. | `pendiente` |

---

## 6. Criterios de Éxito

- [ ] Estando fuera de la PC, el autor puede habilitar y ver completar **al menos un paso completo** del flujo (revisión de diff) desde GitHub.
- [ ] Ningún paso del flujo se ejecuta sin una activación explícita del humano; no hay auto-encadenamiento.
- [ ] Un agente que termina su paso **no** puede habilitar el siguiente; solo deja estado de resultado.
- [ ] El mismo estado de coordinación puede ser atendido por el agente local o por un ejecutor cloud sin cambiar el contrato.
- [ ] `docs/sprints/` se publica vía rama + PR + merge humano, con trazabilidad de quién aprobó.
- [ ] El flujo local existente sigue funcionando sin cambios de comportamiento.
- [ ] El email (si se adopta) notifica y transporta aprobaciones, pero **no** es fuente de verdad del estado.

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Complejidad de la máquina de estados** (labels + estados + comandos) que termine siendo más costosa de mantener que el buzón local.
  - **Colisión de identidades**: al actuar todos los roles como el mismo usuario, se pierden gates formales y trazabilidad fina.
  - **Disponibilidad del ejecutor**: si la PC está apagada y no hay ejecutor cloud, el flujo igual se detiene (aunque el estado sea visible).
  - **Dependencia de terceros** (Jules, n8n) con cambios de API o de disponibilidad.
- **Kill Criterion:** si el esfuerzo de operar y depurar el flujo remoto supera el valor de avanzar mientras el autor está ausente, o si la coordinación por GitHub resulta más lenta y frágil que simplemente esperar a estar en la PC, la iniciativa se abandona y el repositorio se mantiene exclusivamente con el flujo local.

---

## 8. Preguntas Abiertas para el Cliente

- [ ] **STOP blando vs duro:** ¿alcanza con que los agentes *no deban* habilitar el siguiente paso (disciplina de contrato), o querés que GitHub lo impida de forma forzada desde el inicio?
- [ ] **Identidad del revisor:** ¿el revisor comenta como vos y vos decidís, o preferís una identidad separada para un `APPROVE` formal y auditable?
- [ ] **Alcance de la primera entrega:** ¿arrancamos por el contrato de estados (documento) o por un spike funcional de una transición para verlo andar?
- [ ] **Ejecutor remoto preferido:** ¿Jules como ejecutor cloud principal, o preferís invertir primero en runners/Actions propios?

---

## 9. Historial de Iteraciones

- **2026-12-04 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial a partir de sesión de diseño *grill-me*. Se define la variante remota como extensión del flujo local; se separa plano de coordinación (GitHub) del plano de ejecución (intercambiable); se establece el principio de activación explícita del humano y la regla "los agentes consumen, no crean, activaciones"; se propone el uso de email/n8n como superficie de notificación y no como estado; se planifican los sprints `008`–`012`. Estado `en revisión`, pendiente de auditoría de `@Revisor Técnico`.
