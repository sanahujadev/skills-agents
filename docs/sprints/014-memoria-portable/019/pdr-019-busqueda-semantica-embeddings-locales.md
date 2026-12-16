# PDR-019 — Búsqueda Semántica Opcional con Embeddings Locales (`memory/internal/embed`)

> Propuesta de Decisión de Diseño. Documento previo al ADR-019.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` *(opcional / diferido — auditado `Aprobado limpio` en `.minisprints/pdr-019-review.md`; **no abrir `ADR-019` ni implementar hasta completar migración `020`–`021`, 3 semanas de uso real con FTS5 y 3 casos reales donde FTS5 falla**)*
> Fecha de propuesta: 2026-12-16
> Última iteración: 2026-12-16
> Requerimientos relacionados: [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.5`, Sprint `019` opcional); [`../../011-memoria-arquitectonica-mcp/pdr-memoria-arquitectonica-mcp.md`](../../011-memoria-arquitectonica-mcp/pdr-memoria-arquitectonica-mcp.md) (`v2.5`)

---

## Contexto

La memoria arquitectónica (`memory/` / `skills-memory`, `ADR-011`–`016`) opera hoy con búsqueda textual **FTS5** sobre SQLite (`nodes_fts`), ofreciendo latencia sub-milisegundo, cero dependencias externas y binario estático `CGO_ENABLED=0`.

FTS5 resuelve búsquedas por términos literales, pero puede perder relevancia cuando el usuario o un agente formula una consulta por sinónimos o conceptos (p. ej. buscar *"evitar cobros duplicados"* cuando el invariante guardado dice *"idempotencia en pagos"*).

Este PDR técnico deja fijados los criterios arquitectónicos para añadir **búsqueda híbrida (FTS5 + similitud semántica local)** de forma estrictamente opcional, local-first ($0), sin romper `CGO_ENABLED=0` ni contaminar los snapshots JSON portables (`ADR-014`). Su implementación permanece **diferida** hasta confirmar en uso real (tras migrar los datos de Engram en `020`–`021`) que FTS5 se queda corto.

---

## Decisión propuesta

1. **Gate de activación diferida (`M4`):** la aprobación de este PDR congela el diseño técnico de referencia pero **no habilita** abrir `ADR-019` ni escribir código hasta cumplir el gate de entrada (3 semanas de uso real post-migración + al menos 3 casos documentados donde FTS5 falla por diferencia léxica).
2. **Desacoplamiento total del motor mediante HTTP loopback fail-closed (`/v1/embeddings`, `I2`):**
   - `skills-memory` permanece 100% Go puro (`CGO_ENABLED=0`, cero dependencias C++/ONNX/`sqlite-vec`, cero nuevas dependencias en `go.mod`).
   - El paquete `memory/internal/embed` invoca únicamente el endpoint estándar OpenAI-compatible `POST /v1/embeddings` sobre interfaz loopback (compatible con **Ollama**, **LM Studio** o **`llama-server`**).
   - **Loopback siempre fail-closed (`I2`):** se valida la URL con `net/url` exigiendo host `localhost` o IP `net.IP.IsLoopback()`; cualquier URL no-loopback es rechazada siempre sin override posible.
   - **Prohibido encender/apagar el servidor desde agentes o MCP:** el ciclo de vida del runtime local pertenece al sistema operativo (`systemd`/Ollama); `skills-memory` solo intenta la petición HTTP con timeout acotado y degrada automáticamente a FTS5 si el servidor no responde.
3. **Vectores como índice derivado local (1 fila vigente por nodo, `I1`, `I3`, `M1`):**
   - Nueva migración `002_embeddings.sql` creando `node_embeddings` con `node_id TEXT PRIMARY KEY` (una fila vigente por nodo) y columnas `model`, `dims`, `content_hash`, `vector BLOB` y `updated_at`.
   - **Regla de espacio vectorial único:** solo se comparan vectores cuyo `(model, dims)` coincida exactamente con el modelo activo **y** cuyo `content_hash` coincida con el SHA-256 actual de `nodes.title + "\n" + nodes.body` (`I3`, descartando vectores obsoletos en lectura).
   - **Exclusión absoluta de portabilidad (`ADR-014`):** `node_embeddings` **nunca** se incluye en `zmem export` ni en `zmem import`; cada máquina regenera sus vectores localmente si habilita embeddings.
4. **Indexación exclusivamente batch vía `skills-memory --role human embed` (`I5`):**
   - Para evitar latencia o bloqueos en `memory_remember` interactivo (MCP/CLI) y mantener limpia la frontera de escritura por rol, la vectorización corre únicamente en el comando batch `embed` (`--role human` obligatorio, `exit 2` otros). `memory_remember` no llama al servidor HTTP de embeddings.
   - **`--rebuild` atómico (`I3`):** calcula todos los vectores nuevos antes de mutar la tabla y ejecuta el reemplazo (`DELETE` + `INSERT`) dentro de una única transacción `BEGIN IMMEDIATE`; si el servidor falla a mitad de `--rebuild`, los vectores previos permanecen 100% intactos (`exit 1`).
5. **Búsqueda híbrida únicamente en `Recall` (heredada por `ui /api/search`, `I4`, `I6`, `M2`):**
   - `ContextPack` no realiza búsqueda textual y queda fuera del híbrido (solo se verifica que no se vea afectado cuando el servidor está apagado).
   - `query.Service.Recall` (y por delegación `ui /api/search` con `RoleHuman`) ejecuta siempre FTS5 y, cuando embeddings está habilitado y el servidor local responde dentro de timeout, calcula similitud coseno en Go puro en memoria sobre nodos elegibles (mismos filtros de rol, `repo`, `kind`, `status`/`includeSuperseded` y capas que FTS5) y fusiona ambos rankings con **RRF 1-based** y desempate determinista `score DESC, node_id ASC` (`M2`). Si el servidor está apagado o falla → degradación silenciosa a **FTS5 puro**.

---

## Especificaciones Técnicas

### 1. Base de Datos y Configuración (`I1`, `I2`)

- **Nueva migración `memory/internal/store/migrations/002_embeddings.sql` (`I1` — statements separados por línea en blanco `"\n\n"` conforme a `store.migrate`):**

```sql
CREATE TABLE IF NOT EXISTS node_embeddings (
    node_id TEXT PRIMARY KEY REFERENCES nodes(id) ON DELETE CASCADE,
    model TEXT NOT NULL,
    dims INTEGER NOT NULL CHECK (dims > 0),
    content_hash TEXT NOT NULL,
    vector BLOB NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_node_embeddings_model ON node_embeddings(model, dims);
```

*(Almacenamiento `vector BLOB` como array `float32` little-endian: 768 dims = 3.072 bytes por nodo; una fila vigente por nodo, `M1`.)*

- **Regla de activación y precedencia (`I2`):**
  - **Opt-in explícito:** el cliente de embeddings se activa **únicamente** si `SKILLS_MEMORY_EMBED_MODEL` (o `--model` en `embed`) está definido y no vacío. Si está vacío, el sistema opera 100% en FTS5 puro sin abrir ninguna conexión HTTP.
  - **Precedencia:** `flag CLI > variable de entorno > default`.
  - **Variables de entorno:**
    - `SKILLS_MEMORY_EMBED_MODEL`: identificador del modelo abierto local (p. ej. `nomic-embed-text`; vacío = deshabilitado).
    - `SKILLS_MEMORY_EMBED_URL`: default `http://127.0.0.1:11434/v1/embeddings` (solo se usa cuando hay modelo activo). Validada siempre como loopback fail-closed (`localhost` o `net.IP.IsLoopback()`; cualquier otra URL → error inmediato).
    - `SKILLS_MEMORY_EMBED_TIMEOUT_MS`: timeout para consultas interactivas en `Recall` (default `2000` ms).
    - `SKILLS_MEMORY_EMBED_BATCH_TIMEOUT_MS`: timeout por petición en el comando batch `embed` (default `10000` ms).

### 2. Dominio e Invariantes (`I3`, `I6`, `I7`)

- **Matriz completa de roles en lectura híbrida (`I6`, `ADR-012`):**
  - `architect`: **solo Capa 3**.
  - `reviewer`: **Capas 1–3**.
  - `human`: **Capas 1–3** (CLI y `ui /api/search`).
  - `engineer` o desconocido: **rechazado (`exit 2`)**.
  - Los candidatos semánticos aplican exactamente los mismos filtros que FTS5 (`allowedLayers(role)`, `RepoSlug`, `Kind`, `IncludeSuperseded`).
- **Validación de respuesta HTTP y coseno seguro (`I7`):**
  - Rechazar respuestas HTTP `!= 200`, JSON malformado, array vacío, vectores con `NaN`/`Inf`, o `len(vec) == 0`.
  - En coseno: si `dims` difiere del vector de consulta o cualquiera de los dos vectores tiene norma cero → retornar similitud `0` / descartar candidato sin `NaN` ni pánico.
- **Descarte de vectores obsoletos (`I3`):**
  - `content_hash` = SHA-256 hex de `title + "\n" + body`.
  - En `Recall`, toda fila de `node_embeddings` cuyo `(model, dims)` o `content_hash` no coincida con el modelo activo y el texto actual del nodo se ignora (nunca se rankea contenido desactualizado).
- **Degradación garantizada:** `memory_remember`, `memory_recall`, `memory_context_pack`, `zmem ui` y `zmem export/import` operan al 100% con el servidor de embeddings apagado o sin `SKILLS_MEMORY_EMBED_MODEL` configurado.

### 3. Contrato CLI (`skills-memory embed`, `I2`, `I3`)

| Subcomando | Flags | Comportamiento |
|---|---|---|
| `embed` | `--role human` **(obligatorio, `exit 2` otros)**, `--db <path>`, `--url <loopback-url>`, `--model <name>` (o `SKILLS_MEMORY_EMBED_MODEL`, si falta → `exit 2`), `--rebuild`, `--dry-run`, `--json` | Precedencia `flag > env > default`; valida URL loopback fail-closed (`exit 2` si no-loopback). En `--dry-run` no llama al servidor ni modifica SQLite: reporta nodos `to_embed`, `to_skip`, `total`. En corrida normal vectoriza faltantes/obsoletos (`content_hash` o `model` distinto), persiste éxitos y si `failed > 0` retorna `exit 1` para reintento idempotente. En `--rebuild` calcula todos los vectores antes de abrir `BEGIN IMMEDIATE` y reemplaza atómicamente (`DELETE` + `INSERT`); si falla cualquier nodo, aborta sin alterar los vectores previos (`exit 1`). |

### 4. Secuencias Normativas

#### Consulta Híbrida (`query.Service.Recall`, `I4`, `I6`, `M2`)
1. Ejecutar búsqueda FTS5 habitual con los filtros del llamador (`role`, `RepoSlug`, `Kind`, `IncludeSuperseded`, `topK = max(limit*3, 50)`).
2. Si `embed` está habilitado (`model != ""`) y existen filas en `node_embeddings` para `model`:
   - Solicitar vector de consulta (`POST /v1/embeddings`, timeout `SKILLS_MEMORY_EMBED_TIMEOUT_MS`).
   - Si falla, hace timeout o devuelve vector inválido → retornar resultados FTS5 truncados a `limit`.
   - Cargar nodos elegibles (mismos filtros de rol/capas/`repo`/`kind`/`IncludeSuperseded`) con su fila en `node_embeddings` filtrando `model == activeModel && dims == len(queryVec) && content_hash == sha256(title+"\n"+body)` (`I3`).
   - Calcular similitud coseno en Go puro, ordenar top-K (`topK = max(limit*3, 50)`) con desempate `sim DESC, node_id ASC`.
   - Fusionar ambos rankings con **RRF 1-based** (`rank >= 1`, `k = 60`: `score(id) = 1/(60 + rank_fts) + 1/(60 + rank_sem)`, deduplicando por `node_id`), ordenar por **`score DESC, node_id ASC`** (`M2`) y retornar los primeros `limit` nodos.

### Gates de Activación y Dependencias

- **Gate de entrada (obligatorio antes de abrir `ADR-019`):**
  1. Completar migración de Engram (`020`–`021`) y acumular **3 semanas de uso real** con FTS5.
  2. Documentar al menos 3 casos reales donde FTS5 falló en recuperar un hecho relevante existente por diferencia léxica/sinónimos.
- **No regresión:** `memory/go.mod` sin dependencias C/CGO nuevas (`CGO_ENABLED=0` intacto), `portable` (`Snapshot v1`) sin incluir `node_embeddings`, `ContextPack` intacto con servidor apagado, y todas las suites del repositorio en verde.

### Criterios de Aceptación (cuando se active)

- [ ] Migración `001_init.sql → 002_embeddings.sql` se aplica limpiamente sobre una DB existente con datos (statements separados por `"\n\n"`, `I1`), y `zmem export`/`import` producen exactamente el mismo `Snapshot v1` ignorando `node_embeddings` (`I7`).
- [ ] `skills-memory --role human embed` respeta precedencia `flag > env > default`, rechaza URLs no-loopback (`exit 2`, fail-closed) y roles distintos de `human` (`exit 2`), soporta `--dry-run` sin red ni escritura (`I2`), es idempotente por `content_hash`, y `--rebuild` realiza swap atómico preservando vectores previos ante fallo del servidor (`I3`).
- [ ] Suite sociable de `memory/internal/embed` cubre explícitamente todos los bordes (`I7`): endpoint caído, HTTP 500, JSON malformado, `dims` mismatch, `NaN`/`Inf`, vector de norma cero, timeout y `content_hash` obsoleto descartado.
- [ ] `Recall` híbrido (y `/api/search` vía delegación) fusiona FTS5 + coseno con RRF 1-based y desempate determinista, respeta estrictamente aislamiento de capas para `architect` (solo L3), `reviewer` (L1–L3) y `human` (L1–L3) más filtros `repo`/`kind`/`IncludeSuperseded` (`I4`, `I6`), y degrada a FTS5 puro sin error si el servidor está apagado o hace timeout.
- [ ] `CGO_ENABLED=0 go build` y todas las suites (`go test ./...`, `go vet ./...`, suites Bash del repo) pasan al 100%.

---

## Plan de Mini-Sprints (Previsto al Activarse)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Migración `002_embeddings.sql`, persistencia en `memory/internal/store/embeddings.go` y paquete `memory/internal/embed` (cliente HTTP `/v1/embeddings` loopback fail-closed, codificación `float32` LE, `content_hash`, coseno seguro, RRF 1-based determinista y todos los tests de borde con `httptest`, `I1`–`I3`, `I7`). | Gate de 3 semanas + 3 casos reales cumplido, aprobación de `PDR-019` y apertura de `ADR-019`. |
| **MS2** | Integración híbrida en `memory/internal/query` (`Recall` respetando matriz `architect`/`reviewer`/`human` + filtros, `I4`, `I6`), subcomando CLI `skills-memory --role human embed` (`--rebuild` atómico, `--dry-run`, `--json`), tests CLI/query y actualización de `memory/README.md`. | `MS1` completado y certificado en `ADR-019`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **Embeber ONNX Runtime / `llama.cpp` vía CGO en `skills-memory`** | Rechazada | Rompe `CGO_ENABLED=0`, complica compilación/distribución en Linux y añade librerías `.so` C++. |
| **Auto-vectorización en `memory_remember` (MCP/CLI)** | Rechazada (`I5`) | Añade latencia/timeout en guardados interactivos y mezcla escritura de índice derivado en gates de rol; el batch `embed` (`--role human`) mantiene el write-path rápido y limpio. |
| **Carpeta/microservicio propio `embeddings/` en Python** | Rechazada | Añade un tercer toolchain/runtime cuando Ollama / LM Studio ya resuelven `/v1/embeddings` con auto-descarga de RAM. |
| **API cloud de embeddings (Gemini / OpenAI)** | Rechazada | Rompe la postura local-first / offline / $0 y envía notas privadas a terceros. |

---

## Consecuencias

**Positivas:**
- Deja el criterio arquitectónico 100% verificado contra `store`, `query`, `ui`, `mcp` y `portable` sin construir complejidad prematura hoy.
- Cero impacto en `memory_remember`, `ContextPack`, `zmem export/import` y `CGO_ENABLED=0`.

**Negativas o restricciones:**
- Los nodos nuevos requieren correr `skills-memory --role human embed` (o un hook/timer local opcional) para entrar al índice semántico; mientras tanto siguen siendo 100% encontrables vía FTS5.

---

## Módulos afectados (cuando se active)

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/store/migrations/002_embeddings.sql` | Nuevo (`MS1` — tabla derivada `node_embeddings`, separada por `"\n\n"`) |
| `memory/internal/store/embeddings.go` | Nuevo (`MS1` — lectura, upsert y reemplazo atómico `BEGIN IMMEDIATE` de embeddings, `I5`) |
| `memory/internal/embed/embed.go` | Nuevo (`MS1` — cliente HTTP `/v1/embeddings` loopback fail-closed, `content_hash`, coseno y RRF) |
| `memory/internal/embed/embed_test.go` | Nuevo (`MS1` — tests sociables `httptest` cubriendo `I7`) |
| `memory/internal/query/query.go` | Modificado (`MS2` — búsqueda híbrida en `Recall`, heredada por `ui /api/search`, `I4`, `I6`) |
| `memory/internal/query/query_test.go` | Modificado (`MS2` — tests de aislamiento de capas `architect`/`human` y degradación FTS5) |
| `memory/cmd/skills-memory/main.go` | Modificado (`MS2` — subcomando `embed` `--role human`, `--rebuild`, `--dry-run`, `--json`) |
| `memory/cmd/skills-memory/main_test.go` | Modificado (`MS2` — tests CLI `embed` y rechazo `exit 2`) |
| `memory/README.md` | Modificado (`MS2` — documentación de embeddings locales y Ollama/LM Studio) |

---

## Historial de revisión

- **2026-12-16 — `Arquitecto` (v0)**: propuesta técnica inicial dejada en estado `propuesto` (opcional/diferido) fijando contrato `/v1/embeddings` loopback, `node_embeddings` derivado y gate de 3 semanas.
- **2026-12-16 — `Revisor Técnico` (v0)**: `Aprobado con condiciones` (`.minisprints/pdr-019-review.md`, sin `🔴`). Condiciones `I1`–`I7` y menores `M1`–`M4`.
- **2026-12-16 — `Arquitecto` (v1)**: integración completa de `I1`–`I7` y `M1`–`M4` (separador `"\n\n"` en `002_embeddings.sql`, opt-in por `SKILLS_MEMORY_EMBED_MODEL` + loopback siempre fail-closed + `--dry-run`, `--rebuild` atómico + filtro `content_hash` obsoleto en `Recall`, `ContextPack` excluido del híbrido, indexación solo batch `embed` sin tocar `memory_remember`, rol `human` en matriz híbrida, bordes HTTP/norma cero/dims mismatch en aceptación y tabla de módulos con `store/embeddings.go`). Lista para re-auditoría de cierre (permanece diferido sin abrir `ADR-019`).
- **2026-12-16 — `Revisor Técnico` (v1)**: `Aprobado limpio` (`.minisprints/pdr-019-review.md`, sección *Re-auditoría v1*). Sellado `aprobado` como diseño técnico diferido/opcional; no se abre `ADR-019` ni se implementa hasta cumplir el gate (`020`–`021` + 3 semanas de uso real + 3 casos reales donde FTS5 falla).
