# Protocolo MCP de `arquitecto-sprint` (Capa 3)

Servidor `skills-memory-architect` (rol fijo `architect`, *opt-in*). Sin acceso a Capa 1 ni Capa 2. Si el binario `skills-memory` no está en `$PATH` o no responde, continuar con `docs/sprints/` sin error ni bloqueo (`RF-08`).

## Lectura antes de diseñar

Antes de redactar un PDR o evaluar impacto cross-repo, consultar:

| Tool | Uso |
| --- | --- |
| `memory_context_pack` | Contexto de Capa 3 para el tema. |
| `memory_recall` | Búsqueda de nodos y aristas previas. |
| `memory_roadmap` | Items de roadmap y su estado. |
| `memory_repos` | Metadatos `slug` y `last_ingested_sha` (sin `root_path`, `D1`). |

## Escritura solo en gates de decisión

Registrar nodos y aristas únicamente al aprobar un PDR, descartar un enfoque (`dead_end`) o diferir un sprint (`roadmap_item`). Nodos válidos: `contract`, `infra`, `solution`, `glossary`, `dead_end`, `roadmap_item`. Aristas válidas: `cross_repo_contract`, `depends_on`, `defers`, `supersedes`.

- Usar `memory_remember`, `memory_link` y `memory_status` con `source` explícito: `pdr:NNN`, `adr:NNN` o `roadmap:R-NNN`.
- Prohibido usar el MCP como diario orgánico de sesión.

## Degradación elegante

Si el servidor no está configurado o falla, operar como la versión previa: leer `docs/sprints/`, mantener el flujo y no emitir errores.
