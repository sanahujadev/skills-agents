# PDR Funcional — Memoria Arquitectónica Relacional con MCP (`memory/`)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `en iteración` (`v1` — levantamiento inicial tras sesión *grill-me*; pendiente auditoría de `@Revisor Técnico`)
> **Fecha de creación:** 2026-12-08
> **Última actualización:** 2026-12-08
> **Cliente / Product Owner:** `zitrojj` (`sanahujadev` en GitHub)
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** un **índice relacional tipado con procedencia** y capa de conocimiento blando expuesto vía **MCP** (subpaquete aislado y *opt-in* `memory/` dentro de `skills-agents`, compilado como binario estático en Go con SQLite local centralizado). **No** es un diario orgánico ni una segunda fuente de verdad: `PDR`/`ADR`, Git y `AGENTS.md` siguen siendo las fuentes canónicas; la base guarda únicamente las **aristas de impacto** entre artefactos/repositorios y los **hechos blandos** que no viven en un PDR ni se leen en el código.
- **Para quién es:** para el autor (`zitrojj`) y sus agentes de arquitectura y revisión (`@Arquitecto` y `@Revisor Técnico`) operando sobre múltiples repositorios conectados (p. ej. `dashboard`, `web`, `api`, `skills-agents`) desde su estación Linux (Fedora).
- **Métrica norte:** responder en **una sola consulta MCP** (`impact` / `context_pack`) qué ADRs, contratos cross-repo, invariantes blandos, gotchas y decisiones superadas afectan a un archivo, módulo o repositorio antes de diseñar o auditar un cambio, evitando excavar manualmente commits o romper supuestos de sprints anteriores.

---

## 1. Resumen Ejecutivo

Los sistemas de memoria orgánica genéricos (como Engram) acumulan notas libres que compiten con un flujo disciplinado de `PDR`/`ADR` y terminan generando ruido o hechos obsoletos sin respaldo. Sin embargo, incluso con `PDR`/`ADR` rigurosos, existen dos brechas reales que hoy cuestan tiempo y causan regresiones:

1. **Acoplamiento cross-repo:** múltiples repositorios independientes (`dashboard`, `web`, `api`) con sus propios PDRs están conectados por contratos implícitos (payloads, claves compartidas, orden de despliegue, glosario).
2. **Impacto granular sobre archivos transversales:** archivos tocados en muchos sprints distintos (`SecurityConfig`, `AuthFilter`, `Email.java`) acumulan **invariantes blandos** (*"Email debe ser idempotente"*, *"AuthFilter corre antes que X"*), suposiciones ocultas de ADRs previos, *dead-ends* y gotchas de toolchain/OS que no están explícitos en un único ADR ni en el código.

Este producto resuelve ambas brechas mediante un **grafo en 3 capas con proyecciones estrictas por rol** y un **ingestor determinista sin IA** que construye automáticamente la mitad dura del grafo desde Git y `docs/sprints/`, dejando a `@Arquitecto` y `@Revisor Técnico` únicamente la curación acotada de la capa blanda en gates específicos.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **Contratos cross-repo invisibles** | Cambiar un payload, endpoint o variable en `api` rompe `dashboard` o `web` porque sus PDRs viven en repos separados sin aristas entre sí. |
| **Invariantes blandos ocultos en archivos transversales** | Modificar un archivo transversal (`SecurityConfig`, `Email.java`) rompe supuestos de un sprint pasado que no menciona el archivo en su ADR, obligando a excavar commits. |
| **Pérdida de *dead-ends* y gotchas de toolchain/OS** | Enfoques descartados y trampas operativas (p. ej. `timeout -k`, `jq .[0] // empty`, `${var#\~/}`) no pertenecen a un PDR pero se olvidan y vuelven a morder. |
| **Ruido y deriva en memorias genéricas** | Memorias de texto libre donde cualquier agente escribe cuando quiere duplican ADR/Git y se pudren en semanas sin señal de vigencia. |
| **Contaminación de contexto entre roles** | Exponer listas crudas de archivos y commits a `@Arquitecto` viola su economía de tokens y su nivel de abstracción; dar escritura a `@Ingeniero` introduce ruido. |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Frontera de Fuentes de Verdad (Invariante Duro)

- **[RF-01] Fuente única por tipo de conocimiento:**
  - **Diseño y decisiones formales:** viven en `PDR`/`ADR` (`docs/sprints/`).
  - **Código e historial:** viven en Git.
  - **Reglas obligatorias permanentes del agente:** viven en `AGENTS.md` / `docs/technical-notes.md`.
  - **Grafo de aristas, invariantes blandos, contratos cross-repo, gotchas, *dead-ends*, glosario, incidentes e ideas diferidas:** viven en `memory/` con procedencia obligatoria (`source`: ADR, commit, PR o sesión) y ciclo de vida (`active` | `needs_review` | `superseded`).

### 3.2 Modelo de 3 Capas y Proyecciones Estrictas por Rol

- **[RF-02] Separación de capas de conocimiento:**
  1. **Capa 1 — Grafo duro (Ingestor determinista, sin IA):** aristas objetivas ingeridas desde Git y `docs/sprints/` (commits ↔ archivos tocados ↔ `ADR-NNN`/`PDR-NNN`, relaciones `implements` y `supersedes`). Cero juicio subjetivo.
  2. **Capa 2 — Capa granular de código y operación:** invariantes blandos por archivo/módulo, gotchas de OS/toolchain, recetas/runbooks de debugging, incidentes/postmortems y contradicciones detectadas.
  3. **Capa 3 — Capa macro / conceptual:** contratos cross-repo (`dashboard ↔ web ↔ api`), topología/arquitectura de infraestructura, problemas y soluciones de alto nivel, glosario/lenguaje ubicuo, *dead-ends* de diseño e ideas diferidas (roadmap no aprobado con disparador).
- **[RF-03] Proyecciones obligatorias de lectura y escritura por rol:**
  - **Ingestor (script/comando determinista):** lee Git/`docs/sprints/` y escribe **solo Capa 1** (en cada merge/commit o bajo demanda).
  - **`@Arquitecto` (`arquitecto-sprint`):**
    - **Lee:** **exclusivamente Capa 3** (nunca recibe listas crudas de archivos/commits de Capa 1 ni micro-gotchas de línea de código).
    - **Escribe:** **solo en gates de cierre/aprobación o descarte de PDR** — únicamente hechos y aristas de **Capa 3**.
  - **`@Revisor Técnico` (`arquitecto-revisor`):**
    - **Lee:** **Capas 1 + 2 + 3** (conecta código real con arquitectura e infraestructura; al auditar órdenes `MSx`, inyecta los invariantes relevantes de Capa 2 en los ajustes hacia `@Ingeniero`).
    - **Escribe:** **solo al emitir `APROBADO para merge` (cierre de `MSx`) o al confirmar un bloqueo/incidente real** — únicamente hechos de **Capa 2**, contradicciones y marcado de hechos previos como `needs_review` / `superseded`.
  - **`@Ingeniero` (`ingeniero-sprint`):** **nunca lee ni escribe** en `memory/` (ejecutor puro; si descubre un gotcha lo incluye en su reporte y `@Revisor Técnico` decide si se persiste).
  - **Humano (`zitrojj`):** lectura total (Capas 1 + 2 + 3) y autoridad final para curar, corregir, marcar vigente o eliminar cualquier nodo o arista.

### 3.3 Capacidades Clave y Contrato MCP Acotado

- **[RF-04] Consultas estrella (`impact` y `context_pack`):**
  - Dado un objetivo (archivo, módulo, ADR o repositorio) y el **rol solicitante**, devolver en una sola llamada un paquete compacto, filtrado por la proyección del rol, con procedencia y estado de vigencia.
  - Ejemplo para `@Revisor Técnico` sobre `Email.java`: ADRs/commits que lo tocaron (Capa 1) + invariantes blandos y gotchas (Capa 2) + contratos cross-repo/sprints que dependen de él (Capa 3).
  - Ejemplo para `@Arquitecto` sobre `api`: contratos cross-repo con `dashboard`/`web`, arquitectura de infra, glosario, *dead-ends* e ideas diferidas (solo Capa 3).
- **[RF-05] Superficie MCP mínima y tipada:**
  - Operaciones acotadas y tipadas (sin dumps de texto libre): registrar hecho tipado (`remember`), enlazar entidades (`link`), búsqueda textual con FTS (`recall`), análisis de impacto (`impact`), paquete de contexto por rol (`context_pack`), consulta de ideas diferidas (`roadmap`) e ingesta determinista (`ingest`).
- **[RF-06] Procedencia y frescura obligatorias:**
  - Todo hecho blando requiere procedencia explícita (`source`) y estado (`active`, `needs_review`, `superseded`). Los hechos `needs_review` se muestran marcados como contexto potencialmente obsoleto que debe verificarse antes de asumirlo como verdad.

### 3.4 Frontera de Monorepo, Aislamiento y Degradación Elegante

- **[RF-07] Subpaquete aislado y *opt-in* (`memory/`) dentro de `skills-agents`:**
  - Vive bajo `memory/` con su propio toolchain, build, migraciones, tests y documentación (binario estático en Go + SQLite embebido + MCP stdio; sin Docker, sin `node_modules` y sin daemons).
  - La base SQLite local vive centralizada bajo `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/` y atiende a múltiples repositorios registrados por ruta local.
- **[RF-08] Cero contaminación sobre `install.sh`, `skills/` y `remote/`:**
  - `install.sh` base permanece 100% Bash puro sin dependencias nuevas; la instalación del binario/MCP es *opt-in* aparte.
  - Las skills consumen exclusivamente el contrato MCP (cero acoplamiento a código de `memory/`) y **degradan elegantemente** (no-op / operación normal sin bloqueo) cuando el MCP no está instalado o disponible.
  - Cero regresiones sobre `validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh` (`T7`), `test_install.sh` (`#36`) y `tests/test_remote_poller.sh` (`840` tests).

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Reemplazar `PDR`/`ADR`, Git o `AGENTS.md`:** la base es un índice relacional y capa blanda, nunca una segunda fuente de verdad.
- **Dump libre de diarios de sesión o transcripciones completas:** descartado explícitamente para no repetir el problema de ruido de Engram.
- **Embeddings / búsqueda vectorial en el MVP:** diferidos a etapa evolutiva (`Sprint 015`); el grafo tipado + búsqueda textual FTS5 cubre el 95% de los casos con latencia local instantánea y cero modelos externos.
- **Docker, servidores HTTP multi-usuario, sincronización cloud o soporte no-Linux:** fuera de alcance (postura *personal-first* en Linux / Fedora).
- **Lectura o escritura directa desde `@Ingeniero`:** descartado para preservar pureza de rol y disciplina de escritura.

---

## 5. Mapa de Sprints Planificados

> Convención de carpetas vigente en esta iniciativa: `docs/sprints/012-memoria-arquitectonica-mcp/<NNN>/` (numeración global continuando tras `Sprint 010` implementado y `Sprint 011` diferido en `008-workflow-remoto`).

| Sprint | Ruta normativa | Objetivo funcional | Estado |
|---|---|---|---|
| **`012`** | `docs/sprints/012-memoria-arquitectonica-mcp/012/` | **Núcleo de datos, 3 capas e Ingestor determinista (`memory/` en Go + SQLite FTS5):** modelo tipado de nodos/aristas con procedencia y vigencia, ingestión automática de Git + `docs/sprints/` (Capa 1) y comandos CLI `ingest`, `remember`, `link`, `recall`, `impact`, `context-pack` y `roadmap` con proyecciones por rol. | `planificado` |
| **`013`** | `docs/sprints/012-memoria-arquitectonica-mcp/013/` | **Servidor MCP stdio y curación humana:** exponer el contrato MCP acotado sobre el núcleo de `012` con validación estricta de rol (`architect` / `reviewer` / `human`), gestión de ciclo de vida (`needs_review`/`superseded`) y configuración *opt-in* en clientes locales (`opencode` / Antigravity). | `pendiente` |
| **`014`** | `docs/sprints/012-memoria-arquitectonica-mcp/014/` | **Integración con la tríada (`arquitecto-sprint` / `arquitecto-revisor`) y validación cross-repo:** incorporar el contrato MCP con degradación elegante en ambas skills, validar el flujo real sobre `skills-agents` + repos del autor (`dashboard`/`web`/`api`) y documentar frontera de ownership. | `pendiente` |
| **`015`** | `docs/sprints/012-memoria-arquitectonica-mcp/015/` | **Búsqueda semántica opcional y auditoría de vigencia (evolutivo / opcional):** embeddings locales como palanca sobre FTS5 solo si el volumen de hechos lo justifica, más flujo asistido de revisión de hechos `needs_review`. | `opcional` |

---

## 6. Criterios de Éxito

- [ ] El ingestor determinista construye automáticamente la Capa 1 (commits ↔ archivos ↔ `ADR`/`PDR`) sobre múltiples repositorios locales sin intervención de IA ni duplicar contenido de Git/ADR.
- [ ] Una consulta `impact` / `context_pack` sobre un archivo transversal (p. ej. `remote/poller.sh` o `Email.java`) devuelve en 1 llamada para `@Revisor Técnico` sus ADRs, commits relevantes, invariantes blandos, gotchas y dependencias cross-repo con procedencia y estado de vigencia.
- [ ] Una consulta `context_pack` para `@Arquitecto` devuelve **exclusivamente Capa 3** (contratos cross-repo, infra, glosario, *dead-ends*, roadmap diferido), sin filtrar archivos ni commits de Capa 1.
- [ ] `@Ingeniero` opera sin acceso al MCP; las skills `arquitecto-sprint` y `arquitecto-revisor` funcionan normalmente (degradación elegante) si el binario MCP no está instalado.
- [ ] `install.sh` sigue siendo 100% Bash puro/zero-deps y las 5 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`) pasan al 100% sin regresiones.

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Deriva hacia "otro Engram":** si se relaja el tipado o los gates de escritura, la DB se llena de texto libre sin señal.
  - **Fricción de curación de Capa 2/3:** si registrar un invariante o contrato cross-repo toma demasiados pasos, se deja de usar.
  - **Obsolescencia silenciosa:** hechos blandos desactualizados que nadie marca como `needs_review` generan confianza falsa.
  - **Contaminación de `skills-agents`:** riesgo de que el segundo toolchain (Go) filtre dependencias o rompa contratos del instalador Bash.
- **Kill Criterion (medible):** la iniciativa se detiene o simplifica drásticamente si, tras **3 semanas de uso real** después de `Sprint 014`:
  - Menos del **30%** de los diseños de PDR o auditorías de PR consultan `impact`/`context_pack` de forma útil.
  - Más del **25%** de los hechos devueltos en consultas activas resultan obsoletos o ruido que obliga a ignorarlos.
  - Mantener `memory/` introduce alguna regresión o fricción en el flujo base de `install.sh` o de la tríada local.

---

## 8. Preguntas Abiertas para `PDR-012` (Técnico)

- [ ] Definir en `PDR-012` la convención exacta de identificación de repositorios en la DB (p. ej. slug `owner/repo` derivado de `remote.origin.url` con fallback a nombre de carpeta) para mantener estabilidad si un repo se mueve de ruta local.
- [ ] Definir si la ingesta de Capa 1 se dispara manualmente (`memory ingest`), vía hook git local *opt-in*, o automáticamente al invocar `context_pack`/`impact` cuando el `HEAD` del repo cambió desde la última ingesta.
- [ ] Definir el nombre definitivo del binario CLI/MCP (p. ej. `skills-memory` o `triad-memory`).

---

## 9. Historial de Iteraciones

- **2026-12-08 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial tras *grill-me*: grafo relacional en 3 capas con proyecciones estrictas por rol (`Ingestor` Capa 1, `@Revisor Técnico` Capas 1–3 / escribe Capa 2 en cierre de `MSx`, `@Arquitecto` lee/escribe solo Capa 3 en cierre de PDR, `@Ingeniero` sin acceso), monorepo aislado `memory/` en Go + SQLite FTS5 + MCP stdio sin contaminar `install.sh` ni suites previas, mapa de Sprints `012`–`015`.
