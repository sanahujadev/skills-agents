# PDR-003 — Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR

> Propuesta de Decisión de Diseño. Documento previo al ADR-003.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-003)
> Fecha de propuesta: 2026-11-27
> Última iteración: 2026-11-27
> Requerimientos relacionados: [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md), [`../002/adr-002-workflow-triada-agentes.md`](../002/adr-002-workflow-triada-agentes.md)

---

## Contexto

Con el Sprint `002` cerrado (`ADR-002` en estado `implementado`, commit `0c1caef`, `43/43` pruebas estructurales y `34/34` pruebas de contratos en verde), el repositorio cuenta con los tres paquetes LLM-first (`arquitecto-sprint` `v3.0` con `442` palabras / `3784` bytes, `arquitecto-revisor` `v3.0` con `523` palabras / `4034` bytes e `ingeniero-sprint` `v1.0` con `485` palabras / `3614` bytes). No obstante, al contrastar ese contrato con la operación real del autor en múltiples repositorios productivos (incluyendo arquitecturas exigentes con líneas rojas operativas y tres modelos con perfiles de costo/esfuerzo asimétricos), emergieron cinco desajustes verificables en el árbol actual que justifican **superar parcialmente `ADR-002`** en lo relativo al *ownership* del ADR, el modo operativo del Revisor y la gobernanza de proyectos:

1. **Contradicción directa en `arquitecto-revisor` sobre ejecución de pruebas y ausencia de certificación en el ADR**:
   - `skills/arquitecto-revisor/SKILL.md` exige hoy en sus líneas `24` y `42` la *"ejecución real de tests y linters"* / *"ejecutar empíricamente las comprobaciones, tests o comandos"*. En la operación real, el Revisor corre sobre un modelo económico a esfuerzo máximo especializado en inspección estática profunda donde **ejecutar suites, builds o formateadores está expresamente no deseado**.
   - Asimismo, tras emitir `APROBADO para merge`, hoy el usuario queda bloqueado sin poder confirmar el commit hasta regresar a `@Arquitecto` (modelo costoso que no inspeccionó el diff) únicamente para redactar `## 3.X` en `adr-<NNN>-<sprint-slug>.md`, desperdiciando un ciclo humano y tokens de alto costo.
2. **Fuga potencial de tokens y riesgo de escaneo masivo en `arquitecto-sprint`**:
   - `skills/arquitecto-sprint/SKILL.md` (`v3.0`) no delimita cómo realizar el *onboarding* inicial sin escanear el código fuente ni prohíbe delegar en subagentes implícitos (que heredan por defecto el mismo modelo costoso `inherit`), ni establece que al sellar el PDR e inicializar el ADR debe entregar una propuesta de commit corto de documentación para limpiar el árbol previo a `MS1`.
3. **Brecha de trazabilidad en el Paso 3 (observaciones `🟡/🟢` de órdenes de mini-sprint)**:
   - Cuando `@Revisor Técnico` audita `.minisprints/pdr-<NNN>-ms<X>.md` sin bloqueantes críticos (`GO` o `GO con ajustes` con puntos `🟡 Importantes` / `🟢 Menores`), el usuario transfiere directamente a `@Ingeniero` la orden original junto con la revisión del Revisor para ahorrar un turno del Arquitecto. Hoy `ingeniero-sprint` no contempla esa entrada dual ni reporta explícitamente qué ajustes `🟡/🟢` aplicó para su posterior registro en el ADR.
4. **Ausencia de gobernanza transversal de proyecto (`AGENTS.md` + `docs/technical-notes.md`)**:
   - Ninguno de los tres paquetes contempla hoy descubrir y acatar en *preflight* (cuando existan en el repositorio destino) `AGENTS.md` como enrutador ligero y `docs/technical-notes.md` como constitución técnica del proyecto, ni `arquitecto-sprint` dispone de una plantilla canónica `assets/technical-notes-template.md` para ofrecer cuando un proyecto la requiera (manteniendo operativo sin fricción el caso de repositorios fundacionales como `skills-agents` que operan sin dichos archivos).
5. **Estándar incompleto de pruebas unitarias y evidencia de ejecución en `ingeniero-sprint` y `arquitecto-revisor`**:
   - Falta fijar como disciplina universal por defecto (salvo *override* expreso en `docs/technical-notes.md`) el diseño de **tests unitarios sociables** (*mocks* restringidos exclusivamente a puertos de frontera externa), los cuatro comentarios obligatorios **`GIVEN / WHEN / THEN / WHY`** y un formato determinista de evidencia mínima en el reporte de ejecución (comando exacto, código de salida, resumen cuantitativo y fecha/turno) para que el Revisor audite sin correr suites.

Insertar esta evolución ahora como **Sprint `003`** (desplazando el motor `install.sh` al Sprint `004` y la interfaz TUI al Sprint `005`, según `pdr-profesionalizacion-repo.md` `v3.3`) permite estabilizar definitivamente los contratos de la tríada y validarlos en caliente (*dogfooding*) durante la construcción del propio instalador.

---

## Decisión propuesta

1. **Capa de Gobernanza Global No Bloqueante (*Preflight* condicional + `assets/technical-notes-template.md`)**:
   - Incorporar en `arquitecto-sprint` (`v4.0`), `arquitecto-revisor` (`v4.0`) e `ingeniero-sprint` (`v2.0`) un *preflight* determinista sobre `AGENTS.md` y `docs/technical-notes.md` (o guía equivalente del proyecto): **si existen en el repositorio, se acatan como Ley Suprema por encima de cualquier heurística genérica; si no existen (p. ej. repositorios en etapa fundacional como `skills-agents`), los tres roles continúan sin fallar aplicando los estándares por defecto de la tríada**.
   - `@Arquitecto` únicamente sugiere instanciar `skills/arquitecto-sprint/assets/technical-notes-template.md` cuando la complejidad del proyecto lo amerite o el usuario lo solicite expresamente, **nunca creándola por iniciativa propia**.
   - Estructurar `assets/technical-notes-template.md` en **9 segmentos estrictamente proyecto-específicos** (evitando repetir heurísticas generales de SOLID/Hexagonal/TDD ya integradas en las skills).
2. **Superación Parcial de `ADR-002` en el *Ownership* PDR/ADR y Eliminación del Peaje Post-Review**:
   - Declarar explícitamente que `ADR-003` **supera parcialmente a `ADR-002`** en tres cláusulas (exclusividad del Arquitecto sobre `## 3.X` y cierre del ADR, exigencia de ejecución real de tests en `arquitecto-revisor`, y ausencia de gobernanza/evidencia trazable), preservando vigentes de `ADR-002` la partición LLM-first de 6 secciones, `docs/sprints/`, `.minisprints/`, bloques ```` ```text ```` `agy`-safe y el arnés `tests/test_triad_skills.sh`, y dejando asentado el enlace en `## Historial de superación` de `ADR-002`.
   - **`@Arquitecto` (`arquitecto-sprint` `v4.0`)**: dueño de `pdr-<feature>.md`, `pdr-<NNN>-<sprint-slug>.md`, la inicialización de `adr-<NNN>-<sprint-slug>.md` (`§1 Contexto`, `§2 Decisión`, `§4 Motivo y alternativas`, `§5 Consecuencias`, `§6–10` iniciales) en el mismo turno en que sella el PDR técnico —entregando además una **propuesta de commit corto** (`docs(sprints): ...`)—, las órdenes `.minisprints/pdr-<NNN>-ms<X>.md` y la sincronización de documentos vivos declarados. Tras cada commit de mini-sprint recibe la revisión del Revisor y lee únicamente `adr-<NNN>-<sprint-slug>.md` para emitir `MS(X+1)` o evaluar el cierre; si requiere precisar un matiz arquitectónico o corregir un sellado prematuro de estado, anexa `## Addendum Arquitectónico` sin alterar `## 3.1..3.N`.
   - **`@Revisor Técnico` (`arquitecto-revisor` `v4.0`)**: único certificador incremental y de cierre de `adr-<NNN>-<sprint-slug>.md`, con escritura prohibida sobre cualquier otro archivo. En el turno exacto en que dictamina `APROBADO para merge` sobre `git diff --cached` (solicitando explícitamente al usuario habilitar edición en ese turno si la sesión estuviera en modo solo-lectura `Plan`, **sin *fallback* silencioso**), edita `adr-<NNN>-<sprint-slug>.md` anexando `## 3.X`, actualizando `Estado`, `§6–10` e `Historial`, y —cuando es el último mini-sprint (`MSN`) con todos los criterios de `§7` cumplidos— sellando `Estado: implementado` junto con el mensaje Conventional Commits listo para `git add <adr> && git commit`.
3. **Economía Estricta de Modelos y Prohibición de Ejecución de Suites en el Revisor**:
   - En `arquitecto-sprint`: *onboarding* restringido a artefactos índice + entrevista *grill-me* (mitigando posibles huecos en proyectos con poca documentación mediante solicitud de relevamiento estático puntual a `@Revisor Técnico` antes de sellar el PDR, o `Addendum` post-cierre), prohibiendo subagentes implícitos y escaneo masivo del árbol de código en sprints (máximo 1–2 archivos puntuales citados por el Revisor).
   - En `arquitecto-revisor`: **prohibición absoluta de ejecutar tests, builds, linters o formateadores**; audita estáticamente código, `git diff --cached`, tests y la evidencia mínima determinista del reporte de `@Ingeniero`, pidiendo al usuario o a `@Ingeniero` correr cualquier comando faltante antes de aprobar.
4. **Entrada Dual, Evidencia Determinista en Reporte y TDD Sociable `GIVEN/WHEN/THEN/WHY` en `@Ingeniero`**:
   - Evolucionar `ingeniero-sprint` a `v2.0` para integrar `.minisprints/pdr-<NNN>-ms<X>.md` + observaciones `🟡/🟢` del Revisor, aplicar por defecto **tests unitarios sociables** (*mocks* solo en puertos de frontera externa) con comentarios **`GIVEN / WHEN / THEN / WHY`**, y reportar en `assets/execution-report-template.md` tanto los ajustes `🟡/🟢` aplicados como la **evidencia mínima obligatoria por comando** (`comando exacto` + `exit code` numérico + `resumen cuantitativo` + `fecha/turno`).
5. **Evolución por Etapas de `tests/test_triad_skills.sh` y Sincronización de `README.md` en 2 Mini-Sprints Verdes**:
   - Mantener intactos `tests/validate_skills.sh` y `tests/test_validate_skills.sh` (`ADR-001`), aplicando expectativas intermedias exactas en **MS1** (`14` archivos en `T1(b)`, `T2 = 4.0 / 3.0 / 1.0`, `T6-c` actualizado solo para `arquitecto-sprint`) y expectativas finales en **MS2** (`T2 = 4.0 / 4.0 / 2.0`, `T6-c` completo para los 3 paquetes + nuevos *fixtures* negativos + `README.md`).

---

## Especificaciones Técnicas

### 1. Estructura de Archivos y Matriz de *Ownership* de Artefactos

Árbol versionado objetivo al cierre del Sprint `003` (se destaca con `(+)` el archivo nuevo):

```text
skills/
├── arquitecto-revisor/
│   ├── SKILL.md                             (v4.0)
│   ├── assets/
│   │   ├── adr-review-template.md
│   │   └── diff-review-template.md
│   └── references/
│       └── review-criteria.md
├── arquitecto-sprint/
│   ├── SKILL.md                             (v4.0)
│   ├── assets/
│   │   ├── adr-template.md
│   │   ├── functional-pdr-template.md
│   │   ├── minisprint-order-template.md
│   │   ├── pdr-template.md
│   │   └── technical-notes-template.md      (+)
│   └── references/
│       └── workflow-guide.md
└── ingeniero-sprint/
    ├── SKILL.md                             (v2.0)
    ├── assets/
    │   └── execution-report-template.md
    └── references/
        └── execution-guide.md
```

Matriz normativa de permisos de escritura sobre artefactos del proyecto:

| Artefacto | Crea | Edita / Actualiza | Rol con escritura prohibida |
|---|---|---|---|
| `AGENTS.md` y `docs/technical-notes.md` (opcionales; si el proyecto los usa) | Humano o `@Arquitecto` (bajo pedido expreso) | Humano o `@Arquitecto` | `@Revisor Técnico`, `@Ingeniero` |
| `pdr-<feature>.md` y `pdr-<NNN>-<sprint-slug>.md` | `@Arquitecto` | `@Arquitecto` | `@Revisor Técnico`, `@Ingeniero` |
| `.minisprints/pdr-<NNN>-ms<X>.md` (efímero, no versionado) | `@Arquitecto` | `@Arquitecto` | `@Revisor Técnico`, `@Ingeniero` |
| Código de producción, pruebas y configuración del stack | `@Ingeniero` | `@Ingeniero` | `@Arquitecto`, `@Revisor Técnico` |
| `adr-<NNN>-<sprint-slug>.md` — Inicialización (`§1, §2, §4, §5`, estructura base) | `@Arquitecto` (al sellar el PDR técnico) | — (inmutable salvo `Addendum`) | `@Ingeniero` |
| `adr-<NNN>-<sprint-slug>.md` — Certificación incremental (`Estado`, `## 3.X`, `§6–10`, `Historial`) y cierre a `implementado` | — | **`@Revisor Técnico`** (solo en turno `APROBADO para merge`) | `@Ingeniero` |
| `adr-<NNN>-<sprint-slug>.md` — `## Addendum Arquitectónico` post-cierre o corrección de estado | — | `@Arquitecto` o Humano (sin alterar `## 3.1..3.N`) | `@Revisor Técnico`, `@Ingeniero` |

### 2. Invariantes Deterministas Actualizados (`T1`–`T7` en `tests/test_triad_skills.sh`)

Se preservan íntegramente `R1`–`R6` (`validate_skills.sh`) y la estructura de `T1`–`T7` de `ADR-002` (`<= 220` bytes en `description`, cero `# H1`, las 6 secciones H2 canónicas en orden, `[120, 600]` palabras y `<= 4500` bytes por `SKILL.md`, `T4` anti-deuda/anti-voseo, `T5` confinamiento de `references/*.md`, `T6-a`/`T6-b` geometría ASCII `^[!-~][ -~]{0,99}$` en bloques ```` ```text ```` y `T7` sincronización de `README.md`), evolucionando por corte:

| Regla | Estado intermedio al cerrar **MS1** | Estado final al cerrar **MS2** |
|---|---|---|
| **T1(a)** | Invoca `validate_skills.sh --root "$TARGET_ROOT"` incluyendo primer fragmento de `stderr` en el diagnóstico si falla, y recorta prefijos de ruta con `index()`/`substr()` literal en `awk`. | Sin cambios adicionales respecto de MS1. |
| **T1(b)** | Verifica los **14 archivos exactos** de la tríada (los 13 previos + `skills/arquitecto-sprint/assets/technical-notes-template.md`). | Sin cambios adicionales respecto de MS1 (`14` archivos). |
| **T2** | `metadata.version` esperada: `arquitecto-sprint = "4.0"`, `arquitecto-revisor = "3.0"`, `ingeniero-sprint = "1.0"`. | `metadata.version` esperada: `arquitecto-sprint = "4.0"`, `arquitecto-revisor = "4.0"`, `ingeniero-sprint = "2.0"`. |
| **T6-c** | Actualiza literales de `arquitecto-sprint/SKILL.md` a su lista `v4.0` (`11` tokens abajo); mantiene listas previas en `arquitecto-revisor` e `ingeniero-sprint`. | Actualiza literales de los 3 paquetes a sus listas definitivas:<br>• `skills/arquitecto-sprint/SKILL.md`: `assets/adr-template.md`, `assets/functional-pdr-template.md`, `assets/minisprint-order-template.md`, `assets/pdr-template.md`, `assets/technical-notes-template.md`, `references/workflow-guide.md`, `AGENTS.md`, `technical-notes.md`, `docs/sprints/`, `.minisprints/`, `Addendum`.<br>• `skills/arquitecto-revisor/SKILL.md`: `assets/adr-review-template.md`, `assets/diff-review-template.md`, `references/review-criteria.md`, `AGENTS.md`, `technical-notes.md`, `git diff --cached`, `APROBADO para merge`, `REQUIERE AJUSTES`, `Co-Authored-By`, `implementado`.<br>• `skills/ingeniero-sprint/SKILL.md`: `assets/execution-report-template.md`, `references/execution-guide.md`, `AGENTS.md`, `technical-notes.md`, `.minisprints/`, `docs/sprints/`, `GIVEN`, `WHEN`, `THEN`, `WHY`, `git add`, `git commit`. |

### 3. Contratos Específicos por Paquete

#### 3.1 `skills/arquitecto-sprint/` (`v4.0`)
- **`description` propuesta (`182` bytes sin comillas bajo `LC_ALL=C`)**:
  `"Trigger: arquitecto, sprint, ADR, PDR, decidir arquitectura, propuesta de diseño, mini sprint. Lidera gobernanza, PDRs en docs/sprints/, apertura de ADR y órdenes en .minisprints/."`
- **Reglas operativas clave en `SKILL.md` y `references/workflow-guide.md`**:
  1. **Gobernanza no bloqueante y *Onboarding* económico**: comprobar primero si existen `AGENTS.md` y `docs/technical-notes.md`; si existen, acatarlos como ley; si no existen, continuar sin fallar con los estándares de la tríada, ofreciendo instanciar `assets/technical-notes-template.md` únicamente cuando la escala del proyecto lo justifique o el usuario lo pida (nunca unilateralmente). En *onboarding* leer solo índices/documentación raíz y conducir entrevista *grill-me* (1 pregunta por turno); si un repositorio carece de notas técnicas y requiere relevar un módulo concreto antes de diseñar, solicitar un diagnóstico estático acotado a `@Revisor Técnico` en vez de escanear código ni lanzar subagentes implícitos. Durante los sprints, abrir como máximo 1–2 archivos puntuales citados con ruta exacta por el Revisor.
  2. **Sello de PDR + Inicialización de ADR + Propuesta de Commit Corto**: al aprobarse `pdr-<NNN>-<sprint-slug>.md`, sellarlo en `aprobado`, inicializar `adr-<NNN>-<sprint-slug>.md` en el mismo turno y entregar un bloque de **mensaje de commit corto** (`docs(sprints): ...`, sin `Co-Authored-By`) para limpiar el árbol antes de `MS1`.
  3. **Órdenes `.minisprints/` y Flujo Paso 3**: redactar órdenes alineadas a `docs/technical-notes.md` (cuando exista). Si el Revisor emite `NO-GO` (`🔴`), ajustar `.minisprints/pdr-<NNN>-ms<X>.md` *in-place*; si emite `GO` / `GO con ajustes` (`🟡/🟢`), el usuario transfiere orden + revisión directo a `@Ingeniero`.
  4. **Continuación y Evaluación Post-Cierre sin tocar código**: tras cada MS confirmado, recibir el dictamen del Revisor y leer `adr-<NNN>-<sprint-slug>.md` (ya actualizado por el Revisor) para emitir `MS(X+1)` o evaluar el cierre del sprint (y sincronizar documentos vivos declarados si aplica). Si detecta un matiz arquitectónico que precisar tras el cierre —o debe corregir un sellado `implementado` prematuro—, anexar `## Addendum Arquitectónico` al final del ADR (y ajustar `Estado` si fuera una reapertura) sin modificar `## 3.1..3.N`.
- **Especificación de plantillas en `assets/`**:
  - `assets/technical-notes-template.md` (Nuevo): plantilla en español neutro organizada en **9 segmentos estrictamente específicos del proyecto destino** (prohibido rellenar con teoría genérica de SOLID, Hexagonal o TDD ya presente en las skills; cada sección pide rutas reales, tipos concretos, límites numéricos y comandos exactos del repositorio):
    1. `## 1. Filosofía Operativa, Infraestructura y Presupuesto` (postura de costos/disponibilidad, topología de despliegue, límites de memoria/CPU, servicios externos vetados).
    2. `## 2. Arquitectura, Pureza de Dominio y Convenciones de Stack` (paquetes concretos del proyecto, imports vetados en `domain`, estructuras de datos/inmutabilidad del lenguaje, convención específica de mapeo como `Domain / Item / Mapper` y jerarquía concreta de excepciones tipadas).
    3. `## 3. Transversalidad, Núcleo Compartido y Deuda Técnica Aceptada` (inventario con rutas exactas de Value Objects y utilidades compartidas del repo de reuso obligatorio + registro explícito de deuda técnica conocida que no debe tocarse fuera de sprint).
    4. `## 4. Base de Datos, Índices y Eficiencia de Consultas` (operaciones prohibidas en el motor del repo, exclusividad del autor sobre nuevos índices/GSIs/migraciones, precisión temporal/nulos/palabras reservadas).
    5. `## 5. Seguridad, Control de Acceso y Protección de Recursos` (*rate limiting*, políticas de caché acotada sin *leaks*, anti-bot, validaciones previas a escrituras costosas y auditoría RBAC/`AuditLog`).
    6. `## 6. Observabilidad, Correlación y Disparadores de Alarma Crítica` (literales exactos de log que disparan alertas reales e identificadores trazables obligatorios).
    7. `## 7. Clasificación de Tests, Tags y Scripts Operativos` (tags/grupos específicos del proyecto, wrappers obligatorios, comandos exactos de build/formato y prohibición de deshabilitar tests sin permiso —sin repetir principios generales de TDD—).
    8. `## 8. Líneas Rojas Personales y Exclusividades del Autor` (suites/comandos prohibidos a agentes autónomos como E2E no idempotentes, y potestad exclusiva humana sobre versionado SemVer `vX.Y.Z`).
    9. `## 9. Gobernanza de Documentación Viva y Registro de Releases` (jerarquía de verdad de ADRs en el repo, archivos vivos concretos a sincronizar y formato exacto de entradas en `changelog.md`).
  - `assets/adr-template.md`: explicitar en cabecera y guías comentadas el doble *ownership* por fase (`@Arquitecto` inicializa base; `@Revisor Técnico` certifica `## 3.X` + tablas y cierra `implementado`; bloque opcional comentado al pie `## Addendum Arquitectónico` para precisiones o corrección de estado por `@Arquitecto` sin tocar `## 3.1..3.N`).
  - `assets/minisprint-order-template.md`: añadir en `### 0. Precondiciones` la comprobación condicional de `AGENTS.md` + `docs/technical-notes.md` (si existen) y la aplicación trazable de observaciones `🟡/🟢` adjuntas cuando el Revisor haya emitido `GO con ajustes`.

#### 3.2 `skills/arquitecto-revisor/` (`v4.0`)
- **`description` propuesta (`179` bytes sin comillas bajo `LC_ALL=C`)**:
  `"Trigger: revisor tecnico, revisar adr, revisar pdr, revisar diff, code review arquitectonico, revisar minisprint. Audita estáticamente PDRs, órdenes y diffs, y certifica el ADR."`
- **Reglas operativas clave en `SKILL.md`, `references/review-criteria.md` y `assets/diff-review-template.md`**:
  1. ***Preflight* Condicional de Gobernanza y Auditoría Estática Pura**: comprobar si existen `AGENTS.md` y `docs/technical-notes.md` (si existen, aplicarlos como ley de auditoría; si no existen, continuar sin fallar con los estándares base de la tríada). Inspeccionar en profundidad código, dependencias e índice Git (`git status --short`, `git diff`, `git diff --cached`, `git ls-files --others --exclude-standard`).
  2. **Prohibición Estricta de Ejecutar Tests, Builds o Formateadores**: jamás lanzar suites de pruebas, compilaciones, `spotless` ni scripts de ejecución del proyecto. Evaluar estáticamente que los tests sean sociables (*mocks* solo en puertos de frontera externa) y contengan los comentarios `GIVEN / WHEN / THEN / WHY`, y auditar la tabla de evidencia mínima del reporte de `@Ingeniero` (comando exacto, exit code, resumen cuantitativo y fecha/turno); si falta ejecutar algún comando requerido o la evidencia está incompleta, solicitar explícitamente al usuario o a `@Ingeniero` que lo ejecute antes de aprobar.
  3. **Escritura Confinada Exclusivamente a `adr-<NNN>-<sprint-slug>.md` en el Turno de `APROBADO para merge`**: prohibido editar cualquier archivo durante revisiones de PDRs, órdenes o diffs con `REQUIERE AJUSTES`. En el turno exacto en que dictamina `APROBADO para merge` sobre `git diff --cached`:
     - Si el entorno de sesión está en modo solo-lectura (`Plan`), **solicitar explícitamente al usuario habilitar la edición en ese turno** para escribir el ADR (prohibido omitir la actualización en silencio).
     - Actualizar únicamente `adr-<NNN>-<sprint-slug>.md`: anexar `## 3.X Registro incremental: Mini-Sprint X` (`### 3.X.1` con lo construido y los ajustes `🟡/🟢` incorporados; `### 3.X.2` con la cobertura estática auditada y la evidencia reportada por `@Ingeniero`), actualizar `Estado`, `§6–10` e `Historial` (autoría `Revisor Técnico`) y, **únicamente si `MSX` es el último mini-sprint planificado y todos los criterios de `§7` están cumplidos**, sellar `Estado` en **`implementado`**. (Si por error se sellara `implementado` prematuramente, la corrección se realiza vía `## Addendum Arquitectónico` del Arquitecto o edición del autor sin alterar `## 3.1..3.N`).
  4. **Salida de Cierre Lista para Commit**: en `APROBADO para merge`, entregar el dictamen con `assets/diff-review-template.md` confirmando la actualización en disco de `adr-<NNN>-<sprint-slug>.md`, el recordatorio `git add <ruta-adr>` y la propuesta exhaustiva de Conventional Commits sin `Co-Authored-By`.

#### 3.3 `skills/ingeniero-sprint/` (`v2.0`)
- **`description` propuesta (`182` bytes sin comillas bajo `LC_ALL=C`)**:
  `"Trigger: ingeniero, implementar minisprint, ejecutar mini-sprint, orden de minisprint. Ejecuta órdenes de .minisprints/ bajo gobernanza del proyecto, TDD sociable y git diff limpio."`
- **Reglas operativas clave en `SKILL.md`, `references/execution-guide.md` y `assets/execution-report-template.md`**:
  1. ***Preflight* Condicional de Gobernanza y Líneas Rojas**: además de validar `git status --porcelain` y `.minisprints/` ignorado, comprobar si existen `AGENTS.md` y `docs/technical-notes.md`: si existen, obedecer estrictamente sus wrappers, convenciones y **líneas rojas de ejecución prohibida**; si no existen, operar sin fallo bajo los estándares de la tríada.
  2. **Integración de Entrada Dual (Orden + Observaciones `🟡/🟢` del Revisor)**: implementar `.minisprints/pdr-<NNN>-ms<X>.md` incorporando las observaciones `🟡 Importantes` y `🟢 Menores` adjuntas del dictamen `GO` / `GO con ajustes` de `@Revisor Técnico` siempre que no contradigan contratos duros del PDR ni `docs/technical-notes.md` (ante contradicción, detenerse y escalar a `@Arquitecto`).
  3. **TDD Sociable y Estructura `GIVEN / WHEN / THEN / WHY`**: salvo que `docs/technical-notes.md` disponga otra pauta específica, diseñar tests unitarios ejercitando múltiples artefactos reales colaborando entre sí (*mocks* permitidos **únicamente** en puertos de frontera externa) e incluir en cada test los cuatro comentarios de intención en orden exacto (`GIVEN`, `WHEN`, `THEN`, `WHY`).
  4. **Staging Preventivo y Evidencia Mínima Determinista en el Reporte**: ejecutar las pruebas y formateadores permitidos hasta lograr `0` fallos, indexar con `git add -- <rutas declaradas>` (cero `git commit`) y completar `assets/execution-report-template.md` exigiendo:
     - Tabla de verificación con cuatro columnas obligatorias por comando: **`Comando exacto` | `Exit code` | `Resumen cuantitativo` | `Fecha / Turno`** (p. ej. `` `./tests/test_triad_skills.sh` | `0` | `34/34 triad test(s) passed` | `2026-11-27 MS2` ``).
     - Sección `## Ajustes de Revisión de Orden Aplicados` detallando cada punto `🟡/🟢` incorporado para su traspaso directo al `ADR` por `@Revisor Técnico`.

### 4. Flujos Asíncronos

No aplica (coordinación secuencial Human-in-the-Loop apoyada en artefactos locales e índice Git).

### Secuencias Normativas

#### Caso de Uso 1: Flujo Completo Optimizado por Sprint (`v4.0` / `v2.0`)
1. **Diseño y Commit #1 de Documentación**: `@Arquitecto` comprueba si existen `AGENTS.md` / `docs/technical-notes.md`, redacta `pdr-<NNN>-<sprint-slug>.md`, itera con `@Revisor Técnico` y, al quedar aprobado, sella el PDR, inicializa `adr-<NNN>-<sprint-slug>.md` y propone un mensaje de commit corto (`docs(sprints): ...`). El usuario confirma en Git dejando el árbol limpio.
2. **Orden y Pase Directo (Paso 3)**: `@Arquitecto` escribe `.minisprints/pdr-<NNN>-ms<X>.md`. `@Revisor Técnico` la audita estáticamente: si hay `🔴 Críticos` (`NO-GO`) regresa a `@Arquitecto`; si es `GO` o `GO con ajustes` (`🟡/🟢`), el usuario pasa directamente a `@Ingeniero` la ruta de la orden más el dictamen del Revisor.
3. **Implementación Gobernada (Paso 4)**: `@Ingeniero` valida `git status --porcelain`, acata `AGENTS.md` + `docs/technical-notes.md` (si existen), implementa la orden y los ajustes `🟡/🟢` con tests sociables `GIVEN/WHEN/THEN/WHY`, ejecuta suites/formateadores permitidos, hace `git add -- <rutas>` sin commitear y entrega su reporte con evidencia determinista (`comando + exit code + resumen + fecha/turno`) y lista de ajustes `🟡/🟢`.
4. **Auditoría Estática, Certificación de ADR y Commit Directo (Paso 5)**: `@Revisor Técnico` audita estáticamente `git diff --cached` y la evidencia del reporte sin correr suites ni builds (si falta ejecutar algo, pide correrlo). Al emitir `APROBADO para merge` (solicitando habilitar edición en ese turno si estuviera en modo `Plan`), **edita únicamente `adr-<NNN>-<sprint-slug>.md`** registrando `## 3.X` (y sellando `implementado` si es el último MS con `§7` completo) y entrega el mensaje Conventional Commits. El usuario ejecuta `git add <adr> && git commit` sin viaje intermedio al Arquitecto.
5. **Continuación o Evaluación Post-Cierre (Paso 6)**: el usuario pasa el dictamen del Revisor a `@Arquitecto`, quien lee `adr-<NNN>-<sprint-slug>.md` para emitir `MS(X+1)` o dar por revisado el cierre (anexando `## Addendum Arquitectónico` solo si requiere precisar un matiz o corregir un estado prematuro).

### Gates de Migración y Dependencias

- **Superación documentada de `ADR-002`**: `docs/sprints/002/adr-002-workflow-triada-agentes.md` queda marcado con superación parcial hacia `ADR-003` antes de ejecutar **MS1**.
- **Ejecución bajo árbol limpio**: `pdr-profesionalizacion-repo.md` (`v3.3`), `ADR-002` (nota de superación), `PDR-003` (`v1` sellado) y `ADR-003` inicializado se confirman juntos en Git antes de ejecutar **MS1**.
- **Inmutabilidad de `ADR-001` y Suites Siempre en Verde**: `tests/validate_skills.sh` y `tests/test_validate_skills.sh` permanecen sin cambios; **MS1** aplica las expectativas intermedias (`14` archivos, `4.0/3.0/1.0`) y **MS2** las finales (`4.0/4.0/2.0`) en `tests/test_triad_skills.sh`.
- **Frontera con el Sprint `004`**: no se modifica `~/.agents/skills/` ni ninguna ruta de `$HOME` en este sprint.

### Criterios de Aceptación

- [ ] **Verificación automática (`T1` + `R1`–`R6`)**: existen los **14 archivos exactos** de la tríada (incluyendo `skills/arquitecto-sprint/assets/technical-notes-template.md`), `T1(a)` incluye detalle diagnóstico de `stderr` y recorte literal `index()`/`substr()`, y `./tests/validate_skills.sh` retorna `0` con `stderr` vacío.
- [ ] **Verificación automática (`T2` + `T3`)**: al cierre del sprint los 3 `SKILL.md` declaran versiones `"4.0"`, `"4.0"` y `"2.0"` (habiendo pasado por `"4.0"`/`"3.0"`/`"1.0"` en verde al cierre de **MS1**), `description <= 220` bytes sin comillas con prefijo `Trigger: `, cero `# H1`, las 6 secciones H2 canónicas en orden y cuerpo dentro de `[120, 600]` palabras (`<= 4500` bytes).
- [ ] **Verificación automática (`T4` + `T5` + `T6` + `T7`)**: cero ocurrencias de `@Inspector`, `docs/(pdr|adr)` y voseo regional; enlaces en `references/*.md` confinados a cada paquete; bloques ```` ```text ```` cumpliendo `^[!-~][ -~]{0,99}$` con ancla en disco; presencia de los `33` literales `T6-c` (`11` en `arquitecto-sprint`, `10` en `arquitecto-revisor`, `12` en `ingeniero-sprint`); `README.md` sincronizado; y `./tests/test_triad_skills.sh` + `./tests/test_validate_skills.sh` en `0` desde la raíz y desde `/tmp`.
- [ ] **Gates de revisión humana (`@Revisor Técnico`)**: *preflight* no bloqueante (`si existen -> ley; si no -> continuar sin fallar`) en los 3 roles; `assets/technical-notes-template.md` con los 9 segmentos proyecto-específicos sin duplicar heurísticas genéricas; veto a tests/builds y escritura exclusiva en `adr-<NNN>-*.md` (con solicitud explícita de modo edición si aplica) en `arquitecto-revisor`; evidencia mínima determinista (`comando + exit code + resumen + fecha/turno`) y TDD sociable `GIVEN/WHEN/THEN/WHY` en `ingeniero-sprint`; y trazabilidad de superación parcial en `ADR-002`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` a `v4.0` (*preflight* condicional no bloqueante, economía de *onboarding*/sprint, apertura de ADR + commit corto y `## Addendum Arquitectónico`), creación de `assets/technical-notes-template.md` (9 segmentos proyecto-específicos), actualización de `workflow-guide.md`, `adr-template.md` y `minisprint-order-template.md`, y ajuste intermedio de `tests/test_triad_skills.sh` (`T1(a)` mejorado, `T1(b) = 14` archivos, **`T2 = 4.0 / 3.0 / 1.0`** y `T6-c` actualizado para `arquitecto-sprint`). | `pdr-profesionalizacion-repo.md` (`v3.3`), `ADR-002` (nota de superación), `PDR-003` (`v1`) y `ADR-003` confirmados en Git; suites en verde. |
| **MS2** | Evolución de `skills/arquitecto-revisor/` a `v4.0` (*preflight* condicional, veto a correr tests/builds, escritura exclusiva en `adr-<NNN>-*.md` solicitando modo edición si está en `Plan` y sellado `implementado` en el último MS) y de `skills/ingeniero-sprint/` a `v2.0` (*preflight* condicional, entrada dual con `🟡/🟢`, tests sociables `GIVEN/WHEN/THEN/WHY` y evidencia mínima determinista en `execution-report-template.md`), cierre final de `tests/test_triad_skills.sh` (**`T2 = 4.0 / 4.0 / 2.0`**, `T6-c` completo y *fixtures* negativos nuevos) y actualización de `README.md` (`Sprints 004–005`). | MS1 completado, auditado y confirmado en Git. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Posponer este rediseño al Sprint `005` después de construir `install.sh` | Rechazada | Insertarlo como Sprint `003` permite probar en combate real (*dogfooding*) el nuevo flujo de gobernanza y certificación de ADR durante los Sprints `004` y `005` antes de cerrar la iniciativa. |
| Exigir existencia obligatoria de `AGENTS.md` / `docs/technical-notes.md` o creación automática por `@Arquitecto` | Rechazada | Bloquearía o ensuciaría repositorios pequeños o en etapa fundacional como `skills-agents`; el *preflight* condicional (`si existen -> ley; si no -> estándares base`) ofrece rigor sin fricción. |
| Mantener a `@Revisor Técnico` 100% *read-only* emitiendo un resumen en chat para que `@Arquitecto` edite el ADR | Rechazada | Mantiene el viaje obligatorio por el modelo costoso antes de cada `git commit`; confinar la escritura del Revisor exclusivamente a `adr-<NNN>-<sprint-slug>.md` en `APROBADO para merge` elimina ese peaje preservando inalterada la zona de decisión inicial del Arquitecto. |
| Exigir que `@Arquitecto` selle `implementado` en un turno adicional obligatorio al final de cada sprint | Rechazada | Introduce un commit documental extra en el 95% de los sprints que cierran sin desvíos; permitir que el Revisor selle `implementado` en el último MS y habilitar un `## Addendum Arquitectónico` opcional logra cero fricción sin perder gobierno ni capacidad de corrección. |
| Habilitar subagentes exploradores en `arquitecto-sprint` para resumir repositorios en *onboarding* | Rechazada | Los subagentes heredan por defecto el mismo modelo padre (`inherit`), multiplicando silenciosamente el gasto del modelo caro; leer índices + *grill-me* (o pedir relevamiento estático puntual al Revisor económico) resuelve el *onboarding* a fracción del costo. |
| Fijar el reuso de Value Objects de `common` como regla universal dentro de `SKILL.md` | Rechazada | El nombre y estructura de módulos compartidos depende de cada proyecto; ubicarlo en la sección 3 de `assets/technical-notes-template.md` mantiene las skills agnósticas al repositorio. |
| Aplicar `T2 = 4.0/4.0/2.0` ya en MS1 o ejecutar los 13 archivos en un único mini-sprint | Rechazada | Aplicar `4.0/4.0/2.0` en MS1 rompería la suite antes de MS2, y un único MS generaría un diff excesivo; graduar `T2` (`4.0/3.0/1.0` -> `4.0/4.0/2.0`) mantiene cada commit acotado y 100% verde. |

---

## Consecuencias

**Positivas:**
- Eliminación directa de al menos `1` relevo humano y `1` invocación de modelo costoso por cada mini-sprint, además de suprimir el commit extra de cierre de sprint cuando no existen desviaciones arquitectónicas.
- Adecuación exacta de cada skill a la naturaleza física y económica de su modelo: razonamiento estratégico sin escaneo en `@Arquitecto`, auditoría estática exhaustiva sin ejecución de builds/tests en `@Revisor Técnico` e implementación disciplinada con TDD sociable `GIVEN/WHEN/THEN/WHY` y reporte de evidencia determinista en `@Ingeniero`.
- Trazabilidad histórica limpia entre `ADR-001` (intacto), `ADR-002` (parcialmente superado con nota explícita) y `ADR-003` (contrato vigente).

**Negativas o restricciones:**
- En clientes donde `@Revisor Técnico` opere habitualmente en modo `Plan` bloqueado contra escritura, en el turno específico de `APROBADO para merge` solicitará habilitar edición para actualizar `adr-<NNN>-<sprint-slug>.md` (sin *fallback* silencioso).
- En repositorios con `docs/technical-notes.md` ausente o escueto, el Arquitecto depende del relevamiento estático solicitado al Revisor y del `## Addendum Arquitectónico` para cubrir detalles finos del código legado sin escanear el árbol por sí mismo.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Modificado (`v3.3`, inserción del Sprint `003`, *preflight* no bloqueante de gobernanza y renumeración `004`/`005`) |
| `docs/sprints/002/adr-002-workflow-triada-agentes.md` | Modificado (adición de `## Historial de superación` parcial hacia `ADR-003`) |
| `skills/arquitecto-sprint/SKILL.md` | Modificado (`v4.0`, gobernanza condicional, economía de tokens, apertura de ADR + commit corto y `Addendum` opcional) |
| `skills/arquitecto-sprint/references/workflow-guide.md` | Modificado (protocolo de *onboarding* económico, flujo Paso 3/Paso 5 y `Addendum`) |
| `skills/arquitecto-sprint/assets/technical-notes-template.md` | Nuevo (plantilla oficial de constitución técnica proyecto-específica en 9 segmentos) |
| `skills/arquitecto-sprint/assets/adr-template.md` | Modificado (*ownership* por fase Arquitecto/Revisor y guía de `## Addendum Arquitectónico`) |
| `skills/arquitecto-sprint/assets/minisprint-order-template.md` | Modificado (*preflight* condicional de gobernanza e integración de ajustes `🟡/🟢`) |
| `skills/arquitecto-revisor/SKILL.md` | Modificado (`v4.0`, *preflight* condicional, prohibición de correr tests/builds y certificación/cierre exclusivo sobre `adr-<NNN>-*.md`) |
| `skills/arquitecto-revisor/references/review-criteria.md` | Modificado (auditoría contra `technical-notes.md`, TDD sociable `GIVEN/WHEN/THEN/WHY` y protocolo de escritura en ADR) |
| `skills/arquitecto-revisor/assets/diff-review-template.md` | Modificado (validación de evidencia determinista de `@Ingeniero`, confirmación de actualización en ADR y `git add <adr>`) |
| `skills/ingeniero-sprint/SKILL.md` | Modificado (`v2.0`, *preflight* condicional, entrada dual con `🟡/🟢` y TDD sociable `GIVEN/WHEN/THEN/WHY`) |
| `skills/ingeniero-sprint/references/execution-guide.md` | Modificado (respeto de líneas rojas, integración de observaciones del Revisor y pautas de tests sociables) |
| `skills/ingeniero-sprint/assets/execution-report-template.md` | Modificado (tabla de evidencia mínima determinista y sección de ajustes `🟡/🟢` aplicados) |
| `tests/test_triad_skills.sh` | Modificado (`14` archivos en `T1(b)`, evolución `4.0/3.0/1.0` -> `4.0/4.0/2.0` en `T2`, `33` literales `T6-c` y mejoras de robustez) |
| `README.md` | Modificado (descripciones actualizadas de las 3 skills y referencia transitoria `Sprints 004–005`) |

---

## Historial de revisión

- [2026-11-27] `Arquitecto`: v0 inicial sometida a revisión técnica tras cierre de `ADR-002` y sesión de diseño *grill-me* con el Product Owner (`pdr-profesionalizacion-repo.md` `v3.3`).
- [2026-11-27] `Revisor Técnico`: v0 — `Aprobado con condiciones` — Cero puntos críticos; condiciones importantes I1 (*preflight* no bloqueante cuando no existen archivos de gobernanza), I2 (trazabilidad de superación parcial en `ADR-002`), I3 (expectativas intermedias `4.0/3.0/1.0` de `T2` en MS1) e I4 (evidencia mínima determinista en `execution-report-template.md`), más observaciones menores M1–M4.
- [2026-11-27] `Arquitecto`: v1 — Incorporadas íntegramente I1–I4 y M1–M4 en `pdr-profesionalizacion-repo.md` (`v3.3`), `ADR-002` (`## Historial de superación`) y este documento; `PDR-003` sellado en estado `aprobado` e inicializado `ADR-003`.
