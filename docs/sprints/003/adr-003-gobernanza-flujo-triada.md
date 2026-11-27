# ADR-003 — Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR

| Campo | Valor |
|---|---|
| **ID** | ADR-003 |
| **Título** | Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR |
| **Estado** | `en implementación — borrador incremental; MS1 registrado` |
| **Fecha** | 2026-11-27 |
| **PDR de origen** | [`pdr-003-gobernanza-flujo-triada.md`](pdr-003-gobernanza-flujo-triada.md), aprobado tras revisión v1 |
| **Decisiones relacionadas** | [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), sin cambios (`validate_skills.sh` intacto); supera parcialmente [`../002/adr-002-workflow-triada-agentes.md`](../002/adr-002-workflow-triada-agentes.md); guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.3`) |

---

## 1. Contexto

Tras cerrar el Sprint `002` (`ADR-002`), el análisis operativo junto al Product Owner evidenció la necesidad de alinear la tríada de agentes con la economía asimétrica de sus modelos reales (razonamiento costoso en `@Arquitecto`, auditoría estática intensiva de bajo costo en `@Revisor Técnico` y ejecución de esfuerzo medio en `@Ingeniero`), eliminar el relevo intermedio redundante para registrar incrementos en el ADR tras cada `APROBADO para merge`, erradicar la orden errónea de ejecutar suites/builds en `arquitecto-revisor`, incorporar una capa condicional no bloqueante de gobernanza de proyecto (`AGENTS.md` + `docs/technical-notes.md` con plantilla oficial de 9 segmentos) y fijar por defecto pruebas unitables sociables con comentarios `GIVEN / WHEN / THEN / WHY` y reporte de evidencia mínima determinista.

De acuerdo con `PDR-003` (`v1`), la construcción se ejecuta en dos mini-sprints con suites siempre en verde (**MS1**: `arquitecto-sprint` `v4.0`, `assets/technical-notes-template.md`, plantillas asociadas y actualización intermedia `4.0/3.0/1.0` en `test_triad_skills.sh`; **MS2**: `arquitecto-revisor` `v4.0`, `ingeniero-sprint` `v2.0`, cierre `4.0/4.0/2.0` de `test_triad_skills.sh` y sincronización de `README.md`).

---

## 2. Decisión

Se adopta la arquitectura sellada en `PDR-003` (`v1`), superando parcialmente a `ADR-002` únicamente en las cláusulas de *ownership* del ADR, ejecución de pruebas en el Revisor y gobernanza/testing por defecto (manteniendo vigentes de `ADR-002` la estructura LLM-first de 6 secciones, `docs/sprints/`, `.minisprints/`, handoffs ```` ```text ```` `agy`-safe y el arnés `tests/test_triad_skills.sh`):

1. **Gobernanza condicional no bloqueante y `assets/technical-notes-template.md`**: los tres roles comprueban en *preflight* si existen `AGENTS.md` y `docs/technical-notes.md`; si existen los acatan como Ley Suprema del Proyecto y si no existen continúan sin fallar bajo los estándares de la tríada. `@Arquitecto` dispone de `assets/technical-notes-template.md` (9 segmentos estrictamente proyecto-específicos) para ofrecerla solo cuando el proyecto lo amerite o el usuario lo solicite.
2. **Separación entre decisión (`@Arquitecto`) y certificación/cierre (`@Revisor Técnico`) sobre el ADR, con Triage Anti-Sobreingeniería**:
   - `@Arquitecto` (`v4.0`): autoridad final de diseño (con `@Revisor Técnico` en rol asesor), economía estricta de tokens, dueño de PDRs, inicializa `adr-<NNN>-<sprint-slug>.md` al sellar el PDR entregando propuesta de commit corto, aplica triage explícito sobre observaciones `🔴` (frenando y consultando al usuario con pros/contras e híbrido si detecta sobreingeniería, expansión de alcance o reglas no pedidas), emite `.minisprints/` y dispone de `## Addendum Arquitectónico` opcional post-cierre sin alterar `## 3.1..3.N`.
   - `@Revisor Técnico` (`v4.0`): prohibición absoluta de ejecutar tests, builds, linters o formateadores; audita estáticamente el diff y la evidencia determinista del reporte de `@Ingeniero`; y en el turno exacto de `APROBADO para merge` (solicitando habilitar modo edición si la sesión estuviera en `Plan`) edita exclusivamente `adr-<NNN>-<sprint-slug>.md` para registrar `## 3.X`, actualizar tablas y, en el último MS con `§7` cumplido, sellar `Estado: implementado`.
   - `@Ingeniero` (`v2.0`): integra orden `.minisprints/` + observaciones `🟡/🟢` no decisionales del Revisor (escalando a `@Arquitecto` cualquiera que altere contratos o alcance), aplica TDD sociable (*mocks* solo en puertos de frontera externa) con comentarios `GIVEN / WHEN / THEN / WHY`, hace staging explícito sin commit y entrega reporte con evidencia determinista (`comando + exit code + resumen cuantitativo + fecha/turno`).
3. **Evolución graduada de `tests/test_triad_skills.sh`**: **MS1** fija `T1(b) = 14` archivos, mejoras de `T1(a)`/`awk` y `T2 = 4.0 / 3.0 / 1.0`; **MS2** completa `T2 = 4.0 / 4.0 / 2.0`, los `33` literales `T6-c` y nuevos *fixtures* negativos, manteniendo `ADR-001` intacto.

Estado actual: **MS1** auditado y registrado (por `Arquitecto`, dado que `arquitecto-revisor` aún opera en `v3.0` hasta completarse **MS2**); **MS2** pendiente de ejecución y cierre.

---

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- **Evolución de `skills/arquitecto-sprint/` a `v4.0` (`538` palabras, `4400` bytes tras frontmatter)**:
  - `SKILL.md` incorpora el *preflight* condicional no bloqueante (`AGENTS.md` + `docs/technical-notes.md`), la economía estricta de tokens en *onboarding* y sprints (sin subagentes implícitos ni escaneo masivo), la apertura simultánea de `ADR-<NNN>` + propuesta de commit corto al sellar `PDR-<NNN>`, y el nuevo *ownership* de certificación delegada con `## Addendum Arquitectónico` opcional (habilitado también para revertir un `Estado` prematuro sin alterar `## 3.1..3.N`).
  - **Refinamiento incorporado durante la revisión de orden (`A1` — Triage de observaciones del Revisor y alarma anti-sobreingeniería)**: codificado tanto en `SKILL.md` (línea 22) como en `references/workflow-guide.md` (`§3`), fijando a `@Arquitecto` como autoridad final de diseño y a `@Revisor Técnico` como asesor: las observaciones `🟢`/`🟡` pasan directo a `@Ingeniero`, mientras las `🔴` regresan a `@Arquitecto`, quien incorpora las válidas dentro del objetivo pero **frena y consulta al usuario** (con pros/contras de ambas posturas e híbrido opcional) ante señales de sobreingeniería, expansión de alcance o reglas no solicitadas.
- **Plantillas creadas y actualizadas en `skills/arquitecto-sprint/assets/`**:
  - `assets/technical-notes-template.md` (nueva): estructurada exactamente en los **9 segmentos proyecto-específicos** (`## 1.`..`## 9.`) sin encabezados H2 adicionales ni teoría genérica repetida de SOLID/Hexagonal/TDD.
  - `assets/adr-template.md`: explicita el *ownership* por fase (`@Arquitecto` inicializa base; `@Revisor Técnico` certifica `## 3.X` + tablas y cierra `implementado`) e incluye bloque comentado para `## Addendum Arquitectónico`.
  - `assets/minisprint-order-template.md`: incorpora en `### 0. Precondiciones` la gobernanza condicional y la recepción de ajustes `🟡/🟢`.
- **Etapa intermedia en `tests/test_triad_skills.sh`**:
  - `T1(a)` enriquecido con el primer fragmento de `stderr` de `validate_skills.sh` en caso de fallo, y `awk` de `T6` actualizado a recorte literal `index()`/`substr()`.
  - `T1(b)` ampliado a `14` archivos exactos, `T2` graduado a `4.0 / 3.0 / 1.0` (condicional de 3 vías), `T6-c` ampliado a los `11` literales de `arquitecto-sprint` `v4.0` y caso negativo adicional para `Addendum` (`35` casos totales).

### 3.1.2 Cobertura revisada en código
Auditoría independiente de `@Revisor Técnico` (`APROBADO para merge`) complementada con ejecución real de las suites en este entorno:
- **Validadores y suites**: `./tests/validate_skills.sh` (`OK: validated 3 skill package(s) under skills/.`, `exit 0`), `./tests/test_validate_skills.sh` (`43/43` aprobadas) y `./tests/test_triad_skills.sh` (`35/35` aprobadas).
- **Presupuesto y contratos (`T2`–`T6`)**: `arquitecto-sprint/SKILL.md` en `538` palabras / `4400` bytes (`<= 600` / `<= 4500`), `11` literales `T6-c` presentes, `9` segmentos exactos `## 1.`..`## 9.` en `technical-notes-template.md`, `0` infracciones de `T4` y confinamiento `T5`/`T6` en verde.
- **Higiene Git**: exactamente los `6` archivos de MS1 en `git diff --cached` (`5` modificados, `1` nuevo), `git diff --name-only` vacío, `0` archivos *untracked* no ignorados y `.minisprints/pdr-003-ms1.md` ignorado.

---

<!-- Bloque incremental pendiente al aprobarse MS2:
## 3.2 Registro incremental: Mini-Sprint 2
### 3.2.1 Detalles técnicos y contratos implementados en MS2
### 3.2.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

- **Insertar el Sprint `003` antes de `install.sh` (`004`) y TUI (`005`) frente a posponerlo al cierre**: habilita *dogfooding* real del nuevo flujo de certificación de ADR y economía de modelos durante los Sprints `004` y `005`.
- ***Preflight* condicional no bloqueante frente a obligatoriedad de `AGENTS.md` / `docs/technical-notes.md`**: evita fricción artificial en repositorios fundacionales como `skills-agents` mientras impone obediencia estricta en repositorios con gobernanza declarada.
- **Escritura del Revisor confinada a `adr-<NNN>-<sprint-slug>.md` en `APROBADO para merge` (con cierre directo a `implementado` en el último MS) frente a peaje obligatorio por `@Arquitecto`**: elimina un relevo humano y una invocación de modelo costoso por mini-sprint más el commit extra de cierre en sprints sin desvíos, conservando `## Addendum Arquitectónico` como mecanismo de precisión o corrección.
- **Triage explícito con alarma anti-sobreingeniería frente a aceptación automática de objeciones `🔴`**: preserva a `@Arquitecto` como guardián del alcance y devuelve al usuario las decisiones con *trade-offs* reales.
- **Expectativa intermedia `T2 = 4.0/3.0/1.0` en MS1 frente a actualización en bloque**: garantiza que `./tests/test_triad_skills.sh` permanezca en verde en cada commit del repositorio.

---

## 5. Consecuencias

**Positivas:**
- Flujo libre de peajes post-aprobación (a partir del cierre de **MS2**): tras `APROBADO para merge` del Revisor, el usuario ejecutará directamente `git add <adr> && git commit`.
- Protección explícita del presupuesto de tokens del modelo de arquitectura y blindaje frente a sobreingeniería inducida en rondas de revisión.
- Trazabilidad completa de superación parcial desde `ADR-002` hacia `ADR-003`.

**Restricciones y riesgos:**
- `skills/arquitecto-sprint/SKILL.md` queda en `4400` bytes (`100` bytes bajo el límite duro de `4500`); cualquier regla o ejemplo futuro deberá alojarse en `references/workflow-guide.md`.
- Si `@Revisor Técnico` se invoca en modo `Plan` bloqueado contra escritura, requerirá habilitación puntual de edición en el turno de `APROBADO para merge` para actualizar `adr-<NNN>-<sprint-slug>.md`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Actualizado en preparación (`v3.3`, Sprint `003` insertado, *preflight* condicional y renumeración `004`/`005`) |
| `docs/sprints/002/adr-002-workflow-triada-agentes.md` | Actualizado en preparación (`## Historial de superación` parcial apuntando a `ADR-003`) |
| `skills/arquitecto-sprint/` | Implementado en MS1 (`SKILL.md` `v4.0`, `workflow-guide.md` con triage `A1`, nueva `technical-notes-template.md`, `adr-template.md`, `minisprint-order-template.md`) |
| `skills/arquitecto-revisor/` | Pendiente en MS2 (`SKILL.md` `v4.0`, `review-criteria.md`, `diff-review-template.md`) |
| `skills/ingeniero-sprint/` | Pendiente en MS2 (`SKILL.md` `v2.0`, `execution-guide.md`, `execution-report-template.md`) |
| `tests/test_triad_skills.sh` | Etapa intermedia implementada en MS1 (`35` casos, `14` archivos, `T2 = 4.0/3.0/1.0`); cierre pendiente en MS2 (`4.0/4.0/2.0` + `33` literales `T6-c`) |
| `README.md` | Pendiente en MS2 (descripciones actualizadas y referencia `Sprints 004–005`) |

---

## 7. Criterio de implementación completa

- [x] **MS1**: `skills/arquitecto-sprint/` (`v4.0`), nueva plantilla `assets/technical-notes-template.md` (9 segmentos proyecto-específicos), plantillas actualizadas y etapa intermedia de `tests/test_triad_skills.sh` (`14` archivos, `T2 = 4.0/3.0/1.0`) implementados y auditados con `APROBADO para merge`.
- [ ] **MS2**: `skills/arquitecto-revisor/` (`v4.0`), `skills/ingeniero-sprint/` (`v2.0`), etapa final de `tests/test_triad_skills.sh` (`T2 = 4.0/4.0/2.0`, `33` literales `T6-c` y *fixtures* negativos) y `README.md` implementados y auditados con `APROBADO para merge`.
- [ ] Verificación final en verde de `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh` (desde la raíz y desde `/tmp`) para sellar `ADR-003` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` (`v4.0`), `assets/technical-notes-template.md` y etapa intermedia de `tests/test_triad_skills.sh` (`4.0/3.0/1.0`) | Código revisado; registrado en ADR |
| **MS2** | Evolución de `skills/arquitecto-revisor/` (`v4.0`), `skills/ingeniero-sprint/` (`v2.0`), cierre de `tests/test_triad_skills.sh` (`4.0/4.0/2.0`) y `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

- `skills/arquitecto-sprint/` actualizado a `v4.0` con gobernanza condicional no bloqueante, economía estricta de tokens, apertura conjunta de ADR + commit corto, regla explícita de triage con alarma anti-sobreingeniería (`A1`), `## Addendum Arquitectónico` con capacidad de corrección de estado y plantilla oficial `assets/technical-notes-template.md` en 9 segmentos.
- `tests/test_triad_skills.sh` evolucionado en su corte intermedio (`35/35` en verde, `14` archivos, `4.0/3.0/1.0`, mejoras de `stderr` y `index()`/`substr()`).

---

## 10. Fuera del incremento actual

- Evolución de `skills/arquitecto-revisor/` (`v4.0`) e `skills/ingeniero-sprint/` (`v2.0`), cierre `4.0/4.0/2.0` de `tests/test_triad_skills.sh` y actualización de `README.md` (alcance de **MS2**).
- Motor e interfaz TUI del instalador `./install.sh` (renumerados a Sprints `004` y `005`).

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización del borrador incremental de `ADR-003` en estado `en implementación — borrador incremental; pendiente de MS1` tras incorporar `I1`–`I4` y `M1`–`M4` en `PDR-003` (`v1`, sellado en `aprobado`), `pdr-profesionalizacion-repo.md` (`v3.3`) y `ADR-002`.
- [2026-11-27] `Arquitecto`: registro incremental de **MS1** (`## 3.1`, incluyendo la regla de triage anti-sobreingeniería `A1`) tras dictamen `APROBADO para merge` de `@Revisor Técnico` y verificación empírica (`43/43` y `35/35` en verde); estado actualizado a `en implementación — borrador incremental; MS1 registrado`.
