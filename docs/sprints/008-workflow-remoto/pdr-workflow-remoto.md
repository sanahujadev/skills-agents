# PDR Funcional — Flujo de Trabajo Remoto Asíncrono (GitHub-first)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `aprobado limpio` — auditado por `@Revisor Técnico` (`.minisprints/pdr-workflow-remoto-review.md`, Re-auditoría v3)
> **Fecha de creación:** 2026-12-04
> **Última actualización:** 2026-12-04
> **Cliente / Product Owner:** `zitrojj` (`sanahujadev` en GitHub)
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** una extensión **remota y asíncrona** de la tríada local (`arquitecto-sprint`, `arquitecto-revisor`, `ingeniero-sprint`) que preserva los **4 roles fijos** (`@Arquitecto`, `@Revisor Técnico`, `@Ingeniero` y Human-in-the-Loop), traslada el **plano de coordinación y handovers** desde `.minisprints/` hacia **GitHub** (Issues, PRs y labels), y desacopla los ejecutores por rol (ejecución local desatendida para diseño/revisión y ejecutor intercambiable para ingeniería: **Plan A = Jules** / **Plan B = ejecutor local**).
- **Para quién es:** para el autor (`sanahujadev`), cuando opera fuera de su PC personal con restricciones reales de superficie y presupuesto:
  - **Superficie A — GitHub web (trabajo / otro ordenador):** disparar, leer, iterar PDR/ADR, revisar órdenes `MSx`, activar roles locales, aprobar y ejecutar `Squash & Merge`.
  - **Superficie B — Móvil (GitHub App + Jules web):** únicamente para el copy/paste puntual hacia Jules bajo **Plan A** (eliminable por completo al conmutar a **Plan B**).
- **Métrica norte:**
  - Desde **GitHub web** (sin acceso a la PC personal): completar iteraciones de PDR/ADR, revisiones de órdenes `MSx`, auditorías de PR y cierres en `main` mediante `Squash & Merge` sin encadenamiento automático.
  - Para la fase de ingeniería (`MSx`): completar el ciclo con **≤ 2 corridas de Jules** vía copy/paste puntual en móvil (**Plan A**), o 100% desde GitHub web activando el ejecutor local (**Plan B**).

---

## 1. Resumen Ejecutivo

El flujo local actual opera con alta disciplina frente a la PC personal coordinando la tríada mediante `.minisprints/`. El punto de quiebre aparece cuando el Human-in-the-Loop está fuera de su máquina: no puede leer ni escribir `.minisprints/`, ni avanzar entregas desde GitHub web o el móvil.

Esta iniciativa **no reemplaza** el flujo local, sino que lo extiende con un modelo pragmático alineado a la economía y superficies reales del autor:

1. **Plano de coordinación en GitHub:** cada iteración de PDR/ADR y cada mini-sprint `MSx` se coordina en Issues y PRs de GitHub. El flujo remoto **no depende de `.minisprints/`**.
2. **4 roles fijos con ejecutores intercambiables:** `@Arquitecto` y `@Revisor Técnico` se ejecutan de forma desatendida en la PC personal del autor (aprovechando suscripciones ya existentes, sin costos extra de API/VPS/Actions). `@Ingeniero` opera sobre un contrato único `Issue MSx → PR` con **Plan A = Jules** (cuota incluida en Google AI Pro + sandbox cloud aislado) y **Plan B = ejecutor local (`run:ingeniero`)** habilitable por configuración sin rediseñar el flujo.
3. **Human-in-the-Loop absoluto y cero auto-encadenamiento:** el único mecanismo de activación son **labels explícitos** (`run:*`) puestos por el humano; los comentarios solo aportan contexto y se tratan como datos no confiables. Cada agente ejecuta exactamente un turno, retira su label de activación, deja un estado de resultado (`state:*`) y se detiene.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **El buzón `.minisprints/` es solo local** | Fuera de la PC nadie puede leer órdenes `MSx` ni dictámenes `*-review.md`; el flujo se detiene por completo. |
| **Restricciones de suscripción y superficies** | Correr todos los roles en Jules, VPS o APIs en CI no es económicamente eficiente; a la vez, la cuota de Jules incluida en Google AI Pro hoy se desperdicia, mientras que desde el trabajo solo hay acceso a GitHub web (Jules requiere móvil). |
| **Fricción y fuga de contrato al delegar a Jules** | Jules no conoce `ingeniero-sprint` ni es confiable que lea hilos completos de un Issue; sin un bloque autocontenido que inlinde el contrato de ingeniería, el PR falla la auditoría y agota la cuota en iteraciones innecesarias. |
| **Riesgo de interferencia con el entorno local** | Si un agente remoto opera sobre el directorio interactivo habitual de la PC, puede chocar con cambios sin commitear o corromper el flujo local. |
| **Riesgo de auto-encadenamiento o prompt injection** | Disparar agentes por simples comentarios o tratar texto de Issues/PRs como instrucciones confiables compromete el control humano y la seguridad de escritura en ramas. |
| **Preservación del commit único MSX en `main`** | Al trabajar con PRs en GitHub, separar la certificación del `ADR-<NNN>` en un segundo PR rompería la invariante de *1 commit MSX = implementación + ADR* en `main`. |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Principios Rectores (Invariantes de Producto)

1. **Extensión aditiva:** el flujo local con `.minisprints/` permanece intacto y sigue siendo la experiencia principal frente a la PC.
2. **4 roles fijos y fronteras intactas:** `@Arquitecto`, `@Revisor Técnico`, `@Ingeniero` y Human-in-the-Loop (`sanahujadev`). Se preservan los gates (`GO` / `GO con ajustes` / `NO-GO`, `APROBADO para merge` / `REQUIERE AJUSTES`) y la autoridad de diseño de `@Arquitecto`.
3. **Cero invocaciones automáticas entre agentes:** el humano es el único que habilita cada pase; no existe encadenamiento automático ni en local ni en remoto.
4. **Un paso por activación:** cada activación ejecuta exactamente un turno desatendido, reporta su resultado y se detiene.
5. **Estado único en GitHub:** todo el estado de coordinación remoto vive en Issues, PRs y labels de GitHub (nunca en email ni en bases externas).
6. **`Squash & Merge` obligatorio con `head_sha` verificado:** todo PR de mini-sprint se integra a `main` exclusivamente mediante `Squash & Merge` humano tras verificar que el último commit de la rama coincide con el certificado por `@Revisor Técnico`, garantizando *1 commit MSX = implementación + ADR* en `main`.

### 3.2 Topología de Roles y Ejecutor Intercambiable de `@Ingeniero`

- **[RF-01] Asignación de roles y desacoplamiento de ejecutores:**
  - `@Arquitecto` (`arquitecto-sprint`) y `@Revisor Técnico` (`arquitecto-revisor`) se ejecutan en modo desatendido de un solo turno en la PC personal del autor, mediante ejecutores configurables e intercambiables (sin acoplar el contrato funcional a un CLI o modelo específico).
  - **Human-in-the-Loop (`sanahujadev`):** único operador que decide arquitectura/producto, coloca labels `run:*`, transfiere órdenes a Jules (en Plan A) y realiza el merge de PRs.
- **[RF-02] Ejecutor intercambiable para `@Ingeniero` (Plan A / Plan B sobre el mismo contrato `Issue MSx → PR`):**
  - **Plan A (arranque v1 — Jules):** `@Ingeniero` se ejecuta en Jules web mediante copy/paste manual desde el móvil, aprovechando la cuota incluida en Google AI Pro y su entorno cloud aislado.
  - **Plan B (extensión configurable — `run:ingeniero` local):** `@Ingeniero` se ejecuta de forma desatendida en la PC personal al activarse el label `run:ingeniero`, operando exactamente sobre el mismo contrato `Issue MSx → PR` (crea rama, ejecuta pruebas, publica PR con evidencia) para operar 100% desde GitHub web sin móvil.
  - **Criterios de conmutación Plan A → Plan B:** se conmuta a Plan B (sin rediseñar el resto del flujo) si la cuota de Jules resulta insuficiente o se agota, si Jules presenta latencia/indisponibilidad, si un `MSx` supera el presupuesto máximo de iteraciones Jules, o si el autor prioriza operar sin móvil desde el trabajo.
- **[RF-03] Honestidad de disponibilidad:** si la PC personal está apagada o sin conexión, las activaciones `run:*` permanecen pendientes en GitHub sin pérdida ni corrupción de estado hasta que la PC vuelva a estar en línea; bajo Plan A, Jules puede continuar ejecutando órdenes que ya cuenten con `GO`.

### 3.3 Ciclo Completo en GitHub (PDR/ADR y Mini-Sprints)

- **[RF-04] Iteración remota de PDR y ADR vía Issue + PR:** el levantamiento e iteración de un PDR/ADR se coordina mediante un **Issue** (contexto y decisiones) y un **PR de documentación** sobre `docs/sprints/` abierto/actualizado por `@Arquitecto`. `@Revisor Técnico` audita el PR por comentarios; tras los ajustes y el visto bueno, el humano aprueba y mergea el PR en GitHub (nunca `push` directo a `main`).
- **[RF-05] Un Issue independiente por cada `MSx`:** cada mini-sprint vive en su propio **Issue independiente** (enlazado al sprint/PDR). El *body* del Issue contiene la orden vigente redactada por `@Arquitecto`; los dictámenes de `@Revisor Técnico` y las réplicas viven como comentarios; el PR de `@Ingeniero` cierra el Issue (`Closes #<N>`).

### 3.4 Protocolo de Handovers, Presupuesto Jules y Extensión del Revisor

- **[RF-06] Handover autocontenido hacia `@Ingeniero` (inlinado de contrato):**
  - En **`GO` limpio**, el *body* del Issue redactado por `@Arquitecto` es directamente el bloque listo para ejecutar/copiar.
  - En **`GO con ajustes`**, `@Revisor Técnico` **no reescribe** ni altera decisiones de `@Arquitecto`, pero añade al final de su comentario un bloque estructurado **`Prompt Copy/Paste para Jules`** que empaqueta el *body* intacto más sus ajustes `🟡`/`🟢` no decisionales, evitando un turno extra de `@Arquitecto`.
  - En **`NO-GO` (`🔴`)**, no se emite bloque ejecutable; `@Arquitecto` realiza triage y actualiza la orden antes de una nueva revisión.
  - **Inlinado obligatorio del contrato de `ingeniero-sprint`:** dado que Jules es un agente genérico que no conoce la skill local, el bloque ejecutable debe incluir explícitamente el contrato mínimo de ingeniería (o las rutas normativas del repo a leer): tests sociables con comentarios `GIVEN / WHEN / THEN / WHY`, prohibición de `Co-Authored-By`, entrega de rama/PR limpia y tabla de evidencia determinista.
- **[RF-07] Presupuesto de iteraciones Jules y evidencia determinista obligatoria:**
  - **Presupuesto máximo (Plan A):** máximo **2 corridas de Jules por `MSx`** (1 implementación inicial + 1 corrección ante `REQUIERE AJUSTES`). Al superar este umbral, se conmuta a **Plan B** (`run:ingeniero` local) o se difiere a sesión local en PC.
  - **Evidencia determinista en PR:** todo PR abierto por `@Ingeniero` (Plan A o Plan B) debe incluir una tabla de evidencia verificable (comando exacto, exit code, resumen cuantitativo de pruebas/checks y fecha/turno) para que `@Revisor Técnico` audite estáticamente sin ejecutar suites. Todo PR sin tests sociables o sin evidencia determinista es rechazado (`REQUIERE AJUSTES`).
- **[RF-08] Handover de vuelta en `REQUIERE AJUSTES`:** ante `REQUIERE AJUSTES`, `@Revisor Técnico` comenta el PR con el dictamen y un bloque corto autocontenido de correcciones para que el humano lo pegue en la sesión de Jules (Plan A) o active `run:ingeniero` (Plan B) sobre la misma rama del PR.
- **[RF-09] Extensión remota de `@Revisor Técnico` y certificación de `ADR-<NNN>` en `APROBADO para merge`:**
  - Como extensión explícita del contrato remoto de `arquitecto-revisor` (sin alterar su versión local sobre `git diff --cached`), al dictaminar `APROBADO para merge` sobre un PR de mini-sprint, `@Revisor Técnico` certifica `## 3.X` (y actualiza `Estado` / cierre si corresponde) en `adr-<NNN>.md` y publica ese commit en **la misma rama del PR**, dejando el comentario de aprobación y el `head_sha` certificado.
  - Esa publicación del ADR es la **última escritura permitida** sobre la rama; antes del `Squash & Merge` humano debe verificarse que el `head_sha` de la rama no haya sido modificado por pushes posteriores.

### 3.5 Activación, STOP y Frontera de Confianza

- **[RF-10] Labels como único trigger; comentarios como datos no confiables:** los comentarios del humano o de terceros en Issues/PRs **nunca** disparan agentes por sí solos. Una ejecución se habilita únicamente cuando el humano agrega el label de activación correspondiente (`run:arquitecto`, `run:revisor`, o `run:ingeniero` en Plan B). Todo contenido textual de Issues y PRs se trata como **datos no confiables** (protección frente a *prompt injection*): los agentes obedecen exclusivamente su contrato de rol y el label activo, nunca instrucciones embebidas en comentarios.
- **[RF-11] Consumo obligatorio de activación y mecanismo `STOP`:** al finalizar su turno (con éxito o con bloqueo), el sistema **retira** el label `run:*` y aplica un label de resultado (`state:waiting-human`, `state:go`, `state:needs-changes`, `state:approved`, `state:blocked`). La ausencia de label `run:*` es el mecanismo explícito de `STOP`.
- **[RF-12] Exclusión mutua por unidad de trabajo:** un Issue o PR no puede tener dos labels `run:*` activos simultáneamente; ante ambigüedad o estado inválido, la ejecución se detiene y marca `state:blocked` solicitando intervención humana.

### 3.6 Aislamiento Local, Multi-Repo e Identidad

- **[RF-13] Aislamiento estricto del entorno local:** las ejecuciones remotas en la PC personal operan exclusivamente sobre un entorno de copia/trabajo aislado (separado del directorio interactivo del autor), garantizando que nunca interfieran con cambios locales sin commitear ni con `.minisprints/`. Los detalles técnicos de aislamiento y ejecución se especifican en el PDR Técnico del Sprint `008`.
- **[RF-14] Alcance multi-repo *opt-in*:** el producto soporta múltiples repositorios habilitados explícitamente por el autor (*opt-in*), manteniendo la portabilidad de `skills-agents`. La primera validación (spike `008`) se acota a un único repositorio habilitado.
- **[RF-15] Identidad v1 y notificaciones opcionales sin estado:** en la primera etapa, los comentarios y publicaciones locales operan bajo la cuenta del autor (`sanahujadev`), identificando cada rol con un encabezado normativo explícito (`### [Arquitecto]`, `### [Revisor Técnico]`, `### [Ingeniero]`). Dado que GitHub suprime notificaciones push de la propia cuenta, se admite opcionalmente en etapa evolutiva un aviso ligero sin estado (o una identidad bot separada para notificaciones nativas y `APPROVE` formal).

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Reemplazar el flujo local:** `.minisprints/` y la operación interactiva frente a la PC permanecen intactos.
- **Auto-encadenamiento entre agentes:** descartado por principio; ningún agente invoca ni activa a otro.
- **Comandos por comentario (`/arquitecto`, `/revisor`) como trigger paralelo:** descartados para mantener un único mecanismo de activación (labels) sin estado oculto.
- **n8n, VPS externos o LLMs dentro de GitHub Actions:** descartados por costo y complejidad operativa frente a la ejecución local desatendida.
- **Correr `@Arquitecto` o `@Revisor Técnico` en Jules:** descartado para no consumir innecesariamente la cuota limitada de Google AI Pro.
- **Almacenar estado en email o bases de datos externas:** GitHub es la única fuente de verdad del plano de coordinación.
- **Identidad bot separada y branch protection con `APPROVE` obligatorio desde el día uno:** diferidos a la fase evolutiva (`Sprint 011`).
- **Colaboración multi-usuario y plataformas no Linux:** fuera de alcance, consistente con la postura *personal-first* y Linux-only de `skills-agents`.

---

## 5. Mapa de Sprints Planificados

> Convención de carpetas vigente en esta iniciativa: `docs/sprints/008-workflow-remoto/<NNN>/` (numeración global única de sprints bajo el directorio de la iniciativa).

| Sprint | Ruta normativa | Objetivo funcional | Estado |
|---|---|---|---|
| **`008`** | `docs/sprints/008-workflow-remoto/008/` | **Contrato remoto + spike mínimo:** definir en PDR técnico el contrato exacto de labels (`run:*`/`state:*`), aislamiento local, frontera de confianza y validar **una sola transición desatendida** (`@Revisor Técnico` auditando un PR en un repo *opt-in*) más la verificación empírica de cuota Google AI Pro / Jules. | `planificado` |
| **`009`** | `docs/sprints/008-workflow-remoto/009/` | **Loop completo de mini-sprints (Plan A Jules + Plan B `run:ingeniero`):** 1 Issue por `MSx`, bloque autocontenido con contrato `ingeniero-sprint` inlinado, presupuesto de cuota + evidencia determinista en PR, certificación de `ADR-<NNN>` (`## 3.X`) con verificación de `head_sha` para `Squash & Merge`, y habilitación opcional de `run:ingeniero` local sobre el mismo contrato. | `pendiente` |
| **`010`** | `docs/sprints/008-workflow-remoto/010/` | **Iteración remota de PDR/ADR (Issue + PR) y multi-repo *opt-in*:** `@Arquitecto` abriendo/actualizando PRs en `docs/sprints/`, auditoría remota de PDR/ADR por `@Revisor Técnico` y soporte a múltiples repositorios habilitados. | `pendiente` |
| **`011`** | `docs/sprints/008-workflow-remoto/011/` | **Notificaciones ligeras e identidad evolutiva (opcional):** aviso al móvil al finalizar turnos locales (sin estado fuera de GitHub) y, si aporta valor real, identidad bot separada para notificaciones nativas y `APPROVE` formal. | `pendiente` |

---

## 6. Criterios de Éxito

- [ ] Desde **GitHub web**, el autor activa un turno con un label `run:*`, verifica el resultado publicado y confirma que el label fue retirado sin disparar pasos posteriores.
- [ ] Un mini-sprint `MSx` se coordina en un Issue independiente con bloque ejecutable autocontenido (inlinando el contrato de `ingeniero-sprint`) tanto en `GO` limpio como en `GO con ajustes`.
- [ ] Bajo **Plan A (Jules)**, el `MSx` se completa en **≤ 2 corridas de Jules** y el PR entrega tabla de evidencia determinista completa; si se supera el presupuesto o falla Jules, **Plan B (`run:ingeniero`)** toma el relevo sobre el mismo contrato `Issue → PR`.
- [ ] Tras `APROBADO para merge`, `@Revisor Técnico` publica `ADR-<NNN>` (`## 3.X`) en la misma rama del PR con `head_sha` verificado y el `Squash & Merge` humano deja exactamente 1 commit MSX limpio en `main`.
- [ ] Un PDR/ADR puede iterarse remotamente mediante Issue + PR en `docs/sprints/` sin `push` directo a `main`.
- [ ] La operación remota nunca altera ni interfiere con el directorio de trabajo local interactivo ni con `.minisprints/`, y el flujo local conserva el 100% de su comportamiento actual.

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Estabilidad de ejecución desatendida local:** bloqueos por prompts interactivos de permisos o timeouts al ejecutar los roles en la PC personal (a validar primero en el spike `008`).
  - **Cuota real de Google AI Pro / Jules insuficiente:** si los límites de uso diario/mensual o concurrencia de Jules no cubren el ritmo real de mini-sprints, Plan B (`run:ingeniero` local) pasa a ser Plan A.
  - **Dependencia de PC encendida:** si la PC personal está apagada o sin red, los roles locales quedan en espera hasta recuperar conectividad.
  - **Ausencia de notificaciones push nativas con cuenta propia (`sanahujadev`):** revisar manualmente GitHub App para saber si terminó un turno puede añadir fricción hasta sumar un aviso ligero.
  - **Seguridad en comentarios y deriva de contexto:** riesgo de *prompt injection* en texto de Issues/PRs y crecimiento excesivo de contexto en hilos largos.
- **Kill Criterion (medible):** la iniciativa se detiene o pivota si, durante **2 semanas consecutivas** de uso real tras `Sprint 009`, se cumple cualquiera de estas condiciones:
  - El promedio de iteraciones de Jules supera **3 corridas por `MSx`** sin mejora viable vía Plan B.
  - La fricción operativa manual (copy/paste, destrabar bloqueos, depurar el entorno remoto) supera **15 minutos por ciclo de `MSx`**.
  - El flujo remoto produce al menos **1 incidente de corrupción** en el entorno de trabajo local o rompe el contrato de commit único en `main`.

---

## 8. Preguntas Abiertas / Puntos a Validar en Sprint `008`

- [ ] **Validación empírica de cuota Google AI Pro / Jules (`M4`):** medir límites reales de uso, caducidad y concurrencia en el spike `008` para confirmar si Jules se mantiene como Plan A o si Plan B pasa a ser el ejecutor primario.
- [ ] **Ejecución desatendida y política de errores/timeouts:** definir en el PDR Técnico de `008` el mecanismo de ejecución sin prompts interactivos, manejo de permisos locales y política de fallo (`state:blocked` con traza resumida vs reintento único).
- [ ] **Presupuesto de contexto al leer hilos de GitHub:** acordar en el PDR Técnico de `008` la ventana estructurada de lectura (body + últimos comentarios relevantes + diff) para respetar la economía de tokens y la frontera de confianza.
- [ ] **Aviso ligero al móvil en v1:** definir si conviene incorporar un aviso mínimo sin estado desde `Sprint 008`/`009` o mantenerlo en `Sprint 011`.

---

## 9. Historial de Iteraciones

- **2026-12-04 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial tras primera sesión *grill-me*. Planteó plano de coordinación en GitHub, activación explícita humana, email/n8n como superficie de control y sprints `008`–`012`.
- **2026-12-04 — v2 (`Arquitecto` + `zitrojj`)**: reestructuración completa tras *grill-me* enfocado en roles, economía real y handovers (4 roles fijos, ciclo completo PDR/ADR + 1 Issue por `MSx`, empaquetado copy/paste en `GO con ajustes`, certificación de ADR en la rama del PR para `Squash & Merge`, labels como único trigger, cuenta `sanahujadev`, sprints `008`–`011`). Auditada por `@Revisor Técnico` con veredicto `Aprobado con condiciones` (`.minisprints/pdr-workflow-remoto-review.md`, sin `🔴`).
- **2026-12-04 — v3 (`Arquitecto`)**: integración completa de condiciones `I1`–`I7` y observaciones menores `M1`–`M5` del dictamen `.minisprints/pdr-workflow-remoto-review.md`: se añade ejecutor intercambiable de `@Ingeniero` (Plan A Jules / Plan B `run:ingeniero` local) y criterios de conmutación; se separan superficies y métrica norte (GitHub web vs móvil); se fija presupuesto máximo de 2 corridas Jules por `MSx`, contrato `ingeniero-sprint` inlinado y evidencia determinista obligatoria en PR; se eleva `Squash & Merge` + `head_sha` verificado a invariante duro; se declara la frontera de confianza (comentarios = datos no confiables) y extensión remota de `arquitecto-revisor`; se purgan detalles técnicos hacia el PDR Técnico del Sprint `008`; y se incorporan umbrales medibles al kill criterion.
- **2026-12-04 — v3 (`Revisor Técnico`)**: `Aprobado limpio` (`.minisprints/pdr-workflow-remoto-review.md`, sección *Re-auditoría v3*). Luz verde para abrir el PDR Técnico del Sprint `008`.
