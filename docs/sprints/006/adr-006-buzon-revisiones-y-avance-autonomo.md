# ADR-006 — Buzón Efímero de Revisiones en `.minisprints/`, Avance Autónomo del Arquitecto y Pulido de `install.sh`

| Campo | Valor |
|---|---|
| **ID** | ADR-006 |
| **Título** | Buzón Efímero de Revisiones en `.minisprints/`, Avance Autónomo del Arquitecto y Pulido de `install.sh` |
| **Estado** | `en implementación — borrador incremental; pendiente de MS1` |
| **Fecha** | 2026-11-27 |
| **PDR de origen** | [`pdr-006-buzon-revisiones-y-avance-autonomo.md`](pdr-006-buzon-revisiones-y-avance-autonomo.md), aprobado tras revisión v1 |
| **Decisiones relacionadas** | [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), sin cambios (`43` tests intactos); supera parcialmente [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md); pule detalles menores de [`../005/adr-005-tui-interactiva-y-cierre-documental.md`](../005/adr-005-tui-interactiva-y-cierre-documental.md) (`36` tests intactos); guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.4`) |

---

## 1. Contexto

Durante el *dogfooding* real de los Sprints `004` y `005` (`117/117` pruebas en verde en `de1d1be`) se detectaron tres oportunidades de mejora operativa directa: (1) un fallo de renderizado Markdown en OpenCode obligó a copiar manualmente a `.minisprints/*-review.md` los dictámenes de `@Revisor Técnico`, evidenciando que persistir sistemáticamente las revisiones en `.minisprints/` (ya ignorado por Git) elimina la fragilidad de copiar bloques largos desde la terminal; (2) pedir autorización humana para emitir `MS(X+1)` o pasar al siguiente sprint/cierre documental tras cada commit limpio añade un turno redundante cuando el plan ya está aprobado; y (3) en `install.sh` quedaron tres observaciones menores con valor real de limpieza (`005-MS1 M1–M3`: variables muertas `TUI_CONFIRMED` y `cat_dirs`, y diagnóstico en `stderr` si `realpath -m` falla en `validate_custom_dir_path`).

Conforme a [`pdr-006-buzon-revisiones-y-avance-autonomo.md`](pdr-006-buzon-revisiones-y-avance-autonomo.md) (`v1`), todo el alcance se ejecuta en **un único Mini-Sprint (`MS1`)**.

---

## 2. Decisión

Se adopta la arquitectura aprobada en [`pdr-006-buzon-revisiones-y-avance-autonomo.md`](pdr-006-buzon-revisiones-y-avance-autonomo.md) (`v1`), superando parcialmente a `ADR-003` en las cláusulas de escritura del Revisor y avance post-commit del Arquitecto:

1. **Buzón Efímero de Revisiones en `.minisprints/*-review.md` (`v4.1` / `v4.1` / `v2.1`)**:
   - `@Revisor Técnico` (`arquitecto-revisor` `v4.1`) verifica `git check-ignore -q .minisprints/` y persiste siempre el dictamen completo en `.minisprints/` (`pdr-<feature>-review.md`, `pdr-<NNN>-review.md`, `pdr-<NNN>-ms<X>-review.md` o `pdr-<NNN>-ms<X>-diff-review.md`), manteniendo `adr-<NNN>-<sprint-slug>.md` como único archivo versionado editable exclusivamente en el turno de `APROBADO para merge`.
   - `@Ingeniero` (`ingeniero-sprint` `v2.1`) y `@Arquitecto` (`arquitecto-sprint` `v4.1`) leen dichos archivos directamente desde `.minisprints/` con *fallback* en pantalla.
2. **Avance Autónomo sin Pedir Permiso y Presupuesto `<= 4450` Bytes en `arquitecto-sprint` (`v4.1`, `A1`)**:
   - Con árbol limpio tras cada commit de mini-sprint, `@Arquitecto` emite directamente `MS(X+1)` o ejecuta directamente el siguiente sprint / cierre documental de `pdr-<feature>.md` sin pedir permiso (frenando solo ante *trade-offs* reales detectados en triage `A1` o dudas de producto).
   - El cuerpo post-frontmatter de `skills/arquitecto-sprint/SKILL.md` se compacta delegando el detalle operativo a `references/workflow-guide.md` con tope verificable `<= 4450` bytes (`A1`).
3. **Suite `tests/test_triad_skills.sh` (`39/39`), `README.md` y Pulido `005-MS1 M1–M3` en `install.sh`**:
   - `T2` exige versiones `"4.1"`, `"4.1"` y `"2.1"`; `T6-c` exige los `36` literales (`12 + 11 + 13`, sumando `-review.md` en las 3 skills) más el caso negativo `#39`.
   - `install.sh` retira `TUI_CONFIRMED` y `cat_dirs`, y emite error explícito en `stderr` si `realpath -m` falla en `validate_custom_dir_path` (`línea 345`).
   - `README.md` sincroniza `v4.1`/`v2.1` sin alterar `T7` ni el test `#36` de `tests/test_install.sh`.

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse `PDR-006` (`v1`). `@Revisor Técnico` anexará `## 3.1`, actualizará `Estado`, `§6–10` e `Historial`, y sellará `implementado` al aprobar **MS1** (único mini-sprint del Sprint `006`).

---

<!-- Sección ## 3.1 reservada para certificación y sellado por @Revisor Técnico tras aprobar MS1 -->

---

## 4. Motivo y alternativas descartadas

- **Abrir el Sprint `006` frente a un simple `## Addendum Arquitectónico` en `ADR-005`**: modificar `skills/**`, `tests/test_triad_skills.sh`, `install.sh` y `README.md` cambia artefactos productivos y supera parcialmente `ADR-003`, requiriendo trazabilidad formal PDR/ADR.
- **Persistir revisiones en `.minisprints/*-review.md` (ignorado por Git) frente a `docs/sprints/`**: evita contaminar `git status --porcelain` y el historial de commits con iteraciones efímeras ya destiladas en los PDR/ADR.
- **Un único `MS1` frente a múltiples mini-sprints**: el cambio completo (~120 líneas) es cohesivo y evita expectativas intermedias artificiales en `T2`.

---

## 5. Consecuencias

**Positivas:**
- Traspasos entre agentes reducidos a pasar rutas en `.minisprints/`, inmunes a fallos de renderizado Markdown en OpenCode u otros clientes.
- Supresión de pausas de confirmación redundantes entre etapas ya planificadas y aprobadas.
- Código de `install.sh` limpio de construcciones muertas y listo para materializar `v4.1`/`v2.1` en `~/.agents/skills/`.

**Restricciones y riesgos:**
- Si `@Revisor Técnico` corre en un cliente en modo solo-lectura estricto (`Plan`), requerirá habilitar edición para persistir `.minisprints/*-review.md`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Sellado en `v3.4` (`aprobado limpio — contrato de producto activo (v3.4)`) |
| `docs/sprints/003/adr-003-gobernanza-flujo-triada.md` | Actualizado con `## Historial de superación` parcial hacia `ADR-006` |
| `docs/sprints/006/pdr-006-buzon-revisiones-y-avance-autonomo.md` | Aprobado y sellado (`v1`) |
| `docs/sprints/006/adr-006-buzon-revisiones-y-avance-autonomo.md` | Inicializado en preparación; se cerrará tras **MS1** |
| `skills/arquitecto-sprint/` | Pendiente en **MS1** (`SKILL.md` `v4.1` `<= 4450` bytes, `workflow-guide.md`, `minisprint-order-template.md`) |
| `skills/arquitecto-revisor/` | Pendiente en **MS1** (`SKILL.md` `v4.1`, `review-criteria.md`, `adr-review-template.md`, `diff-review-template.md`) |
| `skills/ingeniero-sprint/` | Pendiente en **MS1** (`SKILL.md` `v2.1`, `execution-guide.md`, `execution-report-template.md`) |
| `install.sh` | Pendiente en **MS1** (limpieza `005-MS1 M1–M3`) |
| `tests/test_triad_skills.sh` | Pendiente en **MS1** (`T2 = 4.1/4.1/2.1`, `36` literales `T6-c`, caso `#39`) |
| `README.md` | Pendiente en **MS1** (`v4.1`/`v2.1` en `## Available Skills`) |

---

## 7. Criterio de implementación completa

- [ ] **MS1**: evolución de las 3 skills (`v4.1`/`v4.1`/`v2.1`, con `arquitecto-sprint/SKILL.md <= 4450` bytes), limpieza `M1`–`M3` en `install.sh`, actualización de `README.md` y evolución de `tests/test_triad_skills.sh` (`39/39`) implementadas y auditadas con `APROBADO para merge`.
- [ ] Verificación final en verde de `./tests/validate_skills.sh` (`3` paquetes), `./tests/test_validate_skills.sh` (`43/43`), `./tests/test_triad_skills.sh` (`39/39`) y `./tests/test_install.sh` (`36/36`) desde la raíz y desde `/tmp`, más `bash -n` en los `5` scripts, para sellar `ADR-006` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Evolución de la tríada a `v4.1`/`v4.1`/`v2.1` (`.minisprints/*-review.md` + avance autónomo), limpieza `M1`–`M3` en `install.sh`, `README.md` y suite `test_triad_skills.sh` (`39/39`) | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de implementación: se registrará al certificar **MS1**.)*

---

## 10. Fuera del incremento actual

- Implementación en código y skills de **MS1** (pendiente de ejecución en este sprint).
- Tildado final del último criterio `[ ]` en `docs/sprints/pdr-profesionalizacion-repo.md` por `@Arquitecto` una vez sellado `ADR-006`.

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización de `ADR-006` en estado `en implementación — borrador incremental; pendiente de MS1` tras integrar `A1`–`A6` de `.minisprints/pdr-006-review.md` en `PDR-006` (`v1`, sellado en `aprobado`), `pdr-profesionalizacion-repo.md` (`v3.4` activo) y `ADR-003` (`## Historial de superación`).

---

<!-- Bloque opcional post-cierre (uso exclusivo de @Arquitecto o Humano sin alterar ## 3.1..3.N;
     puede precisar matices o corregir/revertir un Estado 'implementado' prematuro):
## Addendum Arquitectónico

- [[YYYY-MM-DD]] `Arquitecto`: [Matiz arquitectónico o corrección de estado posterior al cierre.]
-->

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*
