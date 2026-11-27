# ADR-003 — Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR

| Campo | Valor |
|---|---|
| **ID** | ADR-003 |
| **Título** | Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR |
| **Estado** | `en implementación — borrador incremental; pendiente de MS1` |
| **Fecha** | 2026-11-27 |
| **PDR de origen** | [`pdr-003-gobernanza-flujo-triada.md`](pdr-003-gobernanza-flujo-triada.md), aprobado tras revisión v1 |
| **Decisiones relacionadas** | [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), sin cambios (`validate_skills.sh` intacto); supera parcialmente [`../002/adr-002-workflow-triada-agentes.md`](../002/adr-002-workflow-triada-agentes.md); guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.3`) |

---

## 1. Contexto

Tras cerrar el Sprint `002` (`ADR-002`), el análisis operativo junto al Product Owner evidenció la necesidad de alinear la tríada de agentes con la economía asimétrica de sus modelos reales (razonamiento costoso en `@Arquitecto`, auditoría estática intensiva de bajo costo en `@Revisor Técnico` y ejecución de esfuerzo medio en `@Ingeniero`), eliminar el relevo intermedio redundante para registrar incrementos en el ADR tras cada `APROBADO para merge`, erradicar la orden errónea de ejecutar suites/builds en `arquitecto-revisor`, incorporar una capa condicional no bloqueante de gobernanza de proyecto (`AGENTS.md` + `docs/technical-notes.md` con plantilla oficial de 9 segmentos) y fijar por defecto pruebas unitarias sociables con comentarios `GIVEN / WHEN / THEN / WHY` y reporte de evidencia mínima determinista.

De acuerdo con `PDR-003` (`v1`), la construcción se ejecuta en dos mini-sprints con suites siempre en verde (**MS1**: `arquitecto-sprint` `v4.0`, `assets/technical-notes-template.md`, plantillas asociadas y actualización intermedia `4.0/3.0/1.0` en `test_triad_skills.sh`; **MS2**: `arquitecto-revisor` `v4.0`, `ingeniero-sprint` `v2.0`, cierre `4.0/4.0/2.0` de `test_triad_skills.sh` y sincronización de `README.md`).

---

## 2. Decisión

Se adopta la arquitectura sellada en `PDR-003` (`v1`), superando parcialmente a `ADR-002` únicamente en las cláusulas de *ownership* del ADR, ejecución de pruebas en el Revisor y gobernanza/testing por defecto (manteniendo vigentes de `ADR-002` la estructura LLM-first de 6 secciones, `docs/sprints/`, `.minisprints/`, handoffs ```` ```text ```` `agy`-safe y el arnés `tests/test_triad_skills.sh`):

1. **Gobernanza condicional no bloqueante y `assets/technical-notes-template.md`**: los tres roles comprueban en *preflight* si existen `AGENTS.md` y `docs/technical-notes.md`; si existen los acatan como Ley Suprema del Proyecto y si no existen continúan sin fallar bajo los estándares de la tríada. `@Arquitecto` dispone de `assets/technical-notes-template.md` (9 segmentos estrictamente proyecto-específicos) para ofrecerla solo cuando el proyecto lo amerite o el usuario lo solicite.
2. **Separación entre decisión (`@Arquitecto`) y certificación/cierre (`@Revisor Técnico`) sobre el ADR**:
   - `@Arquitecto` (`v4.0`): economía estricta de tokens (sin subagentes implícitos ni escaneo de código), dueño de PDRs, inicializa `adr-<NNN>-<sprint-slug>.md` al sellar el PDR entregando propuesta de commit corto de documentación, emite `.minisprints/` y dispone de `## Addendum Arquitectónico` opcional post-cierre sin alterar `## 3.1..3.N`.
   - `@Revisor Técnico` (`v4.0`): prohibición absoluta de ejecutar tests, builds, linters o formateadores; audita estáticamente el diff y la evidencia determinista del reporte de `@Ingeniero`; y en el turno exacto de `APROBADO para merge` (solicitando habilitar modo edición si la sesión estuviera en `Plan`) edita exclusivamente `adr-<NNN>-<sprint-slug>.md` para registrar `## 3.X`, actualizar tablas y, en el último MS con `§7` cumplido, sellar `Estado: implementado`.
   - `@Ingeniero` (`v2.0`): integra orden `.minisprints/` + observaciones `🟡/🟢` del Revisor, aplica TDD sociable (*mocks* solo en puertos de frontera externa) con comentarios `GIVEN / WHEN / THEN / WHY`, hace staging explícito sin commit y entrega reporte con evidencia determinista (`comando + exit code + resumen cuantitativo + fecha/turno`).
3. **Evolución graduada de `tests/test_triad_skills.sh`**: **MS1** fija `T1(b) = 14` archivos, mejoras de `T1(a)`/`awk` y `T2 = 4.0 / 3.0 / 1.0`; **MS2** completa `T2 = 4.0 / 4.0 / 2.0`, los `33` literales `T6-c` y nuevos *fixtures* negativos, manteniendo `ADR-001` intacto.

Estado actual: borrador incremental inicializado por `Arquitecto` previo a la ejecución de **MS1**.

---

<!-- Bloques incrementales que se anexarán de forma inmutable al aprobarse cada mini-sprint:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código

## 3.2 Registro incremental: Mini-Sprint 2
### 3.2.1 Detalles técnicos y contratos implementados en MS2
### 3.2.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

- **Insertar el Sprint `003` antes de `install.sh` (`004`) y TUI (`005`) frente a posponerlo al cierre**: habilita *dogfooding* real del nuevo flujo de certificación de ADR y economía de modelos durante los Sprints `004` y `005`.
- ***Preflight* condicional no bloqueante frente a obligatoriedad de `AGENTS.md` / `docs/technical-notes.md`**: evita fricción artificial en repositorios fundacionales como `skills-agents` mientras impone obediencia estricta en repositorios con gobernanza declarada.
- **Escritura del Revisor confinada a `adr-<NNN>-<sprint-slug>.md` en `APROBADO para merge` (con cierre directo a `implementado` en el último MS) frente a peaje obligatorio por `@Arquitecto`**: elimina un relevo humano y una invocación de modelo costoso por mini-sprint más el commit extra de cierre en sprints sin desvíos, conservando `## Addendum Arquitectónico` como mecanismo de precisión o corrección.
- **Expectativa intermedia `T2 = 4.0/3.0/1.0` en MS1 frente a actualización en bloque**: garantiza que `./tests/test_triad_skills.sh` permanezca en verde en cada commit del repositorio.

---

## 5. Consecuencias

**Positivas:**
- Flujo libre de peajes post-aprobación: tras `APROBADO para merge` del Revisor, el usuario ejecuta directamente `git add <adr> && git commit`.
- Protección explícita del presupuesto de tokens del modelo de arquitectura y eliminación de ejecuciones indeseadas de builds/suites en el entorno del Revisor.
- Trazabilidad completa de superación parcial desde `ADR-002` hacia `ADR-003`.

**Restricciones y riesgos:**
- Si `@Revisor Técnico` se invoca en modo `Plan` bloqueado contra escritura, requerirá habilitación puntual de edición en el turno de `APROBADO para merge` para actualizar `adr-<NNN>-<sprint-slug>.md`.
- En proyectos sin `docs/technical-notes.md`, `@Arquitecto` se apoya en relevamientos estáticos puntuales solicitados al Revisor y en el `Addendum` post-cierre para evitar escanear código por cuenta propia.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Actualizado en preparación (`v3.3`, Sprint `003` insertado, *preflight* condicional y renumeración `004`/`005`) |
| `docs/sprints/002/adr-002-workflow-triada-agentes.md` | Actualizado en preparación (`## Historial de superación` parcial apuntando a `ADR-003`) |
| `skills/arquitecto-sprint/` | Pendiente en MS1 (`SKILL.md` `v4.0`, `workflow-guide.md`, nueva `technical-notes-template.md`, `adr-template.md`, `minisprint-order-template.md`) |
| `skills/arquitecto-revisor/` | Pendiente en MS2 (`SKILL.md` `v4.0`, `review-criteria.md`, `diff-review-template.md`) |
| `skills/ingeniero-sprint/` | Pendiente en MS2 (`SKILL.md` `v2.0`, `execution-guide.md`, `execution-report-template.md`) |
| `tests/test_triad_skills.sh` | Pendiente en MS1 (etapa intermedia `4.0/3.0/1.0` + `14` archivos) y MS2 (cierre `4.0/4.0/2.0` + `33` literales `T6-c` + *fixtures*) |
| `README.md` | Pendiente en MS2 (descripciones actualizadas y referencia `Sprints 004–005`) |

---

## 7. Criterio de implementación completa

- [ ] **MS1**: `skills/arquitecto-sprint/` (`v4.0`), nueva plantilla `assets/technical-notes-template.md` (9 segmentos proyecto-específicos), plantillas actualizadas y etapa intermedia de `tests/test_triad_skills.sh` (`14` archivos, `T2 = 4.0/3.0/1.0`) implementados y auditados con `APROBADO para merge`.
- [ ] **MS2**: `skills/arquitecto-revisor/` (`v4.0`), `skills/ingeniero-sprint/` (`v2.0`), etapa final de `tests/test_triad_skills.sh` (`T2 = 4.0/4.0/2.0`, `33` literales `T6-c` y *fixtures* negativos) y `README.md` implementados y auditados con `APROBADO para merge`.
- [ ] Verificación final en verde de `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh` (desde la raíz y desde `/tmp`) para sellar `ADR-003` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` (`v4.0`), `assets/technical-notes-template.md` y etapa intermedia de `tests/test_triad_skills.sh` (`4.0/3.0/1.0`) | Pendiente de implementación y registro |
| **MS2** | Evolución de `skills/arquitecto-revisor/` (`v4.0`), `skills/ingeniero-sprint/` (`v2.0`), cierre de `tests/test_triad_skills.sh` (`4.0/4.0/2.0`) y `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

Ninguno implementado aún en `skills/` o `tests/` (documento inicializado tras sellar `PDR-003` `v1`, actualizar `pdr-profesionalizacion-repo.md` `v3.3` y registrar la superación parcial en `ADR-002`).

---

## 10. Fuera del incremento actual

- Implementación efectiva de **MS1** y **MS2** del Sprint `003`.
- Motor e interfaz TUI del instalador `./install.sh` (renumerados a Sprints `004` y `005`).

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización del borrador incremental de `ADR-003` en estado `en implementación — borrador incremental; pendiente de MS1` tras incorporar `I1`–`I4` y `M1`–`M4` en `PDR-003` (`v1`, sellado en `aprobado`), `pdr-profesionalizacion-repo.md` (`v3.3`) y `ADR-002`.
