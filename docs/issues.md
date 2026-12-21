# Issues conocidos

## ISSUE-001: Antigravity App no descubre skills globales instaladas en `~/.gemini/antigravity/skills/`

- **Estado**: Resuelto
- **Fecha**: 2026-11-27
- **Resuelto**: 2026-12-02 — Sprint `007` / `ADR-007` (`0bfbc9e`)
- **Componente afectado**: `install.sh` (`antigravity-app`, `agy`), `README.md`, `tests/test_install.sh`, `docs/sprints/007/adr-007-rutas-globales-antigravity.md`

### Síntoma

Tras instalar las skills del repositorio, al solicitar a Antigravity App que cargue una skill instalada (por ejemplo `ingeniero-sprint`), la aplicación no la detecta ni en el workspace ni en la configuración global, aunque los symlinks existan correctamente en `~/.gemini/antigravity/skills/<slug> -> ~/.agents/skills/<slug>`.

### Causa raíz

- El catálogo actual de `install.sh` (línea 60) define la ruta destino de `antigravity-app` como `.gemini/antigravity/skills` (con marcador `$HOME/.gemini/antigravity`).
- Sin embargo, `~/.gemini/antigravity/` corresponde al directorio interno de runtime/datos de Antigravity (`brain/`, `builtin/skills/`, etc.).
- Según la documentación interna de customizaciones de Antigravity (`agy-customizations/SKILL.md`, secciones *Discovery Locations* y *Loading Priority and Precedence*), el descubrimiento global de customizaciones lee desde **`~/.gemini/config/`**, por lo que las skills globales deben residir en:

  ```text
  ~/.gemini/config/skills/<slug>/SKILL.md
  ```

  (ya sea como directorio o como symlink hacia `~/.agents/skills/<slug>`). Si la skill también existe en el workspace (`.agent/skills/` o `.agents/skills/`), el workspace tiene precedencia sobre global.

### Workaround temporal

Crear manualmente el symlink en `~/.gemini/config/skills/`:

```bash
ln -s "$HOME/.agents/skills/<slug>" "$HOME/.gemini/config/skills/<slug>"
```

### Siguiente paso propuesto

1. Validar si `antigravity-app` debe migrar su `tool_skills_dir` a `.gemini/config/skills` (y verificar si `antigravity-ide` o `agy` también comparten `~/.gemini/config/skills` o mantienen sus rutas dedicadas).
2. Actualizar `install.sh`, `tests/test_install.sh`, `README.md` y la matriz de herramientas correspondiente si se cambia la ruta objetivo.

### Resolución (2026-12-02)

- `install.sh` migra `antigravity-app` y `agy` a `~/.gemini/config/skills` (destino global compartido, deduplicado en `infer_dirs`, `status` y `uninstall`).
- `antigravity-ide` queda fuera de alcance hasta confirmar su ruta global contra documentación *builtin*.
- Migración de instalaciones previas: `./install.sh --all --force` una vez para adoptar los slugs gestionados que colisionen en `~/.gemini/config/skills`.
- Verificación: `tests/test_install.sh` 38/38, `tests/test_validate_skills.sh` 43/43 y `tests/test_triad_skills.sh` 39/39 en verde.
- Detalle técnico y evidencias: `docs/sprints/007/adr-007-rutas-globales-antigravity.md`.

---

## ISSUE-002: El flujo remoto falla al marcar `state:running` si los labels normativos no existen aún en el repositorio destino

- **Estado**: Resuelto
- **Fecha**: 2026-12-11
- **Resuelto**: 2026-12-21 — `ADR-022` (`ebc375a`/`9efb1b3`): nuevo subcomando `zpoller labels [--repo <owner/repo>] [--config <path>] [--dry-run]` sembrando los 9 labels normativos con `--force` y sugerencia accionable en `remote/poller.sh` cuando falla `--add-label state:running`.
- **Componente afectado**: `remote/zpoller.sh` (`labels`), `remote/poller.sh`

### Síntoma

Al habilitar un repositorio nuevo en `REMOTE_REPOS` (p. ej. `sanahujadev/dominio-online`) y agregar manualmente `run:arquitecto` a un Issue de prueba, el primer tick del poller falla publicando en el Issue:

```text
[Arquitecto] — Gobernanza Remota
Issue #2
No se pudo marcar state:running
gh issue edit fallo
```

### Causa raíz

- `remote/poller.sh` asume que los 9 labels normativos del flujo remoto (`run:arquitecto`, `run:revisor`, `run:ingeniero`, `state:running`, `state:waiting-human`, `state:go`, `state:needs-changes`, `state:approved`, `state:blocked`) ya existen en cada repositorio de `REMOTE_REPOS`.
- Ni `zpoller config` ni `zpoller init` verifican ni ofrecen sembrar (`gh label create --force`) dichos labels en los repositorios configurados, y el mensaje de error de `poller.sh` no indica que la causa probable es un label ausente en GitHub.

### Workaround temporal

Crear los 9 labels una sola vez en el repositorio destino mediante `gh label create --force`:

```bash
for spec in \
  "run:arquitecto|1D76DB|Trigger manual: turno de Arquitecto" \
  "run:revisor|5319E7|Trigger manual: turno de Revisor Tecnico" \
  "run:ingeniero|0E8A16|Trigger manual: turno de Ingeniero" \
  "state:running|FBCA04|Turno remoto en ejecucion" \
  "state:waiting-human|C5DEF5|Esperando decision humana" \
  "state:go|0E8A16|Orden MSx aprobada (GO)" \
  "state:needs-changes|D93F0B|Requiere ajustes / NO-GO" \
  "state:approved|006B75|PR aprobado para Squash and Merge" \
  "state:blocked|B60205|Turno bloqueado; requiere intervencion humana"; do
  IFS='|' read -r name color desc <<<"$spec"
  gh label create "$name" --repo <owner/repo> --color "$color" --description "$desc" --force
done
```

### Siguiente paso propuesto

1. Añadir un comando/paso de bootstrap de labels en `remote/zpoller.sh` (p. ej. `zpoller labels [--repo <owner/repo>]` o validación/siembra opcional en `zpoller init` / `zpoller config`).
2. Mejorar el diagnóstico de `remote/poller.sh` cuando falla `gh issue/pr edit --add-label state:running` sugiriendo verificar o sembrar los labels del repositorio.

---

## ISSUE-003: Ante error de bloqueo sin `state:blocked` en el repo, `remote/poller.sh` no retira `run:*` y reintenta en cada tick

- **Estado**: Resuelto
- **Fecha**: 2026-12-11
- **Resuelto**: 2026-12-21 — `ADR-022` (`ebc375a`): `apply_surface_state` captura `rc` real (`gh ... || rc=$?`), ejecuta fallback de retiro (`--remove-label "$remove_csv"` y retiro individual por cada `run:*`) y retorna `$rc` no-cero para que el caller registre el fallo.
- **Componente afectado**: `remote/poller.sh` (`apply_surface_state`, `architect_issue_block` y helpers de bloqueo equivalentes)

### Síntoma

Tras fallar el marcado de `state:running` en un Issue con `run:arquitecto` (ver `ISSUE-002`), el poller publica el comentario de error pero **no retira el label `run:arquitecto`** del Issue. En cada tick posterior del timer, el poller vuelve a tomar el mismo Issue y repite el fallo y el comentario de bloqueo.

### Causa raíz

- `apply_surface_state` (`remote/poller.sh:141-155`) ejecuta `--add-label state:blocked` y `--remove-label run:arquitecto,state:running` en una única invocación de `gh issue edit` / `gh pr edit`.
- Si el label `state:blocked` tampoco existe en el repositorio destino (o falla la adición), la invocación completa de `gh` falla atómicamente y nunca se ejecuta el retiro del label `run:*`, violando el invariante de consumo obligatorio de activación (`STOP`).

### Workaround temporal

Crear previamente `state:blocked` (ver workaround de `ISSUE-002`) o retirar manualmente `run:*` del Issue/PR desde GitHub.

### Siguiente paso propuesto

1. En `apply_surface_state` (o en los helpers `*_block` de `remote/poller.sh`), si la llamada combinada `--add-label state:blocked --remove-label <run:*>` falla, ejecutar un **fallback inmediato de solo retiro** (`--remove-label <run:*>` únicamente) para garantizar que el trigger `run:*` siempre se consuma incluso si `state:blocked` no existe.
2. Cubrir el escenario en `tests/test_remote_poller.sh` (fallo de `--add-label state:blocked` verificando que se invoca el fallback `--remove-label run:*`).

---

## ISSUE-004: `setup-mcp` falla cerrado con el `mcp_config.json` vacío de Antigravity (0 bytes) y no configura el MCP

- **Estado**: Resuelto
- **Fecha**: 2026-12-14
- **Resuelto**: 2026-12-14 — `ADR-016` `## Addendum Arquitectónico` (vacío → `{}` + backup; fail-closed preservado)
- **Componente afectado**: `memory/internal/setupmcp/setupmcp.go` (parse de config), `install.sh` (paso *opt-in* “Configure MCP entries”), `~/.gemini/config/mcp_config.json` (Antigravity)

### Síntoma

Al correr `./install.sh` y aceptar el paso *opt-in* de MCP, OpenCode se actualiza correctamente pero Antigravity falla cerrado y **no** recibe las entradas MCP, aunque el instalador imprime el snippet válido:

```text
opencode: updated (/home/<user>/.config/opencode/opencode.json)
  backup: /home/<user>/.config/opencode/opencode.json.bak.20261214T091136Z.32a9
  note: updated the managed entries
antigravity: error_invalid_json (/home/<user>/.gemini/config/mcp_config.json)
  note: root is not a JSON object (invalid, null or .jsonc); failing closed
{ "mcpServers": { "skills-memory-architect": { ... }, "skills-memory-reviewer": { ... } } }
setup-mcp: setupmcp: invalid JSON: /home/<user>/.gemini/config/mcp_config.json
[WARN] MCP configuration reported an issue; skills and skills-memory remain installed.
```

El archivo `~/.gemini/config/mcp_config.json` existe pero está **vacío (0 bytes)** en una instalación nueva de Antigravity.

### Causa raíz

- `memory/internal/setupmcp/setupmcp.go:243-248` hace: `trimmed := bytes.TrimSpace(data); if len(trimmed) == 0 || trimmed[0] != '{' { error_invalid_json; fail-closed }`. Un archivo **vacío** (`len(trimmed)==0`) se trata igual que un JSON inválido, un `null` o un `.jsonc` (comentarios/trailing commas).
- Antigravity crea `~/.gemini/config/mcp_config.json` **vacío** (0 bytes) recién instalado; todavía no es un objeto JSON. El caso “archivo inexistente” sí está cubierto (`StatusSkippedMissing`, `:233-237`), pero el caso “archivo vacío” no.
- Resultado: OpenCode (objeto válido) → `updated`; Antigravity (vacío) → `error_invalid_json` *fail-closed*. `install.sh` lo trata como no fatal (`WARN`), por eso el binario y las skills quedan instalados pero Antigravity queda sin MCP.
- El mensaje (“invalid, null or .jsonc”) oculta el caso real “archivo vacío”, dificultando el diagnóstico.

### Workaround temporal

1. Inicializar el archivo vacío como `{}` (con backup) y re-ejecutar `setup-mcp`:

```bash
cp -p ~/.gemini/config/mcp_config.json ~/.gemini/config/mcp_config.json.bak.manual
printf '{}\n' > ~/.gemini/config/mcp_config.json
~/.local/share/skills-agents-memory/bin/skills-memory --role human \
  setup-mcp --client antigravity
```

2. O pegar manualmente el snippet `mcpServers` que imprime el instalador dentro de `~/.gemini/config/mcp_config.json`.

### Siguiente paso propuesto

1. En `memory/internal/setupmcp/setupmcp.go`, distinguir **archivo vacío/whitespace** de JSON inválido: si `len(trimmed)==0`, tratarlo como objeto raíz vacío `{}` e inicializar+mergear con backup, en lugar de `error_invalid_json`. Mantener *fail-closed* para `trimmed[0] != '{'` (JSONC/corrupto/null).
2. Tests: (a) archivo vacío → `updated`/`would_update` con root `{}` (y backup creado); (b) JSONC/comentarios → `error_invalid_json` (regresión del *fail-closed* actual).
3. Afinar el diagnóstico (`error_invalid_json`) para distinguir “vacíos/sin config” de “corrupto/JSONC” en el mensaje y en el `WARN` de `install.sh`.
4. (Opcional) En `install.sh`, ante el caso “archivo vacío”, ofrecer inicializar `{}` automáticamente con backup en lugar de solo advertir.

### Resolución (2026-12-14)

- `memory/internal/setupmcp/setupmcp.go`: un archivo **vacío/whitespace** se trata como objeto raíz `{}` y se inicializa+mergea con backup; el *fail-closed* se mantiene para `.jsonc`/comentarios, `null`, arrays y JSON corrupto (`trimmed[0] != '{'`).
- Test nuevo `TestRunEmptyConfigInitializes` (vacío → `updated` + backup + segunda corrida `unchanged`); `TestRunFailClosed` preserva la cobertura de `.jsonc`/`null`/array/truncado.
- Verificación: `cd memory && CGO_ENABLED=0 go test ./...` (9/9) + `go vet ./...` OK.
- Detalle: `docs/sprints/014-memoria-portable/016/adr-016-instalacion-opt-in-mcp-y-zmem.md` (`## Addendum Arquitectónico`).

---

## ISSUE-005: El cutover de Engram/Gentle AI (`Paso 7` / `disable-engram`) exige binario `engram`, omite canales alternativos y deja ruido global en `user_global`

- **Estado**: Abierto
- **Fecha**: 2026-12-18
- **Componente afectado**: `docs/runbooks/migracion-engram-zmem.sh` (`mode_cutover`), `docs/runbooks/migracion-engram-zmem.md` (`Paso 7`), `memory/internal/engrammigrate/cutover.go` (`disable-engram`)

### Síntoma

Al ejecutar el cutover real de Engram y Gentle AI en el portátil (`fedora-laptop`), el Paso 7 automatizado se quedó corto en 4 frentes que obligaron a limpiar manualmente restos en el sistema (y que se repetirán en el PC):

1. `migracion-engram-zmem.sh cutover` aborta si ya se eliminó el binario `engram` de `$PATH`.
2. Quedan activos canales alternativos de MCP/plugins (`~/.config/opencode/plugins/engram.ts`, `~/.config/opencode/opencode.jsonc`, `~/.gemini/antigravity-cli/mcp_config.json`, `~/.gemini/antigravity-cli/plugins/gentle-ai-engram`, `~/.gemini/config/plugins/gentle-ai-engram/` con hook `SessionStart` y cachés MCP `gentle-ai-engram_engram`).
3. El `grep` de auditoría de Paso 7.3 no excluye `~/.gemini/**/brain/`, inundando la salida con transcripciones viejas de sesiones y tapando los archivos de reglas reales.
4. Incluso tras desinstalar Engram y sus MCPs, el contexto global (`<RULE[user_global]>`) sigue cargando secciones completas heredadas de Gentle AI (`## Engram Persistent Memory`, `## Spec-Driven Development (SDD) Orchestrator` y `## Skills Registry`) desde `~/.gemini/system.md`, `~/.gemini/config/rules/gentle-ai-02-engram-protocol.md`, `gentle-ai-03-orchestrator-part{1,2}.md`, `gentle-ai-04-agent-routing-part{1,2}.md` y `~/.config/opencode/AGENTS.md` con directivas `MANDATORY` que invocan `mem_save`, `mem_context`, `mem_search` y `mem_session_summary`.
5. **Hallazgo adicional tras borrar `~/.local/bin/gentle-ai` en el PC (`fedora`, 2026-12-18):** OpenCode reporta **`failed, local`** en **4 plugins `.ts` huérfanos** dentro de `~/.config/opencode/plugins/` (`model-variants.ts`, `opencode-review-transport.ts`, `skill-registry.ts` y `telemetry-runtime.ts`), ya que invocan `spawn("gentle-ai", ...)` o leen `~/.gentle-ai/cache`. Verificar también si quedaron en el portátil (`fedora-laptop`).

### Causa raíz

- `mode_cutover` en `docs/runbooks/migracion-engram-zmem.sh` llama a `step_0_prereqs`, que exige `command -v engram` aunque el cutover no ejecuta `engram export`.
- `engram-migrate disable-engram` solo contempla `~/.config/opencode/opencode.json` y `~/.gemini/config/mcp_config.json`, sin cubrir el CLI de Antigravity (`~/.gemini/antigravity-cli/mcp_config.json`), variantes `.jsonc` ni plugins locales (`engram.ts`, `gentle-ai-engram`).
- El `grep` del runbook recorre todo `$HOME/.gemini` sin `--exclude-dir=brain`.
- Gentle AI inyecta sus bloques de protocolo directamente en archivos globales del usuario (`~/.gemini/GEMINI.md`, `~/.config/opencode/AGENTS.md` o reglas bajo `rules/`/`commands/`), que no se retiran al quitar únicamente las entradas MCP JSON.

### Workaround temporal

1. Correr `cutover` **antes** de borrar `~/.local/bin/engram` (o ejecutar `disable-engram` manualmente desde `memory/`).
2. Localizar las reglas reales excluyendo `brain/` y hacer backup antes de editar:

```bash
grep -RIn --exclude-dir=brain --exclude-dir=cache --exclude-dir=logs \
  -E 'Engram Persistent Memory|Spec-Driven Development \(SDD\)|mem_save|mem_context|mem_search|gentle-ai-engram' \
  "$HOME/.gemini" "${XDG_CONFIG_HOME:-$HOME/.config}/opencode" 2>/dev/null || true
```

3. En el archivo detectado (típicamente `~/.gemini/GEMINI.md` y/o `~/.config/opencode/AGENTS.md`), respaldar primero (`cp -p <archivo> <archivo>.bak.pre-cutover`) y eliminar únicamente las 3 secciones de Gentle AI (`## Engram Persistent Memory`, `## Spec-Driven Development (SDD) Orchestrator` y `## Skills Registry`), conservando las reglas personales (`Persona`, `Code & Documentation`, `Skills`, `Rules`, `Execution Rules`).
4. Respaldar y retirar los plugins/configs alternativos si existen (`~/.config/opencode/plugins/engram.ts`, `~/.config/opencode/opencode.jsonc`, `~/.gemini/antigravity-cli/mcp_config.json`, `~/.gemini/antigravity-cli/plugins/gentle-ai-engram`, `~/.gemini/config/plugins/gentle-ai-engram/`, `~/.gemini/system.md`, `gentle-ai-02..04*.md`, cachés MCP `gentle-ai-engram_engram`) y, si se retira `~/.local/bin/gentle-ai`, mover también a backup los **4 plugins `.ts` huérfanos** de `~/.config/opencode/plugins/` (`model-variants.ts`, `opencode-review-transport.ts`, `skill-registry.ts`, `telemetry-runtime.ts`) tanto en PC como en portátil; luego reiniciar OpenCode/Antigravity.

### Siguiente paso propuesto

1. Desacoplar `mode_cutover` en `docs/runbooks/migracion-engram-zmem.sh` de `command -v engram` (preflight propio para cutover).
2. Ampliar `engram-migrate disable-engram` (con `--dry-run`/`--yes` y backups `0600`) para cubrir `~/.gemini/antigravity-cli/mcp_config.json`, detectar `.jsonc` y reportar/respaldar plugins `engram.ts` y `gentle-ai-engram`.
3. Añadir `--exclude-dir=brain --exclude-dir=cache --exclude-dir=logs` al `grep` del Paso 7.3 en el runbook y el script.
4. Documentar en el Paso 7.3 / `docs/runbooks/README.md` la limpieza segura de `~/.gemini/system.md`, `gentle-ai-02..04*.md`, `~/.gemini/config/plugins/gentle-ai-engram/`, los bloques de Gentle AI en `GEMINI.md`/`AGENTS.md` y los 4 plugins `.ts` huérfanos en `~/.config/opencode/plugins/` al retirar `gentle-ai` (sin borrar `~/.engram/engram.db`). *(Nota operativa: completado manualmente en portátil y PC; automatizar solo si se repite en nuevas máquinas).*

---

## ISSUE-006: Riesgo de sub-activación de `skills-memory` en gates reales de `@Arquitecto` y `@Revisor Técnico`

- **Estado**: Abierto
- **Fecha**: 2026-12-18
- **Componente afectado**: `skills/arquitecto-sprint/SKILL.md`, `skills/arquitecto-revisor/SKILL.md`, `skills/*/references/memory-mcp.md`

### Síntoma

Aunque `skills-memory-architect` (8 tools) y `skills-memory-reviewer` (9 tools) ya están conectados y activos en sesiones reales tras retirar Engram, sus tools se cargan en modo *lazy* y el protocolo detallado de lectura/escritura vive en `references/memory-mcp.md`. Si un agente no abre `references/memory-mcp.md` en el turno de un gate (aprobación/descarte de PDR o cierre `APROBADO para merge` de `MSx`), puede completar el flujo sin consultar `memory_context_pack` ni persistir hechos vía `memory_remember`.

### Causa raíz

- Para respetar el presupuesto estricto de tamaño en `SKILL.md` (`ADR-013`), la integración MCP se colocó mediante divulgación progresiva en `references/memory-mcp.md` con tono *opt-in* y degradación elegante (`RF-08`).
- **Dato verificado en disco (2026-12-18):** `skills/arquitecto-sprint/SKILL.md` ocupa actualmente **`4712` bytes** y `skills/arquitecto-revisor/SKILL.md` ocupa **`4531` bytes** (ambos por encima de `4450` B), por lo que reforzar los gates directamente en `SKILL.md` requerirá compactar texto existente para no exceder el presupuesto de `validate_skills.sh`.
- En contraste con las reglas globales `MANDATORY` que usaba Gentle AI/Engram, un puntero breve hacia un archivo de referencia tiene menor saliencia en la atención del modelo cuando el turno tiene alta carga de contexto.

### Workaround temporal

Durante las primeras sesiones post-cutover, recordar explícitamente en los gates de cierre (PDR aprobado o `MSx` `APROBADO para merge`) consultar/registrar en `skills-memory-architect` o `skills-memory-reviewer`, o verificar con `skills-memory --role human recall` / `ui` que los hechos del sprint quedaron persistidos.

### Siguiente paso propuesto

1. **Inicio oficial de medición (`2026-12-18` → `2027-01-08`):** con Engram ya apagado en PC y portátil, medir durante las 3 semanas del *kill criterion* (`pdr-memoria-arquitectonica-mcp.md` `§7`) cuántas consultas (`memory_context_pack`/`memory_impact`) y escrituras (`memory_remember`/`memory_status`) ocurren de forma autónoma vs. asistida.
2. Evaluar reforzar la regla de gate directamente en `skills/arquitecto-sprint/SKILL.md` y `skills/arquitecto-revisor/SKILL.md` compactando redacción redundante (respetando el presupuesto de `validate_skills.sh` y degradación elegante `RF-08`).
3. Evaluar una regla global *opt-in* liviana (para OpenCode/Antigravity, fuera de `@Ingeniero` `C1`) que recuerde los gates de `skills-memory` sin convertirla en un diario orgánico ni duplicar `ADR`/Git.

---

## ISSUE-007: `migracion-engram-zmem.sh sync-import --snap <ruta-relativa>` falla al ejecutar `cd "$REPO/memory"`

- **Estado**: Abierto
- **Fecha**: 2026-12-18
- **Componente afectado**: `docs/runbooks/migracion-engram-zmem.sh` (`mode_sync_import`)

### Síntoma

Al ejecutar la sincronización recurrente PC ↔ portátil con una ruta relativa:

```bash
./docs/runbooks/migracion-engram-zmem.sh sync-import --snap backup/imported/snap-fedora-laptop.json
```

el comando falla dentro de `engram-migrate scrub-check --in ...` con `no such file or directory`, aunque el archivo existe respecto al directorio de trabajo actual.

### Causa raíz

El runner cambia de directorio (`cd "$REPO/memory"`) para invocar `go run ./cmd/engram-migrate scrub-check --in "$SNAP_PATH"` sin normalizar previamente `--snap` a ruta absoluta; la ruta relativa pasa a resolverse desde `$REPO/memory/` en lugar del `PWD` original.

### Workaround temporal

Pasar siempre una ruta absoluta a `--snap`:

```bash
./docs/runbooks/migracion-engram-zmem.sh sync-import --snap "$PWD/backup/imported/snap-fedora-laptop.json"
```

### Siguiente paso propuesto

Normalizar `--snap` (y cualquier flag de ruta de entrada) a ruta absoluta al parsear argumentos en `docs/runbooks/migracion-engram-zmem.sh` (p. ej. `realpath -m` o prefijado con `"$PWD/"` si no empieza por `/`) antes de cualquier `cd "$REPO/memory"`, y validar que el archivo existe con mensaje claro si falla.

---

## ISSUE-008: `ALLOWED_PATHS ausente o invalido` en `remote/poller.sh` descarta el motivo real y no deja traza en `poller.log` ni en `journald`

- **Estado**: Resuelto
- **Fecha**: 2026-12-21
- **Resuelto**: 2026-12-21 — `ADR-022` (`ebc375a`): captura separada y sanitizada de `stderr` de `remote_parse_allowed_paths` (`allowed_paths_issue.err` / `allowed_paths_pr.err`, aviso explícito de **body** no comentario, agregación PR + Issue enlazado) y nuevo helper `log_blocked` cubriendo las 10 transiciones a `state:blocked` hacia `poller.log` + `stderr`/`journald` (no-op en `--dry-run`).
- **Componente afectado**: `remote/poller.sh` (`handle_engineer_issue`, `handle_engineer_pr`, `publish_*_blocked`, `log_blocked`), `remote/lib.sh` (`remote_parse_allowed_paths`)

### Síntoma

Al ejecutar `@Ingeniero` remoto (observado en `sanahujadev/dominio-online` Issue #2), el turno termina en `state:blocked` con el mensaje genérico:

```text
ALLOWED_PATHS ausente o invalido
remote_parse_allowed_paths fallo
```

- No existe ninguna otra traza en el repositorio ni en logs locales que explique **por qué** falló:
  - `~/.local/share/skills-agents-remote/logs/poller.log` solo registra el resumen del tick (`processed=1 blocked=1`).
  - `zpoller log --error` (basado en `journalctl --user`) no muestra el `state:blocked`.
- En la corrida observada hubo dos errores distintos invisibles para el usuario:
  1. El bloque `ALLOWED_PATHS:` se añadió en un **comentario** del Issue y no en el **body** del Issue/PR.
  2. Faltaba un salto de línea antes de `END_ALLOWED_PATHS` (`...adr-001-ambientes-dev-test.mdEND_ALLOWED_PATHS`).

### Causa raíz

1. **Solo se evalúa el `body` (no comentarios):** `remote/poller.sh:1725` pasa únicamente `$issue_body` a `remote_parse_allowed_paths`, y en PRs (`:2017`–`:2021`) solo `$pr_body` o `$linked_body` del Issue enlazado (`Closes #N`). El mensaje de bloqueo no advierte que el bloque debe vivir en el **body** (no en un comentario).
2. **`stderr` descartado con `2>/dev/null`:** en `remote/poller.sh:1725`, `:2017` y `:2021` se invoca `remote_parse_allowed_paths ... 2>/dev/null`, perdiendo los motivos exactos que `remote/lib.sh:775,779,789,796` ya imprime a `stderr` (`empty or dot entry`, `invalid entry: <path>`, `empty entry after normalization`, `ALLOWED_PATHS block missing or empty`).
3. **Sin log en bloqueos exitosos ni salida a `journald`:** `publish_engineer_issue_blocked` (`:858-875`) y `publish_engineer_pr_blocked` (`:878-898`) solo invocan `log` si falla `gh` al publicar el comentario o aplicar `state:blocked`, nunca para registrar el bloqueo en sí. Además, `log()` (`:90-97`) escribe únicamente en `$LOG_FILE` cuando `$OPT_DRY_RUN == 0` y no emite a `stderr`, por lo que `journald` (`zpoller log --error`) nunca ve los eventos `state:blocked`.

### Workaround temporal

1. Editar el **body** (descripción principal, no un comentario) del Issue o PR e incluir el bloque `ALLOWED_PATHS:` con `END_ALLOWED_PATHS` en su propia línea:

```text
ALLOWED_PATHS:
- ruta/exacta/archivo.ext
- directorio/permitido/
END_ALLOWED_PATHS
```

2. Para diagnosticar el motivo real antes de re-disparar `run:ingeniero`, probar localmente contra `remote/lib.sh`:

```bash
bash -c 'source remote/lib.sh; remote_parse_allowed_paths "$(gh issue view 2 --repo sanahujadev/dominio-online --json body --jq .body)"'
```

### Siguiente paso propuesto

1. **Capturar `stderr` de `remote_parse_allowed_paths`:** en `remote/poller.sh` (`:1725`, `:2017`, `:2021`), capturar el mensaje de error (vía archivo temporal en `$TMP_WORK` sin mezclar con `stdout`, sanitizado con `remote_sanitize_error`) y pasarlo como detalle real al comentario de `state:blocked`.
2. **Aclarar el requisito de ubicación en el mensaje de bloqueo:** indicar explícitamente que `ALLOWED_PATHS:` ... `END_ALLOWED_PATHS` (en líneas separadas) debe estar en el **body** del Issue/PR (no en un comentario).
3. **Observabilidad en `poller.log` y `journald`:** registrar una línea estructurada `state:blocked <repo>#<num> (<title>: <reason>)` en `publish_engineer_*_blocked` (y evaluar replicar eventos `state:blocked` a `stderr` para que `zpoller log --error` los muestre directamente).
4. **Tests de regresión:** cubrir en `tests/test_remote_poller.sh` que el comentario `state:blocked` incluye el motivo específico de `remote_parse_allowed_paths` y menciona el **body** del Issue/PR.
