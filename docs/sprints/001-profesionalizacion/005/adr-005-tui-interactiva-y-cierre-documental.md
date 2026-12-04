# ADR-005 — Interfaz TUI Interactiva (`install.sh`), Validación `< 2 min` y Cierre Documental (`README.md`)

| Campo | Valor |
|---|---|
| **ID** | ADR-005 |
| **Título** | Interfaz TUI Interactiva (`install.sh`), Validación `< 2 min` y Cierre Documental (`README.md`) |
| **Estado** | `implementado` |
| **Fecha** | 2026-11-27 |
| **PDR de origen** | [`pdr-005-tui-interactiva-y-cierre-documental.md`](pdr-005-tui-interactiva-y-cierre-documental.md), aprobado tras revisión v1 |
| **Decisiones relacionadas** | [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), sin cambios (`43` tests intactos); [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md), sin cambios (`38` tests intactos); extiende [`../004/adr-004-motor-instalador.md`](../004/adr-004-motor-instalador.md) (`install.sh` y `tests/test_install.sh`); cierra [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.3`) |

---

## 1. Contexto

Con los Sprints `001` a `004` implementados en `main` (`e0c959e`, `107/107` pruebas automatizadas en verde), el motor no interactivo de `./install.sh` se encuentra completo, pero ejecutar `./install.sh` sin banderas de selección sigue rechazando la invocación a la espera de la capa TUI interactiva, `README.md` mantiene todavía su sección manual transitoria y resta automatizar la verificación de la métrica norte (`< 2 min` desde `git clone` hasta `./install.sh`) junto con tres ajustes menores opcionales (`M1`–`M3`) anotados al cierre de `ADR-004`.

La ejecución del Sprint `005` se organiza en dos mini-sprints incrementales conforme a [`pdr-005-tui-interactiva-y-cierre-documental.md`](pdr-005-tui-interactiva-y-cierre-documental.md) (`v1`): **MS1** incorpora la TUI interactiva sin dependencias externas en `./install.sh`, absorbe `ADR-004 M1–M3` y suma pruebas sociables PTY en `./tests/test_install.sh`; **MS2** publica el `README.md` definitivo en inglés cumpliendo `T7` y añade en `./tests/test_install.sh` la verificación E2E `< 120s` sobre un *snapshot* Git del *working tree* y la prueba de consistencia `README.md` vs `./install.sh --help`.

---

## 2. Decisión

Se adopta la arquitectura sellada en [`pdr-005-tui-interactiva-y-cierre-documental.md`](pdr-005-tui-interactiva-y-cierre-documental.md) (`v1`):

1. **TUI *Inline* en Bash `5+` Puro Enrutada vía `OPT_TUI=1` y Segura Bajo `set -e` / Señales**:
   - `parse_cli_args()` activa `OPT_TUI=1` únicamente cuando `CMD == "install"` sin objetivos explícitos, sin `--dry-run` ni `--yes`, y con `[[ -t 0 && -t 1 && -n "${TERM:-}" && "${TERM}" != "dumb" ]]` (`I2`, `M1`); `main()` ejecuta primero `validate_environment_and_paths` y luego `run_interactive_tui` seguido de `cmd_install`.
   - Toda lectura de teclado (incluido `read -rsn1 -t 0.05` para distinguir `ESC` aislado de flechas ANSI) se encapsula en `read_tui_key()` bajo condicionales `if IFS= read ...; then ... fi` inmunes a `set -e` (`I1`).
   - Antes de alterar la terminal se guarda `stty -g`; `cleanup_ephemeral` en `EXIT` restaura siempre cursor (`\033[?25h`) y `stty`, mientras `handle_tui_signal` en `INT TERM HUP QUIT` limpia y retorna `exit 130` (`I3`).
2. **Representación Honesta de `hub-native`, Precarga de Estado y Confirmación Condicional de Colisiones**:
   - La Pantalla 1 muestra el Hub `~/.agents/skills` (`copy`/`dev-link`, `dry-run` `off`/`on`), lista `opencode`, `pi` y `gemini-cli` como `[auto: hub-native] (detected|not detected)` (agregando las detectadas a `OPT_TOOLS` al confirmar, `M6`) y ofrece selección multi-casilla solo sobre los `7` destinos `symlink` más directorios personalizados validados con `validate_custom_dir_path` (`M2`), precargando el estado previo cargado una sola vez (`M3`).
   - Con `dry-run: on` (`d`), `Enter` previsualiza sin mutar disco ni abrir Pantalla 2 (`M4`). Con `dry-run: off` y `OPT_FORCE == 0`, `detect_tui_collisions` presenta la Pantalla 2 `[s]/[r]/[q]` únicamente si existen colisiones reales o symlinks `hub-native` redundantes (`M-a`), sin crear jamás respaldos `.bak`.
3. **Cierre de `ADR-004 M1–M3`, `README.md` Definitivo (`T7`) y Prueba E2E `< 2 min` Sobre *Snapshot* Git**:
   - Se absorben `ADR-004 M1` (retiro de `CASE_SEQ` en `tests/test_install.sh`), `M2` (conteo de trazas inferidas en `cmd_status`) y `M3` (condición `5a` acotada a `PREV_HUB_SKILLS`).
   - **MS2** actualiza `README.md` en inglés preservando los `7` tokens de `T7` y valida el flujo E2E `< 120s` clonando un *snapshot* Git temporal del *working tree* en `/tmp` (`I4`) sobre PTY (`script -qefc`), respetando que `@Ingeniero` no edita `docs/sprints/**` (`ADR-003`).

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse `PDR-005` (`v1`). `@Revisor Técnico` anexará `## 3.1` y `## 3.2` al emitir `APROBADO para merge` en cada mini-sprint, actualizará `Estado`, `§6–10` e `Historial`, y sellará `implementado` al aprobar **MS2**.

---

## 3. Certificación incremental

### 3.1. MS1 — TUI interactiva inline, Pantalla 2 de colisiones y pruebas PTY (2026-11-27)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`install.sh` + `tests/test_install.sh`, `2` archivos modificados `0755`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente.

**Construido:**

- `install.sh` (`1913` líneas): `OPT_TUI=1` en `parse_cli_args()` cuando no hay objetivos, sin `--dry-run`/`--yes` y en TTY con `TERM` válido; `main()` valida el entorno y ejecuta `run_interactive_tui` antes de `cmd_install`. `validate_custom_dir_path()` reutilizable; `read_tui_key()` inmune a `set -e` (`-t 0.05` para ESC/flechas, `IFS=` para Espacio, `\x04`/`\x03` -> EOF -> `exit 130`); `cleanup_ephemeral` restaura cursor/`stty` en EXIT y `handle_tui_signal` cubre `INT TERM HUP QUIT` con `exit 130`; `usage()` documenta la TUI y el código `130`. Pantalla 1 inline con `[auto: hub-native] (detected|not detected)`, memoria de reinstalación (`load_tui_previous_state`, `TUI_PRELOADED`) y `detect_tui_collisions` read-only con Pantalla 2 `[s]/[r]/[q]` sin `.bak`. `cmd_install` reutiliza `PREV_*` vía guard `TUI_PRELOADED`; manifiesto corrupto + `[s]` aborta con `exit 1`. Cierra `ADR-004 M2` (issues por traza inferida) y `M3` (condición 5a acotada a `PREV_HUB_SKILLS`).
- `tests/test_install.sh` (`1016` líneas): `CASE_SEQ` retirado (`mktemp -d`), helper `run_in_pty` con `script -qefc` y `8` tests nuevos `#27..#34` (status M2/M3, guards de TUI, fast-path Enter, navegación/modo/memoria/0 symlinks, custom-dir inline, dry-run, colisiones `[s]/[r]/[q]` y cancelación `q`/ESC/EOF/SIGINT).

**Ajustes incorporados durante la revisión:**

- `A1`–`A3`, `A5`, `A6`: cobertura de `Space`/`1`-`7`, `script -qefc`, `handle_tui_signal`, guard `TUI_PRELOADED` y aborto `exit 1` con corrupto + `[s]`.

**Verificación determinista:**

- `bash -n` `5/5` scripts OK; `./tests/validate_skills.sh` `3` paquetes; `./tests/test_validate_skills.sh` `43/43`; `./tests/test_triad_skills.sh` `38/38`; `./tests/test_install.sh` `34/34`; corridas desde raíz y `/tmp` con `exit 0`; `0` `CASE_SEQ`.
- Índice: `2` archivos modificados exactos, `worktree == index`, `0` untracked no ignorados, `.minisprints/` ignorado.

**Estado tras MS1:** TUI interactiva y cierre de `ADR-004 M1–M3` operativos; `README.md` definitivo y E2E `< 120s` quedan para MS2.

### 3.2. MS2 — README definitivo en inglés, E2E `< 2 min` y cierre del Sprint 005 (2026-11-27)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS2 (`README.md` + `tests/test_install.sh`, `2` archivos modificados). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente.

**Construido:**

- `README.md`: documentación definitiva en inglés con resumen, Quick Start (< 2 min), Product Posture & Support, Available Skills (`v4.0`/`v4.0`/`v2.0`), Installer Usage & Tool Matrix (Hub/manifiesto, controles TUI, subcomandos/banderas/exit codes `0`/`1`/`2`/`130`, matriz de los `10` slugs `symlink`/`hub-native`, colisiones GNU Stow, preservación de `.git` y `uninstall` cero-rastros), Repository Layout, Validation (las `4` suites) y License. Elimina `Manual Installation (Interim)`, `Until the interactive`, `cp -r skills/*` y `Sprints 004`, preservando los `7` tokens de `T7`.
- `tests/test_install.sh`: `#35` E2E sobre un snapshot Git del working tree (`git init`/`add`/`commit` aislado con `commit.gpgsign=false`, `git clone`, `cd` + `./install.sh` en PTY, `status`, `< 120s` como flujo) y `#36` consistencia README vs `--help` (subcomandos, `8` banderas, `10` slugs extraídos entre `Supported tools:` y `Exit codes:`, `130`, `~/.agents/skills`, `.skills-agents.json`, `4` scripts); `36/36`.

**Ajustes incorporados durante la revisión:**

- `A1`–`A4`: `work_clone` con `mktemp -d`, `cd` + `./install.sh` en PTY, extracción `awk` de slugs, y `< 120s` documentado como flujo.

**Verificación determinista:**

- `bash -n` `5/5` scripts OK; `./tests/validate_skills.sh` `3` paquetes; `./tests/test_validate_skills.sh` `43/43`; `./tests/test_triad_skills.sh` `38/38` (`T7` intacto); `./tests/test_install.sh` `36/36`; corridas desde raíz y `/tmp` con `exit 0`; `0` `CASE_SEQ`.
- Índice: `2` archivos modificados exactos, `worktree == index`, `0` untracked no ignorados, `.minisprints/` ignorado.

**Estado tras MS2:** Sprint `005` cerrado; `ADR-005` sellado en `implementado`. El cierre documental del contrato funcional (`docs/sprints/pdr-profesionalizacion-repo.md`) queda a cargo de `@Arquitecto`.

---

## 4. Motivo y alternativas descartadas

- **TUI en Bash `5+` con `read_tui_key` y redibujo *inline* frente a `gum`/`fzf`/`whiptail` o *alternate screen***: garantiza cero paquetes externos en Linux/Fedora limpia y conserva el resumen visual en el historial de la terminal y en capturas PTY.
- **Enrutamiento `OPT_TUI=1` posterior a `validate_environment_and_paths` y guardas `if IFS= read ...` frente a lectura directa en `parse_cli_args`**: asegura disponibilidad de variables canónicas bajo `set -u` (`I2`) y evita abortos espurios por *timeout* bajo `set -e` (`I1`).
- **Indicador `[auto: hub-native]` frente a casillas desmarcables en `opencode`/`pi`/`gemini-cli`**: evita fingir que se puede desactivar la lectura nativa del Hub mientras mantiene la auditoría de duplicados en `cmd_install`.
- **Snapshot Git temporal del *working tree* en `/tmp` para el E2E pre-commit frente a `git clone "$REPO_ROOT"`**: permite medir y verificar los cambios reales de **MS2** antes de ejecutar `git commit` (`I4`).

---

## 5. Consecuencias

**Positivas:**
- La experiencia interactiva `./install.sh` completa la instalación en una máquina limpia con una sola pulsación `Enter` en pocos segundos (`<< 2 min`), recordando elecciones previas en reinstalaciones y pidiendo autorización expresa solo ante colisiones reales.
- El repositorio alcanza su estado final publicable con documentación definitiva en inglés y suite automatizada integral sobre CLI + PTY.

**Restricciones y riesgos:**
- Las pruebas PTY requieren `/usr/bin/script` (`util-linux`, estándar en sistemas Linux/Fedora).
- Tras sellarse `ADR-005` en `implementado`, restará un último commit corto documental de `@Arquitecto` para tildar los criterios cumplidos en `docs/sprints/pdr-profesionalizacion-repo.md`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/005/pdr-005-tui-interactiva-y-cierre-documental.md` | Aprobado y sellado (`v1`) en preparación del sprint |
| `docs/sprints/005/adr-005-tui-interactiva-y-cierre-documental.md` | Actualizado: `## 3.1` (MS1) y `## 3.2` (MS2) certificados; `Estado: implementado` |
| `install.sh` | Implementado completo en **MS1**; sin cambios en **MS2** |
| `tests/test_install.sh` | Implementado completo: `34` de **MS1** + `2` de **MS2** (E2E/README) = `36/36` |
| `README.md` | Actualizado en **MS2**: documentación definitiva en inglés preservando `T7` |

---

## 7. Criterio de implementación completa

- [x] **MS1**: TUI interactiva en `./install.sh` (`OPT_TUI=1`, `read_tui_key` inmune a `set -e`, `validate_custom_dir_path`, `run_interactive_tui`, `detect_tui_collisions` *read-only*, restauración `stty`/cursor + `exit 130` en señales, `usage()` actualizado y mejoras `ADR-004 M2–M3`) junto con retiro de `CASE_SEQ` (`ADR-004 M1`) y pruebas sociables PTY en `./tests/test_install.sh`, auditados con `APROBADO para merge`.
- [x] **MS2**: `README.md` definitivo en inglés (sin sección manual interina y conservando los `7` tokens `T7`) y pruebas sociables finales en `./tests/test_install.sh` (E2E `< 120s` con `git clone` de *snapshot* del *working tree* en PTY + consistencia `README.md` vs `--help`), auditados con `APROBADO para merge`.
- [x] Verificación final en verde de `./tests/validate_skills.sh` (`3` paquetes), `./tests/test_validate_skills.sh` (`43/43`), `./tests/test_triad_skills.sh` (`38/38`) y `./tests/test_install.sh` (`36/36` desde la raíz y desde `/tmp`, más `bash -n`) para sellar `ADR-005` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | TUI interactiva sin dependencias en `./install.sh`, mejoras `ADR-004 M1–M3` y pruebas sociables PTY en `./tests/test_install.sh` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| **MS2** | `README.md` definitivo en inglés (`T7`) + pruebas sociables E2E `< 120s` sobre *snapshot* Git y consistencia documental en `./tests/test_install.sh` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2`; `ADR-005` sellado `implementado` |

---

## 9. Features resueltos en este incremento

**MS1 (registrado):**

- TUI interactiva inline en Bash `5+` puro (`OPT_TUI=1`, `read_tui_key` inmune a `set -e`, restauración `stty`/cursor y `exit 130` en señales) con Pantalla 1 (`[auto: hub-native]`, memoria de reinstalación) y Pantalla 2 condicional `[s]/[r]/[q]` sin `.bak`.
- `validate_custom_dir_path` reutilizable, `usage()` con TUI y código `130`, guard `TUI_PRELOADED` en `cmd_install` y aborto `exit 1` con manifiesto corrupto + `[s]`.
- Cierre de `ADR-004 M1` (`CASE_SEQ`), `M2` (conteo de trazas inferidas) y `M3` (condición 5a); suite PTY con `script -qefc` (`34/34`).

**MS2 (registrado):**

- `README.md` definitivo en inglés (Quick Start < 2 min, TUI, CLI con exit codes `0`/`1`/`2`/`130`, matriz de `10` herramientas, colisiones GNU Stow, preservación de `.git` y `uninstall` cero-rastros) sin notas interinas y preservando `T7`.
- Suite final `36/36` con E2E `< 120s` sobre snapshot Git del working tree y consistencia `README.md` vs `--help`.

---

## 10. Fuera del incremento actual

- Sincronización de cierre del contrato funcional `docs/sprints/pdr-profesionalizacion-repo.md` por `@Arquitecto` una vez sellado `ADR-005`.

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización de `ADR-005` en estado `en implementación — borrador incremental; pendiente de MS1` tras resolver `I1`–`I4` y `M1`–`M6` en `PDR-005` (`v1`, sellado en `aprobado`).
- [2026-11-27] `Revisor Técnico`: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`install.sh` + `tests/test_install.sh`, `2` archivos modificados, `43/43`, `38/38`, `34/34` desde raíz y `/tmp`, `0` `CASE_SEQ`). `A1`–`A3`, `A5` y `A6` registrados; observaciones menores `M1`–`M5` anotadas como no bloqueantes en el diff review local. `Estado` actualizado a `en implementación — MS1 registrado; pendiente de MS2`.
- [2026-11-27] `Revisor Técnico`: certificación `## 3.2` de **MS2** y sellado de `ADR-005` en `implementado` tras `APROBADO para merge` del `git diff --cached` (`README.md` + `tests/test_install.sh`, `2` archivos modificados, `43/43`, `38/38`, `36/36` desde raíz y `/tmp`, `T7` intacto). `A1`–`A4` registrados; observaciones menores `M1`–`M4` anotadas como no bloqueantes en el diff review local.

---

<!-- Bloque opcional post-cierre (uso exclusivo de @Arquitecto o Humano sin alterar ## 3.1..3.N;
     puede precisar matices o corregir/revertir un Estado 'implementado' prematuro):
## Addendum Arquitectónico

- [[YYYY-MM-DD]] `Arquitecto`: [Matiz arquitectónico o corrección de estado posterior al cierre.]
-->

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*
