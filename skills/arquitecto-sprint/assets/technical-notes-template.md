# Technical Notes — [Nombre del Proyecto]

> **Propósito:** Documento vivo de gobernanza técnica específica del repositorio. Completar **únicamente** con decisiones, rutas, tipos, límites numéricos y comandos concretos del proyecto destino. Prohibido repetir teoría genérica de SOLID, Arquitectura Hexagonal o TDD ya cubierta por las skills.

## 1. Filosofía Operativa, Infraestructura y Presupuesto

- **Postura de costos y disponibilidad:** [ej. Monolito modular / serverless / presupuesto acotado]
- **Topología de despliegue y límites:** [ej. CPU/RAM máximos, timeouts de gateway, regiones]
- **Servicios o dependencias vetadas:** [Listado concreto de servicios externos o librerías no permitidas]

## 2. Arquitectura, Pureza de Dominio y Convenciones de Stack

- **Paquetes y capas del proyecto:** [Rutas exactas de `domain`, `application`, `infrastructure`]
- **Imports prohibidos en dominio:** [ej. anotaciones de framework, clientes HTTP, ORM en entidades]
- **Estructuras de datos e inmutabilidad:** [ej. `record`, `dataclass(frozen=True)`, value objects]
- **Convención de mapeo y excepciones tipadas:** [ej. `Domain / Item / Mapper` y jerarquía concreta de errores]

## 3. Transversalidad, Núcleo Compartido y Deuda Técnica Aceptada

- **Inventario de núcleo compartido (reuso obligatorio):**
  - `[ruta/al/shared-vo]` — [Propósito y cuándo reutilizarlo]
- **Deuda técnica conocida (no tocar fuera de sprint asignado):**
  - `[ruta/o/modulo]` — [Limitación aceptada y motivo]

## 4. Base de Datos, Índices y Eficiencia de Consultas

- **Operaciones prohibidas en el motor activo:** [ej. `Scan`, `SELECT *`, joins sin índice]
- **Exclusividad sobre esquema e índices:** [Regla de aprobación humana para migraciones, índices o GSIs]
- **Precisión temporal, nulos y palabras reservadas:** [ej. UTC ISO-8601, manejo estricto de `null`]

## 5. Seguridad, Control de Acceso y Protección de Recursos

- **Límites de tráfico y anti-abuso:** [Políticas de *rate limiting*, validación previa a escrituras costosas]
- **Caché y fugas de memoria:** [Tamaños acotados, TTLs obligatorios, prohibición de caché sin límite]
- **Auditoría y RBAC:** [Eventos obligatorios de `AuditLog` y verificación de permisos en casos de uso]

## 6. Observabilidad, Correlación y Disparadores de Alarma Crítica

- **Identificadores de correlación obligatorios:** [ej. `traceId`, `requestId`, `tenantId`]
- **Literales exactos de log que disparan alertas reales:** [ej. `[CRITICAL_BILLING_MISMATCH]` — no usar fuera de su condición exacta]

## 7. Clasificación de Tests, Tags y Scripts Operativos

- **Tags y grupos de pruebas del repositorio:** [ej. `unit`, `integration`, `smoke`]
- **Wrappers y comandos exactos obligatorios:**
  - Build / Test: `[comando exacto del proyecto]`
  - Linter / Formateador: `[comando exacto del proyecto]`
- **Política de deshabilitación:** Prohibido deshabilitar o saltar tests existentes sin autorización expresa.

## 8. Líneas Rojas Personales y Exclusividades del Autor

- **Comandos o suites prohibidos a agentes autónomos:** [ej. suites E2E no idempotentes, scripts destructivos de entorno]
- **Exclusividades humanas:** [ej. publicación de tags SemVer `vX.Y.Z`, rotación de secretos en producción]

## 9. Gobernanza de Documentación Viva y Registro de Releases

- **Jerarquía de verdad:** Los ADRs en `docs/sprints/` prevalecen sobre notas informales.
- **Documentos vivos a sincronizar al cerrar sprint:** [Rutas concretas, ej. `README.md`, `changelog.md`]
- **Formato de entrada de release/changelog:** [Formato exacto adoptado por el repositorio]
