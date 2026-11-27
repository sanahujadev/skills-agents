# ADR-003 — Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR

| Campo | Valor |
|---|---|
| **ID** | ADR-003 |
| **Título** | Gobernanza de Proyecto, Economía de Modelos y Redefinición del Flujo PDR/ADR |
| **Estado** | `implementado (parcialmente superado por ../006/adr-006-buzon-revisiones-y-avance-autonomo.md)` |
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
2. **Separación entre decisión (`@Arquitecto`) y certificación/cierre (`@Revisor Técnico`) sobre el ADR, con Triage Anti-Sobreingeniería**:
   - `@Arquitecto` (`v4.0`): autoridad final de diseño (con `@Revisor Técnico` en rol asesor), economía estricta de tokens, dueño de PDRs, inicializa `adr-<NNN>-<sprint-slug>.md` al sellar el PDR entregando propuesta de commit corto, aplica triage explícito sobre observaciones `🔴` (frenando y consultando al usuario con pros/contras e híbrido si detecta sobreingeniería, expansión de alcance o reglas no pedidas), emite `.minisprints/` y dispone de `## Addendum Arquitectónico` opcional post-cierre sin alterar `## 3.1..3.N`.
   - `@Revisor Técnico` (`v4.0`): prohibición absoluta de ejecutar tests, builds, linters o formateadores; audita estáticamente el diff y la evidencia determinista del reporte de `@Ingeniero`; y en el turno exacto de `APROBADO para merge` (solicitando habilitar modo edición si la sesión estuviera en `Plan`) edita exclusivamente `adr-<NNN>-<sprint-slug>.md` para registrar `## 3.X`, actualizar tablas y, en el último MS con `§7` cumplido, sellar `Estado: implementado`.
   - `@Ingeniero` (`v2.0`): integra orden `.minisprints/` + observaciones `🟡/🟢` no decisionales del Revisor (escalando a `@Arquitecto` cualquiera que altere contratos o alcance), aplica TDD sociable (*mocks* solo en puertos de frontera externa) con comentarios `GIVEN / WHEN / THEN / WHY`, hace staging explícito sin commit y entrega reporte con evidencia determinista (`comando + exit code + resumen cuantitativo + fecha/turno`).
3. **Evolución graduada de `tests/test_triad_skills.sh`**: **MS1** fija `T1(b) = 14` archivos, mejoras de `T1(a)`/`awk` y `T2 = 4.0 / 3.0 / 1.0`; **MS2** completa `T2 = 4.0 / 4.0 / 2.0`, los `33` literales `T6-c` y nuevos *fixtures* negativos, manteniendo `ADR-001` intacto.

Con **MS1** y **MS2** auditados y las suites completas (`43/43` estructurales y `38/38` contratos de tríada desde raíz y `/tmp`) en verde, esta decisión queda cerrada en estado `implementado`.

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

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- **Evolución de `skills/arquitecto-revisor/` a `v4.0` (`518` palabras, `3886` bytes tras frontmatter)**:
  - `SKILL.md` establece el *preflight* condicional de gobernanza (`AGENTS.md` / `docs/technical-notes.md`), formaliza su posición asesora bajo la autoridad final de `@Arquitecto` y el usuario (`A1`), prohíbe de forma absoluta ejecutar suites de tests, builds o formateadores, audita estáticamente tests sociables `GIVEN / WHEN / THEN / WHY` más la evidencia determinista del reporte de `@Ingeniero`, y restringe su escritura en disco exclusivamente a `adr-<NNN>-<sprint-slug>.md` en el turno de `APROBADO para merge` (solicitando modo edición si la sesión estuviera en `Plan` y sellando `implementado` en el último MS con `§7` completo).
  - `references/review-criteria.md` y `assets/diff-review-template.md`: incorporan la frontera asesora, el protocolo paso a paso de certificación en ADR, la sección `## 📝 Certificación en ADR` con recordatorio `git add <ruta-adr>` y la conservación de enlaces `../assets/*.md` (`M1`).
- **Evolución de `skills/ingeniero-sprint/` a `v2.0` (`452` palabras, `3457` bytes tras frontmatter)**:
  - `SKILL.md` y `references/execution-guide.md` incorporan el *preflight* condicional de gobernanza y líneas rojas, el filtro alineado con `A1` sobre `GO con ajustes` (integrar directo observaciones `🟡/🟢` no decisionales y escalar a `@Arquitecto` cualquiera que altere alcance, contratos o decisiones), y el estándar por defecto de tests unitarios sociables (*mocks* solo en puertos de frontera externa) con comentarios obligatorios `GIVEN`, `WHEN`, `THEN`, `WHY`.
  - `assets/execution-report-template.md`: incorpora la tabla obligatoria de 4 columnas (`Comando exacto | Exit code | Resumen cuantitativo | Fecha / Turno`) y la sección `## 3. Ajustes de Revisión de Orden Aplicados`.
- **Cierre de `tests/test_triad_skills.sh` y sincronización de `README.md` (con integración directa de ajustes `GO con ajustes`)**:
  - `tests/test_triad_skills.sh` cierra `T2 = 4.0 / 4.0 / 2.0`, verifica los `33` literales `T6-c` (`11 + 10 + 12`), añade `1` caso positivo `--root .` ejecutado en subshell con `cd "$REPO_ROOT"` para mantener independencia de `cwd` desde `/tmp` (**ajuste `A1` de la orden aplicado directamente por `@Ingeniero` sin regreso al Arquitecto**) y `2` casos negativos adicionales (`implementado` en `arquitecto-revisor` y `WHY` en `ingeniero-sprint`), alcanzando `38` pruebas totales.
  - `README.md` actualizado en inglés con las descripciones `v4.0`/`v2.0` y la referencia `Sprints 004–005`.
  - *(Nota operativa de transición `O1`)*: dado que en esta corrida `@Revisor Técnico` aún operó en sesión de solo lectura y con el Hub `~/.agents/skills/` previo a la materialización, este cierre `## 3.2` se asienta desde `@Arquitecto` tras el veredicto `APROBADO para merge`.

### 3.2.2 Cobertura revisada en código
Auditoría estática de `@Revisor Técnico` (`APROBADO para merge`) y ejecución real completa en este entorno:
- **Validador universal (`ADR-001` intacto)**: `./tests/validate_skills.sh` retorna `0` con `stderr` vacío (`OK: validated 3 skill package(s) under skills/.`).
- **Suites desde raíz y desde `/tmp`**: `./tests/test_validate_skills.sh` (`43/43` aprobadas) y `./tests/test_triad_skills.sh` (`38/38` aprobadas).
- **Presupuestos finales (`T3`)**: `arquitecto-sprint` `538` palabras / `4400` bytes; `arquitecto-revisor` `518` palabras / `3886` bytes; `ingeniero-sprint` `452` palabras / `3457` bytes.
- **Higiene Git**: exactamente los `8` archivos modificados de MS2 en `git diff --cached`, `git diff --name-only` vacío, `0` *untracked* no ignorados y `.minisprints/pdr-003-ms2.md` ignorado.

---

## 4. Motivo y alternativas descartadas

- **Insertar el Sprint `003` antes de `install.sh` (`004`) y TUI (`005`) frente a posponerlo al cierre**: habilita *dogfooding* real del nuevo flujo de certificación de ADR y economía de modelos durante los Sprints `004` y `005` (y su Paso 3 de transferencia directa de `GO con ajustes` a `@Ingeniero` ya quedó probado con éxito en **MS2**).
- ***Preflight* condicional no bloqueante frente a obligatoriedad de `AGENTS.md` / `docs/technical-notes.md`**: evita fricción artificial en repositorios fundacionales como `skills-agents` mientras impone obediencia estricta en repositorios con gobernanza declarada.
- **Escritura del Revisor confinada a `adr-<NNN>-<sprint-slug>.md` en `APROBADO para merge` (con cierre directo a `implementado` en el último MS) frente a peaje obligatorio por `@Arquitecto`**: elimina un relevo humano y una invocación de modelo costoso por mini-sprint más el commit extra de cierre en sprints sin desvíos, conservando `## Addendum Arquitectónico` como mecanismo de precisión o corrección.
- **Triage explícito con alarma anti-sobreingeniería frente a aceptación automática de objeciones `🔴`**: preserva a `@Arquitecto` como guardián del alcance y devuelve al usuario las decisiones con *trade-offs* reales.
- **Expectativa intermedia `T2 = 4.0/3.0/1.0` en MS1 frente a actualización en bloque**: garantizó que `./tests/test_triad_skills.sh` permaneciera en verde en cada commit del repositorio.

---

## 5. Consecuencias

**Positivas:**
- Tríada definitiva (`arquitecto-sprint` `v4.0`, `arquitecto-revisor` `v4.0`, `ingeniero-sprint` `v2.0`) alineada a la economía real de modelos, gobernanza condicional de proyectos, triage anti-sobreingeniería, TDD sociable `GIVEN/WHEN/THEN/WHY` y suite combinada de `81` pruebas automatizadas (`43` + `38`).
- En el propio **MS2** ya se validó empíricamente el ahorro del Paso 3: el ajuste `A1` (`--root .` en subshell) pasó directo de `@Revisor Técnico` a `@Ingeniero` sin consumir un turno extra del Arquitecto.

**Restricciones y riesgos:**
- `skills/arquitecto-sprint/SKILL.md` opera en `4400` bytes (`100` bytes de margen respecto de `4500`); futuras ampliaciones deberán ubicarse en `references/workflow-guide.md`.
- Para activar en caliente las versiones `v4.0`/`v2.0` en las sesiones globales de agentes antes o durante el Sprint `004`, deben copiarse o enlazarse hacia `~/.agents/skills/` (lo que `install.sh` automatizará precisamente en el Sprint `004`).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Actualizado en preparación (`v3.3`, Sprint `003` insertado, *preflight* condicional y renumeración `004`/`005`) |
| `docs/sprints/002/adr-002-workflow-triada-agentes.md` | Actualizado en preparación (`## Historial de superación` parcial apuntando a `ADR-003`) |
| `skills/arquitecto-sprint/` | Implementado en MS1 (`SKILL.md` `v4.0`, `workflow-guide.md` con triage `A1`, nueva `technical-notes-template.md`, `adr-template.md`, `minisprint-order-template.md`) |
| `skills/arquitecto-revisor/` | Implementado en MS2 (`SKILL.md` `v4.0`, `review-criteria.md`, `diff-review-template.md`) |
| `skills/ingeniero-sprint/` | Implementado en MS2 (`SKILL.md` `v2.0`, `execution-guide.md`, `execution-report-template.md`) |
| `tests/test_triad_skills.sh` | Implementado en MS1 y MS2 (`38` casos totales, `14` archivos, `T2 = 4.0/4.0/2.0`, `33` literales `T6-c`) |
| `README.md` | Implementado en MS2 (descripciones `v4.0`/`v2.0` y referencia `Sprints 004–005`) |

---

## 7. Criterio de implementación completa

- [x] **MS1**: `skills/arquitecto-sprint/` (`v4.0`), nueva plantilla `assets/technical-notes-template.md` (9 segmentos proyecto-específicos), plantillas actualizadas y etapa intermedia de `tests/test_triad_skills.sh` (`14` archivos, `T2 = 4.0/3.0/1.0`) implementados y auditados con `APROBADO para merge`.
- [x] **MS2**: `skills/arquitecto-revisor/` (`v4.0`), `skills/ingeniero-sprint/` (`v2.0`), etapa final de `tests/test_triad_skills.sh` (`T2 = 4.0/4.0/2.0`, `33` literales `T6-c` y *fixtures* negativos) y `README.md` implementados y auditados con `APROBADO para merge`.
- [x] Verificación final en verde de `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh` (desde la raíz y desde `/tmp`) para sellar `ADR-003` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` (`v4.0`), `assets/technical-notes-template.md` y etapa intermedia de `tests/test_triad_skills.sh` (`4.0/3.0/1.0`) | Código revisado; registrado en ADR |
| **MS2** | Evolución de `skills/arquitecto-revisor/` (`v4.0`), `skills/ingeniero-sprint/` (`v2.0`), cierre de `tests/test_triad_skills.sh` (`4.0/4.0/2.0`) y `README.md` | Código revisado; registrado en ADR |

---

## 9. Features resueltos en este incremento

- Tríada completa actualizada a `arquitecto-sprint` `v4.0`, `arquitecto-revisor` `v4.0` e `ingeniero-sprint` `v2.0` con gobernanza condicional no bloqueante (`AGENTS.md` + `docs/technical-notes.md`), plantilla oficial `assets/technical-notes-template.md` en 9 segmentos, economía estricta por modelo, triage anti-sobreingeniería (`A1`), prohibición de ejecución de tests/builds en el Revisor, certificación directa del ADR en `APROBADO para merge` y TDD sociable `GIVEN / WHEN / THEN / WHY` con evidencia determinista de 4 columnas.
- Suite `tests/test_triad_skills.sh` cerrada con `38` pruebas aisladas en verde (sumando `81` pruebas automatizadas junto a las `43` de `ADR-001`) y `README.md` sincronizado con el roadmap de 5 sprints.

---

## 10. Fuera del incremento actual

- Motor core del instalador `./install.sh` (Sprint `004`) e interfaz interactiva TUI y cierre documental definitivo (Sprint `005`).

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización del borrador incremental de `ADR-003` en estado `en implementación — borrador incremental; pendiente de MS1` tras incorporar `I1`–`I4` y `M1`–`M4` en `PDR-003` (`v1`, sellado en `aprobado`), `pdr-profesionalizacion-repo.md` (`v3.3`) y `ADR-002`.
- [2026-11-27] `Arquitecto`: registro incremental de **MS1** (`## 3.1`, incluyendo la regla de triage anti-sobreingeniería `A1`) tras dictamen `APROBADO para merge` de `@Revisor Técnico` y verificación empírica (`43/43` y `35/35` en verde); estado actualizado a `en implementación — borrador incremental; MS1 registrado`.
- [2026-11-27] `Arquitecto`: registro incremental de **MS2** (`## 3.2`, incluyendo integración directa del ajuste `A1` de subshell en `--root .`) tras dictamen `APROBADO para merge` de `@Revisor Técnico` (en sesión aún *read-only* previa a materializar el Hub) y ejecución real de las suites (`43/43` y `38/38` desde raíz y `/tmp`); `ADR-003` sellado en estado `implementado`.

---

## Historial de superación

**Estado:** `parcialmente superado`  
**Superado por:** [`../006/adr-006-buzon-revisiones-y-avance-autonomo.md`](../006/adr-006-buzon-revisiones-y-avance-autonomo.md)  
**Fecha:** 2026-11-27  
**Motivo:** `ADR-006` preserva vigentes de `ADR-003` la gobernanza condicional no bloqueante (`AGENTS.md` + `docs/technical-notes.md`), la economía de modelos por rol, la prohibición de ejecutar suites/builds en `@Revisor Técnico`, el triage anti-sobreingeniería (`A1`), la certificación directa de `adr-<NNN>-*.md` en `APROBADO para merge` y el TDD sociable `GIVEN / WHEN / THEN / WHY`, pero supera dos cláusulas operativas al evolucionar la tríada a `v4.1`/`v4.1`/`v2.1`: (1) habilita a `@Revisor Técnico` a escribir siempre sus dictámenes efímeros en `.minisprints/*-review.md` (manteniendo `adr-<NNN>-*.md` como único archivo versionado editable en `APROBADO para merge`) para que `@Ingeniero` y `@Arquitecto` los consuman desde disco, y (2) establece el avance autónomo sin pedir autorización en `arquitecto-sprint` al emitir `MS(X+1)` o pasar al siguiente sprint/cierre documental tras cada commit limpio.
