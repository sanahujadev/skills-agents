# PDR Funcional — Memoria Portable, Dashboard Local y Ergonomía (`zmem`)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `aprobado limpio — implementación base completa (014–016)` (`v2.5` — embeddings opcionales renumerados `017 → 019` por `017-remote-ergonomia`)
> **Fecha de creación:** 2026-12-10
> **Última actualización:** 2026-12-10
> **Cliente / Product Owner:** `zitrojj` (`sanahujadev` en GitHub)
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** la evolución operativa de la memoria arquitectónica (`memory/` / `skills-memory`, implementada en `ADR-011`–`013`) para dotarla de **portabilidad sin colisiones entre equipos** (portátil ↔ PC mediante snapshots JSON), **exploración visual local de solo lectura** (Dashboard web efímero en `localhost` incluyendo auditoría visual de hechos `needs_review`), **instalación *opt-in* ergonómica** desde `install.sh` (con DX de pre-check de Go, conexión MCP asistida e idempotente para herramientas del autor y alias de shell interactiva **`zmem`**).
- **Para quién es:** para el autor (`zitrojj`), que opera sobre los mismos repositorios desde más de una máquina Linux (portátil y PC principal) y necesita inspeccionar el grafo de conocimiento, revisar hechos `needs_review`, conectar los MCPs a OpenCode/Antigravity sin edición silenciosa y transferir su memoria curada sin romper el instalador base.
- **Métrica norte:**
  - Transferir hechos de Capa 2 y Capa 3 entre portátil y PC en **un solo comando** (`zmem export` → `zmem import`) con **0 colisiones** y **0 sobrescrituras** de rutas locales (`root_path`).
  - Inspeccionar cualquier repositorio, nodo, arista o hecho `needs_review` desde el navegador local (`zmem ui`) en **< 5 segundos**, sin escribir SQL ni memorizar flags CLI.
  - Habilitar `skills-memory`, su conexión MCP asistida y el alias `zmem` de forma *opt-in* desde `install.sh` manteniendo el **100% de compatibilidad zero-deps** para instalaciones estándar sin Go y el aislamiento `C1` fuera de `$PATH`.

---

## 1. Resumen Ejecutivo

Tras completar la base de `memory/` en los Sprints `011`–`013` (`ADR-011`, `ADR-012`, `ADR-013`), el sistema ya ingiere Capa 1 y sirve consultas MCP con proyecciones estrictas por rol. Al iniciar la ventana de 3 semanas de uso real entre portátil y PC principal aparecen cuatro fricciones operativas concretas:

1. **Aislamiento por máquina:** los hechos blandos curados (Capa 2 y Capa 3) viven en SQLite local sin un mecanismo seguro e idempotente para moverlos del portátil al PC.
2. **Baja visibilidad humana:** explorar nodos, relaciones cross-repo y hechos `needs_review` únicamente por CLI dificulta auditar la salud de la memoria en el día a día.
3. **Fricción de instalación y diagnóstico de Go:** instalar `memory/` hoy está desconectado de `install.sh` y si falta `go` no orienta al usuario según su gestor de paquetes.
4. **Brecha de conexión MCP en clientes:** tras instalar `skills-memory`, OpenCode y Antigravity siguen sin ver `skills-memory-architect` ni `skills-memory-reviewer` hasta configurar manualmente sus JSON.

Esta iniciativa resuelve estas brechas en **tres sprints cortos e independientes (`014`–`016`)**, manteniendo `install.sh` en Bash puro zero-deps por defecto, `skills-memory` fuera de `$PATH` (`C1`), y empujando los embeddings opcionales al `Sprint 019` diferido hasta completar la evaluación empírica de 3 semanas.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **Sin sincronización portátil ↔ PC** | Los invariantes, gotchas y contratos cross-repo curados en el portátil quedan atrapados en esa máquina o requieren manipulación riesgosa de SQLite. |
| **Fragilidad de dumps `.sql` crudos en SQLite** | Los volcados SQL nativos mezclan DDL, tablas internas FTS5, IDs autoincrementales locales (`edges.id`) y rutas específicas por máquina (`repos.root_path`). |
| **Exploración y auditoría `needs_review` solo por CLI** | Revisar el grafo de impacto o detectar hechos obsoletos únicamente por terminal añade fricción durante el periodo de validación de 3 semanas. |
| **Instalación desconectada, sin guía de Go y sin registro MCP** | Falta un punto de entrada *opt-in* desde `install.sh` que guíe si falta Go, permita conectar los MCPs a OpenCode/Antigravity de forma explícita e idempotente (`014 RF-08`), y ofrezca un alias corto (`zmem`) sin romper el aislamiento `C1` ni el contrato zero-deps (`011 RF-08`). |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Principios Rectores (Invariantes de Producto)

1. **Cero ruptura de `011 RF-08` (flujo por defecto zero-deps):** `install.sh` sigue siendo 100% Bash puro y nunca requiere Go ni compila `memory/` por defecto en ejecuciones no interactivas. Los hooks *opt-in* (`--with-memory` / oferta TUI) degradan limpiamente (`exit 0`) si falta el entorno.
2. **Binario único Go para toda la lógica de memoria:** `export`, `import` y `ui` son subcomandos nativos de `skills-memory` (sin scripts ETL externos, sin Docker y sin dependencias externas de frontend).
3. **Aislamiento `C1` preservado (`skills-memory` fuera de `$PATH`):** el binario canónico permanece instalado fuera de `$PATH` (`${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory`). El alias ergonómico `zmem` se implementa como **alias/función de shell interactiva** (no como binario en `~/.local/bin`), de modo que los subprocesos no interactivos (`run:ingeniero`) siguen sin verlo en `$PATH`.
4. **Dashboard estrictamente de solo lectura:** la interfaz web no expone operaciones CRUD ni mutaciones de base de datos, preservando intactas las fronteras de rol y escritura de `ADR-012`.
5. **Prohibida la edición silenciosa de configuraciones externas:** ninguna herramienta del proyecto modifica `~/.config/opencode/opencode.json`, configuraciones de Antigravity ni el rc de shell sin confirmación explícita o flag opt-in dedicado.

### 3.2 Matriz de Roles para Nuevos Subcomandos (`I1`, `ADR-012`)

Todos los nuevos subcomandos respetan la proyección de roles de `ADR-012` y rechazan explícitamente roles insuficientes o desconocidos (con tests sociables obligatorios):

| Subcomando | Roles permitidos (`--role` obligatorio, `ADR-012 C5`) | Capas / Alcance | Roles rechazados explícitamente (`exit 2`) |
|---|---|---|---|
| `export` | `human`, `reviewer` (sin default) | Lectura Capas 1–3 (por defecto exporta Capas 2 y 3 + referencias requeridas) | `architect`, `engineer`, ausente o desconocidos |
| `import` | `human` únicamente (sin default) | Escritura transaccional de Capa 2/3 y registro de repos (preservando rutas locales) | `architect`, `reviewer`, `engineer`, ausente o desconocidos |
| `ui` | `human` únicamente (sin default) | Lectura Capas 1–3 en navegador local (`127.0.0.1`), 100% solo lectura | `architect`, `reviewer`, `engineer`, ausente o desconocidos |

### 3.3 Portabilidad de Datos (`export` / `import` en JSON)

- **[RF-01] Exportación en snapshot JSON tipado y versionado:**
  - `export` genera un snapshot JSON legible, versionado (`schema_version`) y auditable en `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/exports/` por defecto (evitando contaminar el árbol Git; salida configurable mediante flag `--out`).
  - Omite claves internas locales (`edges.id`) y tablas derivadas reconstruibles (índice textual FTS5).
  - Soporta filtrado por alcance (por defecto Capa 2 y Capa 3 completas, o por repositorio), garantizando las referencias necesarias para preservar integridad en destino.
- **[RF-02] Importación idempotente, transaccional y sin colisiones:**
  - `import` procesa un snapshot JSON dentro de una única transacción atómica (todo o nada), soporta modo simulación (`--dry-run`) y reporta contadores exactos (**insertados, actualizados y omitidos**).
  - Resuelve conflictos de nodos por identidad lógica con política por defecto **`--on-conflict newest`** (actualiza solo si `updated_at` entrante es más reciente; opciones explícitas `skip` / `overwrite`), y aristas por clave natural (`from`, `to`, `relation`), eliminando toda colisión de claves autoincrementales.
  - Preserva intactos los datos específicos de la máquina destino en repositorios ya registrados (`root_path` y `last_ingested_sha`); para repositorios nuevos en destino, los registra sin inventar rutas falsas y reporta la vinculación local pendiente.
  - Maneja de forma determinista las aristas de Capa 2/3 hacia nodos de Capa 1 aún no ingeridos en destino (detalle de *stubs* mínimos vs. pre-ingesta a formalizar en `PDR-014` técnico), sin estados corruptos ni fallos silenciosos.

### 3.4 Dashboard Web Local de Solo Lectura (`ui`)

- **[RF-03] Servidor local efímero, aislado y de solo lectura:**
  - `ui` levanta una interfaz web local bajo demanda (sin daemon permanente, detenible con `Ctrl+C`), vinculada estrictamente a `127.0.0.1:<puerto>` (nunca `0.0.0.0`).
  - Todos los activos web viajan embebidos dentro del binario único Go (cero `node_modules`, cero Docker) y la interfaz es **100% solo lectura** (sin endpoints de escritura ni CRUD).
- **[RF-04] Vistas de exploración y auditoría visual de vigencia:**
  - **Vista tabular:** exploración filtrable y paginada de repositorios, nodos y aristas (por capa `1/2/3`, tipo, estado `active`/`needs_review`/`superseded` y repositorio).
  - **Vista concepto a concepto:** ficha de detalle de cada nodo con procedencia (`source`), commit verificado, aristas entrantes/salientes y navegación interactiva por el grafo de impacto.
  - **Búsqueda instantánea:** buscador conectado al índice textual FTS5.
  - **Vista dedicada `needs_review`:** listado focalizado de hechos marcados para revisión con su procedencia y señal de drift, absorbiendo la mitad de auditoría visual del antiguo `014` de `011-memoria-arquitectonica-mcp`.

### 3.5 Instalación *Opt-In*, DX de Go, Conexión MCP Asistida y Alias `zmem` (`016`)

- **[RF-05] Activación explícita *opt-in* en `install.sh`:**
  - `install.sh` incorpora la bandera explícita `--with-memory` y una oferta opcional al final del **flujo interactivo TUI (TTY)** (`M1`; nunca compila ni instala `skills-memory` por defecto en ejecuciones no interactivas sin `--with-memory`).
- **[RF-06] Pre-checks *fail-fast* no bloqueantes y DX concreta de Go (`I4` / `RN-1`):**
  - Antes de delegar en `memory/scripts/install-memory.sh`, `install.sh` valida existencia del script, disponibilidad de `go`, versión mínima compatible (`go >= 1.24.0` según `memory/go.mod`) y permisos de escritura en `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin`.
  - Cuando `go` no está instalado o no está en `$PATH`, `memory/scripts/install-memory.sh`:
    - Detecta el gestor de paquetes vía `command -v` en orden determinista (`dnf`, `apt-get`, `pacman`, `zypper`, `apk`, `yum`, `brew`), **sin ejecutar `sudo` ni instalar nada**.
    - Imprime por `stderr` el comando sugerido para ese gestor (p. ej. `sudo dnf install golang` en Fedora, `sudo apt-get install golang-go` en Debian/Ubuntu), o fallback a `https://go.dev/dl/` si no se detecta ninguno.
    - Advierte explícitamente el requisito mínimo **`go >= 1.24.0`** (avisando que si la distro provee una versión inferior se use el enlace oficial).
    - **Compatibilidad:** conserva la línea `error: go is not installed or not in PATH` y **`exit 1`** en `install-memory.sh` (sin romper contratos existentes).
  - Cuando `install.sh --with-memory` (o la oferta TUI) recibe fallo de pre-check o compilación, explica claramente qué falló y por qué se omite `skills-memory`, **degradando de forma no bloqueante (`exit 0` en `install.sh`, salvo flag CLI inválido)**.
- **[RF-07] Alias ergonómico `zmem` en shell interactiva (`I2`):**
  - Para preservar `C1` (`skills-memory` fuera de `$PATH`), `zmem` se configura como **alias de shell interactiva** (bloque delimitado e idempotente en el archivo rc del usuario, únicamente bajo opt-in explícito; si se declina, se imprime la línea lista para copiar), nunca como binario en `~/.local/bin`.
  - El ciclo de vida incluye remoción limpia del bloque delimitado al desinstalar la memoria opcional.
- **[RF-08] Conexión MCP asistida e idempotente para herramientas del autor (Opción A):**
  - Bajo confirmación interactiva explícita o bandera opt-in dedicada (`--configure-mcp`), detecta configuraciones existentes de herramientas compatibles (OpenCode `~/.config/opencode/opencode.json` y Antigravity), realiza un **merge JSON idempotente y validado** inyectando/actualizando únicamente las entradas `skills-memory-architect` y `skills-memory-reviewer` con la ruta real instalada del binario — **sin alterar ni pisar** servidores existentes (`context7`, `engram`, etc.).
  - Si el usuario declina la escritura asistida (o en modo no interactivo sin `--configure-mcp`), no modifica archivos externos e imprime el bloque JSON ya renderizado con la ruta real listo para copiar/pegar.

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Reescribir `install.sh` en Go o exigir Go para instalar skills:** descartado por violar `011 RF-08` (flujo base zero-deps).
- **Exponer `zmem` o `skills-memory` en `~/.local/bin` / `$PATH`:** descartado para preservar intacto el aislamiento `C1` frente a subprocesos no interactivos (`run:ingeniero`).
- **Autoeditar configuraciones de OpenCode, Antigravity o rc de shell en silencio:** prohibido; toda escritura sobre archivos de configuración externos exige confirmación explícita o flag opt-in.
- **Operaciones CRUD / edición desde el Dashboard web:** descartado deliberadamente; la UI es 100% solo lectura.
- **Formato `.sql` crudo como transporte de `import`:** descartado frente a JSON tipado y versionado.
- **Bootstrap de `remote.conf` e integración `--with-remote` en `install.sh` (`RN-2`):** fuera del alcance de esta iniciativa; registrado en [`docs/roadmap.md`](../../roadmap.md) (`R-003`) bajo el ámbito de `008-workflow-remoto`.
- **Embeddings / búsqueda vectorial en `014`–`016`:** diferidos al `Sprint 019` opcional (sujetos a las 3 semanas de uso real; vectores regenerables localmente, nunca en snapshots JSON).

---

## 5. Mapa de Sprints Planificados

> Convención de carpetas vigente: `docs/sprints/014-memoria-portable/<NNN>/` con numeración global única continuando tras `ADR-013`. Sustituye y desdobla el `014` opcional previo de `011-memoria-arquitectonica-mcp` (actualizado en `v2.5`), moviendo embeddings al `Sprint 019` opcional (los sprints `017`–`018` pertenecen a [`017-remote-ergonomia`](../017-remote-ergonomia/pdr-remote-ergonomia.md)).

| Sprint | Ruta normativa | Objetivo funcional | Estado |
|---|---|---|---|
| **`014`** | `docs/sprints/014-memoria-portable/014/` | **Portabilidad JSON (`export` / `import` sin colisiones):** snapshot JSON versionado en `XDG_DATA_HOME/skills-agents-memory/exports/`, matriz de roles (`I1`), importación transaccional idempotente con `--on-conflict newest` y `--dry-run`, preservación de `root_path` local, manejo determinista de aristas hacia Capa 1 y reporte exacto de contadores. | `implementado` (`ADR-014`, `c0e886d`) |
| **`015`** | `docs/sprints/014-memoria-portable/015/` | **Dashboard web local de solo lectura (`ui`):** servidor efímero en `127.0.0.1` (`human` únicamente, `I1`) con activos embebidos en el binario Go, vistas tabular, concepto/grafo, búsqueda FTS5 instantánea y vista dedicada de hechos `needs_review`. | `implementado` (`ADR-015`, `1780d7d`) |
| **`016`** | `docs/sprints/014-memoria-portable/016/` | **Integración *opt-in* en `install.sh`, DX de Go (`RN-1`), conexión MCP asistida y alias `zmem`:** `--with-memory` + oferta en TUI (TTY), pre-checks fail-fast no bloqueantes con detección de gestor de paquetes + advertencia `go >= 1.24.0`, merge JSON asistido e idempotente para OpenCode/Antigravity (`--configure-mcp`), alias de shell interactiva `zmem` (preservando `C1`), actualización de `README.md` y cobertura en `tests/test_install.sh` + `memory/scripts/test_install_memory.sh`. | `implementado` (`ADR-016`, `abd3fcd`) |
| **`019`** | `docs/sprints/014-memoria-portable/019/` | **Búsqueda semántica opcional con embeddings locales (opcional / diferido):** activar solo si tras 3 semanas de uso real FTS5 resulta insuficiente; vectores regenerables localmente y excluidos de los snapshots JSON. | `opcional` |

---

## 6. Criterios de Éxito

- [x] Un snapshot exportado en el portátil (`skills-memory --role human export`) se importa limpiamente en el PC (`skills-memory --role human import`) con **0 colisiones**, preservando `root_path` local y mostrando contadores exactos (incluyendo `--dry-run`) (`ADR-014`, `c0e886d`).
- [x] Re-importar el mismo snapshot dos veces consecutivas es 100% idempotente (`0` duplicados en nodos y aristas; índice FTS5 consistente) y los subcomandos `export`/`import`/`ui` rechazan roles no autorizados con `exit 2` según la matriz `§3.2` (`ADR-014`, `ADR-015`).
- [x] `skills-memory --role human ui` levanta en `127.0.0.1`, permite filtrar tablas, navegar concepto a concepto por aristas, buscar vía FTS5 y revisar hechos `needs_review`, sin exponer ninguna operación de escritura ni requerir dependencias externas (`ADR-015`, `2fa95ff`/`1780d7d`).
- [x] `memory/scripts/install-memory.sh` ante Go ausente conserva `error: go is not installed or not in PATH` + `exit 1`, sugiere el comando por gestor de paquetes y advierte `go >= 1.24.0` (verificado con gestor simulado y fallback en `memory/scripts/test_install_memory.sh`, `83/83`, `ADR-016` `5f706c2`).
- [x] `./install.sh` sin `--with-memory` mantiene comportamiento idéntico zero-deps; con `--with-memory` (o aceptando en prompt post-TUI) instala `skills-memory`, ofrece conexión MCP asistida idempotente (`setup-mcp`, sin tocar `context7`/`engram`) y alias de shell `zmem` preservando `C1`, limpia `zmem` en `uninstall` y degrada limpiamente (`exit 0`) si falta Go o falla la compilación (`ADR-016`, `aeb0f1c`/`abd3fcd`).
- [x] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh` `44/44`, `test_remote_poller.sh` `840/840`, `memory/scripts/test_install_memory.sh` `83/83` y `go test ./...` `9/9` + `go vet` en `memory/`) pasan al 100% sin regresiones (`I5`, `ADR-016`).

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Aristas huérfanas al importar solo Capa 2/3:** si una arista exportada referencia un nodo de Capa 1 aún no ingerido en destino, una estrategia ingenua de FK puede abortar la importación.
  - **Conflictos de frescura entre máquinas:** editar el mismo hecho en portátil y PC requiere una política determinista (`--on-conflict newest`).
  - **Edición corrupta de configs de clientes (`opencode.json` / Antigravity):** un merge JSON mal validado podría romper otros MCPs del usuario (`context7`, `engram`); exige validación estricta previa a escritura atómica y confirmación explícita.
  - **Acoplamiento accidental en `install.sh`:** delegar toda la lógica de Go en `memory/scripts/install-memory.sh` mantiene `install.sh` limpio y previene regresiones en `test_install.sh`.
- **Kill Criterion (medible):** la iniciativa se detiene o recorta si:
  - El flujo `export`/`import` provoca al menos **1 pérdida de datos o sobrescritura de `root_path` local** en pruebas de uso real portátil ↔ PC.
  - La integración `--with-memory` rompe alguna garantía zero-deps de `install.sh` o falla la degradación no bloqueante en un entorno sin Go.
  - La conexión MCP asistida corrompe o pierde entradas existentes (`context7`, `engram`) en pruebas sobre configuraciones reales.

---

## 8. Preguntas Abiertas para el Cliente

*Sin preguntas abiertas de producto pendientes para iniciar `PDR-014` (`M2`): las políticas de producto (`--on-conflict newest`, salida por defecto en `XDG_DATA_HOME/skills-agents-memory/exports/`, `zmem` como alias de shell interactiva y conexión MCP asistida opt-in) quedaron cerradas. El detalle técnico de stubs de Capa 1 en aristas y formato exacto del snapshot JSON se formaliza en el PDR Técnico `014`.*

---

## 9. Historial de Iteraciones

- **2026-12-10 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial a partir de `.minisprints/roadmap-memory-mcp.md`. Acuerda iniciativa independiente `014-memoria-portable`, JSON tipado para `export`/`import`, Dashboard solo lectura en `127.0.0.1`, `--with-memory` en `install.sh` y alias `zmem`; sprints `014`–`016` y embeddings al `017` opcional.
- **2026-12-10 — v1 (`Revisor Técnico`)**: `Aprobado con condiciones` (`.minisprints/pdr-memoria-portable-review.md`, sin `🔴`). Condiciones `I1`–`I6` (matriz de roles, aislamiento `C1` de `zmem`, reconciliación `011 RF-08`/roadmap, **RN-1** DX Go, `test_install_memory.sh`, **RN-2** remoto) y `M1`–`M4`.
- **2026-12-10 — v2 (`Arquitecto` + `zitrojj`)**: integración completa de `I1`–`I6`, `RN-1`, `M1`–`M4` y nuevo requerimiento de conexión MCP asistida e idempotente (`RF-08`, Opción A): matriz explícita de roles (`§3.2`), `zmem` como alias de shell interactiva preservando `C1`, DX concreta de Go (`dnf`/`apt-get`/`pacman`/`zypper`/`apk`/`yum`/`brew`, `go >= 1.24.0`, conservación de error/`exit 1` en `install-memory.sh` y degradación `exit 0` en `install.sh`), `memory/scripts/test_install_memory.sh` en §6, reconciliación en `011/pdr-memoria-arquitectonica-mcp.md` (`v2.4`) y registro de `RN-2` como `R-003` en `docs/roadmap.md`. Lista para cierre de auditoría y pase a `PDR-014` técnico.
- **2026-12-10 — v2 (`Revisor Técnico`)**: `Aprobado limpio` (`.minisprints/pdr-memoria-portable-review.md`, sección *Re-auditoría v2*). Luz verde para abrir `PDR-014` técnico; observaciones `O1`–`O4` (rutas/esquema MCP, merge atómico con backup, punto de entrada `--configure-mcp` y rc por `$SHELL`) quedan registradas como entradas normativas para `PDR-016`, y `O5`–`O6` aplicados al sellar este documento.
- **2026-12-10 — v2.1 (`Arquitecto`)**: sincronización puntual de `§3.2` (`C1` de `.minisprints/pdr-014-review.md`): se retira `(default)` en `export`/`import`/`ui` para alinear explícitamente con `ADR-012 C5` (`--role` obligatorio sin default; rol ausente o prohibido → `exit 2`).
- **2026-12-10 — v2.2 (`Arquitecto`)**: actualización post-cierre de `ADR-014` (`implementado`, `c0e886d`): Sprint `014` marcado `implementado`, criterios `§6` de portabilidad tildados y Sprint `015` pasado a `en planificación` (`PDR-015` `v0`).
- **2026-12-10 — v2.3 (`Arquitecto`)**: actualización post-cierre de `ADR-015` (`implementado`, `1780d7d`): Sprint `015` marcado `implementado`, criterios `§6` de Dashboard/roles tildados y Sprint `016` pasado a `en planificación` (`PDR-016` `v0`).
- **2026-12-10 — v2.4 (`Arquitecto`)**: cierre de la implementación base de `014-memoria-portable` (`014`–`016`) tras sellar `ADR-016` (`implementado`, `abd3fcd`): Sprint `016` marcado `implementado` y `6/6` criterios de éxito de `§6` completados. El `Sprint 017` (embeddings locales) permanece `opcional` sujeto a la evaluación empírica de 3 semanas de uso real; `R-003` (bootstrap `remote.conf` + `--with-remote`) permanece registrado en `docs/roadmap.md`.
- **2026-12-11 — v2.5 (`Arquitecto`)**: renumeración de embeddings opcionales (`017 → 019`, `I1` de `.minisprints/pdr-remote-ergonomia-review.md`) al promoverse [`017-remote-ergonomia`](../017-remote-ergonomia/pdr-remote-ergonomia.md) (`017`–`018`).
