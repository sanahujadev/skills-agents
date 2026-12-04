# ADR-002 — Evolución del Workflow y Tríada de Agentes

| Campo | Valor |
|---|---|
| **ID** | ADR-002 |
| **Título** | Evolución del Workflow y Tríada de Agentes |
| **Estado** | `implementado (parcialmente superado por ../003/adr-003-gobernanza-flujo-triada.md)` |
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

Con **MS1** y **MS2** auditados y todas las suites automatizadas en verde desde la raíz y desde `/tmp`, esta decisión queda cerrada definitivamente en estado `implementado`.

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
- **T4, T5 y T6**: `0` coincidencias (`rc=1` exacto) de `@Inspector`, `docs/(pdr|adr)` y voseo regional; todos los enlaces `../assets/*.md` en `references/*.md` resuelven confinados a su propio paquete; bloques ```` ```text ```` en geometría ASCII pura `^[!-~][ -~]{0,99}$` sin cabeceras de diff y con ancla en disco; presencia confirmada de los `14` literales `T6-c`.
- **Higiene Git**: exactamente los `10` archivos de MS1 en `git diff --cached` (`7` modificados, `3` nuevos), `git diff --name-only` vacío, `0` archivos *untracked* no ignorados y `0` cambios en `tests/`, `docs/sprints/` o `README.md`.

---

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- **Creación del paquete ejecutor `skills/ingeniero-sprint/` (`v1.0`)**:
  - `SKILL.md` (`485` palabras, `3614` bytes tras frontmatter), sin `# H1`, con las 6 secciones H2 canónicas exactas, `description` de `186` bytes sin comillas bajo `LC_ALL=C` y `metadata.version: "1.0"`. Formaliza la lectura desde disco de `.minisprints/pdr-<NNN>-ms<X>.md` y `docs/sprints/`, el *preflight* Git obligatorio (`git status --porcelain` vacío en MS nuevo y `.minisprints/` ignorado), la prohibición de editar `docs/sprints/**` o inventar alcance, el staging explícito preventivo (`git add -- <rutas>`) y el veto a `git commit` / `git push` sin orden humana directa.
  - `references/execution-guide.md` (nuevo): detalla *preflight* Git en arranque limpio frente a iteraciones de *code review*, disciplina de escalamiento temprano a `@Arquitecto`, controles post-staging (`git ls-files --others --exclude-standard` y `git diff --name-only` vacíos), enlace confinado a `../assets/execution-report-template.md` y dos bloques ```` ```text ```` `agy`-safe en ASCII puro hacia `@Revisor Técnico` y `@Arquitecto`.
  - `assets/execution-report-template.md` (nuevo): plantilla concisa de cierre de mini-sprint (archivos en `git diff --cached --name-status`, matriz de verificación real, higiene Git y notas/escalaciones).
- **Validador y suite aislada `tests/test_triad_skills.sh` (`661` líneas, ejecutable `+x`)**:
  - Implementado en Bash 5+ con `set -euo pipefail`, `export LC_ALL=C`, resolución independiente de `cwd` vía `BASH_SOURCE[0]` y limpieza segura con `trap`.
  - Expone modo validador `--root <dir>` (`0`/`1`/`2`) con acumulador no abortivo `report_failure` evaluando `T1`–`T7` (limpieza completa de *code spans* inline en `T5`, cercas conscientes de longitud/carácter en `T3`/`T5`/`T6`, delimitadores simétricos ASCII + puntuación UTF-8 explícita en `T4`), y modo suite por defecto con estrategia de *baseline* clonado + mutación puntual en `mktemp -d`.
- **Sincronización de `README.md` en inglés**: catálogo `Available Skills` ampliado a los 3 paquetes de la tríada, mención de `references/` en `Repository Layout` e incorporación de `./tests/test_triad_skills.sh` en `Validation`.

### 3.2.2 Cobertura revisada en código
Auditoría independiente de `@Revisor Técnico` (`APROBADO para merge`) complementada con ejecución real de todas las suites en este entorno:
- **Validador universal (`R1`–`R6`)**: `./tests/validate_skills.sh` retorna `0` con `stderr` vacío (`OK: validated 3 skill package(s) under skills/.`), sin tocar `tests/validate_skills.sh` ni `tests/test_validate_skills.sh` (`ADR-001` intacto).
- **Suites aisladas desde raíz y desde `/tmp`**: `./tests/test_validate_skills.sh` (`43/43` casos en verde) y `./tests/test_triad_skills.sh` (`34/34` casos en verde: `3` chequeos `bash -n`, `4` casos CLI `0`/`2`, `2` positivos incluyendo `extra-helper` con controles `túabrí`/placeholder, `24` negativos individuales `T1`–`T7` fuera de cercas cuando corresponde y `1` prueba de acumulación multi-fallo `T4+T6+T7`).
- **Higiene Git**: exactamente los `5` archivos de MS2 en `git diff --cached` (`1` modificado, `4` nuevos), `git diff --name-only` vacío, `0` archivos *untracked* no ignorados y `.minisprints/pdr-002-ms2.md` ignorado.

---

## 4. Motivo y alternativas descartadas

- **Suite dedicada `tests/test_triad_skills.sh` (`T1`–`T7`) desacoplada del conteo global frente a extender `validate_skills.sh` (`R7`)**: conserva `validate_skills.sh` como validador estructural universal para cualquier skill futura sin invalidar `ADR-001` ni provocar roturas artificiales si se añade una cuarta skill utilitaria (demostrado empíricamente por el *fixture* `extra-helper`).
- **Detector determinista ASCII puro (`^[!-~][ -~]{0,99}$`) para bloques ```` ```text ```` frente a revisión exclusivamente manual**: convierte el objetivo central del sprint (inmunidad al recorte de margen izquierdo y corrupción de puntuación en `agy`) en una aserción automática reproducible con ERE POSIX estándar.
- **Staging explícito `git add -- <rutas declaradas>` en `@Ingeniero` frente a `git add -A` indiscriminado**: previene que archivos residuales no cubiertos por `.gitignore` entren silenciosamente al índice antes de la auditoría.
- **Delimitadores explícitos ASCII + puntuación UTF-8 en `T4` frente a `\b` o `[^[:alnum:]_]` bajo `LC_ALL=C`**: evita tanto falsos negativos tras vocales acentuadas multibyte (`\b`) como falsos positivos dentro de palabras con tildes (`[^[:alnum:]_]`).

---

## 5. Consecuencias

**Positivas:**
- La tríada completa (`arquitecto-sprint` `v3.0`, `arquitecto-revisor` `v3.0`, `ingeniero-sprint` `v1.0`) opera con contratos compactos (`442`, `523` y `485` palabras respectivamente) sin pérdida de reglas de dominio gracias a `references/` y `assets/` autocontenidos por paquete.
- Cobertura automatizada combinada de `77` pruebas (`43` estructurales + `34` de contratos de la tríada) en Bash 5+ y utilidades POSIX/GNU coreutils estándar sin herramientas externas adicionales.
- Consistencia total entre el contrato de producto vivo (`v3.2`), `PDR-002` (`v1.1`), `ADR-001` y `README.md`.

**Restricciones y riesgos:**
- Las convenciones transversales (como el formato de handoff `agy`-safe) se replican de forma autocontenida en el directorio `references/` de cada skill para respetar el confinamiento `R5`/`T5`, mitigando deriva mediante el detector `T6`.
- `skills/arquitecto-revisor/SKILL.md` (`523` palabras) e `skills/ingeniero-sprint/SKILL.md` (`485` palabras) mantienen margen bajo el tope de `600` palabras; futuras extensiones operativas deberán alojarse en sus respectivos archivos `references/`.
- La materialización en `~/.agents/skills/` y herramientas locales permanece diferida a los sprints de instalador y TUI.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Reconciliado en preparación (`v3.2`, `§3.3` buzón `.minisprints/` en `ingeniero-sprint`) |
| `skills/arquitecto-sprint/` | Implementado en MS1 (`SKILL.md` `v3.0`, `references/workflow-guide.md`, nueva `functional-pdr-template.md` y 3 plantillas actualizadas) |
| `skills/arquitecto-revisor/` | Implementado en MS1 (`SKILL.md` `v3.0`, `references/review-criteria.md` y 2 plantillas actualizadas) |
| `skills/ingeniero-sprint/` | Implementado en MS2 (`SKILL.md` `v1.0`, `references/execution-guide.md`, `assets/execution-report-template.md`) |
| `tests/test_triad_skills.sh` | Implementado en MS2 (validador/suite determinista `T1`–`T7` con `34` casos aislados) |
| `README.md` | Implementado en MS2 (sincronización de catálogo de 3 skills, `references/` y suite `test_triad_skills.sh`) |

---

## 7. Criterio de implementación completa

- [x] **MS1**: `skills/arquitecto-sprint/` (`v3.0`) y `skills/arquitecto-revisor/` (`v3.0`) implementados con sus archivos `SKILL.md`, `references/*.md` y `assets/*.md`, cumpliendo `R1`–`R6` y los invariantes `T2`–`T6` aplicables a ambos paquetes, auditados con `APROBADO para merge`.
- [x] **MS2**: `skills/ingeniero-sprint/` (`v1.0`), `tests/test_triad_skills.sh` (`T1`–`T7` + *fixtures* negativos) y `README.md` implementados y auditados con `APROBADO para merge`.
- [x] Verificación final en verde de `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh` (desde la raíz y desde `/tmp`) antes de cambiar el estado de `ADR-002` a `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` (`v3.0`) y normalización LLM-first de `skills/arquitecto-revisor/` (`v3.0`) con sus `references/` y `assets/` | Código revisado; registrado en ADR |
| **MS2** | Creación de `skills/ingeniero-sprint/` (`v1.0`), suite `tests/test_triad_skills.sh` (`T1`–`T7`) y sincronización de `README.md` | Código revisado; registrado en ADR |

---

## 9. Features resueltos en este incremento

- Tríada completa (`arquitecto-sprint` `v3.0`, `arquitecto-revisor` `v3.0`, `ingeniero-sprint` `v1.0`) estandarizada bajo contrato LLM-first con partición autocontenida `SKILL.md` + `references/` + `assets/`, español neutro profesional y bloques de traspaso `agy`-safe en ASCII puro.
- Flujo documental cohesivo en `docs/sprints/` con doble nivel de PDR (`pdr-<feature>.md` funcional vivo + `pdr-<NNN>-<sprint-slug>.md` técnico pseudo-inmutable), buzón efímero no versionado `.minisprints/` y staging explícito preventivo sin commit automático.
- Red automatizada de contratos `tests/test_triad_skills.sh` (`34` pruebas aisladas `T1`–`T7` complementando las `43` estructurales de `ADR-001`) y `README.md` sincronizado en inglés.

---

## 10. Fuera del incremento actual

- Rediseño del modelo de *ownership* de artefactos PDR/ADR entre `@Arquitecto` y `@Revisor Técnico` (a abordar en el Sprint `003` como decisión arquitectónica dedicada).
- Motor e interfaz TUI del instalador `./install.sh` y materialización sobre `~/.agents/skills/` (previstos para los sprints subsiguientes).

---

## Historial

- [2026-11-26] `Arquitecto`: inicialización del borrador incremental de `ADR-002` en estado `en implementación — borrador incremental; pendiente de MS1` tras sellar `PDR-002` (`v1` / `v1.1` con veredicto `Aprobado limpio`) y reconciliar `pdr-profesionalizacion-repo.md` (`v3.2`).
- [2026-11-26] `Arquitecto`: registro incremental de **MS1** (`## 3.1`) tras revisión de código de `@Revisor Técnico` con veredicto `APROBADO para merge`; estado actualizado a `en implementación — borrador incremental; MS1 registrado`.
- [2026-11-27] `Arquitecto`: registro incremental de **MS2** (`## 3.2`) tras revisión de `@Revisor Técnico` (`APROBADO para merge`) y ejecución empírica completa de las suites (`43/43` estructurales y `34/34` contratos de tríada desde raíz y `/tmp`); `ADR-002` sellado en estado `implementado`.

---

## Historial de superación

**Estado:** `parcialmente superado`  
**Superado por:** [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md)  
**Fecha:** 2026-11-27  
**Motivo:** `ADR-003` mantiene vigentes de `ADR-002` la partición LLM-first de 6 secciones, `docs/sprints/`, `.minisprints/`, los bloques ```` ```text ```` `agy`-safe y el arnés `tests/test_triad_skills.sh`, pero supera tres cláusulas operativas: (1) transfiere la certificación incremental (`## 3.X`, tablas) y el cierre a `implementado` del ADR hacia `@Revisor Técnico` en el turno de `APROBADO para merge` (dejando en `@Arquitecto` la inicialización y un `Addendum` opcional), (2) prohíbe a `@Revisor Técnico` ejecutar tests/builds en favor de auditoría estática pura más evidencia determinista reportada por `@Ingeniero`, e (3) introduce gobernanza condicional no bloqueante (`AGENTS.md` + `docs/technical-notes.md`) y TDD sociable `GIVEN / WHEN / THEN / WHY`.
