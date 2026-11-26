# ADR-001 — Cimientos del Repositorio y Portabilidad de Skills

| Campo | Valor |
|---|---|
| **ID** | ADR-001 |
| **Título** | Cimientos del Repositorio y Portabilidad de Skills |
| **Estado** | `en implementación — borrador incremental; MS1 registrado` |
| **Fecha** | 2026-11-26 |
| **PDR de origen** | [`pdr-001-cimientos-portabilidad.md`](pdr-001-cimientos-portabilidad.md), aprobado tras revisión v1.1 |
| **Decisiones relacionadas** | Ninguna previa (primer registro arquitectónico del repositorio; guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md)) |

---

## 1. Contexto

El repositorio `skills-agents` nació con las carpetas `arquitecto-sprint` y `arquitecto-revisor` ubicadas directamente en la raíz, con 10 enlaces Markdown acoplados a rutas locales del autor (`file:///home/zitrojj/.agents/skills/...`) y sin archivos de licencia, documentación pública ni verificación automatizada de estructura. De acuerdo con el contrato aprobado en `PDR-001` (v1.1), este sprint sienta los cimientos físicos y de calidad del repositorio en dos incrementos secuenciales (**MS1**: reubicación, desacoplamiento e higiene legal/documental; **MS2**: validador estructural determinista en Bash puro y suite aislada de auto-pruebas), manteniendo congelada la semántica interna de las skills hasta el Sprint `002`.

---

## 2. Decisión

Se adopta la topología canónica `skills/<slug>/` preservando historia mediante `git mv`, el reemplazo exclusivo de URIs locales por rutas relativas confinadas (`assets/...`), la incorporación de `.gitignore`, `LICENSE` (Apache-2.0 verificada por SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) y `README.md` base en inglés en **MS1**, seguido en **MS2** por el validador `tests/validate_skills.sh` (`R1`–`R6`, `LC_ALL=C`, `grep -IEn`, acumulador compatible con `set -euo pipefail`) y su suite `tests/test_validate_skills.sh` con `bash -n` individual por archivo y *fixtures* temporales.

Con **MS1** completado y aprobado, la estructura física del repositorio y los paquetes portables bajo `skills/` ya se encuentran materializados; resta ejecutar **MS2** para incorporar el validador automatizado y su batería de pruebas.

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

<!-- Para mini-sprints posteriores, añadir aquí:
## 3.2 Registro incremental: Mini-Sprint 2
### 3.2.1 Detalles técnicos y contratos implementados en MS2
### 3.2.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

- **Bash 5+ puro con utilidades POSIX frente a Python/`PyYAML` o `bats` + `shellcheck`**: en el entorno Fedora 41 objetivo no están instalados `bats` ni `shellcheck`, y `PyYAML` requiere dependencias externas. Bash 5+ con `LC_ALL=C`, `bash -n` individual por script y *fixtures* temporales garantiza ejecución inmediata cero-fricción tras clonar.
- **Separación estricta entre migración física (Sprint `001`) y rediseño de prompts (Sprint `002`)**: permitió conservar índices de similitud `R087`–`R100` en `git mv` y auditar en segundos que solo cambiaron las 10 líneas de enlaces.
- **Confinamiento de `R5` sobre `SKILL.md` eximiendo `assets/*.md`**: previene falsos positivos por marcadores posicionales en plantillas (`pdr-[NUM]-[slug].md`), mientras `R4` protege todo `skills/**` contra rutas absolutas o esquemas `file://`.

---

## 5. Consecuencias

**Positivas:**
- El repositorio ya es portable para cualquier usuario o *fork* en Linux, cuenta con licencia Apache-2.0 verificable y expone su postura de producto en `README.md`.
- Cada carpeta `skills/<slug>/` cumple por construcción el aislamiento necesario para copiarse o enlazarse en el Hub `~/.agents/skills/`.

**Restricciones y riesgos:**
- El conjunto de directorios podados en `R6` (`.git`, `.atl`, `.minisprints`, `.vscode`, `.idea`) debe mantenerse alineado con `.gitignore`.
- La protección automatizada contra regresiones queda pendiente hasta completar `tests/validate_skills.sh` en **MS2**.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `skills/arquitecto-sprint/` | Implementado en MS1 (`git mv` desde raíz + 8 enlaces relativos `assets/...`) |
| `skills/arquitecto-revisor/` | Implementado en MS1 (`git mv` desde raíz + 2 enlaces relativos `assets/...`) |
| `.gitignore` | Implementado en MS1 (normalizado a las 7 reglas canónicas) |
| `LICENSE` | Implementado en MS1 (Apache-2.0 oficial verificada por SHA-256) |
| `README.md` | Implementado base en MS1; pendiente actualización de sección `Validation` en MS2 |
| `tests/validate_skills.sh` | Pendiente en MS2 (validador estructural `R1`–`R6`) |
| `tests/test_validate_skills.sh` | Pendiente en MS2 (suite aislada de auto-pruebas) |

---

## 7. Criterio de implementación completa

- [x] `arquitecto-sprint` y `arquitecto-revisor` reubicados bajo `skills/<slug>/` vía `git mv` sin `SKILL.md` fuera de `skills/`.
- [x] Las 10 referencias `file:///home/zitrojj/...` reemplazadas por `assets/...` sin cambios semánticos colaterales, cumpliendo `R4` en todo `skills/**`.
- [x] `.gitignore`, `LICENSE` (SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) y `README.md` en inglés creados y verificados en la raíz.
- [ ] `tests/validate_skills.sh` implementado y retornando `0` sobre el repositorio bajo `LC_ALL=C`.
- [ ] `tests/test_validate_skills.sh` implementado (`bash -n` por archivo + *fixtures* de `R1`–`R6` y código `2`) retornando `0`.
- [ ] Verificación final de la suite y cierre del ADR a estado `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Migración `git mv` a `skills/<slug>/`, desacoplamiento de los 10 enlaces a `assets/...`, `.gitignore`, `LICENSE` (Apache-2.0 verificada por SHA-256) y `README.md` inicial en inglés | Código revisado; registrado en ADR |
| MS2 | Validador `tests/validate_skills.sh` (`R1`–`R6`), suite `tests/test_validate_skills.sh` y ajuste de sección de validación en `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

- Paquetes `arquitecto-sprint` y `arquitecto-revisor` reubicados bajo `skills/<slug>/` con historia preservada y 100% libres de rutas acopladas a máquina o usuario local.
- Configuración base del repositorio público consolidada (`.gitignore` de 7 reglas, `LICENSE` Apache-2.0 íntegra y `README.md` inicial en inglés con postura *personal-first / Linux-only / no-support*).

---

## 10. Fuera del incremento actual

- Validador estructural automatizado `tests/validate_skills.sh`, batería de auto-pruebas `tests/test_validate_skills.sh` y comando definitivo de validación en `README.md` (pendientes para **MS2** de este Sprint `001`).
- Normalización LLM-first de `arquitecto-revisor`, creación de `ingeniero-sprint`, actualización funcional de `arquitecto-sprint` y bloques de handoff para `agy` (reservados al Sprint `002`).
- Motor e interfaz interactiva de `install.sh` sobre `~/.agents/skills`, incluyendo la preservación de `~/.agents/skills/.git` como repositorio ajeno intocable (reservados a los Sprints `003` y `004`).

---

## Historial

- [2026-11-26] `Arquitecto`: inicialización del borrador incremental de `ADR-001` tras sellarse `PDR-001` (v1.1) en estado `aprobado`. Pendiente ejecución de MS1.
- [2026-11-26] `Arquitecto`: registro incremental de **MS1** tras revisión de código y veredicto `APROBADO para merge` de `@Revisor Técnico`.

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*

**Estado:** —  
**Superado por:** —  
**Fecha:** —  
**Motivo:** —
