# PDR-018 — Integración *Opt-In* `--with-remote` en `install.sh` y Función Interactiva `zpoller`

> Propuesta de Decisión de Diseño. Documento previo al ADR-018.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — `Aprobado limpio` en `.minisprints/pdr-018-review.md`; integradas observaciones `O1`–`O4`; habilita `ADR-018` y `MS1`–`MS2`)
> Fecha de propuesta: 2026-12-11
> Última iteración: 2026-12-11
> Requerimientos relacionados: [`../pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`v2.1`, `aprobado limpio`)

---

## Contexto

Cerrado el `Sprint 017` (`ADR-017`, `92c0bf2`), el repositorio ya cuenta con `remote/zpoller.sh` y su suite aislada (`20/20` en `tests/test_zpoller.sh`). Resta completar el segundo y último sprint de [`pdr-remote-ergonomia.md`](../pdr-remote-ergonomia.md) (`RF-05`, `RF-06`, `I2`, `I3`):

1. **Función de shell interactiva `zpoller`:** hoy `remote/zpoller.sh` debe invocarse por ruta; replicar el patrón ya probado en `ADR-016` (`zmem`) instalando una función interactiva en el rc detectado por `$SHELL` (`bash`/`zsh`/`fish`) apuntando a la ruta absoluta `<repo>/remote/zpoller.sh`, con limpieza idempotente al desinstalar.
2. **Integración *opt-in* no bloqueante en `install.sh` (`--with-remote` / `--with-zpoller-alias`):** validar `gh`/`gh auth` y `systemd --user` de forma *fail-fast* no bloqueante (degradando con `exit 0`), validar u ofrecer bootstrap de `remote.conf` vía `zpoller config` (`I2`), ofrecer activación opcional en prompt post-TUI canónico, y limpiar el bloque `zpoller` en `install.sh uninstall` sin borrar `remote.conf` ni units (`I3`), manteniendo intacto el flujo por defecto zero-deps (`011 RF-08`).

---

## Decisión propuesta

1. **Delegación simétrica a `ADR-016`: gestión del alias interactivo dentro de `remote/zpoller.sh`:** se añade el subcomando `zpoller alias --install | --uninstall [--shell-rc <path>] [--dry-run]` en `remote/zpoller.sh`, manteniendo `install.sh` liviano y sin duplicar lógica de rc/quoting.
   - Bloque delimitado idempotente: `# >>> skills-agents zpoller >>>` ... `# <<< skills-agents zpoller <<<`.
   - Target absoluto (`I3`): `zpoller_bin="${REPO_ROOT}/remote/zpoller.sh"` (escapando `'` como `'\''` para rutas con espacios):
     - `bash`/`zsh`: `zpoller() { '<escaped_path>' "$@" ; }`
     - `fish`: `function zpoller; '<escaped_path>' $argv; end`
   - `--uninstall` es idempotente (`exit 0` incluso si no existe el rc o el bloque) y **no** requiere `gh` ni `systemd`, **ni** borra `remote.conf` ni units de `systemd --user`.
2. **Nuevas banderas *opt-in* en `install.sh` (`RF-05`, `I2`):**
   - `--with-remote`: tras instalar skills, ejecuta `run_optional_remote_install`.
   - `--with-zpoller-alias`: requiere `--with-remote` (si se pasa solo → `[ERROR] --with-zpoller-alias requires --with-remote`, **`exit 2`**).
   - Flujo por defecto (sin `--with-remote` en modo no interactivo): 0 cambios de comportamiento, 0 dependencias de `gh`/`systemd`, 100% compatible con `011 RF-08` y los 44 tests previos de `tests/test_install.sh`.
3. **Secuencia de `run_optional_remote_install` con degradación no bloqueante (`exit 0`, `I2`, `O1`, `O2`, `O3`):**
   - **Call sites (`O1`):** invocada únicamente cuando `WITH_REMOTE == 1`, al final de `cmd_install` y antes del retorno de `--dry-run` (mismo patrón que `run_optional_memory_install`).
   - Pre-check 1: `ZPOLLER_SCRIPT="${REPO_ROOT}/remote/zpoller.sh"` existe y es ejecutable; si no → `[WARN]` en `stderr`, retorna `0`.
   - **Instalación de alias independiente de `gh` (`O2`):** si `WITH_ZPOLLER_ALIAS == 1`, invoca `"$ZPOLLER_SCRIPT" alias --install` (propagando `--dry-run`; si falla → `[WARN]`, continúa) **incluso si falta `gh`**, ya que `zpoller alias` y `zpoller config` no dependen de `gh`.
   - Pre-check 2: `command -v gh >/dev/null 2>&1` y `gh auth status >/dev/null 2>&1`; si falla → `[WARN]` explicando instalar/autenticar `gh`, retorna **`0`** (skills y alias intactos).
   - Pre-check 3 (informativo): `command -v systemctl >/dev/null 2>&1` y `systemctl --user show-environment >/dev/null 2>&1`; si falla → `[WARN]` avisando que el timer requiere `systemd --user` (pero permite continuar con `config`).
   - **Bootstrap de `remote.conf` (`I2`, `O3`):**
     - `REMOTE_CONF="${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf"`.
     - Si `REMOTE_CONF` **ya existe**: valida con `"$ZPOLLER_SCRIPT" config --validate --config "$REMOTE_CONF"` (si falla → `[WARN]` sin sobrescribir, continúa).
     - Si `REMOTE_CONF` **no existe**:
       - En `--dry-run`: imprime `[DRY-RUN] remote.conf not found; run: "$ZPOLLER_SCRIPT" config`.
       - En modo interactivo (`OPT_YES == 0 && [[ -t 0 ]] && [[ -t 1 ]]`): pregunta **una única vez** `remote.conf not found. Run guided 'zpoller config' now? [y/N]: ` (`read -r ans || ans=""`); si `y`/`Y` → ejecuta `"$ZPOLLER_SCRIPT" config` (si falla → `[WARN]`, continúa).
       - En modo no interactivo (`OPT_YES == 1` o sin TTY): **no inventa `REMOTE_REPOS`**; imprime aviso claro indicando ejecutar `"$ZPOLLER_SCRIPT" config` (o `zpoller config`) y continúa.
   - Retorna siempre **`0`** (nunca falla la instalación de skills por errores del módulo remoto opcional).
4. **Prompt post-TUI canónico y `cleanup_zpoller_alias` en `cmd_uninstall` (`I3`, `O1`, `O3`):**
   - En `main()` tras `cmd_install`, orden fijo: **1) prompt de memoria** (si `OPT_TUI == 1 && OPT_DRY_RUN == 0 && OPT_YES == 0 && WITH_MEMORY == 0`) → **2) prompt remoto** (condición independiente: `OPT_TUI == 1 && OPT_DRY_RUN == 0 && OPT_YES == 0 && WITH_REMOTE == 0`, `O1`).
   - El prompt remoto pregunta `Configure optional remote workflow (zpoller; requires gh)? [y/N]: ` (`read -r ans || ans=""`), y si acepta, pregunta si añadir la función interactiva `zpoller` al rc (`[y/N]`) y llama `run_optional_remote_install` (evitando doble pregunta sobre `zpoller config`, que solo aparece si `remote.conf` no existe, `O3`).
   - En `cmd_uninstall`: helper `cleanup_zpoller_alias` (espejo exacto de `cleanup_zmem_alias` en `ADR-016`), invocado antes del early-return *"Nothing to uninstall"*, en `--dry-run` y al final de `cmd_uninstall`; delega en `"$ZPOLLER_SCRIPT" alias --uninstall` (propagando `--dry-run`, idempotente y no bloqueante `|| [WARN]`), preservando `remote.conf` y units de `systemd --user`.

---

## Especificaciones Técnicas

### 1. Subcomando `alias` en `remote/zpoller.sh`

| Invocación | Comportamiento | Códigos de salida |
|---|---|---|
| `zpoller.sh alias --install [--shell-rc <path>] [--dry-run]` | Detecta rc por `$SHELL` (`zsh` → `${ZDOTDIR:-$HOME}/.zshrc`, `bash` → `$HOME/.bashrc`, `fish` → `${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish`; otro → imprime snippet sin tocar disco). Inserta o reemplaza de forma idempotente el bloque `# >>> skills-agents zpoller >>>` apuntando a `"${REPO_ROOT}/remote/zpoller.sh"`. | `0` éxito; `1` error E/S; `2` flags inválidos |
| `zpoller.sh alias --uninstall [--shell-rc <path>] [--dry-run]` | Remueve únicamente el bloque `# >>> skills-agents zpoller >>>` ... `# <<< skills-agents zpoller <<<` preservando el resto del rc. No-op limpio si el archivo o bloque no existen. | `0` éxito/no-op; `2` flags inválidos |

- Contradicción `--install` + `--uninstall` simultáneos o ausencia de ambos → **`exit 2`**.
- Quoting seguro idéntico a `ADR-016` (`escape_single_quotes`: `'` → `'\''`).

### 2. Flags y Comportamiento en `install.sh`

- Variables globales: `WITH_REMOTE=0`, `WITH_ZPOLLER_ALIAS=0`.
- Parser `install`: acepta `--with-remote`, `--with-zpoller-alias`; `--with-zpoller-alias` sin `--with-remote` → `exit 2`; en `status`/`doctor`/`uninstall` siguen rechazándose con `exit 2`.
- `usage()` actualizado listando `--with-remote` y `--with-zpoller-alias`.

### Gates de Validación y Dependencias

- **Cero impacto sobre `remote/lib.sh`, `remote/poller.sh`, `memory/` ni `skills/`.**
- **Cero dependencias externas nuevas en `install.sh`** (100% Bash puro zero-deps por defecto).
- **No regresión:** las 8 suites (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `test_zpoller.sh`, `memory/scripts/test_install_memory.sh`, `cd memory && go test ./... && go vet ./...`) al 100% en verde.

### Criterios de Aceptación

- [ ] `remote/zpoller.sh alias --install` / `--uninstall` gestiona de forma idempotente el bloque `zpoller` apuntando a `<repo>/remote/zpoller.sh` en `bash`, `zsh` y `fish` (incluyendo rutas con espacios y `--dry-run`) sin tocar `remote.conf` ni units; cubierto en `tests/test_zpoller.sh`.
- [ ] `./install.sh` sin `--with-remote` conserva los 44 tests previos de `tests/test_install.sh` en verde sin cambios.
- [ ] `./install.sh --all --with-remote` sin `gh` (o con `gh auth status` fallando) instala skills y degrada limpiamente con aviso en `stderr` y **`exit 0`**.
- [ ] `./install.sh --all --with-remote --with-zpoller-alias` con `MOCK_BIN` (`gh` autenticado + `systemctl` mock) valida `remote.conf` si existe (o imprime instrucción `zpoller config` en no-interactivo si falta), instala el bloque `zpoller` en `$HOME/.bashrc` y sale **`0`**.
- [ ] `./install.sh --all --with-zpoller-alias` (sin `--with-remote`) retorna **`exit 2`**.
- [ ] `./install.sh uninstall` limpia el bloque `zpoller` del rc de forma idempotente y no bloqueante sin borrar `remote.conf` ni units (`I3`).
- [ ] `README.md` documenta `--with-remote`, `--with-zpoller-alias`, el comportamiento de bootstrap/degradación y la dependencia de la ruta del repo para la función `zpoller`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Subcomando `alias` (`--install`, `--uninstall`, `--shell-rc`, `--dry-run`) en `remote/zpoller.sh` (bloque `# >>> skills-agents zpoller >>>`, ruta absoluta `<repo>/remote/zpoller.sh`, `bash`/`zsh`/`fish`, quoting espacios, idempotencia) + tests en `tests/test_zpoller.sh`. | Aprobación de `PDR-018` y apertura de `ADR-018`. |
| **MS2** | Integración *opt-in* en `install.sh` (`--with-remote`, `--with-zpoller-alias`, `run_optional_remote_install`, bootstrap/validación `remote.conf` `I2`, prompt post-TUI canónico, `cleanup_zpoller_alias` en `cmd_uninstall` `I3` y degradación `exit 0`) + tests con `MOCK_BIN` en `tests/test_install.sh` + actualización de `README.md`. | `MS1` completado y certificado en `ADR-018`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **Duplicar la lógica de edición de shell rc dentro de `install.sh`** | Rechazada | Infla `install.sh` y duplica el patrón de bloques delimitados; delegar en `remote/zpoller.sh alias` mantiene la misma simetría limpia de `ADR-016` (`install-memory.sh`). |
| **Crear `remote.conf` con valores inventados en modo no interactivo** | Rechazada (`I2`) | No se puede adivinar `REMOTE_REPOS` sin el usuario; en no-interactivo se informa el comando `zpoller config` y se sale `0`. |

---

## Consecuencias

**Positivas:**
- Paridad completa de ergonomía entre `zmem` (`--with-memory`) y `zpoller` (`--with-remote`) en `install.sh`, manteniendo 100% zero-deps por defecto.
- Limpieza automática del bloque `zpoller` al desinstalar sin riesgo de perder `remote.conf` ni tocar units de `systemd`.

**Negativas o restricciones:**
- La función `zpoller` queda ligada a la ruta absoluta del repositorio clonado (`I3`); si se mueve el clon, basta re-ejecutar `remote/zpoller.sh alias --install`.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/zpoller.sh` | Modificado (`MS1` — subcomando `alias --install/--uninstall`) |
| `tests/test_zpoller.sh` | Modificado (`MS1` — tests de `alias` en `bash`/`zsh`/`fish`, espacios, `--dry-run`, idempotencia) |
| `install.sh` | Modificado (`MS2` — `--with-remote`, `--with-zpoller-alias`, `run_optional_remote_install`, prompt post-TUI y `cleanup_zpoller_alias`) |
| `tests/test_install.sh` | Modificado (`MS2` — tests con `MOCK_BIN` de `gh`/`systemctl`, degradación `exit 0`, flags `exit 2` y `uninstall`) |
| `README.md` | Modificado (`MS2` — documentación de `--with-remote`, `--with-zpoller-alias` y `zpoller`) |
| `docs/sprints/017-remote-ergonomia/018/adr-018-install-with-remote-y-zpoller-alias.md` | Nuevo (al aprobarse este PDR) |

---

## Historial de revisión

- **2026-12-11 — `Arquitecto` (v0)**: propuesta técnica inicial a partir de `pdr-remote-ergonomia.md` (`v2.1`, `aprobado limpio`) siguiendo la simetría de `ADR-016`.
- **2026-12-11 — `Revisor Técnico` (v0)**: `Aprobado limpio` (`.minisprints/pdr-018-review.md`, sin bloqueantes). Observaciones `O1`–`O4` para `v1`/`MS2`.
- **2026-12-11 — `Arquitecto` (v1)**: integración de `O1`–`O4` (call sites de `run_optional_remote_install` y orden de prompts memoria→remoto; instalación de alias independiente de `gh`; pregunta única para `zpoller config`; criterios de tests y README). Sellado `aprobado`; se abre `ADR-018` y se emite orden `MS1`.
