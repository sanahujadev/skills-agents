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

- **Estado**: Abierto
- **Fecha**: 2026-12-11
- **Componente afectado**: `remote/zpoller.sh` (`init`/`config`), `remote/poller.sh`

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

- **Estado**: Abierto
- **Fecha**: 2026-12-11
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
