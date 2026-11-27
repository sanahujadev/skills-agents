# ADR-005 — Interfaz TUI Interactiva (`install.sh`), Validación `< 2 min` y Cierre Documental (`README.md`)

| Campo | Valor |
|---|---|
| **ID** | ADR-005 |
| **Título** | Interfaz TUI Interactiva (`install.sh`), Validación `< 2 min` y Cierre Documental (`README.md`) |
| **Estado** | `en implementación — borrador incremental; pendiente de MS1` |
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

<!-- Secciones ## 3.1 y ## 3.2 reservadas para certificación incremental por @Revisor Técnico tras aprobar MS1 y MS2 -->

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
| `docs/sprints/005/adr-005-tui-interactiva-y-cierre-documental.md` | Inicializado en preparación; se completará incrementalmente en **MS1** y **MS2** |
| `install.sh` | Pendiente (**MS1**: TUI interactiva, confirmación de colisiones, manejo `stty`/señales, `usage()` y mejoras `ADR-004 M2–M3`) |
| `tests/test_install.sh` | Pendiente (**MS1**: `ADR-004 M1` y pruebas PTY de TUI; **MS2**: E2E `< 120s` sobre *snapshot* Git y consistencia `README.md` vs `--help`) |
| `README.md` | Pendiente (**MS2**: documentación definitiva en inglés preservando los `7` tokens de `T7`) |

---

## 7. Criterio de implementación completa

- [ ] **MS1**: TUI interactiva en `./install.sh` (`OPT_TUI=1`, `read_tui_key` inmune a `set -e`, `validate_custom_dir_path`, `run_interactive_tui`, `detect_tui_collisions` *read-only*, restauración `stty`/cursor + `exit 130` en señales, `usage()` actualizado y mejoras `ADR-004 M2–M3`) junto con retiro de `CASE_SEQ` (`ADR-004 M1`) y pruebas sociables PTY en `./tests/test_install.sh`, auditados con `APROBADO para merge`.
- [ ] **MS2**: `README.md` definitivo en inglés (sin sección manual interina y conservando los `7` tokens `T7`) y pruebas sociables finales en `./tests/test_install.sh` (E2E `< 120s` con `git clone` de *snapshot* del *working tree* en PTY + consistencia `README.md` vs `--help`), auditados con `APROBADO para merge`.
- [ ] Verificación final en verde de `./tests/validate_skills.sh` (`3` paquetes), `./tests/test_validate_skills.sh` (`43/43`), `./tests/test_triad_skills.sh` (`38/38`) y `./tests/test_install.sh` (todos los casos CLI + PTY + E2E desde la raíz y desde `/tmp`, más `bash -n`) para sellar `ADR-005` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | TUI interactiva sin dependencias en `./install.sh`, mejoras `ADR-004 M1–M3` y pruebas sociables PTY en `./tests/test_install.sh` | Pendiente de implementación y registro |
| **MS2** | `README.md` definitivo en inglés (`T7`) + pruebas sociables E2E `< 120s` sobre *snapshot* Git y consistencia documental en `./tests/test_install.sh` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de implementación: se registrará al certificar **MS1** y **MS2**.)*

---

## 10. Fuera del incremento actual

- Implementación en código y documentación de **MS1** y **MS2** (pendiente de ejecución en este sprint).
- Sincronización de cierre del contrato funcional `docs/sprints/pdr-profesionalizacion-repo.md` por `@Arquitecto` una vez sellado `ADR-005`.

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización de `ADR-005` en estado `en implementación — borrador incremental; pendiente de MS1` tras resolver `I1`–`I4` y `M1`–`M6` en `PDR-005` (`v1`, sellado en `aprobado`).

---

<!-- Bloque opcional post-cierre (uso exclusivo de @Arquitecto o Humano sin alterar ## 3.1..3.N;
     puede precisar matices o corregir/revertir un Estado 'implementado' prematuro):
## Addendum Arquitectónico

- [[YYYY-MM-DD]] `Arquitecto`: [Matiz arquitectónico o corrección de estado posterior al cierre.]
-->

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*
