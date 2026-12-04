# ADR-007 — Rutas Globales de Descubrimiento para Antigravity App y CLI

| Campo | Valor |
|---|---|
| **ID** | ADR-007 |
| **Título** | Migración de `antigravity-app` y `agy` a `~/.gemini/config/skills` |
| **Estado** | `implementado` |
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

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- `TOOL_REL_PATH["antigravity-app"]` y `["agy"]` migrados a `.gemini/config/skills`; `TOOL_STRATEGY`, `ALL_CATALOG_SLUGS` e `is_tool_detected` intactos, y `antigravity-ide` conserva `.gemini/antigravity-ide/skills`.
- Deduplicación normativa de `infer_dirs` en `infer_previous_state` (incluye `--custom-dir`) mediante `seen_infer_dirs`, y dedup de trazas inferidas en `cmd_status` (`seen_orphan_links`, `seen_inferred_traces`) y `cmd_uninstall` (`seen_uninstall_links`), para que un destino compartido no duplique enlaces ni estados.
- El destino compartido se materializa una sola vez vía `seen_symlink_dirs`; `ensure_dir_tracked` sigue registrando solo directorios creados por el instalador, por lo que `uninstall` no borra `~/.gemini/config` preexistente ni entradas ajenas.
- `--force` adopta colisiones por *slug* (incluida una skill de terceros con el mismo slug); preserva slugs distintos, `.git` y metadatos. Sin `--force`, las colisiones se omiten con `[WARN]`.

### 3.1.2 Cobertura revisada en código
- Evidencia determinista reportada por `@Ingeniero` (2026-12-02, MS1, exit `0`): `./tests/test_install.sh` 38/38, `./tests/test_validate_skills.sh` 43/43, `./tests/test_triad_skills.sh` 39/39, y `bash -n install.sh && bash -n tests/test_install.sh` OK.
- Nuevos tests sociables `GIVEN/WHEN/THEN/WHY`: `test_shared_destination_selection_and_idempotency` (App, CLI y combinación convergen al mismo destino, reinstall idempotente, manifest sin duplicados) y `test_preserves_third_party_and_config_in_global_destination` (tercero + `config.json` sobreviven a install, `--all --force` y uninstall; directorio creado por el instalador se retira vacío).
- Rutas antiguas (`.gemini/antigravity*/skills`) verificadas como *no creadas* en los tests; fixtures de colisión y de `uninstall` reubicados a `.gemini/config/skills`.
- `antigravity-ide`: ruta intacta y suite general en verde. No existe test dedicado a `--tools antigravity-ide` (mejora futura opcional, 🟢).
- Advertencia operativa de migración: en una instalación previa el prune declarativo retira los enlaces viejos y, si `~/.gemini/config/skills` ya contiene entradas ajenas con el mismo slug, el install sin `--force` las omite; ejecutar `./install.sh --all --force` una vez para adoptar los slugs gestionados.

---

## 4. Motivo y alternativas descartadas

Se eligió migrar ambos slugs (App y CLI) porque su documentación *builtin* declara la misma configuración global. Se descartó mantener la ruta de runtime con workaround manual porque perpetúa un estado que el agente no descubre. Se descartó un slug nuevo `antigravity-global` por romper compatibilidad del catálogo y duplicar detección. Se descartó migrar `antigravity-ide` sin evidencia documental.

---

## 5. Consecuencias

**Positivas:**
- App y CLI descubren las skills globales en la ruta documentada.
- El destino compartido queda explícito, deduplicado y probado.

**Restricciones y riesgos:**
- Instalaciones previas: los enlaces viejos en `.gemini/antigravity*/skills` se podan y las entradas preexistentes en `.gemini/config/skills` con el mismo slug requieren `--force` para su adopción; sin `--force` el install las omite (recomendado `./install.sh --all --force` una vez).
- El directorio global es compartido con otras herramientas; el instalador debe respetar entradas ajenas salvo colisión de mismo *slug* bajo `--force`.
- `antigravity-ide` queda pendiente de validación en un sprint posterior.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `install.sh` | `TOOL_REL_PATH` de `antigravity-app`/`agy`; dedup en `infer_previous_state`, `cmd_status` y `cmd_uninstall` |
| `tests/test_install.sh` | Rutas y conteos del destino compartido; 2 tests nuevos (selección/idempotencia y preservación de terceros) |
| `README.md` | Matriz de herramientas: `antigravity-app` y `agy` a `.gemini/config/skills` |

---

## 7. Criterio de implementación completa

- [x] `install.sh --all` crea una sola vez los symlinks en `~/.gemini/config/skills` para App y CLI.
- [x] `--tools antigravity-app`, `--tools agy` y ambos combinados convergen al mismo destino sin duplicados.
- [x] `status`/`doctor` y `uninstall` operan sin rutas fantasma ni borrados de directorios preexistentes.
- [x] `infer_dirs` deduplicado de forma normativa y `status`/`uninstall` verificados con manifest borrado.
- [x] Test sociable de preservación de terceros en `~/.gemini/config/skills` (install+uninstall) en verde, incluido un tercero con slug distinto bajo `--force`.
- [x] `antigravity-ide` conserva su ruta y sus pruebas (ruta intacta; suite general en verde).
- [x] `tests/test_install.sh` completo en verde y `tests/test_triad_skills.sh` sin regresiones.
- [x] Verificación de la suite y aceptación final antes de cerrar el ADR a `implementado`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Migrar `antigravity-app` y `agy` a `.gemini/config/skills`, idempotencia y pruebas | Código revisado; registrado en ADR (`implementado`) |

---

## 9. Features resueltos en este incremento

Este incremento resuelve `ISSUE-001`: Antigravity App y CLI descubren las skills globales en `~/.gemini/config/skills` (su ruta documentada), con destino compartido deduplicado, migración segura de entradas ajenas y cobertura sociable de preservación de terceros.

---

## 10. Fuera del incremento actual

- `antigravity-ide`: su ruta global no está confirmada por documentación *builtin*; se difiere.
- Reescritura del sistema de colisiones o del manifest: fuera de alcance.

---

## Historial

- [2026-12-02] `Arquitecto`: inicialización de ADR-007 tras sellar PDR-007; estado `en implementación`.
- [2026-12-02] `Revisor Técnico`: registro de MS1 tras `APROBADO para merge` en `git diff --cached` (`install.sh`, `tests/test_install.sh`, `README.md`); `## 3.1`, `§6–9` e `Historial` actualizados y estado sellado `implementado`.
