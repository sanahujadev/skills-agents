# PDR-013 — Integración del Contrato MCP en la Tríada (`v4.3`) y Validación Cross-Repo

> Propuesta de Decisión de Diseño. Documento previo al ADR-013.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — integradas condiciones `C1`–`C3` y clarificación `D1` de `.minisprints/pdr-013-review.md`)
> Fecha de propuesta: 2026-12-09
> Última iteración: 2026-12-09
> Requerimientos relacionados: [`../pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2.2`, `aprobado limpio`); [`../011/adr-011-nucleo-datos-e-ingestor-go.md`](../011/adr-011-nucleo-datos-e-ingestor-go.md) (`implementado`, `e2dd8f9`); [`../012/adr-012-servidor-mcp-stdio-y-curacion.md`](../012/adr-012-servidor-mcp-stdio-y-curacion.md) (`implementado`, `05f2474`)

---

## Contexto

Con `ADR-011` (`e2dd8f9`) y `ADR-012` (`05f2474`) sellados `implementado`, el subpaquete aislado `memory/` ya dispone de un binario estático `CGO_ENABLED=0` (`skills-memory`), un servidor MCP `stdio` con rol inmutable server-side (`architect`=8 tools, `reviewer`=9 tools, `human`=10 tools), instalador *opt-in* fuera de `$PATH` y plantillas listas para `opencode` y Antigravity.

El último sprint obligatorio del plan (`pdr-memoria-arquitectonica-mcp.md` `§5`) es **`Sprint 013`**: integrar el contrato MCP con **degradación elegante** en las skills `arquitecto-sprint` y `arquitecto-revisor`, mantener a `ingeniero-sprint` (`v2.1`) sin acceso al MCP (`RF-03`/`RF-08`), actualizar `tests/test_triad_skills.sh` y `README.md` raíz sin romper `T3`/`T7`/`#36`, y validar de extremo a extremo el flujo cross-repo y el comportamiento *no-op* sin binario MCP.

**Restricción empírica crítica de presupuesto `T3` (verificada en disco sobre `05f2474`):**
- `skills/arquitecto-sprint/SKILL.md` (`v4.2`): body actual = **`4375 / 4500` bytes** (margen: `125` bytes).
- `skills/arquitecto-revisor/SKILL.md` (`v4.2`): body actual = **`4486 / 4500` bytes** (margen: **`14` bytes**).
- `skills/ingeniero-sprint/SKILL.md` (`v2.1`): body actual = **`3620 / 4500` bytes** (sin cambios en este sprint).

Por ese margen de `14` bytes en `arquitecto-revisor/SKILL.md`, el diseño aplica **divulgación progresiva estricta**: todo el protocolo detallado de MCP vive en `references/memory-mcp.md` por skill, y cada `SKILL.md` incorpora una regla corta con puntero a `references/memory-mcp.md`, compactando texto no normativo para quedar **`<= 4450` bytes** (margen mínimo de `50` bytes bajo `T3`).

---

## Decisión propuesta

1. **Divulgación progresiva y versionado `v4.3` / `v4.3` / `v2.1`:**
   - Subir `arquitecto-sprint` (`v4.2` → **`v4.3`**) y `arquitecto-revisor` (`v4.2` → **`v4.3`**); mantener **`ingeniero-sprint` intacta en `v2.1`** (`RF-03`: `@Ingeniero` nunca lee ni escribe en `memory/`).
   - Crear dos referencias dedicadas (consumo exclusivo por contrato MCP, cero imports o acoplamiento a código de `memory/`):
     - `skills/arquitecto-sprint/references/memory-mcp.md`
     - `skills/arquitecto-revisor/references/memory-mcp.md`
   - En ambos `SKILL.md`, compactar redacción redundante (moviendo detalle no normativo a `references/workflow-guide.md` o `references/review-criteria.md` sin eliminar ningún literal `T6-c` ni alterar los H2 requeridos) y añadir la regla dura de memoria MCP con puntero literal `references/memory-mcp.md`, exigiendo **`<= 4450` bytes** verificables en `MS1`.
2. **Protocolo operativo de `@Arquitecto` (`skills/arquitecto-sprint/references/memory-mcp.md` — Capa 3 estricta + metadatos `D1`):**
   - **Lectura:** antes de redactar un PDR o evaluar un cambio cross-repo, si el servidor `skills-memory-architect` está disponible, consultar `memory_context_pack`, `memory_recall`, `memory_roadmap` (exclusivamente Capa 3: contratos cross-repo, infra, soluciones, glosario, *dead-ends* e ideas diferidas) y `memory_repos` (metadatos de repos registrados `slug`/`last_ingested_sha` sin `root_path`, admisible para `architect` conforme a `ADR-012` sin violar `RF-03`, `D1`).
   - **Escritura (solo en gates de decisión, `RF-03`):** al aprobar un PDR, descartar un enfoque (*dead-end*) o diferir un sprint al roadmap (`R-NNN`), persistir hechos y aristas `cross_repo_contract` / `depends_on` / `defers` / `supersedes` vía `memory_remember` / `memory_link` / `memory_status` con `source` explícito (`pdr:NNN` / `adr:NNN`). Nunca escribir notas orgánicas de sesión.
   - **Degradación elegante (`RF-08`):** si el MCP no está configurado o no responde, omitir las llamadas sin error ni bloqueo y continuar el flujo normal usando `docs/sprints/`.
3. **Protocolo operativo de `@Revisor Técnico` (`skills/arquitecto-revisor/references/memory-mcp.md` — Capas 1–3 lectura, Capa 2 escritura):**
   - **Lectura e inyección obligatoria en auditorías de órdenes `MSx` (`I2`):** al auditar **toda** orden `MSx` (tanto en `GO con ajustes` como en **`GO` limpio**), si `skills-memory-reviewer` está disponible, ejecutar `memory_impact` / `memory_context_pack` sobre los archivos/módulos objetivo y añadir al dictamen (`.minisprints/pdr-<NNN>-ms<X>-review.md`) y al handoff hacia `@Ingeniero` un bloque **`Invariantes de Capa 2`** (destacando cualquier hecho marcado `needs_review` para verificación previa).
   - **Escritura (solo en cierre `APROBADO para merge` o bloqueo/incidente confirmado, `RF-03`):** persistir invariantes blandos, gotchas de OS/toolchain, runbooks, incidentes y aristas `applies_to` / `contradicts` / `supersedes` vía `memory_remember` / `memory_link`, y re-verificar hechos `needs_review -> active` vía `memory_status` con `verified_commit`. Opcionalmente ejecutar `memory_ingest` si la Capa 1 está desactualizada.
   - **Auditoría de PRs de documentación (`I5`):** al auditar PDRs o ADRs, `@Revisor Técnico` lee Capas 1–3 pero **no escribe** en `memory/`; eleva sugerencias de Capa 3 en el dictamen para que `@Arquitecto` las consolide en el gate de cierre del PDR.
   - **Degradación elegante (`RF-08`):** si el MCP no está instalado o no responde, operar exactamente como `v4.2` (sin bloque `Invariantes de Capa 2` o indicando `MCP no disponible — omitido`, sin bloquear el `GO`).
4. **Cobertura estructural (`tests/test_triad_skills.sh`) y documentación raíz (`README.md`):**
   - Actualizar `tests/test_triad_skills.sh`:
     - `T2`: versiones esperadas `4.3` (`arquitecto-sprint`), `4.3` (`arquitecto-revisor`) y `2.1` (`ingeniero-sprint`).
     - `T6-c`: añadir el literal `references/memory-mcp.md` a `arquitecto-sprint` y `arquitecto-revisor` (pasando de `36` a `38` literales en `T6-c`; `ingeniero-sprint` no recibe ningún literal MCP) + caso negativo `#40` verificando que retirar `references/memory-mcp.md` falla `T6`.
   - Actualizar `README.md` raíz (en inglés):
     - Tabla `Available Skills`: reflejar `v4.3` (`arquitecto-sprint`), `v4.3` (`arquitecto-revisor`), `v2.1` (`ingeniero-sprint`) mencionando el soporte *opt-in* de memoria MCP con degradación elegante.
     - Sección breve `Optional Architectural Memory (memory/)` apuntando a `memory/README.md` y dejando explícito que es *opt-in*, aislado de `install.sh` y fuera del catálogo de skills.
     - Preservar íntegramente los 7 tokens literales de `T7` y todas las aserciones de `tests/test_install.sh #36`.
5. **Validación cross-repo real en caliente y degradación elegante (`MS2`):**
   - Validar en caliente (cero cambios de código, DB y repos temporales aislados en `mktemp -d`) un escenario multi-repo real (`skills-agents` + segundo repositorio Git local que modele `api`/`web`):
     - Ingesta Capa 1 de ambos repos vía `skills-memory mcp --role reviewer`.
     - Creación y consulta de contrato `cross_repo_contract` (Capa 3) desde `architect` con `0` fugas L1/L2.
     - Creación de invariante Capa 2 en archivo transversal + verificación de bloque `Invariantes de Capa 2` + `cross_repo_edges` en `reviewer`.
     - Señal funcional de drift (`I3`): nuevo commit sobre el archivo transversal en el repo temporal → re-ingesta → invariante pasa automáticamente a `needs_review` → re-verificación `needs_review -> active` con `verified_commit`.
     - Degradación elegante (`RF-08`): ejecutar las 5 suites Bash (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`) con `PATH` limpio sin `skills-memory` y sin DB en `XDG_DATA_HOME`, confirmando `100%` verde.

---

## Especificaciones Técnicas

### 1. Presupuesto `T3` y estrategia de compactación (`MS1`)

| Skill | Versión actual → nueva | Body actual (`05f2474`) | Techo objetivo `MS1` (`T3 <= 4500`) | Archivo de detalle nuevo |
|---|---|---|---|---|
| `arquitecto-sprint` | `4.2` → `4.3` | `4375` B | `<= 4450` B | `skills/arquitecto-sprint/references/memory-mcp.md` |
| `arquitecto-revisor` | `4.2` → `4.3` | `4486` B | `<= 4450` B | `skills/arquitecto-revisor/references/memory-mcp.md` |
| `ingeniero-sprint` | `2.1` (sin cambios) | `3620` B | `3620` B (intacto) | Ninguno (`RF-03`) |

- En `arquitecto-revisor/SKILL.md` (margen actual `14` B): compactar redacción duplicada hacia `references/review-criteria.md` (sin tocar ningún literal `T6-c` existente ni los `6` encabezados H2, manteniendo **`120..600` palabras** `C3`) antes de insertar la línea de memoria MCP con el puntero `references/memory-mcp.md`.
- En `arquitecto-sprint/SKILL.md` (margen actual `125` B): compactar texto auxiliar hacia `references/workflow-guide.md` si fuese necesario para asegurar `<= 4450` B y **`120..600` palabras** (`C3`), preservando todos los literales `T6-c` y los `6` encabezados H2.
- **Restricciones del validador sobre `references/memory-mcp.md` (`C1`, `C2`, `C3`):**
  - **`T4` (`C1`):** cero voseo, cero mención de tokens prohibidos de rol antiguo y cero rutas literales obsoletas de PDR/ADR (usar `pdr:NNN`/`adr:NNN`).
  - **`T5` (`C2`):** *link confinement* estricto — ningún enlace Markdown relativo que salga de `skills/<slug>/` (referir `memory/` en texto plano o ruta externa).
  - **`T6` (`C3`):** si `memory-mcp.md` contiene bloques ` ```text `, cada bloque debe tener apertura/cierre en columna 1, `>= 2` líneas, todas ASCII imprimible `<= 100` bytes y un anchor válido (`docs/sprints/`, `.minisprints/` o `git diff --cached`).

### 2. Contratos de `references/memory-mcp.md`

- **`skills/arquitecto-sprint/references/memory-mcp.md`:**
  - Rol fijo: `skills-memory-architect` (`--role architect`, solo Capa 3).
  - Cuándo leer (`memory_context_pack`, `memory_recall`, `memory_roadmap`, `memory_repos`), cuándo escribir (`memory_remember`, `memory_link`, `memory_status` solo en aprobación/descarte/diferimiento de PDR), qué tipos están permitidos (6 kinds L3, 4 relaciones L3 incluida `cross_repo_contract`), formato de `source` (`pdr:NNN`, `adr:NNN`, `roadmap:R-NNN`) y regla de degradación elegante (*no-op* sin bloqueo).
- **`skills/arquitecto-revisor/references/memory-mcp.md`:**
  - Rol fijo: `skills-memory-reviewer` (`--role reviewer`, lectura L1–L3, escritura solo L2).
  - Cuándo leer e inyectar bloque obligatorio `Invariantes de Capa 2` (toda auditoría de orden `MSx`, incluso `GO` limpio, `I2`), cómo tratar hechos `needs_review` (citarlos como contexto pendiente de verificación, no verdad asumida), cuándo escribir (solo `APROBADO para merge` o bloqueo/incidente real: 4 kinds L2, 3 relaciones L2, `memory_status` con `verified_commit`, `memory_ingest` opcional), regla de solo-lectura en PRs de documentación (`I5`) y degradación elegante (*no-op* sin bloqueo).

### 3. Gates de Validación y Criterios de Aceptación

- [ ] `skills/arquitecto-sprint/SKILL.md` (`v4.3`) y `skills/arquitecto-revisor/SKILL.md` (`v4.3`) pasan `T3` con body **`<= 4450` bytes**, conservan todos sus literales `T6-c` previos + `references/memory-mcp.md`, y `ingeniero-sprint` (`v2.1`) permanece intacta.
- [ ] `./tests/validate_skills.sh` (`3/3`), `./tests/test_validate_skills.sh` (`43/43`), `./tests/test_triad_skills.sh` (`40/40`), `./tests/test_install.sh` (`38/38`, `#36` intacto) y `./tests/test_remote_poller.sh` (`840/840`) pasan al 100% desde raíz y `/tmp`.
- [ ] `cd memory && CGO_ENABLED=0 go test ./... && go vet ./...` y `./memory/scripts/test_install_memory.sh` (`31/31`) pasan al 100%.
- [ ] Validación cross-repo en caliente (`MS2`): arista `cross_repo_contract` entre 2 repos, `0` fugas L1/L2 en `architect`, bloque `Invariantes de Capa 2` + `cross_repo_edges` en `reviewer`, drift automático `active -> needs_review` y re-verificación `needs_review -> active`, y degradación elegante verificada sin binario MCP en `$PATH`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Integración de contrato MCP en `arquitecto-sprint` (`v4.3`) y `arquitecto-revisor` (`v4.3`) con `references/memory-mcp.md` y compactación `<= 4450` B + `tests/test_triad_skills.sh` (`40/40`) + `README.md` raíz (preservando `T7`/`#36`). | Sobre `ADR-012` (`05f2474`); `ingeniero-sprint` (`v2.1`) y `install.sh` intactos. |
| **MS2** | Validación cross-repo real en caliente (2 repos Git, `cross_repo_contract`, `Invariantes de Capa 2`, drift `needs_review` + re-verificación), prueba de degradación elegante sin binario MCP, no-regresión completa y sellado de `ADR-013`. | `MS1` certificado y commiteado; cero cambios de código en `MS2`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Incrustar el protocolo MCP completo dentro de `SKILL.md` | Rechazada | Excedería el límite duro `T3 <= 4500` bytes (`arquitecto-revisor` tiene solo `14` bytes de margen) y penalizaría el consumo de tokens en repos sin MCP instalado. |
| Exponer también memoria MCP a `ingeniero-sprint` | Rechazada (`RF-03`) | Rompe la separación de roles y el aislamiento `C1`; `@Ingeniero` recibe los invariantes ya curados dentro de la orden/revisión de `@Revisor Técnico` (`I2`). |
| Instalar `skills-memory` desde `install.sh` raíz | Rechazada (`RF-08`) | Rompe el contrato Bash puro/zero-deps de `install.sh`; la instalación permanece *opt-in* bajo `memory/scripts/install-memory.sh`. |

---

## Consecuencias

**Positivas:**
- Completa los 5 criterios de éxito del PDR Funcional (`pdr-memoria-arquitectonica-mcp.md` `§6`) y deja el sistema listo para las 3 semanas de uso real del *kill criterion* (`§7`).
- Mantiene `T3 <= 4450` bytes, `0` acoplamiento de código en las skills y degradación elegante verificada.

**Restricciones y riesgos:**
- Tras mergear `MS1`, el usuario debe re-ejecutar `./install.sh` (o sincronizar el Hub `~/.agents/skills/`) para propagar `v4.3` a sus herramientas locales (`opencode` / Antigravity).
- El rendimiento real de la señal de memoria se medirá durante las 3 semanas posteriores a `Sprint 013` antes de decidir si `Sprint 014` (embeddings locales) merece abrirse.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `skills/arquitecto-sprint/` | Modificado (`MS1`) — `SKILL.md` `v4.3` (`<= 4450` B), `references/memory-mcp.md` (nuevo), `references/workflow-guide.md` (compactación si aplica) |
| `skills/arquitecto-revisor/` | Modificado (`MS1`) — `SKILL.md` `v4.3` (`<= 4450` B), `references/memory-mcp.md` (nuevo), `references/review-criteria.md` (compactación) |
| `tests/test_triad_skills.sh` | Modificado (`MS1`) — `T2` (`4.3`/`4.3`/`2.1`), `T6-c` (`references/memory-mcp.md` x2) y caso negativo `#40` |
| `README.md` | Modificado (`MS1`) — `Available Skills` (`v4.3`/`v4.3`/`v2.1`) y sección *opt-in* `memory/`, preservando `T7` y `#36` |

---

## Historial de revisión

- **2026-12-09 — `Arquitecto`**: `v0` inicial tras cierre de `ADR-012` (`implementado`, `05f2474`), verificando presupuesto `T3` en disco (`arquitecto-sprint` `4375/4500`, `arquitecto-revisor` `4486/4500`), con divulgación progresiva en `references/memory-mcp.md`, degradación elegante (`RF-08`), inyección `Invariantes de Capa 2` (`I2`), solo-lectura en PRs de doc (`I5`) y plan `MS1`–`MS2`.
- **2026-12-09 — `Revisor Técnico`**: `v0` — `Aprobado con condiciones` (`.minisprints/pdr-013-review.md`): verificados bodies `T3` (`LC_ALL=C`: `4375`/`4486`/`3620`) y `T6-c` (`36 -> 38`); condiciones `C1` (`T4`), `C2` (`T5`), `C3` (`T6` + `120..600` palabras) y `D1` (`memory_repos` admisible para `architect`).
- **2026-12-09 — `Arquitecto`**: `v1` (`aprobado`) — integración de `C1`–`C3` y `D1`; apertura de `ADR-013` y emisión de `MS1`.
