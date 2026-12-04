# ADR-004 — Motor del Instalador Multi-Herramienta (`install.sh`), Manifiesto Mínimo y Diagnóstico

| Campo | Valor |
|---|---|
| **ID** | ADR-004 |
| **Título** | Motor del Instalador Multi-Herramienta (`install.sh`), Manifiesto Mínimo y Diagnóstico |
| **Estado** | `implementado` |
| **Fecha** | 2026-11-27 |
| **PDR de origen** | [`pdr-004-motor-instalador.md`](pdr-004-motor-instalador.md), aprobado tras revisión v1 (`Aprobado limpio`) |
| **Decisiones relacionadas** | [`../001/adr-001-cimientos-portabilidad.md`](../001/adr-001-cimientos-portabilidad.md), sin cambios (`validate_skills.sh` y `43` tests intactos); [`../003/adr-003-gobernanza-flujo-triada.md`](../003/adr-003-gobernanza-flujo-triada.md), sin cambios (`14` archivos de tríada y `38` tests intactos); guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md) (`v3.3`) |

---

## 1. Contexto

Con los Sprints `001` a `003` implementados y cerrados en `main` (`b07fc7e`), los tres paquetes de skills (`arquitecto-sprint` `v4.0`, `arquitecto-revisor` `v4.0` e `ingeniero-sprint` `v2.0`) son 100 % portables y cuentan con `81` pruebas automatizadas (`43` estructurales + `38` de contratos de tríada). No obstante, la distribución local hacia `~/.agents/skills/` y las superficies de agentes continúa siendo manual, sin reconciliación declarativa ante renombres, sin diagnóstico de enlaces rotos ni desinstalación verificada con cero rastros.

Previo a sellar [`pdr-004-motor-instalador.md`](pdr-004-motor-instalador.md) (`v1`), se resolvieron con evidencia reproducible en Fedora Workstation 41 los tres gates obligatorios del contrato funcional: (1) confirmación de lectura global nativa de `~/.agents/skills/` en `OpenCode`, `Pi` (`0.72.1`) y `Gemini CLI` (`0.42.0`) frente a herramientas que requieren enlace simbólico dedicado; (2) verificación de la subruta `~/.pi/agent/skills` y del comando `gentle-ai skill-registry refresh --force` ejecutado desde `$HOME/.agents`; y (3) preservación estricta de `~/.agents/skills/.git`, archivos ocultos ajenos y skills de terceros (`graphify`). La construcción se divide en dos mini-sprints incrementales (**MS1**: motor de instalación, manifiesto estricto, colisiones y bloque inicial de pruebas; **MS2**: `status`/`doctor`, `uninstall` cero-rastros, inferencia completa y cierre integral de `tests/test_install.sh`), reservando la TUI interactiva y el `README.md` definitivo para el Sprint `005`.

---

## 2. Decisión

Se adopta íntegramente la arquitectura aprobada en [`pdr-004-motor-instalador.md`](pdr-004-motor-instalador.md) (`v1`):

1. **Motor CLI Modular en Bash `5+` sin Dependencias Externas (`./install.sh`)**:
   - Script ejecutable en inglés usando únicamente Bash `5+` y utilidades estándar POSIX/GNU (`awk`, `sed`, `grep`, `find`, `realpath`, `diff`, `mktemp`, `cp`, `ln`, `mv`, `rm`, `rmdir`), sin `sudo`, sin red/`git pull` y sin requerir `jq` ni `python3`.
   - Resolución prioritaria de `--help` antes de validar `$HOME`/SO (`M1`), validación de fronteras en `--custom-dir` rechazando rutas dentro o ancestros de `<repo>` y ancestros/descendientes de `~/.agents` (`I1`, `M-d`), y previsualización por defecto de `--all` al ejecutar `./install.sh --dry-run` sin objetivos explícitos (`I6`).
2. **Materialización Atómica en el Hub (`~/.agents/skills/<slug>`) y Matriz `symlink` vs `hub-native`**:
   - Paquete completo e indivisible descubierto dinámicamente desde `<repo>/skills/<slug>/SKILL.md`, materializado en modo `copy` (por defecto, mediante directorio temporal hermano `.staging-<slug>.XXXXXX` + `mv` y declarando descartables las copias poseídas con nota `[UPDATE]` ante divergencias tras `git pull`) o `--dev-link` (enlace vivo a `<repo>/skills/<slug>`).
   - Estrategia `hub-native` para `opencode`, `pi` y `gemini-cli` (cero creación de `<tool_skills_dir>` ni enlaces redundantes, mensaje `[INFO] <tool>: hub-native`, y poda automática bajo `--force` únicamente de symlinks rotos o cuyo `realpath` apunte a `$HUB_DIR/<slug>` o `$REPO_ROOT/skills/<slug>`) y estrategia `symlink` para `antigravity-app`, `antigravity-ide`, `agy`, `claude-code`, `codex`, `cursor`, `windsurf` y `--custom-dir`.
3. **Manifiesto Estricto (`.skills-agents.json`), Colisiones GNU Stow e Inferencia Conservadora**:
   - Escritura atómica en el mismo directorio (`.skills-agents.json.tmp.XXXXXX` + `mv -f`) con escapado RFC 8259 (`\`/`"`) y parser `awk` de gramática estricta de 6 claves (`schema`, `hub_mode`, `hub_skills`, `tool_links`, `created_dirs`, `created_files`), preservando el invariante `∀ link ∈ tool_links : basename(link) ∈ hub_skills`.
   - Política `skip + warn` (`exit 0`, cero `.bak`) ante colisiones no gestionadas y reemplazo/adopción directa solo bajo `--force`, manteniendo 100 % intocables `.git/`, `.gitignore`, `.atl/` preexistentes y skills de terceros (`graphify/`), mientras `trap` y el barrido propio gobiernan `.staging-*` y `.skills-agents.json.tmp.*`.
   - *Fallback* por inferencia ante ausencia manual de `.skills-agents.json` apoyado en `realpath` y `diff -rq == 0`.
4. **Diagnóstico `status`/`doctor`, `uninstall` Cero-Rastros y Suite Hermética (`./tests/test_install.sh`)**:
   - `status` / `doctor` estrictamente *read-only* (`0` escrituras) verificando las 7 condiciones de salud del contrato funcional.
   - `uninstall` no interactivo retirando `tool_links` (solo si son symlinks), `hub_skills` propias, temporales propios, manifiesto y `created_files`/`created_dirs` vacíos (`rmdir`), sincronizando o limpiando `.atl/skill-registry.md` según su origen.
   - Suite `./tests/test_install.sh` con `$HOME` y repositorios *fixture* efímeros en `/tmp`, `PATH="$MOCK_BIN:/usr/bin:/bin"` hermético con stubs para las 3 ramas de `gentle-ai` y tests sociables con comentarios **`GIVEN / WHEN / THEN / WHY`**.

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse `PDR-004` (`v1`). `@Revisor Técnico` anexará `## 3.1` y `## 3.2` al emitir `APROBADO para merge` en cada mini-sprint, actualizará `Estado`, `§6–10` e `Historial`, y sellará `implementado` al aprobar **MS2**.

---

## 3. Certificación incremental

### 3.1. MS1 — Núcleo de materialización, manifiesto estricto, colisiones e inferencia (2026-11-27)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (2 archivos nuevos `0755`, `1509` líneas). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (el Revisor no ejecuta suites).

**Construido:**

- `install.sh` (`1003` líneas, `0755`, inglés): motor CLI modular con `--help` prioritario; preflight Linux/Bash `5+` y fronteras de `$HOME`/`--custom-dir` (incluye ancestros de `<repo>` y ancestros/descendientes de `~/.agents`); parser CLI (`--all`, `--tools`, `--custom-dir`, `--dev-link`, `--force`, `--dry-run`, `--yes`, `-h/--help`) con `--dry-run` sin destino previsualizando `--all`; serializador y parser `awk` de gramática estricta de 6 claves con escapado RFC 8259; catálogo de 10 herramientas `symlink`/`hub-native`; materialización atómica `copy` (`.staging-*` + `mv -T`) y `--dev-link`; poda declarativa; colisiones `skip + warn`/`--force` preservando `.git`, `.gitignore`, `.atl` y terceros; poda `--force` de symlinks redundantes/rotos en `hub-native`; inferencia conservadora (`realpath`/`diff -rq`); `trap` de temporales propios; *hook* no fatal de `gentle-ai`; `status`/`doctor`/`uninstall` con stub `exit 2` reservado a MS2.
- `tests/test_install.sh` (`506` líneas, `0755`, inglés): suite aislada `cwd`-independent con `$HOME` efímero, `PATH="$MOCK_BIN:/usr/bin:/bin"` y stubs de `gentle-ai`; `16` tests sociables `GIVEN / WHEN / THEN / WHY` (catálogo, transiciones `copy <-> --dev-link`, actualización de copia poseída, poda por renombre/cambio de herramienta, colisiones, `--force` preservando `.git`/terceros, poda `hub-native`, JSON/escapado, inferencia `copy` y `--dev-link`, temporales huérfanos y 3 ramas del *hook*).

**Ajustes incorporados durante la revisión:**

- `C1` (corregido, bloqueante): `resolve_symlink_target` resolvía el componente final vía `realpath -m`; en `--dev-link` el Hub es un symlink al repo, por lo que la inferencia de `tool_links` y el *fast-path* de enlace fallaban. Se canonicalizan ambos lados con `realpath -m` en `install.sh:658` y `:906`, y se añadió cobertura de regresión `--dev-link` + manifiesto borrado en `test_inference_on_install_when_manifest_deleted`.
- `M-a`/`M-b`/`M-c`/`M-d`: poda `hub-native` limitada a symlinks rotos o resueltos a `$HUB_DIR/<slug>`/`$REPO_ROOT/skills/<slug>`; repo *fixture* en `/tmp` para descubrimiento sin skills válidas; `[INFO] <tool>: hub-native`; rechazo simétrico de ancestros de `$REPO_ROOT` en `--custom-dir`.

**Verificación determinista:**

- `bash -n` `5/5` scripts OK; `./tests/validate_skills.sh` `3` paquetes; `./tests/test_validate_skills.sh` `43/43`; `./tests/test_triad_skills.sh` `38/38`; `./tests/test_install.sh` `16/16`; corridas desde la raíz y desde `/tmp` con `exit 0`.
- Índice: `2` archivos nuevos exactos, `worktree == index`, `0` untracked no ignorados, `.minisprints/` ignorado.

**Estado tras MS1:** `install.sh` y `tests/test_install.sh` implementados para el alcance MS1; `status`/`doctor`/`uninstall` permanecen como stubs `exit 2` hasta MS2.

### 3.2. MS2 — Diagnóstico `status`/`doctor`, `uninstall` cero-rastros, inferencia completa y cierre de suite (2026-11-27)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS2 (`install.sh` + `tests/test_install.sh`, `2` archivos modificados `0755`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente.

**Construido:**

- `install.sh` (`1487` líneas): `usage()` sin leyendas provisionales y con exit codes definitivos; validación estricta por subcomando (`status`/`doctor` rechazan toda bandera/argumento; `uninstall` acepta solo `--dry-run`/`--force`/`--yes`); helper `is_hub_skill_symlink()` con canonicalización simétrica; `cmd_status()` 100 % read-only sobre las 7 condiciones (Hub/manifiesto, temporales huérfanos, salud de skills en copy/dev-link, huérfanos del manifiesto, colisiones/duplicados `hub-native`, herramientas `symlink` sin enlace y preservación de `.git`/terceros) con salida `[OK]`/`[INFO]`/`[ISSUE]` y `exit 0/1`; `cmd_uninstall()` no interactivo con cero rastros (retiro de `tool_links`, `hub_skills`, manifiesto, `created_files` y `rmdir` inverso por longitud de `created_dirs`), preservación de `.git`/terceros y protección de entradas reemplazadas por no-symlink; inferencia completa sin manifiesto con protección de copias divergentes hasta `--force`; *hook* de `gentle-ai` no fatal; enrutamiento `status|doctor -> cmd_status` y `uninstall -> cmd_uninstall` en `main()`.
- `tests/test_install.sh` (`796` líneas): test `#3` renombrado a `test_invalid_cli_flags_tools_and_subcommand_guards`; aislamiento por `mktemp -d` en `setup_case_env`/`clone_repo_fixture` y ejecución de cada caso en subshell con `set -e`; `10` tests nuevos `#17..#26` (status/doctor idénticos y sanos, read-only estricto, stale/broken/orphan/colisión, duplicados `hub-native` y remediación `--force`, cero rastros con/sin `gentle-ai`, preservación de `.git`/terceros y refresco `.atl`, `--dry-run`/protección no-symlink, inferencia status/uninstall, copia divergente hasta `--force`, manifiesto corrupto hasta `--force`).

**Ajustes incorporados durante la revisión:**

- `I1`/`G5`: condiciones 3/4 solo con manifiesto válido; sin manifiesto no se emiten falsos "Unmanaged collision in Hub".
- `G1`–`G4`/`G6`: expansión segura de arreglos, inferencia best-effort documentada, `--custom-dir` bajo `$CASE_HOME`, `windsurf` determinístico y total de `26` tests.

**Verificación determinista:**

- `bash -n` `5/5` scripts OK; `./tests/validate_skills.sh` `3` paquetes; `./tests/test_validate_skills.sh` `43/43`; `./tests/test_triad_skills.sh` `38/38`; `./tests/test_install.sh` `26/26`; corridas desde la raíz y desde `/tmp` con `exit 0`.
- Índice: `2` archivos modificados exactos, `worktree == index`, `0` untracked no ignorados, `.minisprints/` ignorado.

**Estado tras MS2:** superficie CLI no interactiva 100 % operativa; `ADR-004` sellado en `implementado`.

---

## 4. Motivo y alternativas descartadas

- **Estrategia estática `hub-native` respaldada en evidencia local NVM frente a `symlink` universal o sonda dinámica `auto`**: los paquetes instalados en Fedora 41 (`@mariozechner/pi-coding-agent` `0.72.1` y `@google/gemini-cli` `0.42.0`) confirman soporte nativo global de `~/.agents/skills/`; evitar enlaces redundantes previene colisiones y escaneos cruzados sin complejizar el motor con sondas en tiempo de ejecución.
- **Copias poseídas descartables (`[UPDATE]`) frente a bloqueo sin `--force` ante `diff -rq != 0`**: al no guardar hashes ni versiones en `.skills-agents.json`, bloquear divergencias en entradas ya poseídas rompería `git pull && ./install.sh --all`; restringir `skip + warn` a entradas no poseídas preserva la actualización idempotente y protege activos ajenos.
- **Serializador/parser JSON canónico en `awk`/Bash frente a `jq` o `python3`**: elimina dependencias externas en entornos Linux mínimos garantizando integridad mediante rechazo de caracteres de control, escapado `\`/`"` y gramática estricta de 6 claves.
- **Ejecución de `gentle-ai skill-registry refresh --force` en `$HOME/.agents` y `PATH` saneado en tests**: evita ensuciar `<repo>/.atl/` y desacopla `tests/test_install.sh` del binario y estado real del host mediante stubs deterministas.
- **Partición en 2 mini-sprints (`MS1` motor/manifiesto/colisiones; `MS2` `status`/`doctor` + `uninstall` + inferencia completa)**: mantiene revisiones estáticas acotadas y commits atómicos en verde.

---

## 5. Consecuencias

**Positivas:**
- Instalación, actualización, poda y desinstalación deterministas en Linux/Fedora sin permisos de superusuario ni dependencias externas, respetando repositorios Git propios (`~/.agents/skills/.git`) y skills de terceros (`graphify`).
- Remediación limpia bajo `--force` de enlaces heredados redundantes en herramientas `hub-native` (como `~/.gemini/skills/arquitecto-revisor`) sin poner en riesgo directorios reales del usuario.
- Este Sprint `004` valida en producción real (*dogfooding*) el nuevo protocolo `ADR-003` donde `@Revisor Técnico` certifica directamente `## 3.1` y `## 3.2` en este documento al aprobar cada diff.

**Restricciones y riesgos:**
- Durante el Sprint `004`, invocar `./install.sh` en modo mutador sin `--all`, `--tools`, `--custom-dir`, `status`/`doctor` o `uninstall` devuelve `exit 2` hasta incorporar la TUI interactiva en el Sprint `005` (`./install.sh --dry-run` sí previsualiza `--all` por defecto).
- En ausencia manual de `.skills-agents.json`, `uninstall` infiere como propios los symlinks en rutas `symlink` del catálogo que apunten a `~/.agents/skills/<slug>` (`M-f`).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `docs/sprints/004/pdr-004-motor-instalador.md` | Aprobado y sellado (`v1`) en preparación del sprint |
| `docs/sprints/004/adr-004-motor-instalador.md` | Actualizado incrementalmente: `## 3.1` (MS1) y `## 3.2` (MS2) certificados; `Estado: implementado` |
| `install.sh` | Implementado completo: **MS1** (motor, manifiesto, poda, colisiones, inferencia, `--dry-run`, *hook*) y **MS2** (`status`/`doctor`, `uninstall`, inferencia completa) |
| `tests/test_install.sh` | Implementado completo: `16` tests de **MS1** + `10` de **MS2** (`26/26`) |

---

## 7. Criterio de implementación completa

- [x] **MS1**: `./install.sh` (preflight, `--help` prioritario, fronteras de `$HOME`/`--custom-dir`, `--dry-run` por defecto sobre `--all`, manifiesto JSON estricto en Bash/`awk`, materialización atómica `copy`/`--dev-link` con `.staging-*` + `trap`, matriz `symlink` vs `hub-native` con poda `--force` de symlinks redundantes, poda declarativa, `skip + warn`/`--force` protegiendo `.git` y terceros, inferencia en `install` y *hook* de `gentle-ai`) y bloque inicial de `./tests/test_install.sh` implementados y auditados con `APROBADO para merge`.
- [x] **MS2**: `status`/`doctor` (`0` escrituras, 7 condiciones de salud), `uninstall` no interactivo con cero rastros del instalador e inferencia completa en `status`/`uninstall` implementados junto al cierre de `./tests/test_install.sh` y auditados con `APROBADO para merge`.
- [x] Verificación en verde de `./tests/validate_skills.sh`, `./tests/test_validate_skills.sh` (`43/43`), `./tests/test_triad_skills.sh` (`38/38`) y `./tests/test_install.sh` (`26/26`, desde la raíz y desde `/tmp`, más `bash -n install.sh tests/test_install.sh`) para sellar `ADR-004` en `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| **MS1** | Motor de instalación en `./install.sh` (`copy`/`--dev-link`, manifiesto estricto, matriz `symlink`/`hub-native`, poda, colisiones GNU Stow, `--dry-run`, *hook* `gentle-ai`) + bloque inicial de `./tests/test_install.sh` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| **MS2** | Diagnóstico `status`/`doctor` *read-only*, `uninstall` cero-rastros, inferencia completa ante manifiesto ausente y cierre integral de `./tests/test_install.sh` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2`; `ADR-004` sellado `implementado` |

---

## 9. Features resueltos en este incremento

**MS1 (registrado):**

- Motor CLI no interactivo `./install.sh` en inglés con `--help` prioritario, preflight Linux/Bash `5+`, fronteras de `$HOME`/`--custom-dir`, catálogo `symlink`/`hub-native` y `--dry-run` sobre `--all` por defecto.
- Manifiesto `.skills-agents.json` de 6 claves con escritura atómica, escapado RFC 8259 y parser `awk` estricto; inferencia conservadora ante ausencia/corrupción (incluyendo `--dev-link`).
- Materialización `copy`/`--dev-link` atómica sin enlaces anidados, poda declarativa por renombre/baja y colisiones GNU Stow `skip + warn`/`--force` sin `.bak`, preservando `.git`/terceros y podando symlinks redundantes `hub-native` bajo `--force`.
- *Hook* no fatal de `gentle-ai`, gobierno de temporales propios y suite aislada `tests/test_install.sh` (`16` tests sociables `PATH` hermético).

**MS2 (registrado):**

- `status`/`doctor` como alias idéntico, 100 % read-only sobre las 7 condiciones de salud con salida `[OK]`/`[INFO]`/`[ISSUE]` y `exit 0/1`.
- `uninstall` no interactivo con cero rastros (links, Hub skills, manifiesto, `created_files` y `rmdir` inverso por longitud), preservación de `.git`/terceros/.atl preexistente y protección de entradas no-symlink.
- Inferencia completa en `status`/`uninstall` sin manifiesto, con protección de copias divergentes hasta `--force`, y suite final `26/26` con aislamiento por subshell.

---

## 10. Fuera del incremento actual

- Interfaz TUI interactiva sobre `./install.sh`, validación integral `< 2 min` en Fedora y actualización final en inglés de `README.md` (reservados para el Sprint `005`).

---

## Historial

- [2026-11-27] `Arquitecto`: inicialización de `ADR-004` en estado `en implementación — borrador incremental; pendiente de MS1` tras obtener dictamen `Aprobado limpio` sobre `PDR-004` (`v1`, sellado en `aprobado` incorporando precisiones no bloqueantes `M-a`–`M-d` y `M-f`).
- [2026-11-27] `Revisor Técnico`: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`install.sh` + `tests/test_install.sh`, `2` archivos nuevos `0755`, `43/43`, `38/38`, `16/16` desde raíz y `/tmp`). `C1` corregido (canonicalización simétrica de symlinks en inferencia y *fast-path* de `--dev-link`) y `M-a`–`M-d` registrados. `Estado` actualizado a `en implementación — MS1 registrado; pendiente de MS2`.
- [2026-11-27] `Revisor Técnico`: certificación `## 3.2` de **MS2** y sellado de `ADR-004` en `implementado` tras `APROBADO para merge` del `git diff --cached` (`install.sh` + `tests/test_install.sh`, `2` archivos modificados, `43/43`, `38/38`, `26/26` desde raíz y `/tmp`). `I1` y `G1`–`G6` registrados; observaciones menores `M1`–`M4` anotadas como no bloqueantes en el diff review local.

---

<!-- Bloque opcional post-cierre (uso exclusivo de @Arquitecto o Humano sin alterar ## 3.1..3.N;
     puede precisar matices o corregir/revertir un Estado 'implementado' prematuro):
## Addendum Arquitectónico

- [[YYYY-MM-DD]] `Arquitecto`: [Matiz arquitectónico o corrección de estado posterior al cierre.]
-->

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*
