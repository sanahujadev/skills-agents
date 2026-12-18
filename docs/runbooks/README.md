# Runbooks Operativos (`docs/runbooks/`)

Guía rápida de ejecución para migrar de **Engram + Gentle AI** a **`skills-memory` (`zmem`)**, sincronizar PC ↔ portátil y aislar/desinstalar Engram y Gentle AI de forma reversible.

- **Runbook detallado paso a paso:** [`migracion-engram-zmem.md`](migracion-engram-zmem.md)
- **Runner trazable *fail-fast*:** [`migracion-engram-zmem.sh`](migracion-engram-zmem.sh)
- **Salida del runner:** `backup/<host>-<YYYYMMDDTHHMMSSZ>/` (ignorado en `.gitignore`, permisos `0700`/`0600`, con traza completa en `migration.log`)

> **Antes de empezar en cada máquina:** cerrar OpenCode, Antigravity y cualquier instancia de `skills-memory ui` para que el backup WAL de SQLite sea consistente.

---

## 1. Migración local completa (Pasos 0–5)

Ejecuta prerrequisitos, backup WAL-safe, `engram export --all`, `engram-migrate convert` (dry-run + real), cuadre de `report.json`, revisión de `quarantine.md`, dry-run en scratch, importación real + verificación de idempotencia (`0` duplicados), `repo add` + `ingest` de `unlinked_repos` y verificación por roles (`architect`/`reviewer`/`human`/`engineer=exit 2`) y `0` prompts/`session_summary`.

```bash
./docs/runbooks/migracion-engram-zmem.sh migrate
```

- Si ocurre cualquier error, el script **frena inmediatamente** e imprime en `stderr` el paso, línea, comando, código de salida, último `stderr` y la ruta a `backup/<host>-<ts>/migration.log`.
- Si aparecen observaciones heredadas bajo `project="zitrojj"` en `quarantine.md`, aplicar el anexo al final de [`migracion-engram-zmem.md`](migracion-engram-zmem.md) antes del paso 2.

---

## 2. Exportar snapshot para sincronizar entre equipos (Paso 6 — Export)

En el equipo origen (por ejemplo `fedora-laptop` o `fedora-pc`):

```bash
./docs/runbooks/migracion-engram-zmem.sh sync-export --label fedora-laptop
```

Qué hace:
1. Exporta nodos Capa 2/3 a `backup/<host>-<ts>/snap-fedora-laptop.json`.
2. Ejecuta `engram-migrate scrub-check` (si hay hallazgos, detiene el proceso y no genera transferencia).
3. Genera `snap-fedora-laptop.sha256` y exige confirmación manual escribiendo `SUBIR`.
4. Tras confirmar, subir manualmente ambos archivos (`snap-<label>.json` y `snap-<label>.sha256`) a tu canal de nube (Google Drive, etc.).

---

## 3. Importar snapshot en el otro equipo (Paso 6 — Import y convergencia)

En el equipo destino (por ejemplo el PC, después de haber corrido el paso 1 en ese equipo):

1. Descargar `snap-fedora-laptop.json` y `snap-fedora-laptop.sha256` en una carpeta local ignorada (por ejemplo `backup/incoming/`):

```bash
mkdir -p backup/incoming && chmod 700 backup/incoming
# Copiar ambos archivos desde Drive dentro de backup/incoming/
```

2. Ejecutar la importación verificada:

```bash
./docs/runbooks/migracion-engram-zmem.sh sync-import --snap backup/incoming/snap-fedora-laptop.json
```

Qué hace:
1. Valida `sha256sum -c` contra `snap-fedora-laptop.sha256`.
2. Re-ejecuta `engram-migrate scrub-check` en destino.
3. Crea backup WAL-safe de `memory.db`, corre `--dry-run`, importa con `--on-conflict newest`, vincula `unlinked_repos` locales (`repo add` + `ingest`) y corre una segunda importación verificando idempotencia (`0` insertados/actualizados).

3. **Convergencia bidireccional:** como `--on-conflict newest` es aditivo, repetir en sentido inverso desde el PC (`sync-export --label fedora-pc` → subir a Drive → `sync-import` en el portátil) para que ambas bases converjan.

---

## 4. Paso 7 — Desinstalar y aislar Engram y Gentle AI (reversible)

> **Importante (`ISSUE-005`):** ejecutar el subcomando `cutover` **antes** de borrar el binario `~/.local/bin/engram`, ya que actualmente valida `engram` en `$PATH`. **Nunca borrar `~/.engram/engram.db`** (se conserva como archivo histórico reversible).

### 4.1 Desactivar MCPs principales (asistido)

```bash
./docs/runbooks/migracion-engram-zmem.sh cutover
```

Ejecuta `disable-engram --dry-run`, pide confirmación escribiendo `APLICAR`, aplica `disable-engram --yes` (creando backups `.bak.*` `0600`), verifica `setup-mcp --dry-run` y lista claves MCP en `opencode.json` y `mcp_config.json`.

### 4.2 Limpiar canales alternativos y plugins (si existen)

`disable-engram` solo edita `opencode.json` y `~/.gemini/config/mcp_config.json`. Respaldar en `backup/cutover-extra/` y retirar los restos alternativos que existan en la máquina:

```bash
EXTRA_BAK="backup/cutover-extra-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$EXTRA_BAK" && chmod 700 "$EXTRA_BAK"

for p in \
  "${XDG_CONFIG_HOME:-$HOME/.config}/opencode/plugins/engram.ts" \
  "${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.jsonc" \
  "$HOME/.gemini/antigravity-cli/plugins/gentle-ai-engram"; do
  if [ -e "$p" ]; then
    cp -a "$p" "$EXTRA_BAK/" && rm -rf "$p"
    echo "Movido a backup: $p"
  fi
done
```

Si existe `~/.gemini/antigravity-cli/mcp_config.json`, respaldarlo en `$EXTRA_BAK` y confirmar que no contiene entradas `engram` / `gentle-ai-engram*` (conservando `skills-memory-architect` y `skills-memory-reviewer`).

### 4.3 Retirar reglas globales de Gentle AI (evitar secuestro de prioridad)

Localizar las reglas activas excluyendo transcripciones (`brain/`):

```bash
grep -RIn --exclude-dir=brain --exclude-dir=cache --exclude-dir=logs \
  -E 'Engram Persistent Memory|Spec-Driven Development \(SDD\)|mem_save|mem_context|mem_search|gentle-ai-engram' \
  "$HOME/.gemini" "${XDG_CONFIG_HOME:-$HOME/.config}/opencode" 2>/dev/null || true
```

En los archivos detectados (típicamente `~/.gemini/GEMINI.md` y/o `~/.config/opencode/AGENTS.md`):
1. Hacer backup previo: `cp -p <archivo> "$EXTRA_BAK/"`.
2. Eliminar únicamente las secciones heredadas de Gentle AI (`## Engram Persistent Memory`, `## Spec-Driven Development (SDD) Orchestrator` y `## Skills Registry`).
3. Conservar intactas tus reglas personales (`Persona`, `Code & Documentation`, `Skills`, `Rules`, `Execution Rules`) y cualquier regla de `skills-memory`.

### 4.4 Retirar binarios de Engram / Gentle AI y reiniciar clientes

Una vez confirmada la migración y el cutover en la máquina:

```bash
rm -f "$HOME/.local/bin/engram" "$HOME/.local/bin/gentle-ai"
# Opcional: respaldar y retirar config de gentle-ai si existe
[ -d "$HOME/.gentle-ai" ] && mv "$HOME/.gentle-ai" "$EXTRA_BAK/"
```

- Conservar **`~/.engram/engram.db`** intacto como archivo histórico.
- Reiniciar **OpenCode** y **Antigravity** y verificar que solo aparecen activos `skills-memory-architect` y `skills-memory-reviewer`.
