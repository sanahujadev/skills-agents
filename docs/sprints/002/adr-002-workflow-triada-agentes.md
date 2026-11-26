# ADR-002 — Evolución del Workflow y Tríada de Agentes

| Campo | Valor |
|---|---|
| **ID** | ADR-002 |
| **Título** | Evolución del Workflow y Tríada de Agentes |
| **Estado** | `en implementación — borrador incremental; MS1 registrado` |
| **Fecha** | 2026-11-26 |
| **PDR de origen** | [`pdr-002-workflow-triada-agentes.md`](pdr-002-workflow-triada-agentes.md), aprobado tras revisión v1 (con refinamiento de precisión v1.1) |
| **Decisiones relacionadas** | [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), sin cambios (`validate_skills.sh` preservado intacto); guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.2`) |

---

## 1. Contexto

Tras consolidar en el Sprint `001` (`ADR-001`) la topología `skills/<slug>/`, la erradicación de rutas absolutas locales y el validador estructural `tests/validate_skills.sh` (`R1`–`R6`), el Sprint `002` aborda la evolución semántica e instruccional del activo central del repositorio: completar la tríada de agentes (`arquitecto-sprint`, `arquitecto-revisor`, `ingeniero-sprint`) bajo el contrato LLM-first, formalizar el doble nivel de PDR y la convención cohesiva `docs/sprints/`, adoptar el buzón efímero no versionado `.minisprints/pdr-<NNN>-ms<X>.md` y estandarizar bloques de traspaso (`handoff`) inmunes al recorte de margen izquierdo en `agy`.

De acuerdo con el contrato cerrado en `PDR-002` (`v1.1`), la implementación se divide en dos mini-sprints secuenciales (**MS1**: evolución de `arquitecto-sprint` y refactorización LLM-first de `arquitecto-revisor`; **MS2**: creación de `ingeniero-sprint`, suite automatizada `tests/test_triad_skills.sh` para los invariantes `T1`–`T7` y sincronización de `README.md`).

---

## 2. Decisión

Se adopta la arquitectura aprobada en `PDR-002` (`v1.1`):

1. **Partición LLM-first `SKILL.md` + `references/*.md` + `assets/*.md` autocontenida por paquete**: los 3 `SKILL.md` carecen de encabezados H1 (`^# `), respetan en orden exacto las 6 secciones H2 canónicas (`Activation Contract`, `Hard Rules`, `Decision Gates`, `Execution Steps`, `Output Contract`, `References`), declaran `description` de una línea entrecomillada con prefijo `Trigger: ` y `<= 220` bytes sin comillas bajo `LC_ALL=C`, y mantienen su cuerpo en `[120, 600]` palabras (`<= 4500` bytes), desplazando guías operativas detalladas a `references/` y plantillas a `assets/`.
2. **Evolución de la tríada y blindaje de traspasos**:
   - `arquitecto-sprint` (`v3.0`): soporte formal de `pdr-<feature>.md` (`assets/functional-pdr-template.md`) y `pdr-<NNN>-<sprint-slug>.md`, organización `docs/sprints/`, buzón efímero `.minisprints/pdr-<NNN>-ms<X>.md` con verificación de `.gitignore`, retiro total de `@Inspector` y unificación simétrica `## 3.1`..`## 3.X` en `assets/adr-template.md`.
   - `arquitecto-revisor` (`v3.0`): español neutro sin voseo, lectura directa en disco con verificación empírica, 4 superficies auditables (PDR funcional, PDR técnico/ADR, orden en `.minisprints/` y `git diff --cached`) y propuesta Conventional Commits sin `Co-Authored-By` exclusiva para `APROBADO para merge`.
   - `ingeniero-sprint` (`v1.0`): preflight Git limpio, ejecución estricta dentro de alcance sin tocar `docs/sprints/**`, pruebas en verde y staging explícito preventivo (`git add -- <rutas declaradas>`, `git ls-files --others --exclude-standard` vacío y cero `git commit`).
   - Bloques de handoff ```` ```text ```` verificables en geometría ASCII pura (`^[!-~][ -~]{0,99}$`), sin cabeceras de diff incrustadas y con ancla explícita a rutas en disco o `git diff --cached`.
3. **Separación de validadores (`validate_skills.sh` universal + `test_triad_skills.sh` de dominio)**: `ADR-001` permanece inalterado y `tests/test_triad_skills.sh` verifica determinísticamente `T1`–`T7` (con modo `--root` y *fixtures* negativos aislados, sin acoplar `T1` al conteo global de skills), mientras la naturalidad idiomática en inglés de `README.md` y el estilo general en español neutro operan como gates explícitos de revisión humana.

Estado actual: **MS1** auditado y registrado; **MS2** pendiente de ejecución y registro.

---

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- **Evolución de `skills/arquitecto-sprint/` a `v3.0` (`SKILL.md` + `references/` + `assets/`)**:
  - `SKILL.md` compactado a `442` palabras (`3784` bytes tras frontmatter), sin encabezado H1, con las 6 secciones H2 canónicas exactas, `description` de `180` bytes sin comillas bajo `LC_ALL=C` y `metadata.version: "3.0"`. Formaliza el doble nivel de PDR (`pdr-<feature>.md` y `pdr-<NNN>-<sprint-slug>.md`), la topología `docs/sprints/` con `<sprint-slug>` autónomo, el buzón efímero `.minisprints/pdr-<NNN>-ms<X>.md` actualizado *in-place*, la eliminación total de `@Inspector` y el registro incremental inmediato en `ADR-<NNN>`.
  - `references/workflow-guide.md` (nuevo): guía operativa detallada con reglas de apertura funcional vs técnica, numeración global `001`..`999`, ciclo de vida de `.minisprints/`, enlaces relativos confinados a `../assets/*.md` y dos bloques ```` ```text ```` `agy`-safe en ASCII puro hacia `@Revisor Técnico` e `@Ingeniero`.
  - `assets/functional-pdr-template.md` (nuevo): plantilla canónica para contratos de producto vivos (`pdr-<feature>.md`) con identidad, métrica norte, mapa de sprints, criterios de éxito, *kill criterion*, preguntas abiertas e historial.
  - `assets/pdr-template.md`, `assets/adr-template.md` y `assets/minisprint-order-template.md` actualizados: eliminación del auto-enlace redundante `PDR relacionado` y del sufijo `(preliminares)`, unificación simétrica `## 3.1 Registro incremental: Mini-Sprint 1` (`### 3.1.1`, `### 3.1.2`) -> `## 3.X`, precondiciones Git (`git status --porcelain` vacío y `.minisprints/` ignorado), pautas de gates deterministas sin falsos positivos y staging explícito preventivo (`git add -- <rutas>`).
- **Normalización LLM-first de `skills/arquitecto-revisor/` a `v3.0`**:
  - `SKILL.md` reestructurado a `523` palabras (`4034` bytes tras frontmatter), sin `# H1`, con las 6 secciones H2 canónicas, `description` de `169` bytes sin comillas, español neutro profesional (eliminando las 2 ocurrencias previas de voseo `Utilizá`), lectura empírica obligatoria en disco, tabla `Decision Gates` para las 4 superficies auditables y regla estricta de propuesta Conventional Commits sin `Co-Authored-By` exclusiva para `APROBADO para merge`.
  - `references/review-criteria.md` (nuevo): preserva íntegramente las heurísticas SOLID/Hexagonal/anti-abstracción prematura, detalla el checklist empírico de las 4 superficies y provee dos bloques ```` ```text ```` `agy`-safe hacia `@Ingeniero` y `@Arquitecto`.
  - `assets/adr-review-template.md` y `assets/diff-review-template.md` actualizados a español neutro, cobertura explícita de órdenes de mini-sprint (`GO` / `GO con ajustes` / `NO-GO`), higiene Git (*worktree* idéntico al índice y cero *untracked*) y trazabilidad `Implements: PDR-<NNN> / ADR-<NNN> Mini-Sprint <X>`.

### 3.1.2 Cobertura revisada en código
Auditoría independiente de `git diff --cached` y verificaciones ejecutadas con veredicto `APROBADO para merge` por `@Revisor Técnico` (confirmadas empíricamente en el árbol):
- **R1–R6 y suite base**: `./tests/test_validate_skills.sh` (`43/43` pruebas aprobadas) y `./tests/validate_skills.sh` (`OK: validated 2 skill package(s) under skills/.`, `exit 0`, `stderr` vacío).
- **T2 y T3**: ambos `SKILL.md` en `v3.0`, `0` encabezados H1, las 6 secciones H2 en orden exacto, sin `Keywords`, dentro del rango `[120, 600]` palabras y `<= 4500` bytes (`442`/`3784` y `523`/`4034`).
- **T4, T5 y T6**: `0` coincidencias (`rc=1` exacto) de `@Inspector`, `docs/(pdr|adr)` y voseo regional; todos los enlaces `../assets/*.md` en `references/*.md` resuelven confinados a su propio paquete; bloques ```` ```text ```` en geometría ASCII pura `^[!-~][ -~]{0,99}$` sin cabeceras de parche y con ancla en disco; presencia confirmada de los `14` literales `T6-c`.
- **Higiene Git**: exactamente los `10` archivos de MS1 en `git diff --cached` (`7` modificados, `3` nuevos), `git diff --name-only` vacío, `0` archivos *untracked* no ignorados y `0` cambios en `tests/`, `docs/sprints/` o `README.md`.

---

<!-- Bloque incremental pendiente al aprobarse MS2:
## 3.2 Registro incremental: Mini-Sprint 2
### 3.2.1 Detalles técnicos y contratos implementados en MS2
### 3.2.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

- **Suite dedicada `tests/test_triad_skills.sh` (`T1`–`T7`) desacoplada del conteo global frente a extender `validate_skills.sh` (`R7`)**: conserva `validate_skills.sh` como validador estructural universal para cualquier skill futura sin invalidar `ADR-001` ni provocar roturas artificiales si se añade una cuarta skill utilitaria.
- **Detector determinista ASCII puro (`^[!-~][ -~]{0,99}$`) para bloques ```` ```text ```` frente a revisión exclusivamente manual**: convierte el objetivo central del sprint (inmunidad al recorte de margen izquierdo y corrupción de puntuación en `agy`) en una aserción automática reproducible con ERE POSIX estándar.
- **Staging explícito `git add -- <rutas declaradas>` en `@Ingeniero` frente a `git add -A` indiscriminado**: previene que archivos residuales no cubiertos por `.gitignore` entren silenciosamente al índice antes de la auditoría.
- **Delimitadores explícitos ASCII + puntuación UTF-8 en `T4` frente a `\b` o `[^[:alnum:]_]` bajo `LC_ALL=C`**: evita tanto falsos negativos tras vocales acentuadas multibyte (`\b`) como falsos positivos dentro de palabras con tildes (`[^[:alnum:]_]`).

---

## 5. Consecuencias

**Positivas:**
- Contratos de ejecución compactos (`<= 600` palabras por `SKILL.md`) sin pérdida de reglas de dominio gracias a `references/` y `assets/` autocontenidos por paquete.
- Cobertura automatizada completa de `T1`–`T7` en Bash 5+ y utilidades POSIX/GNU coreutils estándar sin herramientas externas adicionales.
- Consistencia total entre el contrato de producto vivo (`v3.2`), `PDR-002` (`v1.1`) y `ADR-001`.

**Restricciones y riesgos:**
- Las convenciones transversales (como el formato de handoff `agy`-safe) se replican de forma autocontenida en el directorio `references/` de cada skill para respetar el confinamiento `R5`/`T5`, mitigando deriva mediante el detector `T6`.
- `skills/arquitecto-revisor/SKILL.md` se sitúa en `523` palabras (dentro del límite `<= 600`); futuras extensiones de detalle deberán incorporarse en `references/review-criteria.md` para preservar holgura de presupuesto.
- La materialización en `~/.agents/skills/` y herramientas locales permanece diferida al Sprint `003` (`install.sh`).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Reconciliado en preparación (`v3.2`, `§3.3` buzón `.minisprints/` en `ingeniero-sprint`) |
| `skills/arquitecto-sprint/` | Implementado en MS1 (`SKILL.md` `v3.0`, `references/workflow-guide.md`, nueva `functional-pdr-template.md` y 3 plantillas actualizadas) |
| `skills/arquitecto-revisor/` | Implementado en MS1 (`SKILL.md` `v3.0`, `references/review-criteria.md` y 2 plantillas actualizadas) |
| `skills/ingeniero-sprint/` | Pendiente en MS2 (`SKILL.md` `v1.0`, `references/execution-guide.md`, `assets/execution-report-template.md`) |
| `tests/test_triad_skills.sh` | Pendiente en MS2 (validador/suite determinista `T1`–`T7` con *fixtures* aislados) |
| `README.md` | Pendiente en MS2 (sincronización de catálogo de 3 skills, `references/` y suite `test_triad_skills.sh`) |

---

## 7. Criterio de implementación completa

- [x] **MS1**: `skills/arquitecto-sprint/` (`v3.0`) y `skills/arquitecto-revisor/` (`v3.0`) implementados con sus archivos `SKILL.md`, `references/*.md` y `assets/*.md`, cumpliendo `R1`–`R6` y los invariantes `T2`–`T6` aplicables a ambos paquetes, auditados con `APROBADO para merge`.
- [ ] **MS2**: `skills/ingeniero-sprint/` (`v1.0`), `tests/test_triad_skills.sh` (`T1`–`T7` + *fixtures* negativos) y `README.md` implementados y auditados con `APROBADO para merge`.
- [ ] Verificación final en verde de `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh` (desde la raíz y desde `/tmp`) antes de cambiar el estado de `ADR-002` a `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` (`v3.0`) y normalización LLM-first de `skills/arquitecto-revisor/` (`v3.0`) con sus `references/` y `assets/` | Código revisado; registrado en ADR |
| **MS2** | Creación de `skills/ingeniero-sprint/` (`v1.0`), suite `tests/test_triad_skills.sh` (`T1`–`T7`) y sincronización de `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

- `skills/arquitecto-sprint/` evolucionado a `v3.0` con soporte formal para PDR funcional vivo (`pdr-<feature>.md` + `assets/functional-pdr-template.md`), organización cohesiva `docs/sprints/`, buzón efímero `.minisprints/`, numeración simétrica `## 3.1`..`## 3.X` en `assets/adr-template.md`, orden de mini-sprint endurecida, eliminación de `@Inspector` y guía operativa con handoffs `agy`-safe.
- `skills/arquitecto-revisor/` normalizado a `v3.0` LLM-first en español neutro sin voseo, con 4 superficies auditables explícitas, lectura empírica en disco, plantillas actualizadas y veto explícito a `Co-Authored-By`.

---

## 10. Fuera del incremento actual

- Creación del tercer paquete de la tríada `skills/ingeniero-sprint/` (`v1.0`), implementación del validador/suite `tests/test_triad_skills.sh` (`T1`–`T7`) y actualización de `README.md` (alcance de **MS2**).
- Motor e interfaz TUI del instalador `./install.sh` y materialización sobre `~/.agents/skills/` (reservados para los Sprints `003` y `004`).

---

## Historial

- [2026-11-26] `Arquitecto`: inicialización del borrador incremental de `ADR-002` en estado `en implementación — borrador incremental; pendiente de MS1` tras sellar `PDR-002` (`v1` / `v1.1` con veredicto `Aprobado limpio`) y reconciliar `pdr-profesionalizacion-repo.md` (`v3.2`).
- [2026-11-26] `Arquitecto`: registro incremental de **MS1** (`## 3.1`) tras revisión de código de `@Revisor Técnico` con veredicto `APROBADO para merge`; estado actualizado a `en implementación — borrador incremental; MS1 registrado`.
