# ADR-007 — Rutas Globales de Descubrimiento para Antigravity App y CLI

| Campo | Valor |
|---|---|
| **ID** | ADR-007 |
| **Título** | Migración de `antigravity-app` y `agy` a `~/.gemini/config/skills` |
| **Estado** | `en implementación — borrador incremental; MS1 pendiente de registro` |
| **Fecha** | 2026-12-02 |
| **PDR de origen** | [`pdr-007-rutas-globales-antigravity.md`](pdr-007-rutas-globales-antigravity.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../006/adr-006-buzon-revisiones-y-avance-autonomo.md`](../006/adr-006-buzon-revisiones-y-avance-autonomo.md), sin cambios |

---

## 1. Contexto

`ISSUE-001` reportó que Antigravity App no descubre skills instaladas en `~/.gemini/antigravity/skills/`. La documentación *builtin* de customizaciones (`agy-customizations/SKILL.md`) confirma que el *Global Configuration* de Antigravity App y Antigravity CLI es `~/.gemini/config/`, con las skills en `<customization-root>/skills/`. `install.sh` apuntaba a directorios de runtime/datos, por lo que el estado "instalado" no coincidía con el estado "descubierto".

Este ADR cubre la corrección de rutas del catálogo y la idempotencia del instalador con un destino compartido. `antigravity-ide` queda fuera de alcance hasta validar su ruta global contra documentación oficial.

---

## 2. Decisión

`TOOL_REL_PATH` de `antigravity-app` y `agy` pasa a `~/.gemini/config/skills`. Los marcadores de detección (`~/.gemini/antigravity`, `~/.gemini/antigravity-cli`, `command -v agy`) no cambian. El instalador debe tratar el destino compartido como un único directorio: una sola creación, un solo conjunto de symlinks y una sola eliminación en `uninstall`, respetando entradas no gestionadas de terceros.

---

## 3.1 Registro incremental: Mini-Sprint 1

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

### 3.1.1 [Detalles técnicos y contratos implementados en MS1]
- Pendiente de certificación por `@Revisor Técnico` tras `APROBADO para merge`.

### 3.1.2 Cobertura revisada en código
- Pendiente de certificación por `@Revisor Técnico`.

---

## 4. Motivo y alternativas descartadas

Se eligió migrar ambos slugs (App y CLI) porque su documentación *builtin* declara la misma configuración global. Se descartó mantener la ruta de runtime con workaround manual porque perpetúa un estado que el agente no descubre. Se descartó un slug nuevo `antigravity-global` por romper compatibilidad del catálogo y duplicar detección. Se descartó migrar `antigravity-ide` sin evidencia documental.

---

## 5. Consecuencias

**Positivas:**
- App y CLI descubren las skills globales en la ruta documentada.
- El destino compartido queda explícito, deduplicado y probado.

**Restricciones y riesgos:**
- Instalaciones previas con enlaces viejos en `~/.gemini/config/skills` requieren `--force` o limpieza manual.
- El directorio global es compartido con otras herramientas; el instalador debe respetar entradas ajenas.
- `antigravity-ide` queda pendiente de validación en un sprint posterior.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `install.sh` | [Pendiente de registro por `@Revisor Técnico`] |
| `tests/test_install.sh` | [Pendiente de registro por `@Revisor Técnico`] |
| `README.md` | [Pendiente de registro por `@Revisor Técnico`] |

---

## 7. Criterio de implementación completa

- [ ] `install.sh --all` crea una sola vez los symlinks en `~/.gemini/config/skills` para App y CLI.
- [ ] `--tools antigravity-app`, `--tools agy` y ambos combinados convergen al mismo destino sin duplicados.
- [ ] `status`/`doctor` y `uninstall` operan sin rutas fantasma ni borrados de directorios preexistentes.
- [ ] `infer_dirs` deduplicado de forma normativa y `status`/`uninstall` verificados con manifest borrado.
- [ ] Test sociable de preservación de terceros en `~/.gemini/config/skills` (install+uninstall) en verde, incluido un tercero con slug distinto bajo `--force`.
- [ ] `antigravity-ide` conserva su ruta y sus pruebas.
- [ ] `tests/test_install.sh` completo en verde y `tests/test_triad_skills.sh` sin regresiones.
- [ ] Verificación de la suite y aceptación final antes de cerrar el ADR a `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Migrar `antigravity-app` y `agy` a `.gemini/config/skills`, idempotencia y pruebas | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

[Pendiente de registro por `@Revisor Técnico` al cierre del sprint.]

---

## 10. Fuera del incremento actual

- `antigravity-ide`: su ruta global no está confirmada por documentación *builtin*; se difiere.
- Reescritura del sistema de colisiones o del manifest: fuera de alcance.

---

## Historial

- [2026-12-02] `Arquitecto`: inicialización de ADR-007 tras sellar PDR-007; estado `en implementación`.
