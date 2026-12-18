# Addendum ADR-021 — Runner Trazable de Migración, Ampliación de `DefaultSlugMap` y Rescate `project="zitrojj"`

| Campo | Valor |
|---|---|
| **ID** | ADR-021-ADDENDUM-1 |
| **Título** | Runner Trazable de Migración, Ampliación de `DefaultSlugMap` y Rescate `project="zitrojj"` |
| **Estado** | `implementado (MS1 único — pendiente sincronización PC y cutover Paso 7)` |
| **Fecha** | 2026-12-18 |
| **ADR padre** | [`adr-021-cutover-engram-y-runbook-multi-equipo.md`](adr-021-cutover-engram-y-runbook-multi-equipo.md) (`implementado`, sin mutación) |
| **Decisiones relacionadas** | [`../020/adr-020-migracion-engram-converter-y-cuarentena.md`](../020/adr-020-migracion-engram-converter-y-cuarentena.md) (`DefaultSlugMap` en `memory/internal/engrammigrate/migrate.go`); [`pdr-021-verificacion-cutover-y-runbook-multi-equipo.md`](pdr-021-verificacion-cutover-y-runbook-multi-equipo.md) (`v2`, `aprobado`) |

---

## 1. Contexto y problemas detectados en ejecución real

Al ejecutar el runbook de `ADR-021` (`docs/runbooks/migracion-engram-zmem.md`) sobre los datos reales de Engram en el portátil (`fedora-laptop`), surgieron tres fricciones operativas que no convenía resolver editando manualmente el ADR sellado:

1. **Trazabilidad y parada segura del runbook:** ejecutar los bloques copy-paste a mano dificultaba frenar automáticamente al primer fallo, capturar el error exacto y conservar en disco una traza completa junto con los backups y reportes generados. Se necesitaba un runner ejecutable al lado del runbook que guardara sus salidas en una carpeta `backup/` ignorada por Git.
2. **Repositorios reales ausentes en `DefaultSlugMap()`:** el export real del portátil contenía observaciones legítimas de `casa-lipa-web`, `admin-tenant-vv` y `dominio-online` (incluyendo la variante histórica `domino-online`) que caían en `quarantine.md` bajo `unmapped_project`.
3. **Observaciones heredadas bajo `project="zitrojj"` (~60 registros):** en sesiones antiguas donde Engram se invocó desde `$HOME`, observaciones reales de `sanahuja-dev-backend` y `oxidize-log` quedaron grabadas con `project="zitrojj"`. Mapear `"zitrojj"` en `DefaultSlugMap()` sería incorrecto (contamina el código Go con un nombre de usuario ambiguo que mezcla dos repos distintos).

---

## 2. Decisión (MS1 único)

Mantener intacto `adr-021-cutover-engram-y-runbook-multi-equipo.md` y registrar en este documento separado un único incremento acotado (`MS1`):

1. **Carpeta de salida ignorada (`.gitignore`):** añadir `backup/` a `.gitignore` para alojar backups WAL, exports, snapshots, reportes y logs de trazabilidad sin riesgo de versionarlos accidentalmente.
2. **Runner trazable *fail-fast* (`docs/runbooks/migracion-engram-zmem.sh`, `0755`):**
   - Ubicado deliberadamente al mismo nivel que `docs/runbooks/migracion-engram-zmem.md`.
   - Implementa los modos `migrate` (Pasos 0–5), `sync-export` (Paso 6 exportación), `sync-import` (Paso 6 importación) y `cutover` (Paso 7).
   - Escribe todo en `backup/<host>-<YYYYMMDDTHHMMSSZ>/` con `umask 077` (`0700`/`0600`) y log completo `migration.log`.
   - Usa `set -Eeuo pipefail` + trap `ERR` + `fail_now` para detenerse inmediatamente ante cualquier fallo imprimiendo paso, línea, comando, código de salida, último `stderr` y ruta al log.
   - Detecta automáticamente clones Git locales del mapeo (incluyendo `casa-lipa-web`, `admin-tenant-vv` y `dominio-online`/`domino-online`).
3. **Ampliación acotada de `DefaultSlugMap()` (`memory/internal/engrammigrate/migrate.go` y `migrate_test.go`):**
   - Añadir las 4 entradas faltantes de proyectos reales:
     - `"casa-lipa-web": "sanahujadev/casa-lipa-web"`
     - `"admin-tenant-vv": "sanahujadev/admin-tenant-vv"`
     - `"domino-online": "sanahujadev/dominio-online"`
     - `"dominio-online": "sanahujadev/dominio-online"`
   - Actualizar `TestDefaultSlugMapValidationParseAndRender` en `migrate_test.go` para reflejar el mapa exacto.
   - **No** añadir `"zitrojj"` ni `"oxidize-log"` al código Go.
4. **Anexo reproducible de rescate (`docs/runbooks/migracion-engram-zmem.md`):**
   - Añadir sección *"Anexo — Rescate puntual de observaciones heredadas con `project="zitrojj"` (sin modificar Go)"* con parcheo `jq` por patrón de texto/título (portable entre máquinas sin depender de `local_id`), `slug-map-zitrojj.json` temporal e importación idempotente.

---

## 3. Registro del MS1 único — Qué se hizo y qué NO se hizo

### 3.1 Qué SÍ se ejecutó en el portátil (`fedora-laptop`)

- **Migración local completa (Pasos 0–5):** ejecutado `./docs/runbooks/migracion-engram-zmem.sh migrate` en **2 corridas** para incorporar los repositorios recién añadidos a `DefaultSlugMap()`, con backups WAL-safe, validación en scratch, carga real, verificación de idempotencia (`0` duplicados), vinculación de `unlinked_repos` y verificación por roles/FTS5/`0` prompts.
- **Rescate de observaciones `project="zitrojj"`:** ejecutado el procedimiento del anexo (`jq` + `slug-map-zitrojj.json` temporal), rescatando aproximadamente **60 inserciones** de Engram que estaban mal mapeadas (`oxidize-log` y `sanahuja-dev-backend`) sin modificar el código Go para esos casos.
- **Exportación de sincronización (Paso 6 — sentido portátil):** ejecutado `./docs/runbooks/migracion-engram-zmem.sh sync-export --label fedora-laptop` (`export` → `scrub-check` limpio → `.sha256` → confirmación humana `SUBIR`).
- **Transferencia manual:** el operador subió manualmente el snapshot exportado (`snap-fedora-laptop.json` + `.sha256`) a Google Drive para la sincronización posterior en el PC.

### 3.2 Qué NO se hizo (deliberadamente pendiente o descartado)

- **No se tocó `DefaultSlugMap()` para `zitrojj` ni `oxidize-log`:** se evitó contaminar el mapeo por defecto con un directorio personal (`$HOME`) que mezclaba proyectos distintos.
- **No se importaron automáticamente los 5 ítems `unknown_or_ambiguous_type` de `sanahuja-dev-backend`:** permanecen en `quarantine-patched.md` para curación o revisión manual.
- **No se ejecutó aún la sincronización en el PC (Paso 6 destino + sentido inverso):** queda pendiente ejecutar `migrate` (si aún no se corrió en PC), `sync-import` del snapshot de `fedora-laptop`, y luego `sync-export` desde PC → `sync-import` en portátil para convergencia bidireccional completa.
- **No se ejecutó aún el Paso 7 (`cutover`):** pendiente `disable-engram --yes`, verificación `setup-mcp --dry-run` y retirada de reglas locales de Engram en ambos equipos.
- **No se eliminó `~/.engram/engram.db`:** se mantiene el principio de archivo seguro y reversible de `ADR-021`.
- **Nota de verificación del delta Go:** ejecutar `cd memory && go test ./internal/engrammigrate/...` (y `bash -n docs/runbooks/migracion-engram-zmem.sh`) antes de commitear el cambio para confirmar verde tras la edición de `migrate.go`/`migrate_test.go`.

---

## 4. Motivo y alternativas descartadas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Añadir `"zitrojj"` a `DefaultSlugMap()` en Go | Rechazada | `"zitrojj"` es el nombre de `$HOME` y agrupa observaciones de dos repositorios distintos (`sanahuja-dev-backend` y `oxidize-log`); hardcodearlo introduciría clasificación errónea silenciosa. |
| Re-abrir o mutar `adr-021-cutover-engram-y-runbook-multi-equipo.md` | Rechazada | `ADR-021` ya estaba sellado `implementado`; un archivo addendum separado preserva la trazabilidad histórica del cierre original. |
| Colocar el script en `memory/scripts/` en vez de `docs/runbooks/` | Rechazada | El operador solicitó explícitamente mantener el runner junto a su runbook (`docs/runbooks/`) para descubrimiento inmediato durante la operación multi-equipo. |

---

## 5. Consecuencias y riesgos residuales

**Positivas:**
- La corrida en el PC podrá reutilizar directamente `./docs/runbooks/migracion-engram-zmem.sh`, `DefaultSlugMap()` actualizado y el anexo de rescate `zitrojj` con trazabilidad completa en `backup/`.
- Las ~60 observaciones heredadas quedaron rescatadas y ya forman parte del snapshot `fedora-laptop` subido a Drive.

**Riesgos residuales / pendientes:**
- `backup/` vive dentro del árbol de trabajo del repo (mitigado con `backup/` en `.gitignore` y permisos `0700`/`0600`; nunca forzar `git add -f backup/`).
- La convergencia PC ↔ portátil y el `cutover` (Paso 7) quedan abiertos hasta completar la operación en el PC.

---

## 6. Módulos afectados (MS1 único)

| Archivo | Tipo de cambio | Descripción |
|---|---|---|
| `.gitignore` | Modificado | Añade `backup/` para ignorar salidas, backups WAL y logs del runner |
| `docs/runbooks/migracion-engram-zmem.sh` | Nuevo (`0755`) | Runner trazable *fail-fast* para Pasos 0–7 (`migrate`, `sync-export`, `sync-import`, `cutover`) |
| `docs/runbooks/migracion-engram-zmem.md` | Modificado | Anexo reproducible para rescatar observaciones heredadas con `project="zitrojj"` vía `jq` |
| `memory/internal/engrammigrate/migrate.go` | Modificado | Amplía `DefaultSlugMap()` con `casa-lipa-web`, `admin-tenant-vv`, `domino-online` y `dominio-online` |
| `memory/internal/engrammigrate/migrate_test.go` | Modificado | Actualiza `TestDefaultSlugMapValidationParseAndRender` acorde a `DefaultSlugMap()` |

---

## 7. Criterio de cierre del Addendum (MS1 único)

- [x] `backup/` ignorado en `.gitignore`.
- [x] Runner `docs/runbooks/migracion-engram-zmem.sh` creado, validado en `bash -n` y ejecutado en portátil (`migrate` x2 + `sync-export --label fedora-laptop`).
- [x] `DefaultSlugMap()` y su test actualizados en `memory/internal/engrammigrate/{migrate.go,migrate_test.go}`.
- [x] Anexo de rescate `project="zitrojj"` documentado en `docs/runbooks/migracion-engram-zmem.md` y ejecutado (~60 registros rescatados).
- [ ] Pendiente operativo posterior (fuera de este commit): `sync-import` + convergencia bidireccional en PC y `cutover` (Paso 7) en ambos equipos.

---

## 8. Historial

- **2026-12-18 — `Arquitecto`**: creación de `addendum-adr-021-cutover-engram-y-runbook-multi-equipo.md` (MS1 único) documentando los ajustes operativos detectados durante la migración real en `fedora-laptop`, lo ejecutado (Pasos 0–5, rescate `zitrojj` ~60 registros, Paso 6 `sync-export` y subida a Drive) y lo pendiente (sincronización en PC, curación manual de 5 ítems ambiguos y Paso 7 `cutover`).
