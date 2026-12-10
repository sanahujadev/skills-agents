# Protocolo MCP de `arquitecto-revisor`

Servidor `skills-memory-reviewer` (rol fijo `reviewer`, *opt-in*). Lectura de Capas 1–3; escritura limitada a Capa 2. Si el binario `skills-memory` no está disponible o no responde, operar como la versión previa e indicarlo brevemente (`RF-08`).

## Inyección obligatoria en auditorías de orden

En toda auditoría de orden `MSx`, incluido un `GO` limpio, consultar `memory_impact` y `memory_context_pack` sobre los archivos o módulos objetivo. Añadir al dictamen `.minisprints/pdr-<NNN>-ms<X>-review.md` y al handoff hacia `@Ingeniero` un bloque `Invariantes de Capa 2`.

- Los hechos `needs_review` se presentan como contexto pendiente de verificación, nunca como verdad asumida (`I2`).

## Escritura solo en cierre o bloqueo

Registrar hechos de Capa 2 (`invariant`, `gotcha`, `runbook`, `incident`) y aristas (`applies_to`, `contradicts`, `supersedes`) solo en `APROBADO para merge` o en un bloqueo o incidente confirmado, con `memory_remember` y `memory_link`.

- Re-verificar `needs_review -> active` con `memory_status` y `verified_commit`.
- Opcionalmente sincronizar Capa 1 con `memory_ingest`.
- En PRs de documentación, leer Capas 1–3 pero no escribir en `memory/` (`I5`); elevar sugerencias de Capa 3 en el dictamen para `@Arquitecto`.

## Degradación elegante

Si el MCP no está disponible, omitir el bloque o indicar que no está disponible y continuar sin bloquear el `GO`.
