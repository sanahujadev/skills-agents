# PDR-002 — Evolución del Workflow y Tríada de Agentes

> Propuesta de Decisión de Diseño. Documento previo al ADR-002.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-002)
> Fecha de propuesta: 2026-11-26
> Última iteración: 2026-11-26
> Requerimientos relacionados: [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md), [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md)

---

## Contexto

Concluido el Sprint `001` (`ADR-001` en estado `implementado`), el repositorio cuenta con la topología canónica `skills/<slug>/`, licencia `Apache-2.0` verificada, el validador estructural `tests/validate_skills.sh` (`R1`–`R6`, `2` paquetes validados) y su suite `tests/test_validate_skills.sh` (`43` pruebas en verde). Sin embargo, el contenido semántico e instruccional de los paquetes permanece congelado en su estado previo a la migración y presenta seis brechas verificadas empíricamente en el árbol actual:

1. **Incumplimiento de presupuesto y metadatos LLM-first (según la guía de referencia externa del ecosistema `skill-style-guide.md`, cuyos límites numéricos y estructurales quedan fijados autónomamente en §2 de este PDR)**:
   - `skills/arquitecto-sprint/SKILL.md` (`v2.3`) acumula `1555` palabras (`136` líneas) por repetir reglas entre secciones e incrustar en línea la estructura de sus plantillas, superando ampliamente el tope duro de `1000` tokens recomendado para contratos de ejecución LLM. Su valor `description` mide `275` bytes sin comillas (`277` bytes / `273` caracteres con comillas, superando el máximo de `250`), y su segunda sección se titula `## Axiomas Fundamentales y Reglas Duras` en lugar de `## Hard Rules`.
   - `skills/arquitecto-revisor/SKILL.md` (`v2.0`) acumula `907` palabras (`89` líneas), su `description` mide `296` bytes sin comillas (`298` bytes / `294` caracteres con comillas, `> 250`), inicia con un encabezado H1 (`# Skill: Arquitecto Revisor`), carece por completo de las 6 secciones H2 canónicas LLM-first (`Activation Contract`, `Hard Rules`, `Decision Gates`, `Execution Steps`, `Output Contract`, `References`) e incluye formas verbales de voseo rioplatense (`Utilizá` en las líneas 21 y 52), contradiciendo la política de español neutro profesional definida en el contrato de producto (`§3.1`).
2. **Modelo documental incompleto y rutas legadas en `arquitecto-sprint`**: solo modela PDRs técnicos (`pdr-[NUM]-[slug].md`) bajo `docs/pdr/` y `docs/adr/`, carece de soporte y plantilla para el PDR funcional vivo no técnico (`pdr-<feature>.md`), desconoce la organización cohesiva `docs/sprints/` (proyectos compactos frente a multi-iniciativa con secuencia global de 3 dígitos) y arrastra en `assets/adr-template.md` una asimetría de numeración entre el Mini-Sprint 1 (`## 3.` / `### 3.1` / `### 3.2`) y los subsiguientes (`## 3.X` / `### 3.X.1` / `### 3.X.2`), amén del auto-enlace redundante `PDR relacionado` y el sufijo `(preliminares)` en `assets/pdr-template.md`.
3. **Contradicción sobre el buzón efímero `.minisprints/`**: `arquitecto-sprint` (`v2.3`) prohíbe cualquier archivo local de mini-sprint, mientras que la operación real demostró que emitir órdenes extensas solo en pantalla expone a `@Ingeniero` y `@Revisor Técnico` al recorte de margen izquierdo al copiar desde `agy`. El contrato de producto reconciliado en `v3.2` (`§3.3`) adopta el buzón local efímero ignorado por Git `.minisprints/pdr-<NNN>-ms<X>.md` con *fallback* en pantalla (sin versionarlo jamás ni crear PDRs/ADRs satélite).
4. **Tríada incompleta y referencias huérfanas**: falta el paquete ejecutor `skills/ingeniero-sprint/` (`@Ingeniero`) y persisten menciones huérfanas a `@Inspector` en `skills/arquitecto-sprint/SKILL.md` (líneas 18, 55 y 106), rol descartado deliberadamente (`§4`).
5. **Superficies de revisión no formalizadas en `arquitecto-revisor`**: en la práctica del Sprint `001`, `@Revisor Técnico` auditó cuatro superficies distintas —PDR funcional (`pdr-<feature>.md`), PDR técnico/ADR (`{pdr,adr}-<NNN>-*.md`), órdenes de mini-sprint (`.minisprints/pdr-<NNN>-ms<X>.md`) y diffs en índice (`git diff --cached`)—, pero su `SKILL.md` actual solo contempla dos y no exige leer archivos e índice directamente desde disco ni verificar empíricamente las afirmaciones antes de emitir veredicto.
6. **Ausencia de contrato estándar de traspaso (`handoff`) inmune a `agy`**: los traspasos Human-in-the-Loop requieren bloques planos ```` ```text ```` sin sangría izquierda, con caracteres ASCII puros y referencias a rutas en disco para evitar falsos hallazgos por truncamiento al copiar desde terminal.

---

## Decisión propuesta

1. **Normalización integral de la tríada al contrato LLM-first con partición `SKILL.md` + `references/` + `assets/`**: estandarizar `arquitecto-sprint` (`v3.0`), `arquitecto-revisor` (`v3.0`) y la nueva skill `ingeniero-sprint` (`v1.0`) sin encabezados H1 (`^# `) y bajo las 6 secciones H2 canónicas exactas (`Activation Contract`, `Hard Rules`, `Decision Gates`, `Execution Steps`, `Output Contract`, `References`), `description` de una sola línea física entrecomillada (`<= 220` bytes sin comillas bajo `LC_ALL=C`, iniciando con `Trigger: `) y presupuesto estricto de cuerpo (`120 <= palabras <= 600` y `<= 4500` bytes tras el frontmatter), trasladando el detalle operativo, heurísticas y formatos extensos a `references/*.md` y `assets/*.md` dentro de cada paquete para mantener aislamiento total sin perder ninguna regla de negocio.
2. **Evolución de `skills/arquitecto-sprint/` (`v3.0`)**: incorporar los dos niveles de PDR (`pdr-<feature>.md` funcional vivo desde entrevistas con nueva plantilla `assets/functional-pdr-template.md`, y `pdr-<NNN>-<sprint-slug>.md` técnico pseudo-inmutable), la convención cohesiva por defecto `docs/sprints/` (compacta y multi-iniciativa con numeración global `001`..`999` y adaptabilidad *brownfield*), el buzón efímero no versionado `.minisprints/pdr-<NNN>-ms<X>.md` con verificación previa de `.gitignore`, el retiro total de `@Inspector`, la corrección estructural de `assets/pdr-template.md`, `assets/adr-template.md` y `assets/minisprint-order-template.md`, y bloques de handoff `agy`-safe.
3. **Refactorización sin pérdida semántica de `skills/arquitecto-revisor/` (`v3.0`)**: convertir `SKILL.md` al formato imperativo LLM-first en español neutro profesional (eliminando todo voseo regional), formalizar sus 4 superficies auditables (PDR funcional, PDR técnico/ADR, orden en `.minisprints/` y `git diff --cached`), exigir lectura directa desde disco y verificación empírica en el entorno antes de dictaminar, preservar íntegramente la propuesta exhaustiva de Conventional Commits sin `Co-Authored-By` ni atribución de IA **exclusivamente** cuando el veredicto de código sea `APROBADO para merge`, y actualizar `assets/adr-review-template.md`, `assets/diff-review-template.md` más `references/review-criteria.md`.
4. **Creación de `skills/ingeniero-sprint/` (`v1.0`)**: definir el contrato de `@Ingeniero` para ejecutar órdenes desde `.minisprints/pdr-<NNN>-ms<X>.md` (con *fallback* en pantalla y soporte a correcciones de revisión), con gate previo de limpieza Git (`git status --short` sin cambios colaterales en `docs/sprints/**` y `.minisprints/` ignorado), prohibición de inventar alcance o editar `docs/sprints/**`, ejecución real obligatoria de pruebas/validadores y **staging preventivo explícito** (`git add -- <rutas declaradas>` en lugar de `git add -A` indiscriminado, verificando cero archivos *untracked* no ignorados vía `git ls-files --others --exclude-standard` y `git diff --name-only` vacío, con **prohibición estricta de `git commit` / `git push`** salvo orden directa del usuario humano), apoyado en `references/execution-guide.md` y `assets/execution-report-template.md`.
5. **Preservación intacta de `tests/validate_skills.sh` (`R1`–`R6`) y adición de `tests/test_triad_skills.sh` (`T1`–`T7`)**: mantener `validate_skills.sh` como validador estructural universal para cualquier skill presente o futura del repositorio (sin acoplar `T1` a un conteo global cerrado de paquetes ni invalidar `ADR-001`) e introducir una suite dedicada `tests/test_triad_skills.sh` (en Bash 5+ y utilidades POSIX/GNU coreutils estándar, sin `bats`, `shellcheck`, `shfmt`, Python ni paquetes adicionales) con detectores deterministas ejecutables para `T1`–`T7`, dejando la fluidez idiomática en inglés de `README.md` y la neutralidad estilística general como gates explícitos de revisión humana.

---

## Especificaciones Técnicas

### 1. Estructura de Sistema de Archivos y Topología de Paquetes

Al finalizar el Sprint `002`, el árbol versionado relevante del repositorio contendrá:

```text
skills-agents/
├── .gitignore
├── LICENSE
├── README.md
├── docs/
│   └── sprints/
│       ├── pdr-profesionalizacion-repo.md
│       ├── 001/
│       │   ├── adr-001-cimientos-portabilidad.md
│       │   └── pdr-001-cimientos-portabilidad.md
│       └── 002/
│           ├── adr-002-workflow-triada-agentes.md
│           └── pdr-002-workflow-triada-agentes.md
├── skills/
│   ├── arquitecto-revisor/
│   │   ├── SKILL.md
│   │   ├── assets/
│   │   │   ├── adr-review-template.md
│   │   │   └── diff-review-template.md
│   │   └── references/
│   │       └── review-criteria.md
│   ├── arquitecto-sprint/
│   │   ├── SKILL.md
│   │   ├── assets/
│   │   │   ├── adr-template.md
│   │   │   ├── functional-pdr-template.md
│   │   │   ├── minisprint-order-template.md
│   │   │   └── pdr-template.md
│   │   └── references/
│   │       └── workflow-guide.md
│   └── ingeniero-sprint/
│       ├── SKILL.md
│       ├── assets/
│       │   └── execution-report-template.md
│       └── references/
│           └── execution-guide.md
└── tests/
    ├── test_triad_skills.sh
    ├── test_validate_skills.sh
    └── validate_skills.sh
```

### 2. Dominio de la Tríada e Invariantes Deterministas (`T1`–`T7`)

Además de satisfacer íntegramente `R1`–`R6` en `tests/validate_skills.sh`, los paquetes de la tríada se rigen por los invariantes deterministas `T1`–`T7` evaluados bajo `export LC_ALL=C`:

| ID | Invariante | Regla determinista de validación en `tests/test_triad_skills.sh` |
|---|---|---|
| **T1** | **Integridad de topología de la tríada y validez estructural** | (a) `tests/validate_skills.sh --root <root>` retorna `0` con `stderr` vacío (desacoplado del conteo total de skills bajo `skills/` para no bloquear futuras skills utilitarias); y (b) existen físicamente los 3 paquetes `arquitecto-sprint`, `arquitecto-revisor` e `ingeniero-sprint` con cada uno de sus archivos `SKILL.md`, `assets/*.md` y `references/*.md` declarados en §1 legibles y no vacíos (`-s`). |
| **T2** | **Frontmatter LLM-first estricto** | En los 3 `SKILL.md` de la tríada: (a) `description:` ocupa exactamente una línea física envuelta en comillas dobles (`"..."`), inicia con el prefijo literal `Trigger: ` y tiene longitud sin comillas envolventes `<= 220` bytes bajo `LC_ALL=C` (garantizando `<= 250` bytes/caracteres incluso con comillas); y (b) existe bloque `metadata:` con subclaves indentadas `author: "zitrojj"` y `version:` no vacía (`"3.0"` en `arquitecto-sprint` y `arquitecto-revisor`, `"1.0"` en `ingeniero-sprint`). |
| **T3** | **Política de encabezados (sin H1, 6 H2 canónicas) y presupuesto** | En los 3 `SKILL.md`, fuera de bloques cercados: (a) existen **cero** encabezados H1 (`^# `); (b) los encabezados H2 (`^## `) coinciden exactamente y en ese orden con `## Activation Contract`, `## Hard Rules`, `## Decision Gates`, `## Execution Steps`, `## Output Contract` y `## References` (sin sección `Keywords`); y (c) el cuerpo posterior al cierre `---` del frontmatter cumple `120 <= palabras <= 600` (`wc -w`) y `<= 4500` bytes (`wc -c`) como cota determinista offline inferior al tope duro de `1000` tokens. |
| **T4** | **Ausencia de deuda legada y de voseo regional** | Bajo los 3 paquetes de la tríada (`skills/{arquitecto-sprint,arquitecto-revisor,ingeniero-sprint}/**`) debe haber `0` coincidencias (`grep -IEn` con retorno exacto `rc=1`) para: (a) `@Inspector`; (b) rutas legadas `docs/(pdr|adr)`; y (c) formas verbales de voseo rioplatense evaluadas con delimitadores simétricos ASCII + puntuación tipográfica UTF-8 explícita (sin usar `\b`, que falla tras bytes multibyte bajo `LC_ALL=C`, ni `[^[:alnum:]_]`, que daría falsos positivos dentro de palabras con vocales acentuadas): `(^|[[:space:][:punct:]]|¡|¿|—|–|…|“|”|«|»)([Uu]tilizá|[Uu]sá|[Rr]evisá|[Ee]jecutá|[Cc]reá|[Ll]eé|[Vv]alidá|[Vv]erificá|[Aa]segurate|[Ff]ijate|[Tt]ené|[Mm]antené|[Cc]orré|[Aa]brí|[Ee]scribí)($|[[:space:][:punct:]]|—|–|…|“|”|«|»)`. *(Nota de alcance: el uso de imperativo estándar panhispánico o infinitivo/impersonal se acepta como neutro; la revisión estilística general complementa esta denylist como gate humano).* |
| **T5** | **Confinamiento de enlaces en `references/*.md`** | Todo enlace Markdown local (*inline* o por referencia) situado fuera de bloques cercados y *code spans* inline dentro de `skills/<slug>/references/*.md` (no exento por `http://`, `https://`, `mailto:` o `#`) no debe iniciar con `/` ni `~`, no puede estar vacío, debe existir físicamente y su ruta canónica `realpath -m "$(dirname "$ref_file")/$rel_target"` debe quedar confinada en `realpath -m "skills/<slug>"` (permitiendo `../assets/<tpl>.md` hacia el propio paquete y rechazando escapes a paquetes vecinos). *(Decisión explícita coherente con `ADR-001`: los archivos `assets/*.md` quedan exentos de validación de existencia de enlaces en `R5` y `T5` por contener marcadores posicionales de plantilla como `pdr-<NNN>-<sprint-slug>.md`, pero sí son auditados por `R4` y `T4`).* |
| **T6** | **Bloques de handoff `agy`-safe y contratos semánticos de rol** | Validado mediante tres detectores deterministas:<br>**T6-a (Presencia por paquete y geometría ASCII pura de bloques ```` ```text ````)**: cada uno de los 3 paquetes contiene al menos un bloque cercado abierto exactamente con ```` ```text ```` (columna 1) en el conjunto de sus archivos `references/*.md`, y **todo** bloque ```` ```text ```` presente en `skills/{arquitecto-sprint,arquitecto-revisor,ingeniero-sprint}/{SKILL.md,references/*.md}` tiene `>= 2` líneas internas y cada línea interna no vacía satisface la ERE POSIX `^[!-~][ -~]{0,99}$` bajo `LC_ALL=C` (columna 1 sin espacio ni tabulador, exclusivamente caracteres ASCII imprimibles `0x20`–`0x7E` —excluyendo de raíz `—`, `–`, `…`, comillas tipográficas y bytes multibyte— y longitud `<= 100` bytes).<br>**T6-b (Prohibición de parches incrustados y exigencia de ancla en disco)**: dentro de esos mismos bloques ```` ```text ````, ninguna línea coincide con cabeceras de parche Git `^(diff --git |--- a/|\+\+\+ b/|@@ -[0-9]|index [0-9a-f]{7,}\.\.)` (permitiendo viñetas normales `- ruta`), y el contenido acumulado del bloque referencia al menos un objetivo de inspección local (`docs/sprints/`, `.minisprints/` o `git diff --cached`). *(Regla de autoría: cualquier contraejemplo documental en `references/*.md` debe ir en cercas ```` ```markdown ```` o ```` ```diff ````, reservando ```` ```text ```` exclusivamente para bloques handoff válidos).*<br>**T6-c (Literales contractuales exactos por `SKILL.md`)**: `arquitecto-sprint/SKILL.md` contiene literalmente `assets/adr-template.md`, `assets/functional-pdr-template.md`, `assets/minisprint-order-template.md`, `assets/pdr-template.md`, `references/workflow-guide.md`, `docs/sprints/` y `.minisprints/`; `arquitecto-revisor/SKILL.md` contiene literalmente `assets/adr-review-template.md`, `assets/diff-review-template.md`, `references/review-criteria.md`, `git diff --cached`, `APROBADO para merge`, `REQUIERE AJUSTES` y `Co-Authored-By`; `ingeniero-sprint/SKILL.md` contiene literalmente `assets/execution-report-template.md`, `references/execution-guide.md`, `.minisprints/`, `docs/sprints/`, `git add` y `git commit`. |
| **T7** | **Sincronización estructural de `README.md`** | `<root>/README.md` existe, no está vacío y contiene literalmente los identificadores formateados entre *backticks* `` `arquitecto-sprint` ``, `` `arquitecto-revisor` ``, `` `ingeniero-sprint` `` y `` `references/` `` (convención estructural intencional de formato en tablas/listas), además de las cadenas `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` y `./tests/test_triad_skills.sh`. *(La redacción correcta y natural en inglés de `README.md` se evalúa como gate explícito de revisión humana, no mediante heurísticas léxicas frágiles).* |

Restricción crítica de compatibilidad con `R4` y `R5` de `validate_skills.sh` al redactar `skills/**`:
- Dado que `R4` ejecuta `grep -IEn` sobre la totalidad de cada archivo en `skills/**` (incluidos bloques cercados en `SKILL.md`, `references/*.md` y `assets/*.md`), **ningún archivo bajo `skills/**` puede escribir literales con el esquema prohibido de archivo local ni rutas absolutas de directorios personales de usuario**; la regla debe enunciarse conceptualmente (*"prohibido incluir esquemas URI de archivo local o rutas absolutas de directorios de usuario"*).
- Dado que `R5` valida existencia física de todo enlace Markdown en `SKILL.md` fuera de cercas, los ejemplos de rutas de proyecto (`` `docs/sprints/<NNN>/...` ``, `` `.minisprints/pdr-<NNN>-ms<X>.md` ``) deben escribirse siempre entre *code spans* (`` `...` ``) y nunca como enlaces `[...](...)`.

### 3. Contratos Específicos por Paquete y Suite `tests/test_triad_skills.sh`

#### 3.1 `skills/arquitecto-sprint/` (`v3.0`)
- **`description` propuesta (`180` bytes sin comillas bajo `LC_ALL=C`)**:
  `"Trigger: arquitecto, sprint, ADR, PDR, decidir arquitectura, propuesta de diseño, mini sprint. Lidera PDRs funcionales y técnicos, órdenes en .minisprints/ y ADRs incrementales."`
- **Responsabilidades y reglas duras**:
  1. **Doble nivel de PDR**:
     - **PDR Funcional (`pdr-<feature>.md`, sin número)**: documento vivo, iterativo y no técnico originado en entrevistas o volcados con el cliente/PO usando `assets/functional-pdr-template.md` (identidad de producto y métrica norte, resumen ejecutivo, problemática actual, contrato funcional, fuera de alcance deliberado, mapa de sprints, criterios de éxito, riesgos/*kill criterion*, preguntas abiertas e historial).
     - **PDR Técnico de Sprint (`pdr-<NNN>-<sprint-slug>.md`, con número)**: pseudo-inmutable tras aprobación (`Aprobado limpio` o `Aprobado con condiciones`), relación estricta **1 a 1** con `adr-<NNN>-<sprint-slug>.md`, usando `assets/pdr-template.md`. Prohibido crear PDRs o ADRs satélite por mini-sprint.
  2. **Organización `docs/sprints/` y autonomía de slugs**:
     - Proyectos compactos: `docs/sprints/pdr-<feature>.md` (cuando exista fase de producto) y `docs/sprints/<NNN>/{pdr,adr}-<NNN>-<sprint-slug>.md`.
     - Proyectos amplios/multi-iniciativa: `docs/sprints/<feature>/pdr-<feature>.md` y `docs/sprints/<feature>/<NNN>/{pdr,adr}-<NNN>-<sprint-slug>.md`, donde `<NNN>` mantiene secuencia única global (`001`..`999`, ampliable a 4+ dígitos al superar `999`) y `<sprint-slug>` describe el alcance específico del sprint con autonomía respecto de `<feature>`.
     - Adaptabilidad *brownfield*: si el repositorio destino ya posee otra estructura documental consolidada, se respeta salvo solicitud expresa de migración.
  3. **Buzón efímero `.minisprints/pdr-<NNN>-ms<X>.md` y compromiso técnico**:
     - Las órdenes de mini-sprint jamás se versionan en Git. Se escriben en `.minisprints/pdr-<NNN>-ms<X>.md` tras comprobar que `.minisprints/` está cubierto por `.gitignore` (`git check-ignore -q .minisprints/`) y que `docs/sprints/` no tiene cambios sin confirmar; si se requieren correcciones a la orden antes de cerrar el MS, se actualiza el mismo archivo *in-place* (manteniendo emisión en pantalla como *fallback* solo si el usuario rechaza usar `.gitignore`).
     - Compromiso arquitectónico obligatorio (*"mojarse en el CÓMO"*): firmas exactas, tipos, idempotencia, invariantes de dominio, fronteras de módulo, matriz de aceptación y gates de verificación reales libres de falsos positivos.
  4. **ADR vivo e inmutable hacia el pasado (`assets/adr-template.md`)**: actualización inmediata tras aprobar cada MS agregando `## 3.X Registro incremental: Mini-Sprint X` (`### 3.X.1`, `### 3.X.2`) de forma uniforme desde `X=1` hasta `X=N`, sellando el estado en `implementado` al concluir el último incremento.
- **Actualización de plantillas en `assets/`**:
  - `assets/functional-pdr-template.md` (Nuevo): estructura completa del PDR funcional vivo validada en `pdr-profesionalizacion-repo.md`.
  - `assets/pdr-template.md`: eliminar auto-enlace redundante `PDR relacionado`, retirar `(preliminares)` del encabezado técnico, actualizar referencias a `docs/sprints/` y exigir criterios/comandos verificables.
  - `assets/adr-template.md`: unificar numeración simétrica `## 3.1 Registro incremental: Mini-Sprint 1` (`### 3.1.1`, `### 3.1.2`) -> `## 3.X Registro incremental: Mini-Sprint X` y rutas `docs/sprints/`.
  - `assets/minisprint-order-template.md`: añadir bloque de precondiciones Git (`docs/sprints/` limpio y `.minisprints/` ignorado), pautas de aserciones deterministas (`bash -n` archivo por archivo, banderas explícitas en bucles sin `set -e`, distinción `rc=0`/`1`/`2`) y cierre en staging explícito (`git add -- <rutas declaradas>`, verificación de cero archivos *untracked* no ignorados y cero `git commit`).

#### 3.2 `skills/arquitecto-revisor/` (`v3.0`)
- **`description` propuesta (`169` bytes sin comillas bajo `LC_ALL=C`)**:
  `"Trigger: revisor tecnico, revisar adr, revisar pdr, revisar diff, code review arquitectonico, revisar minisprint. Audita PDRs, ADRs, órdenes de mini-sprint y git diffs."`
- **Responsabilidades y reglas duras**:
  1. **Inspección directa en disco y verificación empírica**: leer siempre los documentos (`docs/sprints/...`, `.minisprints/...`) y el estado Git (`git status --short`, `git diff`, `git diff --cached`, `git ls-files --others --exclude-standard`) directamente del sistema de archivos; prohibido confiar en fragmentos pegados en chat truncados por terminal o validar afirmaciones sin contrastarlas contra el repositorio/entorno real.
  2. **Cuatro superficies auditables en `Decision Gates`**:
     - **PDR Funcional (`pdr-<feature>.md`)**: coherencia de producto, alcance/fuera de alcance, invariantes funcionales, riesgos/*kill criterion* y partición de sprints (`Aprobado limpio` / `Aprobado con condiciones` / `Requiere revisión mayor (Rechazado)`).
     - **PDR Técnico (`pdr-<NNN>-*.md`) y ADR (`adr-<NNN>-*.md`)**: rigor de contratos, SOLID/Hexagonal, acoplamiento, idempotencia y trazabilidad usando `assets/adr-review-template.md` (mismos tres veredictos formales).
     - **Orden de Mini-Sprint (`.minisprints/pdr-<NNN>-ms<X>.md`)**: firmas completas, confinamiento de archivos, precondición Git limpia y ausencia de falsos positivos en los comandos de verificación (`GO` / `GO con ajustes` / `NO-GO`).
     - **Implementación de Mini-Sprint (`git diff --cached` + árbol de trabajo)**: alineación exacta con PDR/ADR/orden, coincidencia *worktree* vs índice (`git diff` vacío), ausencia de *untracked* no ignorados o cambios en `docs/sprints/**`, ejecución real de la suite de pruebas y veredicto `APROBADO para merge` o `REQUIERE AJUSTES` según `assets/diff-review-template.md`.
  3. **Regla incondicional de mensaje de commit**: incluir propuesta exhaustiva y verbosa en formato Conventional Commits (cuerpo técnico detallado, bloque `Tests:` y pie `Implements: PDR-<NNN> / ADR-<NNN> Mini-Sprint <X>`, **estrictamente sin `Co-Authored-By` ni atribución de IA**) **únicamente** cuando el veredicto sea `APROBADO para merge`; omitir por completo si es `REQUIERE AJUSTES`.
- **Archivos de soporte**: `references/review-criteria.md` (heurísticas arquitectónicas, matriz de severidades, protocolo de verificación empírica y plantillas de handoff `agy`-safe en ```` ```text ````) y plantillas `assets/adr-review-template.md` y `assets/diff-review-template.md` actualizadas a español neutro y trazabilidad `docs/sprints/`.

#### 3.3 `skills/ingeniero-sprint/` (`v1.0` — Nuevo)
- **`description` propuesta (`186` bytes sin comillas bajo `LC_ALL=C`)**:
  `"Trigger: ingeniero, implementar minisprint, ejecutar mini-sprint, orden de minisprint. Ejecuta órdenes técnicas de .minisprints/ con alcance estricto, tests en verde y git diff limpio."`
- **Responsabilidades y reglas duras**:
  1. **Fuente de verdad en disco**: leer `.minisprints/pdr-<NNN>-ms<X>.md` (con *fallback* en pantalla solo cuando no exista buzón) y el `PDR-<NNN>` / `ADR-<NNN>` asociados directamente desde el repositorio antes de escribir código.
  2. **Gate de precondición Git**: comprobar `git status --short` al iniciar. Si existen modificaciones previas en `docs/sprints/**` o archivos ajenos al incremento en curso (salvo iteración de ajustes sobre el mismo mini-sprint activo), o si `.minisprints/` no está ignorado por Git cuando existe en disco, detener la ejecución y reportar el bloqueo.
  3. **Frontera estricta y escalamiento temprano**: implementar únicamente los archivos, contratos, firmas y casos de prueba definidos en la orden; **prohibido modificar `docs/sprints/**`**, inventar alcance o rediseñar contratos en silencio. Ante cualquier contradicción técnica o bloqueo real del entorno, detenerse y escalar a `@Arquitecto` con evidencia verificable.
  4. **Verificación real y staging preventivo explícito sin commit**: ejecutar todos los tests focalizados, suite general y linters/validadores exigidos hasta obtener `0` fallos; preparar el índice **únicamente sobre las rutas declaradas en la orden** (`git add -- <archivos principales y tests declarados>`, más `git rm` explícito si la orden incluye bajas/renombres, reservando `git add -A` solo como *fallback* justificado si ya se verificó árbol limpio), y comprobar antes del handoff: (a) `.minisprints/` ignorado, (b) `test -z "$(git ls-files --others --exclude-standard)"` (cero artefactos residuales sueltos), (c) `test -z "$(git diff --name-only)"` (coincidencia total *worktree* vs índice) y (d) `git diff --cached --name-status` restringido a la orden. **Prohibido ejecutar `git commit`, `git push` o cambios de rama** salvo instrucción explícita directa del usuario humano.
- **Archivos de soporte**: `references/execution-guide.md` (protocolo de preflight Git, staging explícito preventivo, resolución de iteraciones de *code review* y bloques de handoff `agy`-safe en ```` ```text ````) y `assets/execution-report-template.md` (plantilla de reporte de ejecución para `@Revisor Técnico`).

#### 3.4 Contrato CLI y Cobertura de `tests/test_triad_skills.sh`

Implementado en Bash 5+ usando únicamente utilidades POSIX/GNU coreutils estándar del sistema base (`find`, `grep`, `awk`, `wc`, `sort`, `realpath`, `mktemp`), sin `bats`, `shellcheck`, `shfmt`, Python ni paquetes externos.

| Invocación | Entrada | Salida y Códigos de Retorno |
|---|---|---|
| `./tests/test_triad_skills.sh` | Sin argumentos: evalúa el repositorio real (`REPO_ROOT` resuelto vía `BASH_SOURCE[0]`) y luego ejecuta la batería de *fixtures* aislados en `mktemp -d` (`trap` de limpieza). | `0` si `bash -n` (individual por script en `tests/*.sh`), `T1`–`T7` sobre el árbol real y todos los *fixtures* positivos/negativos pasan (`stderr` vacío); `1` ante cualquier fallo. |
| `./tests/test_triad_skills.sh --root <dir>` | `<dir>`: raíz alternativa de repositorio a validar con `T1`–`T7` (modo validador directo reutilizado por los propios *fixtures* de auto-prueba). | `0` si `<dir>` cumple `T1`–`T7`; `1` con líneas `[FAIL][T#] <path>: <detail>` en `stderr` si infringe `T1`–`T7`; `2` ante argumento inválido o directorio inexistente. |
| `./tests/test_triad_skills.sh --help` | `-h` o `--help`. | `0`, mostrando sinopsis de uso en inglés en `stdout`. |

Estrategia de aislamiento y cobertura obligatoria de *fixtures* en `tests/test_triad_skills.sh` (invocando `--root <fixture>`):
- **Estrategia de *baseline* clonado con mutación puntual**: cada caso de auto-prueba instancia un directorio limpio bajo `mktemp -d` copiando desde `"$REPO_ROOT"` los activos válidos base (`cp -r "$REPO_ROOT/skills" "$REPO_ROOT/README.md" "$fixture/"`, operación `< 5 ms` sobre ~15 archivos Markdown) e inyecta **únicamente la mutación bajo prueba**, garantizando que `--root <fixture>` ejercite siempre el flujo completo `T1`–`T7` sin añadir banderas artificiales como `--only` y que la etiqueta `[FAIL][T#]` corresponda inequívocamente al defecto inyectado:
1. **T1**: ausencia de un archivo requerido en `references/` o `assets/` (`[FAIL][T1]`), y verificación positiva sobre el *baseline* clonado añadiendo una cuarta skill válida (`skills/extra-helper/SKILL.md`) que **sigue pasando `T1`–`T7`** (`exit 0`).
2. **T2**: `description` sin prefijo `Trigger: `, `description` `> 220` bytes o ausencia de `metadata.version` (`[FAIL][T2]`).
3. **T3**: presencia de `# H1`, sección H2 desordenada/faltante o cuerpo fuera de `[120, 600]` palabras (`[FAIL][T3]`).
4. **T4**: aparición de `@Inspector`, `docs/pdr/`, `Utilizá ` (seguido de espacio ASCII) y `Utilizá—` (seguido de raya UTF-8 `U+2014`), comprobando además que una palabra con vocal acentuada previa no produzca falso positivo (`[FAIL][T4]` / control limpio).
5. **T5**: enlace roto o escape `../../arquitecto-sprint/SKILL.md` en `references/*.md` (`[FAIL][T5]`), verificando que `../assets/...` hacia el propio paquete y marcadores placeholder dentro de `assets/*.md` pasen en verde.
6. **T6**: bloque ```` ```text ```` con espacio en columna 1, con raya `—` (`U+2014`), con línea `> 100` bytes, con cabecera `diff --git a/x b/x` o sin referencia a disco (`[FAIL][T6]`, permitiendo viñetas `- docs/sprints/...`), y ausencia de token contractual requerido en `SKILL.md` (`[FAIL][T6]`).
7. **T7**: `README.md` sin mención a `ingeniero-sprint` o `./tests/test_triad_skills.sh` (`[FAIL][T7]`).

### 4. Flujos Asíncronos

No aplica (la coordinación entre `@Arquitecto`, `@Ingeniero` y `@Revisor Técnico` es secuencial por turnos mediante artefactos locales y el índice de Git).

### Secuencias Normativas

#### Caso de Uso 1: Ciclo Completo de Sprint con la Tríada Renovada
1. `@Arquitecto` levanta requerimientos en `docs/sprints/pdr-<feature>.md` (si aplica fase funcional) y redacta `docs/sprints/<NNN>/pdr-<NNN>-<sprint-slug>.md` (`v0`), emitiendo un bloque ```` ```text ```` ASCII puro sin sangría para `@Revisor Técnico`.
2. `@Revisor Técnico` lee el PDR desde disco, contrasta afirmaciones empíricamente contra el repositorio y emite revisión formal hasta alcanzar `Aprobado limpio` o `Aprobado con condiciones`.
3. Con el árbol `docs/sprints/` confirmado en Git e inicializado `adr-<NNN>-<sprint-slug>.md`, `@Arquitecto` verifica `git check-ignore -q .minisprints/`, escribe `.minisprints/pdr-<NNN>-ms1.md` y emite el handoff plano hacia `@Revisor Técnico` (si se audita la orden) o `@Ingeniero`.
4. `@Ingeniero` valida precondiciones Git, lee `.minisprints/pdr-<NNN>-ms1.md` desde disco, implementa contratos y pruebas sin tocar `docs/sprints/**`, ejecuta la suite, hace staging explícito (`git add -- <rutas declaradas>`), comprueba cero archivos *untracked* residuales y `git diff --name-only` vacío (sin `git commit`), y entrega reporte con handoff plano hacia `@Revisor Técnico`.
5. `@Revisor Técnico` inspecciona `git status --short`, `git diff`, `git diff --cached` y `git ls-files --others --exclude-standard` desde disco, corre las pruebas y, al dictaminar `APROBADO para merge`, adjunta la propuesta de commit Conventional Commits sin `Co-Authored-By`.
6. `@Arquitecto` registra de inmediato `## 3.1 Registro incremental: Mini-Sprint 1` en `adr-<NNN>-<sprint-slug>.md` y repite el ciclo hasta sellar el ADR en `implementado`.

#### Caso de Uso 2: Verificación Automatizada del Repositorio tras Sprint `002`
1. Se ejecuta `./tests/test_validate_skills.sh` (`43` pruebas estructurales `R1`–`R6` en verde) y `./tests/validate_skills.sh` (`exit 0`, `stderr` vacío).
2. Se ejecuta `./tests/test_triad_skills.sh` (desde la raíz y desde `/tmp`), verificando `bash -n` individual sobre los 3 scripts en `tests/`, el cumplimiento de `T1`–`T7` en el repositorio real y los *fixtures* positivos y negativos aislados.

### Gates de Migración y Dependencias

- **Inmutabilidad funcional de `ADR-001`**: `tests/validate_skills.sh` y `tests/test_validate_skills.sh` no se alteran ni debilitan; toda skill nueva o refactorizada debe pasar `R1`–`R6` sin excepciones.
- **Reconciliación previa del contrato de producto (`v3.2`)**: alineada la descripción de `ingeniero-sprint` en `docs/sprints/pdr-profesionalizacion-repo.md` (`§3.3`) con el buzón `.minisprints/pdr-<NNN>-ms<X>.md` y *fallback* en pantalla.
- **Árbol `docs/sprints/` limpio antes de cada Mini-Sprint**: `pdr-profesionalizacion-repo.md` (`v3.2`), `pdr-002-workflow-triada-agentes.md` sellado y la inicialización de `adr-002-workflow-triada-agentes.md` deben confirmarse en Git antes de ejecutar **MS1**, y el registro de **MS1** en `ADR-002` debe confirmarse antes de ejecutar **MS2**.
- **Frontera con el Sprint `003`**: ningún archivo de este sprint modifica ni sincroniza `~/.agents/skills/` ni otras rutas de `$HOME`; la materialización local de las 3 skills renovadas se realizará mediante `install.sh` en el Sprint `003`.

### Criterios de Aceptación

- [ ] **Verificación automática (`T1` + `R1`–`R6`)**: existen `skills/arquitecto-sprint/` (`v3.0`), `skills/arquitecto-revisor/` (`v3.0`) y `skills/ingeniero-sprint/` (`v1.0`) con la topología exacta de §1, y `./tests/validate_skills.sh` retorna `0` con `stderr` vacío sin acoplar `T1` al conteo global de skills.
- [ ] **Verificación automática (`T2` + `T3`)**: los 3 `SKILL.md` carecen de encabezados H1 (`^# `), exhiben exactamente las 6 secciones H2 canónicas en orden, cumplen `description` en 1 línea entrecomillada con prefijo `Trigger: ` y `<= 220` bytes bajo `LC_ALL=C`, declaran `metadata.author` y `metadata.version`, y mantienen cuerpo entre `120` y `600` palabras (`<= 4500` bytes).
- [ ] **Verificación automática (`T4` + `T5`)**: cero coincidencias de `@Inspector`, `docs/(pdr|adr)` y voseo regional (incluyendo fronteras de puntuación UTF-8 explícita) en los 3 paquetes, y todos los enlaces locales en `skills/*/references/*.md` resuelven confinados a su propio paquete (manteniendo `assets/*.md` exentos de `R5`/`T5` por diseño).
- [ ] **Verificación automática (`T6` + `T7`)**: los bloques ```` ```text ```` en `SKILL.md` y `references/*.md` cumplen geometría ASCII pura sin sangría (`^[!-~][ -~]{0,99}$`), cero cabeceras de diff incrustadas y referencia en disco; los 3 `SKILL.md` exponen sus tokens contractuales obligatorios; `README.md` contiene los 3 slugs, `references/` y los 3 comandos en `tests/`; y `./tests/test_triad_skills.sh` + `./tests/test_validate_skills.sh` retornan `0` desde la raíz y desde `/tmp`.
- [ ] **Gates de revisión humana (`@Revisor Técnico`)**: fidelidad semántica completa de reglas de negocio y plantillas (doble PDR, numeración simétrica `## 3.1`..`## 3.X` en `adr-template.md`, 4 superficies de auditoría, staging explícito preventivo en `@Ingeniero`), tono español neutro profesional consistente en `skills/**` y redacción natural en inglés en `README.md`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

*(Nota de foco de revisión: se mantienen 2 mini-sprints cohesivos por frontera funcional; para facilitar la navegación durante la auditoría o en el historial Git si el autor desea separar commits por unidad de trabajo tras aprobarse cada incremento, cada orden agrupa los cambios limpiamente por paquete/superficie).*

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Evolución de `skills/arquitecto-sprint/` (`v3.0`: `SKILL.md` compacto sin H1, `references/workflow-guide.md`, nueva `assets/functional-pdr-template.md` y corrección de las 3 plantillas existentes) y refactorización LLM-first sin pérdida semántica de `skills/arquitecto-revisor/` (`v3.0`: `SKILL.md`, `references/review-criteria.md` y plantillas en español neutro). | PDR-002 sellado, `ADR-002` inicializado, árbol `docs/sprints/` limpio y `./tests/validate_skills.sh` + `./tests/test_validate_skills.sh` en verde. |
| **MS2** | Creación de `skills/ingeniero-sprint/` (`v1.0`: `SKILL.md`, `references/execution-guide.md`, `assets/execution-report-template.md`), implementación de `tests/test_triad_skills.sh` (`--root`, `--help`, validación del repo real + *fixtures* positivos/negativos `T1`–`T7`) y actualización de `README.md` en inglés. | MS1 completado, auditado y registrado en `ADR-002`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Incorporar `T1`–`T7` como regla `R7` en `tests/validate_skills.sh` o fijar conteo exacto `3` en `T1` | Rechazada | `validate_skills.sh` (`ADR-001`) es el validador estructural universal para cualquier skill futura del repositorio; separar `tests/test_triad_skills.sh` y desacoplar `T1` del conteo global preserva esa universalidad sin debilitar el contrato de la tríada. |
| Dejar `T6` (handoff `agy`-safe) exclusivamente a revisión manual | Rechazada | El blindaje contra recortes de copy/paste en `agy` es valor central del Sprint `002`; validar `^[!-~][ -~]{0,99}$` sin cabeceras de parche sobre bloques ```` ```text ```` automatiza el invariante con ERE POSIX pura. |
| Usar `git add -A` por defecto en `@Ingeniero` | Rechazada | `git add -A` indexaría silenciosamente artefactos residuales accidentales no cubiertos por `.gitignore`; hacer `git add -- <rutas declaradas>` previene la contaminación del índice y expone cualquier archivo inesperado en `git ls-files --others --exclude-standard`. |
| Mantener toda la documentación operativa dentro de `SKILL.md` superando `1000` tokens | Rechazada | Incumple el presupuesto de la guía externa `skill-style-guide.md` (cuyos topes numéricos se adoptan autónomamente en `T2`–`T3` de §2), infla el contexto en cada activación y diluye las reglas duras; mover el detalle a `references/*.md` y plantillas a `assets/*.md` conserva el 100% del dominio con carga progresiva. |
| Compartir una carpeta común `skills/common/` con enlaces `../common/...` | Rechazada | Viola el invariante de confinamiento `R5`/`T5` y rompería la autocontención cuando `install.sh` materialice `skills/<slug>` en `~/.agents/skills/<slug>` en el Sprint `003`. |
| Detectar voseo en `T4` usando `\b` o `[^[:alnum:]_]` bajo `LC_ALL=C` | Rechazada | Verificado empíricamente que bajo `LC_ALL=C` `\b` falla tras vocales acentuadas UTF-8 y `[^[:alnum:]_]` provocaría falsos positivos dentro de palabras con tildes adyacentes; se adopta clase simétrica explícita ASCII + puntuación UTF-8. |

---

## Consecuencias

**Positivas:**
- La tríada completa (`@Arquitecto`, `@Ingeniero`, `@Revisor Técnico`) queda formalizada con fronteras sin solapamientos, staging preventivo explícito en `@Ingeniero` y presupuesto de contexto optimizado para LLMs.
- El uso estandarizado de `.minisprints/pdr-<NNN>-ms<X>.md` y bloques ```` ```text ```` verificados automáticamente en geometría ASCII pura (`T6-a`/`T6-b`) elimina de raíz los falsos errores por recorte de terminal en `agy`.
- `tests/test_triad_skills.sh` convierte los contratos `T1`–`T7` en aserciones ejecutables deterministas con su propio modo `--root` y batería de *fixtures* negativos, dejando claramente deslindados los criterios estilísticos humanos.

**Negativas o restricciones:**
- Cada paquete mantiene su propio archivo en `references/` de forma autocontenida (sin herencia transversal por `../`), requiriendo disciplina de sincronización entre los 3 paquetes respaldada automáticamente por `T6`.
- Hasta ejecutar el Sprint `003` (`install.sh`), las copias globales previas en `~/.agents/skills/` del sistema anfitrión no se actualizan automáticamente desde este sprint.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Modificado (`v3.2`, reconciliación de `§3.3` sobre buzón `.minisprints/` con *fallback* en pantalla en `ingeniero-sprint`) |
| `skills/arquitecto-sprint/SKILL.md` | Modificado (`v3.0`, contrato LLM-first compacto sin H1, doble PDR, `docs/sprints/`, `.minisprints/`, sin `@Inspector`) |
| `skills/arquitecto-sprint/references/workflow-guide.md` | Nuevo (guía operativa detallada de niveles PDR, topologías `docs/sprints/`, ciclo ADR y bloques handoff `agy`-safe) |
| `skills/arquitecto-sprint/assets/functional-pdr-template.md` | Nuevo (plantilla oficial para PDR funcional vivo `pdr-<feature>.md`) |
| `skills/arquitecto-sprint/assets/pdr-template.md` | Modificado (limpieza de cabecera y alineación con `docs/sprints/`) |
| `skills/arquitecto-sprint/assets/adr-template.md` | Modificado (numeración simétrica `## 3.1`..`## 3.X` y rutas `docs/sprints/`) |
| `skills/arquitecto-sprint/assets/minisprint-order-template.md` | Modificado (precondiciones Git, gates Bash deterministas y staging explícito preventivo sin commit) |
| `skills/arquitecto-revisor/SKILL.md` | Modificado (`v3.0`, normalización LLM-first sin H1, sin voseo, 4 superficies auditables y lectura empírica en disco) |
| `skills/arquitecto-revisor/references/review-criteria.md` | Nuevo (heurísticas de auditoría, verificación empírica y bloques handoff `agy`-safe) |
| `skills/arquitecto-revisor/assets/adr-review-template.md` | Modificado (español neutro y soporte explícito de PDR funcional/técnico, ADR y orden MS) |
| `skills/arquitecto-revisor/assets/diff-review-template.md` | Modificado (español neutro, reglas estrictas de commit sin `Co-Authored-By` y trazabilidad `docs/sprints/`) |
| `skills/ingeniero-sprint/SKILL.md` | Nuevo (`v1.0`, contrato LLM-first sin H1 del rol ejecutor `@Ingeniero` con staging explícito preventivo) |
| `skills/ingeniero-sprint/references/execution-guide.md` | Nuevo (preflight Git, `git add -- <rutas>`, manejo de bloqueos/iteraciones y bloques handoff `agy`-safe) |
| `skills/ingeniero-sprint/assets/execution-report-template.md` | Nuevo (plantilla de reporte de cierre de mini-sprint en staging) |
| `tests/test_triad_skills.sh` | Nuevo (validador/suite determinista `--root` e independiente de `cwd` para `T1`–`T7` con *fixtures* negativos) |
| `README.md` | Modificado (catálogo de 3 skills, layout con `references/` y comando `./tests/test_triad_skills.sh`) |

---

## Historial de revisión

- [2026-11-26] `Arquitecto`: v0 inicial sometida a revisión técnica.
- [2026-11-26] `Revisor Técnico`: v0 — `Aprobado con condiciones` — Condición bloqueante C1 (especificar detectores deterministas para `T6`/`T7` o deslindar gates manuales), mejoras importantes I1–I5 y observaciones menores M1–M5.
- [2026-11-26] `Arquitecto`: v1 — Resueltos íntegramente C1 (`T6-a`/`T6-b`/`T6-c` deterministas con `^[!-~][ -~]{0,99}$`, modo `--root` y *fixtures* negativos completos en §3.4; `T7` estructural + gate humano de idioma explícito), I1 (`T1` desacoplado del conteo global `3`), I2–I3 (alcance de `T4` acotado a deuda legada/voseo con frontera simétrica ASCII + puntuación UTF-8 explícita), I4 (reconciliado `pdr-profesionalizacion-repo.md` a `v3.2`), I5 (`git add -- <rutas declaradas>` + `git ls-files --others --exclude-standard` en `@Ingeniero`) y M1–M5 (conteos exactos en bytes, atribución de las 43 pruebas, precisión sobre coreutils estándar, exención explícita de `assets/*.md` en `T5` y prohibición de `# H1` en `T3`). Documento sellado en `aprobado` e inicializado `ADR-002`.
- [2026-11-26] `Revisor Técnico` + `Arquitecto`: v1.1 — `Aprobado limpio` confirmado sobre `v1`; incorporadas precisiones no bloqueantes I6–I7 y M6–M8 (enumeración literal exacta en `T6-c` y alcance por paquete en `T6-a`, estrategia de *baseline* clonado con mutación puntual en `§3.4`, referencia externa declarada para `skill-style-guide.md`, regla de contraejemplos fuera de ```` ```text ```` en `T6-b` y nota de *backticks* en `T7`).
