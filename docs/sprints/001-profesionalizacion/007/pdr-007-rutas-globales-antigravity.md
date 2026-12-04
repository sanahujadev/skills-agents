# PDR-007 — Rutas Globales de Descubrimiento para Antigravity App y CLI

> Propuesta de Decisión de Diseño. Documento previo al ADR-007.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-007)
> Fecha de propuesta: 2026-12-02
> Última iteración: 2026-12-02 (`v1`)
> Requerimientos relacionados: [`../../issues.md`](../../issues.md) (`ISSUE-001`), [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md)

---

## Contexto

`ISSUE-001` documenta que Antigravity App no descubre las skills instaladas en `~/.gemini/antigravity/skills/`. La revisión del Sprint 007 confirmó la causa raíz contra la documentación *builtin* de customizaciones:

- `~/.gemini/antigravity/builtin/skills/agy-customizations/SKILL.md` define **Global Configuration** como `~/.gemini/config/` y las skills viven en `<customization-root>/skills/`.
- `~/.gemini/antigravity-cli/builtin/skills/agy-customizations/SKILL.md` aplica la misma ruta global para Antigravity CLI (`agy`).

Estado actual de `install.sh`:

| Slug | Ruta actual (`~/...`) | Ruta global real |
| --- | --- | --- |
| `antigravity-app` | `.gemini/antigravity/skills` | `.gemini/config/skills` |
| `agy` | `.gemini/antigravity-cli/skills` | `.gemini/config/skills` |
| `antigravity-ide` | `.gemini/antigravity-ide/skills` | No confirmada |

Por lo tanto, `antigravity-app` y `agy` escriben en directorios de runtime/datos y no en el árbol de customizaciones globales que el agente sí descubre.

---

## Decisión propuesta

1. **Migrar `antigravity-app` y `agy` a `~/.gemini/config/skills`**: ambas entradas de `TOOL_REL_PATH` en `install.sh` apuntan al mismo *customization root* global. La compartición es intencional: Antigravity App y CLI consumen la misma configuración global.
2. **Mantener intactos los marcadores de detección**: `is_tool_detected` sigue usando `~/.gemini/antigravity` y `~/.gemini/antigravity-cli` (o `command -v agy`). Detección de instalación y ruta de destino son conceptos separados.
3. **Garantizar idempotencia con directorio compartido**: el instalador no debe crear, enlazar, reportar ni eliminar dos veces `~/.gemini/config/skills`. La deduplicación existente por `seen_symlink_dirs` se conserva y se extiende a `infer_dirs`, `status` y `uninstall` si aparece duplicación observable.
4. **Mantener `antigravity-ide` en su ruta actual** hasta contar con documentación *builtin* que confirme su ruta global. Queda fuera de este sprint.
5. **Documentar la migración de instalaciones previas**: las entradas no gestionadas preexistentes en `~/.gemini/config/skills` se reportan como colisión y requieren `--force` para su adopción por *slug*. Los symlinks viejos en `.gemini/antigravity*/skills` se podan declarativamente; la colisión con `--force` aplica solo al destino nuevo.

---

## Especificaciones Técnicas

### 1. Catálogo de herramientas (`install.sh`)

- `TOOL_REL_PATH["antigravity-app"]=".gemini/config/skills"`.
- `TOOL_REL_PATH["agy"]=".gemini/config/skills"`.
- Sin cambios en `TOOL_STRATEGY` (`symlink` para ambos) ni en `ALL_CATALOG_SLUGS`.
- Sin cambios en `is_tool_detected` para estos slugs.

### 2. Directorio compartido e idempotencia

- `run_install` ya deduplica destinos con `seen_symlink_dirs`; se exige que la lista final `DESIRED_SYMLINK_DIRS` contenga `~/.gemini/config/skills` una sola vez aunque se seleccionen `antigravity-app` y `agy`.
- `infer_dirs` (reconstrucción de estado desde manifest) no debe producir entradas duplicadas para el mismo directorio.
- `status`/`doctor` no debe reportar el mismo directorio como dos destinos distintos con estados contradictorios.
- `uninstall` debe eliminar el directorio creado una sola vez y no debe borrar directorios preexistentes del usuario.

### 3. Migración y colisiones

- Entradas no gestionadas en `~/.gemini/config/skills` se reportan con `[WARN] Collision ...` y se omiten salvo `--force`.
- `--force` adopta colisiones por *slug*: reemplaza cualquier entrada con el mismo slug que una skill del repo, incluida una skill de terceros con ese slug. No toca entradas con slugs distintos, `.git` ni metadatos ocultos.
- Los symlinks viejos en `.gemini/antigravity*/skills` se podan declarativamente; no son colisión del destino nuevo.

### 4. Documentación

- `README.md` (matriz de herramientas): filas `antigravity-app` y `agy` apuntan a `.gemini/config/skills`.
- `ISSUE-001` se marca como resuelto al cierre del sprint (responsable: `@Arquitecto`).

### Criterios de aceptación

- [ ] `install.sh --all` con App y CLI detectados crea una sola vez los symlinks en `~/.gemini/config/skills`.
- [ ] `--tools antigravity-app`, `--tools agy` y `--tools antigravity-app,agy` producen el mismo destino final sin duplicados.
- [ ] `status`/`doctor` reporta `~/.gemini/config/skills` correctamente y sin rutas fantasma de runtime.
- [ ] `uninstall` limpia los enlaces gestionados y los directorios creados por el instalador, sin tocar el resto de `~/.gemini/config/`.
- [ ] `antigravity-ide` conserva su ruta actual y sus pruebas siguen en verde.
- [ ] `tests/test_install.sh` completo en verde y `tests/test_triad_skills.sh` sin regresiones.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Migrar `antigravity-app` y `agy` a `.gemini/config/skills`, asegurar idempotencia con directorio compartido, actualizar pruebas y README | Este PDR aprobado y ADR-007 inicializado |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Mantener `antigravity-app` en `.gemini/antigravity/skills` y documentar un workaround manual | Rechazada | El instalador seguiría produciendo un estado que el agente no descubre; el workaround manual contradice la promesa de instalación declarativa. |
| Mapear solo `antigravity-app` y dejar `agy` en `.gemini/antigravity-cli/skills` | Rechazada | La documentación *builtin* de `agy` también declara `~/.gemini/config/` como configuración global; el mismo bug persistiría. |
| Crear un slug nuevo `antigravity-global` para ambos | Rechazada | Rompe la compatibilidad del catálogo (`--tools`), duplica la detección y agrega superficie sin valor. |
| Migrar también `antigravity-ide` sin evidencia | Rechazada | No hay documentación *builtin* local que confirme su ruta global; se difiere a un sprint posterior con validación. |

---

## Consecuencias

**Positivas:**
- Antigravity App y CLI descubren las skills globales en la ruta que su documentación declara.
- Se elimina la discrepancia entre "instalado" y "descubierto" para dos herramientas del catálogo.
- La compartición del directorio global queda explícita y probada.

**Restricciones y riesgos:**
- Instalaciones previas con enlaces viejos en `~/.gemini/config/skills` requieren `--force` o limpieza manual.
- El directorio global es compartido con otras herramientas; el instalador debe respetar entradas ajenas salvo colisión de mismo *slug* bajo `--force`.
- `antigravity-ide` queda pendiente de validación.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `install.sh` | `TOOL_REL_PATH` de `antigravity-app` y `agy`; deduplicación de `infer_dirs`/`status`/`uninstall` |
| `tests/test_install.sh` | Rutas esperadas, fixtures de colisión, pruebas de preservación de terceros y `uninstall` |
| `README.md` | Matriz de herramientas (`antigravity-app`, `agy`) |
| `docs/issues.md` | Cierre de `ISSUE-001` al finalizar el sprint |

---

## Historial de revisión

- [2026-12-02] `Revisor Técnico`: dictamen `.minisprints/pdr-007-ms1-review.md` — `Aprobado con condiciones` (I1–I4) y orden `GO con ajustes` (I2–I5); sin bloqueantes `🔴`. Ajustes I1–I4 integrados en este PDR y en `.minisprints/pdr-007-ms1.md`.
