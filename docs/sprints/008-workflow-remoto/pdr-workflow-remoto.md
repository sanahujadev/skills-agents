# PDR Funcional — Flujo de Trabajo Remoto Asíncrono (GitHub-first)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `aprobado limpio` (`v4.4` — actualizado tras cierre de `ADR-022` `implementado`, `ebc375a`/`9efb1b3`)
> **Fecha de creación:** 2026-12-04
> **Última actualización:** 2026-12-21
> **Cliente / Product Owner:** `zitrojj` (`sanahujadev` en GitHub)
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** una extensión **remota y asíncrona** de la tríada local (`arquitecto-sprint`, `arquitecto-revisor`, `ingeniero-sprint`) que preserva los **4 roles fijos** (`@Arquitecto`, `@Revisor Técnico`, `@Ingeniero` y Human-in-the-Loop), traslada el **plano de coordinación y handovers** desde `.minisprints/` hacia **GitHub** (Issues, PRs y labels), y desacopla los ejecutores por rol (ejecución local desatendida en la PC personal para los tres roles, con **Plan B = `run:ingeniero` local** como ejecutor primario sobre un contrato `Issue MSx → PR` agnóstico al ejecutor; **Plan A = Jules** deprecado tras `ADR-008` `M4`).
- **Para quién es:** para el autor (`sanahujadev`), cuando opera fuera de su PC personal con restricciones reales de superficie y presupuesto:
  - **Superficie única — GitHub web / GitHub App (trabajo, otro ordenador o móvil):** disparar, leer, iterar PDR/ADR, revisar órdenes `MSx`, activar roles locales (`run:arquitecto`, `run:revisor`, `run:ingeniero`), aprobar y ejecutar `Squash & Merge`, sin requerir *copy/paste* manual hacia herramientas externas.
- **Métrica norte:**
  - Desde **GitHub web** (sin acceso directo a la PC personal): completar iteraciones de PDR/ADR, revisiones de órdenes `MSx`, implementación en rama/PR, auditorías de PR y cierres en `main` mediante `Squash & Merge` sin encadenamiento automático.
  - Para la fase de ingeniería (`MSx`): completar el ciclo 100% desde GitHub activando `run:ingeniero` con **≤ 2 corridas por `MSx`** (1 implementación inicial + 1 corrección ante `REQUIERE AJUSTES`).

---

## 1. Resumen Ejecutivo

El flujo local actual opera con alta disciplina frente a la PC personal coordinando la tríada mediante `.minisprints/`. El punto de quiebre aparece cuando el Human-in-the-Loop está fuera de su máquina: no puede leer ni escribir `.minisprints/`, ni avanzar entregas desde GitHub web o el móvil.

Esta iniciativa **no reemplaza** el flujo local, sino que lo extiende con un modelo pragmático alineado a la economía y superficies reales del autor:

1. **Plano de coordinación en GitHub:** cada iteración de PDR/ADR y cada mini-sprint `MSx` se coordina en Issues y PRs de GitHub. El flujo remoto **no depende de `.minisprints/`**.
2. **4 roles fijos con ejecutores locales desacoplados:** `@Arquitecto`, `@Revisor Técnico` y `@Ingeniero` (`run:ingeniero`) se ejecutan de forma desatendida en la PC personal del autor (aprovechando suscripciones locales ya pagadas, sin costos extra de API/VPS/Actions). Tras la medición `M4` en `ADR-008` (y el cierre anunciado de Jules: solo lectura `2026-11-11`, apagado `2026-12-31`, reportado por el autor), **Plan B (`run:ingeniero` local)** asciende a ejecutor primario y **Plan A (Jules)** queda deprecado, conservando el contrato `Issue MSx → PR` agnóstico a futuros ejecutores.
3. **Human-in-the-Loop absoluto y cero auto-encadenamiento:** el único mecanismo de activación son **labels explícitos** (`run:*`) puestos por el humano; los comentarios solo aportan contexto y se tratan como datos no confiables. Cada agente ejecuta exactamente un turno, retira su label de activación, deja un estado de resultado (`state:*`) y se detiene.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **El buzón `.minisprints/` es solo local** | Fuera de la PC nadie puede leer órdenes `MSx` ni dictámenes `*-review.md`; el flujo se detiene por completo. |
| **Restricciones de suscripción y superficies** | Correr los roles en VPS o APIs en CI no es económicamente eficiente frente a suscripciones locales ya pagadas; además, el cierre de Jules (`ADR-008` `M4`) elimina la vía cloud gratuita y exige ejecutar `@Ingeniero` localmente bajo control desde GitHub web. |
| **Fuga de contrato en ejecuciones desatendidas** | Un ejecutor headless invocado en frío puede omitir reglas de `ingeniero-sprint` o desviarse de la orden; sin resolución explícita de la skill y un bloque autocontenido de orden + ajustes, el PR falla la auditoría y consume iteraciones innecesarias. |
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
  - `@Arquitecto` (`arquitecto-sprint`), `@Revisor Técnico` (`arquitecto-revisor`) y `@Ingeniero` (`ingeniero-sprint`) se ejecutan en modo desatendido de un solo turno en la PC personal del autor, mediante ejecutores configurables e intercambiables (sin acoplar el contrato funcional a un CLI o modelo específico).
  - **Human-in-the-Loop (`sanahujadev`):** único operador que decide arquitectura/producto, coloca labels `run:*` y realiza el merge de PRs desde GitHub.
- **[RF-02] Ejecutor intercambiable para `@Ingeniero` sobre contrato único `Issue MSx → PR`:**
  - **Plan B (primario tras `ADR-008` `M4` — `run:ingeniero` local):** `@Ingeniero` se ejecuta de forma desatendida en la PC personal al activarse el label `run:ingeniero`, operando sobre un clon aislado para implementar y probar el `MSx`; el sistema (`poller.sh`) valida la frontera y publica la rama y el PR con tabla de evidencia determinista en nombre de `@Ingeniero`, 100% operable desde GitHub web.
  - **Plan A (deprecado — Jules):** descartado para ejecución activa tras `ADR-008` `M4` (cierre anunciado: solo lectura `2026-11-11`, apagado `2026-12-31`, reportado por el autor). El contrato `Issue MSx → PR` se mantiene agnóstico al ejecutor para admitir futuros ejecutores cloud o locales sin rediseñar el flujo.
- **[RF-03] Honestidad de disponibilidad:** si la PC personal está apagada o sin conexión, las activaciones `run:*` permanecen pendientes en GitHub sin pérdida ni corrupción de estado hasta que la PC vuelva a estar en línea.

### 3.3 Ciclo Completo en GitHub (PDR/ADR y Mini-Sprints)

- **[RF-04] Iteración remota de PDR y ADR vía Issue + PR:** el levantamiento e iteración de un PDR/ADR se coordina mediante un **Issue** (contexto y decisiones) y un **PR de documentación** sobre `docs/sprints/` abierto/actualizado por `@Arquitecto`. `@Revisor Técnico` audita el PR por comentarios; tras los ajustes y el visto bueno, el humano aprueba y mergea el PR en GitHub (nunca `push` directo a `main`).
- **[RF-05] Un Issue independiente por cada `MSx`:** cada mini-sprint vive en su propio **Issue independiente** (enlazado al sprint/PDR). El *body* del Issue contiene la orden vigente redactada por `@Arquitecto`; los dictámenes de `@Revisor Técnico` y las réplicas viven como comentarios; el PR de `@Ingeniero` cierra el Issue (`Closes #<N>`).

### 3.4 Protocolo de Handovers, Presupuesto de Ingeniería y Extensión del Revisor

- **[RF-06] Handover autocontenido hacia `@Ingeniero` (contrato `ingeniero-sprint` explícito):**
  - En **`GO` limpio**, el *body* del Issue redactado por `@Arquitecto` es directamente la orden ejecutable para `run:ingeniero`.
  - En **`GO con ajustes`**, `@Revisor Técnico` **no reescribe** ni altera decisiones de `@Arquitecto`, pero añade al final de su comentario un bloque estructurado de ajustes no decisionales (`🟡`/`🟢`) que `run:ingeniero` consume junto con el *body* intacto del Issue, evitando un turno extra de `@Arquitecto`.
  - En **`NO-GO` (`🔴`)**, no se habilita implementación; `@Arquitecto` realiza triage y actualiza la orden antes de una nueva revisión.
  - **Contrato obligatorio de `ingeniero-sprint`:** toda ejecución remota de `@Ingeniero` resuelve explícitamente la skill local `ingeniero-sprint` y aplica sus guardrails: tests sociables con comentarios `GIVEN / WHEN / THEN / WHY`, prohibición de `Co-Authored-By`, entrega de rama/PR limpia y tabla de evidencia determinista.
- **[RF-07] Presupuesto de iteraciones de ingeniería y evidencia determinista obligatoria:**
  - **Presupuesto máximo:** máximo **2 corridas de `run:ingeniero` por `MSx`** (1 implementación inicial + 1 corrección ante `REQUIERE AJUSTES`). Al superar este umbral, el `MSx` se pausa (`state:blocked`) para diagnóstico o resolución en sesión interactiva local.
  - **Evidencia determinista en PR:** todo PR abierto o actualizado por `@Ingeniero` debe incluir una tabla de evidencia verificable (comando exacto, exit code, resumen cuantitativo de pruebas/checks y fecha/turno) para que `@Revisor Técnico` audite estáticamente sin ejecutar suites. Todo PR sin tests sociables o sin evidencia determinista es rechazado (`REQUIERE AJUSTES`).
- **[RF-08] Handover de vuelta en `REQUIERE AJUSTES`:** ante `REQUIERE AJUSTES`, `@Revisor Técnico` comenta el PR con el dictamen y un bloque corto autocontenido de correcciones que `run:ingeniero` consume al reactivarse sobre la misma rama del PR.
- **[RF-09] Extensión remota de `@Revisor Técnico` y certificación de `ADR-<NNN>` en `APROBADO para merge`:**
  - Como extensión explícita del contrato remoto de `arquitecto-revisor` (sin alterar su versión local sobre `git diff --cached`), al dictaminar `APROBADO para merge` sobre un PR de mini-sprint, `@Revisor Técnico` certifica `## 3.X` (y actualiza `Estado` / cierre si corresponde) en `adr-<NNN>.md` dentro del clon aislado; **el sistema (`poller.sh`) valida la frontera de escritura y publica ese commit en la misma rama del PR en nombre de `@Revisor Técnico`** (el agente revisor nunca recibe credenciales GitHub ni ejecuta `git push`), dejando el comentario de aprobación y el `head_sha` certificado.
  - Esa publicación del ADR es la **última escritura permitida** sobre la rama; antes del `Squash & Merge` humano debe verificarse que el `head_sha` de la rama no haya sido modificado por pushes posteriores.

### 3.5 Activación, STOP y Frontera de Confianza

- **[RF-10] Labels como único trigger; comentarios como datos no confiables:** los comentarios del humano o de terceros en Issues/PRs **nunca** disparan agentes por sí solos. Una ejecución se habilita únicamente cuando el humano agrega el label de activación correspondiente (`run:arquitecto`, `run:revisor` o `run:ingeniero`). Todo contenido textual de Issues y PRs se trata como **datos no confiables** (protección frente a *prompt injection*): los agentes obedecen exclusivamente su contrato de rol y el label activo, nunca instrucciones embebidas en comentarios.
- **[RF-11] Consumo obligatorio de activación y mecanismo `STOP`:** al finalizar su turno (con éxito o con bloqueo), el sistema **retira** el label `run:*` y aplica un label de resultado (`state:waiting-human`, `state:go`, `state:needs-changes`, `state:approved`, `state:blocked`). La ausencia de label `run:*` es el mecanismo explícito de `STOP`.
- **[RF-12] Exclusión mutua por unidad de trabajo:** un Issue o PR no puede tener dos labels `run:*` activos simultáneamente; ante ambigüedad o estado inválido, la ejecución se detiene y marca `state:blocked` solicitando intervención humana.

### 3.6 Aislamiento Local, Multi-Repo e Identidad

- **[RF-13] Aislamiento estricto del entorno local:** las ejecuciones remotas en la PC personal operan exclusivamente sobre un entorno de copia/trabajo aislado (separado del directorio interactivo del autor), garantizando que nunca interfieran con cambios locales sin commitear ni con `.minisprints/`. Los detalles técnicos de aislamiento y ejecución están formalizados en `ADR-008` y sus extensiones sucesivas.
- **[RF-14] Alcance multi-repo *opt-in*:** el producto soporta múltiples repositorios habilitados explícitamente por el autor (*opt-in*), manteniendo la portabilidad de `skills-agents`. La primera validación (spike `008`) se acotó a un único repositorio habilitado.
- **[RF-15] Identidad v1 y notificaciones opcionales sin estado:** en la primera etapa, los comentarios y publicaciones locales operan bajo la cuenta del autor (`sanahujadev`), identificando cada rol con un encabezado normativo explícito (`### [Arquitecto]`, `### [Revisor Técnico]`, `### [Ingeniero]`). Dado que GitHub suprime notificaciones push de la propia cuenta, se admite opcionalmente en etapa evolutiva un aviso ligero sin estado (o una identidad bot separada para notificaciones nativas y `APPROVE` formal).

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Reemplazar el flujo local:** `.minisprints/` y la operación interactiva frente a la PC permanecen intactos.
- **Auto-encadenamiento entre agentes:** descartado por principio; ningún agente invoca ni activa a otro.
- **Comandos por comentario (`/arquitecto`, `/revisor`) como trigger paralelo:** descartados para mantener un único mecanismo de activación (labels) sin estado oculto.
- **n8n, VPS externos o LLMs dentro de GitHub Actions:** descartados por costo y complejidad operativa frente a la ejecución local desatendida.
- **Dependencia de Jules (Plan A):** deprecado tras `ADR-008` `M4` (solo lectura `2026-11-11`, apagado `2026-12-31`, reportado por el autor).
- **Almacenar estado en email o bases de datos externas:** GitHub es la única fuente de verdad del plano de coordinación.
- **Identidad bot separada y branch protection con `APPROVE` obligatorio desde el día uno:** diferidos a la fase evolutiva (ver roadmap vivo [`docs/roadmap.md`](../../roadmap.md)).
- **Colaboración multi-usuario y plataformas no Linux:** fuera de alcance, consistente con la postura *personal-first* y Linux-only de `skills-agents`.

---

## 5. Mapa de Sprints Planificados

> Convención de carpetas vigente en esta iniciativa: `docs/sprints/008-workflow-remoto/<NNN>/` (numeración global única de sprints bajo el directorio de la iniciativa).

| Sprint | Ruta normativa | Objetivo funcional | Estado |
|---|---|---|---|
| **`008`** | `docs/sprints/008-workflow-remoto/008/` | **Contrato remoto + spike mínimo:** definir en PDR técnico el contrato exacto de labels (`run:*`/`state:*`), aislamiento local, frontera de confianza y validar **una sola transición desatendida** (`@Revisor Técnico` auditando un PR en un repo *opt-in*) más la verificación empírica `M4` de cuota Google AI Pro / Jules. | `implementado` (`ADR-008`, `bdbeb09`) |
| **`009`** | `docs/sprints/008-workflow-remoto/009/` | **Loop completo de mini-sprints (`run:ingeniero` primario + certificación de ADR):** 1 Issue por `MSx`, auditoría remota de orden (`run:revisor` en Issue), ejecución local desatendida `run:ingeniero` en clon aislado (rama + PR con evidencia determinista y presupuesto ≤ 2 corridas), certificación controlada de `ADR-<NNN>` (`## 3.X`) con `head_sha` verificado para `Squash & Merge`, más endurecimientos del ejecutor headless (`opencode`). | `implementado` (`ADR-009`, `b2de35e`) |
| **`010`** | `docs/sprints/008-workflow-remoto/010/` | **Iteración remota de PDR/ADR (Issue + PR) y multi-repo *opt-in*:** `@Arquitecto` abriendo/actualizando PRs en `docs/sprints/`, auditoría remota de PDR/ADR por `@Revisor Técnico` y soporte a múltiples repositorios habilitados. | `implementado` (`ADR-010`, `0f6ce52`) |
| **`022`** | `docs/sprints/008-workflow-remoto/022/` | **Hardening del poller remoto (`ISSUE-002`, `ISSUE-003`, `ISSUE-008`):** fallback de retiro `run:*` en `apply_surface_state` preservando `rc`, diagnóstico sanitizado de `ALLOWED_PATHS` (body vs comentario) + `log_blocked` en `poller.log`/`journald`, y subcomando `zpoller labels` para sembrar los 9 labels normativos con `--force`. | `implementado` (`ADR-022`, `ebc375a`/`9efb1b3`) |

> **Sprints futuros / ideas no aprobadas:** `Sprint 011` (automatización local, notificaciones, identidad bot) y demás propuestas diferidas viven en el **roadmap vivo** [`docs/roadmap.md`](../../roadmap.md) (no normativo). La iniciativa `008-workflow-remoto` queda cerrada en `008`–`010`.

---

## 6. Criterios de Éxito

- [x] Desde **GitHub web**, el autor activa un turno con un label `run:*`, verifica el resultado publicado y confirma que el label fue retirado sin disparar pasos posteriores (`ADR-008`, spike `MS3`).
- [x] Un mini-sprint `MSx` se coordina en un Issue independiente con orden ejecutable autocontenida (contrato `ingeniero-sprint` explícito) tanto en `GO` limpio como en `GO con ajustes` (`ADR-009`, `MS2`/`MS6`).
- [x] Bajo **Plan B (`run:ingeniero` primario)**, el `MSx` se completa en **≤ 2 corridas por `MSx`** y el PR entrega tabla de evidencia determinista completa sobre una rama aislada (`ADR-009`, `MS4`/`MS6`).
- [x] Tras `APROBADO para merge`, el sistema publica en nombre de `@Revisor Técnico` la certificación `ADR-<NNN>` (`## 3.X`) en la misma rama del PR con `head_sha` verificado y el `Squash & Merge` humano deja exactamente 1 commit MSX limpio en `main` (`ADR-009`, `MS3`/`MS6`).
- [x] Un PDR/ADR puede iterarse remotamente mediante Issue + PR en `docs/sprints/` sin `push` directo a `main` (`ADR-010`, `MS2`/`MS5`).
- [x] La operación remota nunca altera ni interfiere con el directorio de trabajo local interactivo ni con `.minisprints/`, y el flujo local conserva el 100% de su comportamiento actual (`ADR-008`, `ADR-009`).

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Estabilidad de ejecución desatendida local:** bloqueos por prompts interactivos de permisos, timeouts o formatos de salida transitorios inválidos (como el veredicto transitorio observado en la corrida 1 del spike `008`) al ejecutar roles headless en la PC personal.
  - **Límites de suscripción y latencia en `run:ingeniero` local:** al pasar `run:ingeniero` a ejecutor primario tras la deprecación de Jules (`ADR-008` `M4`), el ritmo de mini-sprints depende de las cuotas y tiempos del CLI/modelo local configurado.
  - **Dependencia de PC encendida:** si la PC personal está apagada o sin red, los roles locales quedan en espera hasta recuperar conectividad.
  - **Ausencia de notificaciones push nativas con cuenta propia (`sanahujadev`):** revisar manualmente GitHub App para saber si terminó un turno puede añadir fricción hasta sumar un aviso ligero.
  - **Seguridad en comentarios y deriva de contexto:** riesgo de *prompt injection* en texto de Issues/PRs y crecimiento excesivo de contexto en hilos largos.
- **Kill Criterion (medible):** la iniciativa se detiene o pivota si, durante **2 semanas consecutivas** de uso real tras `Sprint 009`, se cumple cualquiera de estas condiciones:
  - El promedio de iteraciones de `run:ingeniero` supera **3 corridas por `MSx`** sin mejora viable.
  - La fricción operativa manual (destrabar bloqueos, depurar el entorno remoto, recuperar corridas fallidas) supera **15 minutos por ciclo de `MSx`**.
  - El flujo remoto produce al menos **1 incidente de corrupción** en el entorno de trabajo local o rompe el contrato de commit único en `main`.

---

## 8. Preguntas Abiertas / Puntos Validados en Sprint `008`

- [x] **Validación empírica de cuota Google AI Pro / Jules (`M4`):** resuelta en `ADR-008` `§3.3.3` (100 tareas/día, 15 concurrentes, ventana móvil 24 h; cierre anunciado de Jules solo lectura `2026-11-11` / apagado `2026-12-31` reportado por el autor). Decisión: **Plan B (`run:ingeniero`) primario**, Plan A (Jules) deprecado.
- [x] **Ejecución desatendida y política de errores/timeouts:** resuelta en `ADR-008` (`opencode` headless restringido con `env -u`, `timeout`, `stdin`, fail-closed a `state:blocked`). Queda como mejora para `Sprint 009` endurecer la tasa de `VERDICT:` válido tras el fallo transitorio de la corrida 1.
- [x] **Presupuesto de contexto al leer hilos de GitHub:** resuelto en `ADR-008` mediante ventana acotada de últimos comentarios relevantes y truncado seguro de diffs por líneas (detalles de parámetros en los PDR técnicos).
- [x] **Aviso ligero al móvil:** diferido al roadmap vivo (`docs/roadmap.md` `R-001`); no bloquea el cierre de la iniciativa.

---

## 9. Historial de Iteraciones

- **2026-12-04 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial tras primera sesión *grill-me*. Planteó plano de coordinación en GitHub, activación explícita humana, email/n8n como superficie de control y sprints `008`–`012`.
- **2026-12-04 — v2 (`Arquitecto` + `zitrojj`)**: reestructuración completa tras *grill-me* enfocado en roles, economía real y handovers (4 roles fijos, ciclo completo PDR/ADR + 1 Issue por `MSx`, empaquetado copy/paste en `GO con ajustes`, certificación de ADR en la rama del PR para `Squash & Merge`, labels como único trigger, cuenta `sanahujadev`, sprints `008`–`011`). Auditada por `@Revisor Técnico` con veredicto `Aprobado con condiciones` (`.minisprints/pdr-workflow-remoto-review.md`, sin `🔴`).
- **2026-12-04 — v3 (`Arquitecto`)**: integración completa de condiciones `I1`–`I7` y observaciones menores `M1`–`M5` del dictamen `.minisprints/pdr-workflow-remoto-review.md`: se añade ejecutor intercambiable de `@Ingeniero` (Plan A Jules / Plan B `run:ingeniero` local) y criterios de conmutación; se separan superficies y métrica norte (GitHub web vs móvil); se fija presupuesto máximo de 2 corridas Jules por `MSx`, contrato `ingeniero-sprint` inlinado y evidencia determinista obligatoria en PR; se eleva `Squash & Merge` + `head_sha` verificado a invariante duro; se declara la frontera de confianza (comentarios = datos no confiables) y extensión remota de `arquitecto-revisor`; se purgan detalles técnicos hacia el PDR Técnico del Sprint `008`; y se incorporan umbrales medibles al kill criterion.
- **2026-12-04 — v3 (`Revisor Técnico`)**: `Aprobado limpio` (`.minisprints/pdr-workflow-remoto-review.md`, sección *Re-auditoría v3*). Luz verde para abrir el PDR Técnico del Sprint `008`.
- **2026-12-06 — v4 (`Arquitecto`)**: actualización tras cierre de `ADR-008` (`implementado`, `bdbeb09`): Sprint `008` marcado `implementado`, criterios `§6`/`§8` actualizados, **Plan B (`run:ingeniero` local)** promovido a ejecutor primario y **Plan A (Jules)** deprecado (conforme a `M4` en `ADR-008` `§3.3.3`), superficie unificada en GitHub web/App y alcance de `Sprint 009` realineado al loop completo con `run:ingeniero` + certificación de `ADR-<NNN>`.
- **2026-12-07 — v4.1 (`Arquitecto`)**: integración de observaciones `I1`, `I2` y `M1` de `.minisprints/pdr-009-review.md`: reformulación de `RF-09` (el sistema `poller.sh` valida y publica el commit del ADR en nombre de `@Revisor Técnico`, sin dar `push` al agente), alineación del techo máximo de 2 corridas (`RF-07`) con `PDR-009` `v1` (`1..2`), y purga de nombres de claves técnicas en `§8`.
- **2026-12-07 — v4.1 (`Revisor Técnico` + `Arquitecto`)**: `Aprobado limpio` (`.minisprints/pdr-009-review.md`, Re-auditoría); ajuste editorial `M-a` aplicado en `§6` y `RF-02`.
- **2026-12-07 — v4.2 (`Arquitecto`)**: actualización post-cierre de `ADR-009` (`implementado`, `b2de35e`, `638/638` tests y validación real completa Issue → PR → certificación `ADR` → `Squash & Merge`): Sprint `009` marcado `implementado`, criterios `§6` tildados y Sprint `010` pasado a `en planificación`.
- **2026-12-08 — v4.3 (`Arquitecto`)**: actualización post-cierre de `ADR-010` (`implementado`, `0f6ce52`, `840/840` tests y validación real completa `run:arquitecto` + multi-repo *opt-in*): Sprint `010` marcado `implementado`, los `6/6` criterios de éxito de `§6` completados, y `Sprint 011` movido al roadmap vivo [`docs/roadmap.md`](../../roadmap.md) (no aprobado) por decisión de producto. Iniciativa `008-workflow-remoto` cerrada operativamente.
- **2026-12-21 — v4.4 (`Arquitecto`)**: actualización post-cierre de `ADR-022` (`implementado`, `ebc375a`/`9efb1b3`, `test_remote_poller` `927/927`, `test_zpoller` `33/33`): registrado Sprint `022` (hardening de `remote/poller.sh` y `zpoller labels`) y cerrados `ISSUE-002`, `ISSUE-003` e `ISSUE-008` en `docs/issues.md`.
