# ADR-001 — Cimientos del Repositorio y Portabilidad de Skills

| Campo | Valor |
|---|---|
| **ID** | ADR-001 |
| **Título** | Cimientos del Repositorio y Portabilidad de Skills |
| **Estado** | `en implementación — borrador incremental; sin mini-sprints registrados aún` |
| **Fecha** | 2026-11-26 |
| **PDR de origen** | [`pdr-001-cimientos-portabilidad.md`](pdr-001-cimientos-portabilidad.md), aprobado tras revisión v1.1 |
| **Decisiones relacionadas** | Ninguna previa (primer registro arquitectónico del repositorio; guiado por [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md)) |

---

## 1. Contexto

El repositorio `skills-agents` nació con las carpetas `arquitecto-sprint` y `arquitecto-revisor` ubicadas directamente en la raíz, con 10 enlaces Markdown acoplados a rutas locales del autor (`file:///home/zitrojj/.agents/skills/...`) y sin archivos de licencia, documentación pública ni verificación automatizada de estructura. De acuerdo con el contrato aprobado en `PDR-001` (v1.1), este sprint sienta los cimientos físicos y de calidad del repositorio en dos incrementos secuenciales (**MS1**: reubicación, desacoplamiento e higiene legal/documental; **MS2**: validador estructural determinista en Bash puro y suite aislada de auto-pruebas), manteniendo congelada la semántica interna de las skills hasta el Sprint `002`.

---

## 2. Decisión

Se adopta la topología canónica `skills/<slug>/` preservando historia mediante `git mv`, el reemplazo exclusivo de URIs locales por rutas relativas confinadas (`assets/...`), la incorporación de `.gitignore`, `LICENSE` (Apache-2.0 verificada por SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) y `README.md` base en inglés en **MS1**, seguido en **MS2** por el validador `tests/validate_skills.sh` (`R1`–`R6`, `LC_ALL=C`, `grep -IEn`, acumulador compatible con `set -euo pipefail`) y su suite `tests/test_validate_skills.sh` con `bash -n` individual por archivo y *fixtures* temporales.

Actualmente el ADR se encuentra inicializado y a la espera de la ejecución y auditoría de **MS1**.

---

<!-- Los bloques incrementales se anexarán aquí de forma inmutable al aprobarse cada mini-sprint:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

---

## 4. Motivo y alternativas descartadas

- **Bash 5+ puro con utilidades POSIX frente a Python/`PyYAML` o `bats` + `shellcheck`**: en el entorno Fedora 41 objetivo no están instalados `bats` ni `shellcheck`, y `PyYAML` requiere dependencias externas. Bash 5+ con `LC_ALL=C`, `bash -n` individual por script y *fixtures* temporales garantiza ejecución inmediata cero-fricción tras clonar.
- **Separación estricta entre migración física (Sprint `001`) y rediseño de prompts (Sprint `002`)**: evita degradar el seguimiento de renombres de `git mv` y mantiene commits con una única razón de cambio.
- **Confinamiento de `R5` sobre `SKILL.md` eximiendo `assets/*.md`**: previene falsos positivos por marcadores posicionales en plantillas (`pdr-[NUM]-[slug].md`), mientras `R4` protege todo `skills/**` contra rutas absolutas o esquemas `file://`.

---

## 5. Consecuencias

**Positivas:**
- El repositorio queda autocontenido, portable para cualquier usuario o *fork* en Linux y protegido automáticamente contra regresiones de acoplamiento local antes de abordar los Sprints `002` y `003`.
- Cada carpeta `skills/<slug>/` cumple por construcción el aislamiento necesario para copiarse o enlazarse en el Hub `~/.agents/skills/`.

**Restricciones y riesgos:**
- El conjunto de directorios podados en `R6` (`.git`, `.atl`, `.minisprints`, `.vscode`, `.idea`) debe mantenerse alineado con `.gitignore`.
- La verificación de `LICENSE` y `README.md` recae en la comprobación documental y de hash del Sprint `001`, quedando fuera del alcance de `tests/validate_skills.sh`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `skills/arquitecto-sprint/` | Pendiente en MS1 (`git mv` desde raíz y enlaces relativos `assets/...`) |
| `skills/arquitecto-revisor/` | Pendiente en MS1 (`git mv` desde raíz y enlaces relativos `assets/...`) |
| `.gitignore` | Pendiente en MS1 (consolidación de exclusiones locales) |
| `LICENSE` | Pendiente en MS1 (Apache-2.0 oficial verificada por SHA-256) |
| `README.md` | Pendiente en MS1/MS2 (documentación base en inglés) |
| `tests/validate_skills.sh` | Pendiente en MS2 (validador estructural `R1`–`R6`) |
| `tests/test_validate_skills.sh` | Pendiente en MS2 (suite aislada de auto-pruebas) |

---

## 7. Criterio de implementación completa

- [ ] `arquitecto-sprint` y `arquitecto-revisor` reubicados bajo `skills/<slug>/` vía `git mv` sin `SKILL.md` fuera de `skills/`.
- [ ] Las 10 referencias `file:///home/zitrojj/...` reemplazadas por `assets/...` sin cambios semánticos colaterales, cumpliendo `R4` en todo `skills/**`.
- [ ] `.gitignore`, `LICENSE` (SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) y `README.md` en inglés creados y verificados en la raíz.
- [ ] `tests/validate_skills.sh` implementado y retornando `0` sobre el repositorio bajo `LC_ALL=C`.
- [ ] `tests/test_validate_skills.sh` implementado (`bash -n` por archivo + *fixtures* de `R1`–`R6` y código `2`) retornando `0`.
- [ ] Verificación final de la suite y cierre del ADR a estado `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Migración `git mv` a `skills/<slug>/`, desacoplamiento de los 10 enlaces a `assets/...`, `.gitignore`, `LICENSE` (Apache-2.0 verificada por SHA-256) y `README.md` inicial en inglés | Pendiente de implementación y registro |
| MS2 | Validador `tests/validate_skills.sh` (`R1`–`R6`), suite `tests/test_validate_skills.sh` y ajuste de sección de validación en `README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Ningún mini-sprint implementado aún; sección inicializada a la espera del cierre de MS1.)*

---

## 10. Fuera del incremento actual

- Normalización LLM-first de `arquitecto-revisor`, creación de `ingeniero-sprint`, actualización funcional de `arquitecto-sprint` y bloques de handoff para `agy` (reservados al Sprint `002`).
- Motor e interfaz interactiva de `install.sh` sobre `~/.agents/skills`, incluyendo la preservación de `~/.agents/skills/.git` como repositorio ajeno intocable (reservados a los Sprints `003` y `004`).

---

## Historial

- [2026-11-26] `Arquitecto`: inicialización del borrador incremental de `ADR-001` tras sellarse `PDR-001` (v1.1) en estado `aprobado`. Pendiente ejecución de MS1.

---

## Historial de superación
*(Se completa únicamente si este ADR es superado en el futuro por una decisión posterior)*

**Estado:** —  
**Superado por:** —  
**Fecha:** —  
**Motivo:** —
