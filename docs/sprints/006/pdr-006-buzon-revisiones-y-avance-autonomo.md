# PDR-006 — Buzón Efímero de Revisiones en `.minisprints/`, Avance Autónomo del Arquitecto y Pulido de `install.sh`

> Propuesta de Decisión de Diseño. Documento previo al ADR-006.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-006)
> Fecha de propuesta: 2026-11-27
> Última iteración: 2026-11-27 (`v1`)
> Requerimientos relacionados: [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.4`), [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md), [`../005/adr-005-tui-interactiva-y-cierre-documental.md`](../005/adr-005-tui-interactiva-y-cierre-documental.md)

---

## Resumen Ejecutivo (Ruta Rápida de Revisión — `v1`)

Tras ejecutar en producción real (*dogfooding*) los Sprints `004` y `005` (`117/117` pruebas en verde en `de1d1be`), este Sprint `006` resuelve en **un único mini-sprint atómico (`MS1`)** tres mejoras operativas detectadas en campo:
1. **Buzón efímero de revisiones en `.minisprints/*-review.md`** (`arquitecto-revisor` `v4.1`, `arquitecto-sprint` `v4.1`, `ingeniero-sprint` `v2.1`): habilita a `@Revisor Técnico` a persistir siempre sus dictámenes en `.minisprints/` (`pdr-<feature>-review.md`, `pdr-<NNN>-review.md`, `pdr-<NNN>-ms<X>-review.md` y `pdr-<NNN>-ms<X>-diff-review.md`) eliminando la dependencia del renderizado Markdown en pantalla de clientes como OpenCode, para que `@Arquitecto` e `@Ingeniero` los consuman directamente desde disco.
2. **Avance autónomo sin pedir autorización en `arquitecto-sprint` (`v4.1`, con compactación verificable `<= 4450` bytes, `A1`)**: al confirmarse un mini-sprint con árbol limpio, `@Arquitecto` emite directamente `.minisprints/pdr-<NNN>-ms<X+1>.md` sin preguntar; y al sellarse `ADR-<NNN>` en `implementado`, ejecuta directamente el siguiente sprint planificado o la actualización de cierre de `pdr-<feature>.md` sin pausa artificial.
3. **Pulido selectivo de observaciones menores reales en `install.sh` (`005-MS1 M1–M3`)**: elimina las dos construcciones muertas (`TUI_CONFIRMED` y `cat_dirs`) y añade diagnóstico explícito en `stderr` si `realpath -m` falla en `validate_custom_dir_path` (`install.sh:345`), descartando por sobreingeniería el resto de notas menores cosméticas (`005-MS1 M4–M5` y `005-MS2 M1–M4`).

---

## Contexto

Durante la ejecución real de los Sprints `004` y `005` emergieron tres fricciones verificables en el árbol actual (`de1d1be`):

1. **Dependencia frágil del renderizado en pantalla para transferir dictámenes de `@Revisor Técnico`**:
   - En `ADR-003`, `skills/arquitecto-revisor/SKILL.md` (`línea 22`) prohibió editar cualquier archivo salvo `adr-<NNN>-<sprint-slug>.md` en el turno de `APROBADO para merge`. Cuando se degradó el renderizador Markdown de terminal en OpenCode, el usuario tuvo que persistir manualmente las revisiones en `.minisprints/pdr-004-ms2-diff-review.md`, `.minisprints/pdr-005-review.md`, `.minisprints/pdr-005-ms1-diff-review.md` y `.minisprints/pdr-005-ms2-diff-review.md`.
   - Dado que `.minisprints/` ya está ignorado por `.gitignore`, permitir que `@Revisor Técnico` escriba allí sus dictámenes no contamina el índice Git y reduce cada traspaso humano a pasar únicamente el bloque `text` con la ruta en disco.
2. **Pausas innecesarias pidiendo permiso entre etapas ya aprobadas en `arquitecto-sprint`**:
   - Tras cerrarse un mini-sprint o un sprint completo, pedir confirmación del tipo *"¿avanzamos a MS2?"* o *"¿abrimos el siguiente sprint?"* desperdicia un turno humano y de modelo cuando el plan ya fue aprobado en el PDR. `@Arquitecto` solo debe frenar y preguntar ante *trade-offs* arquitectónicos reales (`A1` Triage) o dudas abiertas de alcance funcional.
3. **Deuda menor acotada en `install.sh` tras `005-MS1` (`A3`)**:
   - En `install.sh` quedaron dos variables/arreglos sin consumidores (`TUI_CONFIRMED` en `líneas 14` y `1843`, y `cat_dirs` en `líneas 1664–1667`) y un `return 2` silencioso si `realpath -m` falla en `validate_custom_dir_path` (`línea 345`), que dejaría `tui_msg` vacío en la tecla `c`.

Dado que el alcance completo modifica menos de `130` líneas y no introduce nuevas dependencias ni flujos asíncronos, se ejecuta en **1 único Mini-Sprint (`MS1`)**.

---

## Decisión propuesta

1. **Superación Parcial Acotada de `ADR-003` (`A2`)**:
   - Declarar explícitamente que `ADR-006` **supera parcialmente a `ADR-003`** únicamente en dos puntos: (a) la prohibición absoluta de escritura del Revisor fuera del turno `APROBADO para merge`, reemplazándola por una **doble zona confinada** (`.minisprints/*-review.md` efímero siempre + `adr-<NNN>-<sprint-slug>.md` versionado solo en `APROBADO para merge`), y (b) el avance autónomo post-commit de `@Arquitecto`; creando la sección `## Historial de superación` en `docs/sprints/003/adr-003-gobernanza-flujo-triada.md` y actualizando su cabecera `Estado`.
2. **Convención Determinista de Dictámenes en `.minisprints/*-review.md`**:
   - Comprobando primero `git check-ignore -q .minisprints/` (y solicitando permiso de edición si el cliente inició en modo solo-lectura, con *fallback* en pantalla solo si el entorno lo impide), `@Revisor Técnico` escribe el dictamen completo en disco sobrescribiendo la ruta canónica de la superficie auditada:

   | Superficie auditada | Ruta canónica escrita por `@Revisor Técnico` | Consumidor principal en disco |
   |---|---|---|
   | PDR Funcional (`pdr-<feature>.md`) | `.minisprints/pdr-<feature>-review.md` | `@Arquitecto` |
   | PDR Técnico / ADR (`pdr-<NNN>-*.md`, `adr-<NNN>-*.md`) | `.minisprints/pdr-<NNN>-review.md` | `@Arquitecto` |
   | Orden de Mini-Sprint (`.minisprints/pdr-<NNN>-ms<X>.md`) | `.minisprints/pdr-<NNN>-ms<X>-review.md` | `@Ingeniero` (en `GO` / `GO con ajustes`) o `@Arquitecto` (en `NO-GO`) |
   | Diff en staging (`git diff --cached` de `MSX`) | `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` | `@Ingeniero` (en `REQUIERE AJUSTES`) o `@Arquitecto` (post-commit) |

   - En el chat, `@Revisor Técnico` emite solo un resumen ejecutivo breve (veredicto + conteo de hallazgos + propuesta de commit si es `APROBADO para merge`) y el bloque ```` ```text ```` `agy`-safe apuntando a `.minisprints/...-review.md`.
   - `@Revisor Técnico` mantiene **prohibición absoluta** de editar código de producción, tests, `README.md`, PDRs o archivos de órdenes `.minisprints/pdr-<NNN>-ms<X>.md`, así como prohibición absoluta de ejecutar suites, builds o formateadores.
3. **Lectura desde `.minisprints/*-review.md` en `@Ingeniero` (`v2.1`) y `@Arquitecto` (`v4.1`)**:
   - `@Ingeniero` (`v2.1`) lee `.minisprints/pdr-<NNN>-ms<X>.md` junto con `.minisprints/pdr-<NNN>-ms<X>-review.md` (si existe, o `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` tras `REQUIERE AJUSTES`, manteniendo *fallback* en pantalla) para aplicar ajustes `🟡/🟢` no decisionales o resolver bloqueantes.
   - `@Arquitecto` (`v4.1`) lee los dictámenes directamente desde `.minisprints/*-review.md` sin requerir que el usuario copie el cuerpo del dictamen en el chat.
4. **Avance Autónomo sin Pedir Autorización en `arquitecto-sprint` (`v4.1`)**:
   - Tras confirmarse el commit de un mini-sprint (`MSX`) con árbol limpio:
     - Si existen mini-sprints pendientes (`MS(X+1)`), lee `ADR-<NNN>` (y `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` si existe) y **escribe inmediatamente `.minisprints/pdr-<NNN>-ms<X+1>.md` entregando el handoff hacia `@Revisor Técnico` en ese mismo turno, sin pedir permiso al usuario**.
     - Si `MSX` era el último mini-sprint y `ADR-<NNN>` quedó sellado en `implementado`: **ejecuta inmediatamente el siguiente paso del roadmap sin pedir permiso** — redactando `pdr-<NNN+1>-<slug>.md` (`v0`) si resta otro sprint planificado en `pdr-<feature>.md`, o actualizando directamente `pdr-<feature>.md` (criterios `[x]` y estado cerrado) + proponiendo su commit corto si toda la iniciativa concluyó.
   - `@Arquitecto` **solo** se detiene a preguntar al usuario cuando el triage `A1` detecta sobreingeniería/*trade-offs* reales o cuando falta definir alcance de producto.
5. **Triage de Observaciones Menores (`005-MS1` y `005-MS2`) y Pulido en `install.sh`**:
   - **Incorporadas en `MS1` sobre `install.sh`**:
     - `005-MS1 M1`: eliminar variable muerta `TUI_CONFIRMED` (`líneas 14` y `1843`).
     - `005-MS1 M2`: eliminar construcción muerta del arreglo `cat_dirs` en `run_interactive_tui` (`líneas 1664–1667`).
     - `005-MS1 M3`: emitir mensaje explícito en `stderr` (`[ERROR] Failed to resolve --custom-dir path: <raw>`) si `realpath -m` falla dentro de `validate_custom_dir_path` (`línea 345`) antes de `return 2`.
   - **Descartadas expresamente (anti-sobreingeniería)**:
     - `005-MS1 M4` (`setsid` en test SIGINT) y `M5` (cálculo de *wrap* en rutas de prompt mayores al ancho de terminal): introducir manejo de sesión TTY o geometría dinámica `COLUMNS` añade fragilidad desproporcionada frente a tests que ya pasan de forma determinista.
     - `005-MS2 M1`–`M4`: son constataciones inocuas o confirmaciones de buen funcionamiento (`.gitignore` en snapshot, `date +%s` para `< 120s`).

---

## Especificaciones Técnicas

### 1. Matriz Actualizada de *Ownership* de Artefactos (`v4.1` / `v4.1` / `v2.1`)

| Artefacto | Crea / Sobrescribe | Rol con escritura prohibida | Versionado en Git |
|---|---|---|---|
| `AGENTS.md` y `docs/technical-notes.md` (opcionales) | Humano o `@Arquitecto` (bajo pedido) | `@Revisor Técnico`, `@Ingeniero` | Sí |
| `pdr-<feature>.md` y `pdr-<NNN>-<sprint-slug>.md` | `@Arquitecto` | `@Revisor Técnico`, `@Ingeniero` | Sí |
| `.minisprints/pdr-<NNN>-ms<X>.md` (órdenes) | `@Arquitecto` | `@Revisor Técnico`, `@Ingeniero` | **No** (`.gitignore`) |
| **`.minisprints/*-review.md` (revisiones)** | **`@Revisor Técnico`** | `@Arquitecto`, `@Ingeniero` | **No** (`.gitignore`) |
| Código de producción, pruebas y configuración | `@Ingeniero` | `@Arquitecto`, `@Revisor Técnico` | Sí |
| `adr-<NNN>-<sprint-slug>.md` — Inicialización y `Addendum` | `@Arquitecto` | `@Ingeniero` | Sí |
| `adr-<NNN>-<sprint-slug>.md` — Certificación `## 3.X` y sello `implementado` | `@Revisor Técnico` (solo en `APROBADO para merge`) | `@Ingeniero` | Sí |

### 2. Presupuesto LLM-First, Compactación Concreta (`A1`) e Invariantes en `tests/test_triad_skills.sh` (`A5`, `A6`)

- **`T1(b)`**: se mantienen exactamente los **`14` archivos** de la tríada (cero archivos nuevos bajo `skills/**`).
- **`T2` y Regla Verificable de Compactación en `arquitecto-sprint/SKILL.md` (`A1`)**:
  - `skills/arquitecto-sprint/SKILL.md`: versión **`"4.1"`**. Para incorporar `-review.md` y la regla de avance autónomo sin acercarse al límite `4500` de `T3`, **se compactan los 6 incisos de `## Hard Rules` eliminando explicaciones redundantes ya detalladas en `references/workflow-guide.md`** (dejando en `SKILL.md` reglas concisas de una frase con puntero a [workflow-guide.md](references/workflow-guide.md)) y **se exige como aserción verificable en `§7` de la orden que el cuerpo post-frontmatter de `skills/arquitecto-sprint/SKILL.md` mida `<= 4450` bytes** (`LC_ALL=C`).
  - `skills/arquitecto-revisor/SKILL.md`: versión **`"4.1"`** (`<= 600` palabras, `<= 4500` bytes).
  - `skills/ingeniero-sprint/SKILL.md`: versión **`"2.1"`** (`<= 600` palabras, `<= 4500` bytes).
- **`T6-c` (`36` literales exactos preservados, `A5`)**:
  - `skills/arquitecto-sprint/SKILL.md` (`12` literales): `assets/adr-template.md`, `assets/functional-pdr-template.md`, `assets/minisprint-order-template.md`, `assets/pdr-template.md`, `assets/technical-notes-template.md`, `references/workflow-guide.md`, `AGENTS.md`, `technical-notes.md`, `docs/sprints/`, `.minisprints/`, `Addendum`, `-review.md`.
  - `skills/arquitecto-revisor/SKILL.md` (`11` literales): `assets/adr-review-template.md`, `assets/diff-review-template.md`, `references/review-criteria.md`, `AGENTS.md`, `technical-notes.md`, `git diff --cached`, `APROBADO para merge`, `REQUIERE AJUSTES`, `Co-Authored-By`, `implementado`, `-review.md`.
  - `skills/ingeniero-sprint/SKILL.md` (`13` literales): `assets/execution-report-template.md`, `references/execution-guide.md`, `AGENTS.md`, `technical-notes.md`, `.minisprints/`, `docs/sprints/`, `GIVEN`, `WHEN`, `THEN`, `WHY`, `git add`, `git commit`, `-review.md`.
  - Se suma `1` caso negativo en `tests/test_triad_skills.sh` verificando que retirar `-review.md` de `arquitecto-revisor/SKILL.md` hace fallar `T6` (`39/39` pruebas totales en `test_triad_skills.sh`).
- **`T7` y `README.md` (`A6`)**: actualizar únicamente las `3` filas de `## Available Skills` en `README.md` (`v4.0`/`v4.0`/`v2.0` -> `v4.1`/`v4.1`/`v2.1` con mención a `.minisprints/*-review.md` y avance autónomo), preservando intactos los `7` literales `T7` y todos los tokens validados por el test `#36` de `tests/test_install.sh`.

### 3. Cambios Puntuales por Archivo

1. **`skills/arquitecto-sprint/` (`v4.1`)**:
   - `SKILL.md`: versión `"4.1"`, cuerpo compactado `<= 4450` bytes (`A1`) con los `12` literales `T6-c`, lectura de `.minisprints/*-review.md` y avance autónomo sin pedir permiso tras cada MS o cierre de sprint con puntero a `references/workflow-guide.md`.
   - `references/workflow-guide.md`: detallar tabla de rutas `.minisprints/*-review.md`, protocolo completo de avance autónomo post-commit (`MS(X+1)` -> siguiente sprint -> cierre de `pdr-<feature>.md`) y bloques ```` ```text ```` actualizados.
   - `assets/minisprint-order-template.md`: en `### 0. Precondiciones` (`punto 4`), indicar lectura directa de `.minisprints/pdr-<NNN>-ms<X>-review.md` si existe.
2. **`skills/arquitecto-revisor/` (`v4.1`)**:
   - `SKILL.md`: versión `"4.1"`, los `11` literales `T6-c` (`A5`), comprobar `git check-ignore -q .minisprints/`, persistir siempre el dictamen en `.minisprints/*-review.md` y mantener escritura versionada exclusiva en `adr-<NNN>-<sprint-slug>.md` solo en `APROBADO para merge`.
   - `references/review-criteria.md`: documentar la tabla de las 4 rutas `.minisprints/*-review.md`, salida concisa en pantalla + bloque `text` con ruta en disco.
   - `assets/adr-review-template.md` y `assets/diff-review-template.md`: añadir metadato de cabecera `> Archivo efímero local (no versionar): .minisprints/...-review.md`.
3. **`skills/ingeniero-sprint/` (`v2.1`)**:
   - `SKILL.md` y `references/execution-guide.md`: versión `"2.1"`, los `13` literales `T6-c`, leer `.minisprints/pdr-<NNN>-ms<X>-review.md` (en `GO con ajustes`) y `.minisprints/pdr-<NNN>-ms<X>-diff-review.md` (en `REQUIERE AJUSTES`) directamente desde disco con *fallback* en pantalla.
   - `assets/execution-report-template.md`: referenciar `.minisprints/pdr-<NNN>-ms<X>-review.md` como fuente de ajustes `🟡/🟢` aplicados.
4. **`install.sh` (`005-MS1 M1–M3`)**:
   - Retirar `TUI_CONFIRMED=0` (`línea 14`) y `TUI_CONFIRMED=1` (`línea 1843`); retirar `cat_dirs` no usado en `run_interactive_tui` (`líneas 1664–1667`); emitir `[ERROR] Failed to resolve --custom-dir path: <raw>` en `stderr` si `realpath -m` falla en `validate_custom_dir_path` (`línea 345`).

### 4. Flujos Asíncronos

No aplica (coordinación local vía archivos en `.minisprints/` y `docs/sprints/`).

### Secuencias Normativas

#### Caso de Uso 1: Ciclo Fluido sin Copiar Markdown ni Pausas de Permiso (`v4.1` / `v2.1`)
1. `@Arquitecto` escribe `.minisprints/pdr-<NNN>-ms1.md` y entrega handoff `text`.
2. `@Revisor Técnico` audita estáticamente, guarda el dictamen completo en `.minisprints/pdr-<NNN>-ms1-review.md` y responde en pantalla con veredicto `GO con ajustes` + bloque `text` apuntando a ambos archivos.
3. El usuario pega solo ese bloque corto en `@Ingeniero`, quien lee de disco `.minisprints/pdr-<NNN>-ms1.md` y `.minisprints/pdr-<NNN>-ms1-review.md`, implementa, corre suites y hace `git add -- <rutas>`.
4. `@Revisor Técnico` audita `git diff --cached`, escribe `.minisprints/pdr-<NNN>-ms1-diff-review.md`, certifica `## 3.1` en `adr-<NNN>-*.md` y propone el commit.
5. El usuario hace `git add <adr> && git commit` y avisa a `@Arquitecto`; `@Arquitecto` lee `adr-<NNN>-*.md` y `.minisprints/pdr-<NNN>-ms1-diff-review.md` y **emite de inmediato `.minisprints/pdr-<NNN>-ms2.md` sin pedir permiso**.

### Gates de Migración y Dependencias

- **Sello conjunto de documentación previo a `MS1` (`A2`, `A4`)**: `pdr-profesionalizacion-repo.md` queda sellado como `aprobado limpio — contrato de producto activo (v3.4)`, `docs/sprints/003/adr-003-gobernanza-flujo-triada.md` registra `## Historial de superación` parcial hacia `ADR-006`, `PDR-006` (`v1`) queda sellado en `aprobado` y `ADR-006` se inicializa en un único commit documental antes de ejecutar `MS1`.
- **Inmutabilidad de `ADR-001`**: `tests/validate_skills.sh` y `tests/test_validate_skills.sh` (`43/43`) permanecen intactos.

### Criterios de Aceptación

- [ ] **Validación estructural, presupuesto `<= 4450` y tríada (`43/43` y `39/39`)**: `./tests/validate_skills.sh` retorna `0` (`3` paquetes), el cuerpo post-frontmatter de `skills/arquitecto-sprint/SKILL.md` mide `<= 4450` bytes (`A1`), `./tests/test_validate_skills.sh` pasa `43/43` y `./tests/test_triad_skills.sh` pasa `39/39` (`T2 = 4.1 / 4.1 / 2.1`, `36` literales `T6-c` incluyendo `-review.md` y `T7` en verde) desde raíz y `/tmp`.
- [ ] **Pulido de `install.sh` y regresión cero (`36/36`)**: `0` ocurrencias de `TUI_CONFIRMED` y `cat_dirs` en `install.sh`, mensaje de error en `stderr` si falla `realpath -m` en `validate_custom_dir_path`, `bash -n` en los `5` scripts y `./tests/test_install.sh` en `36/36` (`#36` de `README.md` incluido) desde raíz y `/tmp`.
- [ ] **Contratos operativos verificados por `@Revisor Técnico`**: doble zona de escritura confinada en `arquitecto-revisor` (`.minisprints/*-review.md` siempre + `adr-<NNN>-*.md` solo en `APROBADO para merge`), lectura de `*-review.md` en `ingeniero-sprint` y `arquitecto-sprint`, y avance autónomo sin pedir permiso en `arquitecto-sprint`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** *(único)* | Evolución de `arquitecto-sprint` (`v4.1`, cuerpo `<= 4450` bytes), `arquitecto-revisor` (`v4.1`) e `ingeniero-sprint` (`v2.1`) con buzón `.minisprints/*-review.md` y avance autónomo, limpieza `M1`–`M3` en `install.sh`, actualización de `README.md` (`v4.1`/`v2.1`) y cierre de `tests/test_triad_skills.sh` (`4.1/4.1/2.1`, `36` literales `T6-c`, `39/39`). | `pdr-profesionalizacion-repo.md` (`v3.4` activo), `ADR-003` (`## Historial de superación`), `PDR-006` (`v1`) y `ADR-006` confirmados en Git. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Registrar estos cambios como un simple `## Addendum Arquitectónico` al pie de `ADR-005` | Rechazada | Modificar `skills/**`, `tests/test_triad_skills.sh`, `install.sh` y `README.md` altera artefactos productivos y contratos de `ADR-003`; un `Addendum` no autoriza cambios de código ni de versiones de skills fuera de un sprint auditado. |
| Versionar los archivos de revisión dentro de `docs/sprints/<NNN>/` | Rechazada | Las revisiones intermedias son artefactos de coordinación efímeros cuyo resultado relevante ya queda destilado en el `Historial` del PDR y en `## 3.X` del ADR; mantenerlas en `.minisprints/` (ignorado por Git) evita ruido en el historial de commits y no interfiere con `git status --porcelain`. |
| Partir el Sprint `006` en 2 mini-sprints | Rechazada | El diff completo ronda ~120 líneas sin cambio estructural de `T1(b)`; un único `MS1` evita una versión intermedia artificial en `T2` y reduce a la mitad los ciclos de revisión. |

---

## Consecuencias

**Positivas:**
- Inmunidad total ante fallos de renderizado Markdown en cualquier cliente de terminal (OpenCode, `agy`, etc.): todas las revisiones quedan legibles en disco bajo `.minisprints/*-review.md` y los traspasos se reducen a pasar un bloque `text` de 4 líneas.
- Flujo más ágil: `@Arquitecto` encadena automáticamente `MS(X+1)` y cierres de sprint sin pedir permisos redundantes.
- `install.sh` queda libre de las variables muertas detectadas en `005-MS1`, listo para materializar las skills `v4.1`/`v2.1` en `~/.agents/skills/` con `./install.sh --all --force`.

**Negativas o restricciones:**
- En clientes donde `@Revisor Técnico` inicie en modo solo-lectura estricto (`Plan`), necesitará permiso de edición para escribir `.minisprints/*-review.md` (siendo seguro mantenerlo con edición habilitada gracias al confinamiento duro de su skill).

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/pdr-profesionalizacion-repo.md` | Modificado y sellado (`v3.4`: checks `001`–`005` tildados y Sprint `006` añadido) |
| `docs/sprints/003/adr-003-gobernanza-flujo-triada.md` | Modificado (`## Historial de superación` parcial hacia `ADR-006`) |
| `docs/sprints/006/pdr-006-buzon-revisiones-y-avance-autonomo.md` | Nuevo (`v1`, sellado en `aprobado`) |
| `docs/sprints/006/adr-006-buzon-revisiones-y-avance-autonomo.md` | Nuevo (inicializado en `en implementación — borrador incremental; pendiente de MS1`) |
| `skills/arquitecto-sprint/` | Modificado en **MS1** (`SKILL.md` `v4.1` `<= 4450` bytes, `workflow-guide.md`, `minisprint-order-template.md`) |
| `skills/arquitecto-revisor/` | Modificado en **MS1** (`SKILL.md` `v4.1`, `review-criteria.md`, `adr-review-template.md`, `diff-review-template.md`) |
| `skills/ingeniero-sprint/` | Modificado en **MS1** (`SKILL.md` `v2.1`, `execution-guide.md`, `execution-report-template.md`) |
| `install.sh` | Modificado en **MS1** (limpieza menor `005-MS1 M1–M3`) |
| `tests/test_triad_skills.sh` | Modificado en **MS1** (`T2 = 4.1/4.1/2.1`, `-review.md` en `T6-c` y caso negativo `#39`) |
| `README.md` | Modificado en **MS1** (versiones `v4.1`/`v2.1` y mención a `.minisprints/*-review.md`) |

---

## Historial de revisión

- [2026-11-27] `Arquitecto`: v0 inicial sometida a revisión técnica junto con la actualización `v3.4` de `pdr-profesionalizacion-repo.md` tras el cierre de `ADR-005` (`de1d1be`).
- [2026-11-27] `Revisor Técnico`: v0 (`.minisprints/pdr-006-review.md`) — `GO con ajustes` — Cero puntos críticos; precisión importante A1 (compactación concreta y tope verificable `<= 4450` bytes en `arquitecto-sprint/SKILL.md` delegando detalle a `references/workflow-guide.md`) y ajustes menores A2 (`## Historial de superación` en `ADR-003`), A3 (`install.sh:345`), A4 (sello de `pdr-profesionalizacion-repo.md` `v3.4`), A5 (preservación de los `36` literales `T6-c`) y A6 (preservación de `T7` y `#36` en `README.md`).
- [2026-11-27] `Arquitecto`: v1 — Incorporados íntegramente A1–A6 en `pdr-profesionalizacion-repo.md` (`v3.4` sellado), `ADR-003` (`## Historial de superación`) y este documento; `PDR-006` sellado en `aprobado` e inicializado `ADR-006`.
