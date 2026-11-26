# ADR-001 — Cimientos del Repositorio y Portabilidad de Skills

| Campo | Valor |
|---|---|
| **ID** | ADR-001 |
| **Título** | Cimientos del Repositorio y Portabilidad de Skills |
| **Estado** | `implementado` |
| **Fecha** | 2026-11-26 |
| **PDR de origen** | [`pdr-001-cimientos-portabilidad.md`](pdr-001-cimientos-portabilidad.md), aprobado tras revisión v1.1 |
| **Decisiones relacionadas** | Ninguna previa (primer registro arquitectónico del repositorio; guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md)) |

---

## 1. Contexto

El repositorio `skills-agents` nació con las carpetas `arquitecto-sprint` y `arquitecto-revisor` ubicadas directamente en la raíz, con 10 enlaces Markdown acoplados a rutas locales del autor (`file:///home/zitrojj/.agents/skills/...`) y sin archivos de licencia, documentación pública ni verificación automatizada de estructura. De acuerdo con el contrato aprobado en `PDR-001` (v1.1), este sprint sienta los cimientos físicos y de calidad del repositorio en dos incrementos secuenciales (**MS1**: reubicación, desacoplamiento e higiene legal/documental; **MS2**: validador estructural determinista en Bash puro y suite aislada de auto-pruebas), manteniendo congelada la semántica interna de las skills hasta el Sprint `002`.

---

## 2. Decisión

Se adopta la topología canónica `skills/<slug>/` preservando historia mediante `git mv`, el reemplazo exclusivo de URIs locales por rutas relativas confinadas (`assets/...`), la incorporación de `.gitignore`, `LICENSE` (Apache-2.0 verificada por SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) y `README.md` base en inglés en **MS1**, completado en **MS2** con el validador `tests/validate_skills.sh` (`R1`–`R6`, `LC_ALL=C`, `grep -IEn`, acumulador compatible con `set -euo pipefail`) y su suite independiente de `cwd` `tests/test_validate_skills.sh` con `bash -n` individual por archivo y *fixtures* temporales aislados.

Con **MS1** y **MS2** auditados y en verde sobre el repositorio real, esta decisión queda cerrada en estado `implementado`.

---

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- **Reubicación con trazabilidad Git (`git mv`)**: se trasladaron los 7 archivos de `arquitecto-sprint/` y `arquitecto-revisor/` hacia `skills/arquitecto-sprint/` y `skills/arquitecto-revisor/`, preservando detección nativa de renombres (`R095`, `R087` y `R100`) y eliminando por completo las carpetas en la raíz.
- **Desacoplamiento quirúrgico de enlaces (`R4` y `R5`)**: se reemplazaron exclusivamente los 10 enlaces `file:///home/zitrojj/.agents/skills/...` por rutas relativas internas al paquete (`assets/...`): 8 en `skills/arquitecto-sprint/SKILL.md` (`minisprint-order-template.md` x4, `pdr-template.md` x2, `adr-template.md` x2) y 2 en `skills/arquitecto-revisor/SKILL.md` (`adr-review-template.md` x1, `diff-review-template.md` x1), sin alterar metadatos YAML, reglas funcionales ni archivos en `assets/`.
- **Higiene Git, licencia y documentación pública base**:
  - `.gitignore` normalizado a las 7 reglas canónicas (`.atl/`, `.minisprints/`, `.vscode/`, `.idea/`, `*~`, `*.swp`, `.DS_Store`) con salto de línea final.
  - `LICENSE` añadido como copia exacta del texto oficial `Apache License 2.0` con SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`.
  - `README.md` redactado en inglés con las 7 secciones acordadas (descripción general, postura *personal-first / Linux-only / no-support*, tabla de skills disponibles, topología del repositorio, instalación manual transitoria hacia `~/.agents/skills/`, nota de validación diferida a MS2 y licencia).
- **Aprendizaje operativo sobre gates de verificación en Bash interactivo**: durante la preparación y auditoría de MS1 se blindaron las aserciones de consola para no depender de `set -e` activo, exigiendo `rc=1` estricto de `grep` (evitando falsos positivos ante `rc=2`), banderas explícitas de fallo en bucles de existencia/`git check-ignore -q` y verificación `test -z "$(git diff --name-only)"` para asegurar coincidencia exacta entre árbol de trabajo e índice.

### 3.1.2 Cobertura revisada en código
Auditoría de `git diff --cached` y ejecución de aserciones verificada con veredicto `APROBADO para merge` por `@Revisor Técnico`:
- **R4**: `0` coincidencias para `file://`, `/home/`, `/Users/` y `/root` bajo `skills/` con retorno exacto `rc=1`.
- **R2 / R6**: coincidencia exacta del conjunto de archivos `SKILL.md` (`./skills/arquitecto-revisor/SKILL.md` y `./skills/arquitecto-sprint/SKILL.md`; cero en raíz y cero anidados).
- **R5**: resolución física confirmada para los 10 enlaces relativos `assets/...` (3 plantillas en `arquitecto-sprint` y 2 en `arquitecto-revisor`).
- **Licencia e higiene**: `sha256sum -c` en verde sobre `LICENSE`; las 7 reglas de `.gitignore` validadas individualmente con `git check-ignore -q`; `0` archivos *untracked* y coincidencia total entre *worktree* e índice.

---

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- **Validador estructural determinista (`tests/validate_skills.sh`)**: implementado en Bash 5+ ejecutable (`+x`) con `set -euo pipefail`, `export LC_ALL=C`, resolución relativa mediante `BASH_SOURCE[0]` y acumulador no abortivo `FAILURES` + `report_failure`:
  - **CLI**: soporte de `--root <dir>` con expansión defensiva `${2:-}`, `-h`/`--help` (`exit 0`), rechazo de banderas desconocidas o raíces inexistentes (`exit 2`), y auditoría completa (`exit 0` o `exit 1`).
  - **R1 y R2**: verificación de `skills/` como directorio real no simbólico con al menos un subdirectorio real, rechazo de archivos o symlinks sueltos, validación de *slugs* en *kebab-case* estricto, exigencia de `<slug>/SKILL.md` regular legible y no vacío, y prohibición de `SKILL.md` anidados (`find -mindepth 2`).
  - **R3**: delimitadores `---` simétricos cerrando estrictamente en el primer `---` posterior a la línea 1 (soportando reglas horizontales `---` en el cuerpo Markdown), validación de `name`, `description` y `license` (tanto valores *inline*/entrecomillados como indicadores multilínea `>`, `>-`, `|`, `|-`), rechazo de claves duplicadas y coincidencia exacta `name == slug`.
  - **R4**: escaneo ordenado de archivos regulares bajo cada paquete con `grep -IEn` distinguiendo `rc=0` (infracción), `rc=1` (limpio) y `rc>=2` (error de lectura), manteniendo `~/` permitido en prosa.
  - **R5**: máquina de estados para cercas de código (```` ``` ```` y `~~~`), descarte previo de enlaces envueltos íntegramente en *code spans* inline (`` `[x](y)` ``), extracción de enlaces *inline* no anclados (párrafos, *blockquotes*, tablas, listas y destinos vacíos `[x]()`) y por referencia (`[id]: destino`), exención de `http://`, `https://`, `mailto:` y `#`, rechazo de rutas absolutas/`~` y segmentos `..`, y comprobación simétrica de confinamiento físico canónico mediante `realpath -m` sobre paquete y destino.
  - **R6**: detección de `SKILL.md` huérfanos fuera de `skills/` podando `.git`, `.atl`, `.minisprints`, `.vscode`, `.idea` y `skills/`.
- **Suite aislada e independiente de `cwd` (`tests/test_validate_skills.sh`)**: *runner* ejecutable con limpieza garantizada (`trap 'rm -rf "${TMP_BASE:-}"' EXIT`), aserción de `stderr` vacío en casos positivos (`assert_pass`), verificación de etiquetas exactas `[FAIL][R#]` en casos negativos (`assert_fail_rule`) y prueba de acumulación simultánea (`R4` + `R5` + `R6`).
- **Cierre documental en `README.md`**: actualizadas las secciones `Repository Layout` y `Validation` eliminando los textos transitorios de MS1 y documentando la invocación de ambos scripts.

### 3.2.2 Cobertura revisada en código
Ejecución real verificada y auditada con veredicto `APROBADO para merge` (incluyendo las mejoras menores incorporadas en el mismo ciclo):
- **Sintaxis estática**: `bash -n` individual en verde (`2/2` scripts).
- **Suite automatizada**: `43/43` casos aprobados (`OK: all 43 test(s) passed.`) ejecutados tanto desde la raíz del repositorio como desde `/tmp`, cubriendo contrato CLI (`0`/`2`), *fixtures* válidos (multilínea, *blockquotes*, cercas, *code spans* inline, referencias, `.atl`/`.minisprints`), casos negativos completos de `R1`–`R6` (incluyendo claves duplicadas y enlaces vacíos `[empty]()`) y acumulación multi-fallo.
- **Repositorio real**: `./tests/validate_skills.sh` retorna `0` con `stderr` vacío (`OK: validated 2 skill package(s) under skills/.`).

---

## 4. Motivo y alternativas descartadas

- **Bash 5+ puro con utilidades POSIX frente a Python/`PyYAML` o `bats` + `shellcheck`**: en el entorno Fedora 41 objetivo no están instalados `bats` ni `shellcheck`, y `PyYAML` requiere dependencias externas. Bash 5+ con `LC_ALL=C`, `bash -n` individual por script y *fixtures* temporales garantiza ejecución inmediata cero-fricción tras clonar.
- **Separación estricta entre migración física (Sprint `001`) y rediseño de prompts (Sprint `002`)**: permitió conservar índices de similitud `R087`–`R100` en `git mv` y auditar en segundos que solo cambiaron las 10 líneas de enlaces.
- **Confinamiento de `R5` sobre `SKILL.md` eximiendo `assets/*.md`**: previene falsos positivos por marcadores posicionales en plantillas (`pdr-[NUM]-[slug].md`), mientras `R4` protege todo `skills/**` contra rutas absolutas o esquemas `file://`.

---

## 5. Consecuencias

**Positivas:**
- El repositorio es portable para cualquier usuario o *fork* en Linux, cuenta con licencia Apache-2.0 verificada criptográficamente, expone su postura de producto en `README.md` y dispone de una red de seguridad automatizada de 43 pruebas en menos de 1 segundo sin dependencias externas.
- Cada carpeta `skills/<slug>/` cumple y valida automáticamente el aislamiento necesario para copiarse o enlazarse en el Hub `~/.agents/skills/`.

**Restricciones y riesgos:**
- El conjunto de directorios podados en `R6` (`.git`, `.atl`, `.minisprints`, `.vscode`, `.idea`) debe mantenerse alineado con `.gitignore`.
- Limitación conocida y documentada en cabecera de `validate_skills.sh`: `R4` escanea archivos regulares mediante `find -type f` sin seguir enlaces simbólicos internos.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `skills/arquitecto-sprint/` | Implementado en MS1 (`git mv` desde raíz + 8 enlaces relativos `assets/...`) |
| `skills/arquitecto-revisor/` | Implementado en MS1 (`git mv` desde raíz + 2 enlaces relativos `assets/...`) |
| `.gitignore` | Implementado en MS1 (normalizado a las 7 reglas canónicas) |
| `LICENSE` | Implementado en MS1 (Apache-2.0 oficial verificada por SHA-256) |
| `README.md` | Implementado en MS1 y completado en MS2 (secciones `Repository Layout` y `Validation`) |
| `tests/validate_skills.sh` | Implementado en MS2 (validador estructural determinista `R1`–`R6`) |
| `tests/test_validate_skills.sh` | Implementado en MS2 (suite aislada de 43 pruebas independiente de `cwd`) |

---

## 7. Criterio de implementación completa

- [x] `arquitecto-sprint` y `arquitecto-revisor` reubicados bajo `skills/<slug>/` vía `git mv` sin `SKILL.md` fuera de `skills/`.
- [x] Las 10 referencias `file:///home/zitrojj/...` reemplazadas por `assets/...` sin cambios semánticos colaterales, cumpliendo `R4` en todo `skills/**`.
- [x] `.gitignore`, `LICENSE` (SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) y `README.md` en inglés creados y verificados en la raíz.
- [x] `tests/validate_skills.sh` implementado y retornando `0` sobre el repositorio bajo `LC_ALL=C`.
- [x] `tests/test_validate_skills.sh` implementado (`bash -n` por archivo + *fixtures* de `R1`–`R6` y código `2`, 43 casos en total) retornando `0`.
- [x] Verificación final de la suite y cierre del ADR a estado `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Migración `git mv` a `skills/<slug>/`, desacoplamiento de los 10 enlaces a `assets/...`, `.gitignore`, `LICENSE` (Apache-2.0 verificada por SHA-256) y `README.md` inicial en inglés | Código revisado; registrado en ADR |
| MS2 | Validador `tests/validate_skills.sh` (`R1`–`R6`), suite `tests/test_validate_skills.sh` (43 casos) y actualización definitiva de `Validation` en `README.md` | Código revisado; registrado en ADR |

---

## 9. Features resueltos en este incremento

- Paquetes `arquitecto-sprint` y `arquitecto-revisor` reubicados bajo `skills/<slug>/` con historia Git preservada y 100% libres de rutas acopladas a máquina o usuario local.
- Configuración base del repositorio público consolidada (`.gitignore` de 7 reglas, `LICENSE` Apache-2.0 íntegra y `README.md` en inglés con postura *personal-first / Linux-only / no-support* y guía de validación).
- Validador estructural determinista (`tests/validate_skills.sh`) y suite aislada independiente de `cwd` (`tests/test_validate_skills.sh` con 43 pruebas en verde) protegiendo automáticamente los invariantes `R1`–`R6`.

---

## 10. Fuera del incremento actual

- Normalización LLM-first de `arquitecto-revisor`, creación de `ingeniero-sprint`, actualización funcional de `arquitecto-sprint` y bloques de handoff para `agy` (reservados al Sprint `002`).
- Motor e interfaz interactiva de `install.sh` sobre `~/.agents/skills`, incluyendo la preservación de `~/.agents/skills/.git` como repositorio ajeno intocable (reservados a los Sprints `003` y `004`).

---

## Historial

- [2026-11-26] `Arquitecto`: inicialización del borrador incremental de `ADR-001` tras sellarse `PDR-001` (v1.1) en estado `aprobado`. Pendiente ejecución de MS1.
- [2026-11-26] `Arquitecto`: registro incremental de **MS1** tras revisión de código y veredicto `APROBADO para merge` de `@Revisor Técnico`.
- [2026-11-26] `Arquitecto`: registro incremental de **MS2** (incluyendo mejoras menores verificadas: 43/43 pruebas en verde), verificación de suite completa sobre el repositorio real y sellado definitivo de `ADR-001` en estado `implementado`.

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*

**Estado:** —  
**Superado por:** —  
**Fecha:** —  
**Motivo:** —
