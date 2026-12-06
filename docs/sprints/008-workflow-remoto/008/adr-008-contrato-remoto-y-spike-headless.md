# ADR-008 — Contrato Remoto GitHub-first y Spike Headless Mínimo

| Campo | Valor |
|---|---|
| **ID** | ADR-008 |
| **Título** | Contrato Remoto GitHub-first y Spike Headless Mínimo |
| **Estado** | `en implementación — MS1 registrado; pendiente MS2–MS3` |
| **Fecha** | 2026-12-04 |
| **PDR de origen** | [`pdr-008-contrato-remoto-y-spike-headless.md`](pdr-008-contrato-remoto-y-spike-headless.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v3`, `aprobado limpio`); [`../../001-profesionalizacion/007/adr-007-rutas-globales-antigravity.md`](../../001-profesionalizacion/007/adr-007-rutas-globales-antigravity.md), sin cambios |

---

## 1. Contexto

El PDR Funcional [`pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v3`, `aprobado limpio`) establece la extensión remota asíncrona de la tríada sobre GitHub manteniendo los 4 roles fijos, cero auto-encadenamiento, ejecutor intercambiable de `@Ingeniero` (Plan A = Jules / Plan B = `run:ingeniero` local) y `Squash & Merge` obligatorio con `head_sha` verificado.

El PDR Técnico [`pdr-008-contrato-remoto-y-spike-headless.md`](pdr-008-contrato-remoto-y-spike-headless.md) (`v1`, `aprobado`) formaliza el contrato técnico (taxonomía de labels `run:*`/`state:*`, frontera de seguridad por capacidades `I1`, marcador estructurado `VERDICT:` `I2`, parseo `gh --jq` `I3`, aislamiento con assert `FETCH_HEAD == HEAD_BEFORE` `I4`, idempotencia y recuperación `I5`, presupuesto de diff UTF-8-safe `I6`, resolución reproducible de la skill `I7` y umbrales/convenciones `O2`–`O5`) y particiona la entrega del spike en tres mini-sprints incrementales (`MS1`–`MS3`).

---

## 2. Decisión

Se adopta un runner local ligero en Bash `5+` + `gh` CLI (`remote/lib.sh` y `remote/poller.sh`) aislado del instalador `install.sh` y del checkout interactivo del autor, que valida de punta a punta **una sola transición desatendida** (`run:revisor` auditando un PR en modo solo-comentario) sobre 1 repositorio *opt-in*, junto con la verificación empírica de la cuota real de Google AI Pro / Jules (`M4`).

El incremento se construye en 3 mini-sprints:
- **MS1:** librería pura `remote/lib.sh` + suite sociable inicial `tests/test_remote_poller.sh`.
- **MS2:** motor `remote/poller.sh` con aislamiento, `flock`, `gh --jq`, `env -u` + `stdin`, tests con dobles de frontera + test de inyección y actualización de `README.md`.
- **MS3:** spike real en caliente (`--once` manual con `opencode` headless obligatorio; `agy` opcional) + medición empírica de cuota Google AI Pro / Jules y cierre manual/local del sprint.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

### 3.1. MS1 — Librería pura `remote/lib.sh` y suite sociable (2026-12-06)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`2` archivos nuevos). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.1.1 Construido:**

- `remote/lib.sh` (`437` líneas, `100644`): parser de config seguro (`KEY=VALUE`, whitelist, sin `source`/`eval`, defaults `300/10/400`, validación de enteros y `REMOTE_REPOS`), validación de labels con exclusión mutua y precedencia `multiple-run-labels > stale-running`, extractor estricto de `VERDICT:` (`pr`/`order`, exactamente uno y final, fail-closed), marcadores de idempotencia, truncado UTF-8-safe por líneas (`awk NR`), resolución de `arquitecto-revisor` (configured > hub > repo), neutralización de `VERDICT:`/`</untrusted_github_data>` en datos no confiables, ensamblador de prompt con frontera de confianza y saneamiento de tokens/errores.
- `tests/test_remote_poller.sh` (`704` líneas, `100755`): suite sociable `GIVEN/WHEN/THEN/WHY` (`57` bloques, `133` tests), incluyendo inyección por clave whitelisted, `order` `GO`/`NO_GO`, superficie inválida `rc=2`, config ausente, marcador plantado → `state:blocked` y truncado con/sin salto de línea final.

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte de `@Ingeniero`: `bash -n` OK; `./tests/test_remote_poller.sh` `133/133`; `validate_skills.sh` `3` paquetes; `test_validate_skills.sh` `43/43`; `test_triad_skills.sh` `39/39`; `test_install.sh` `38/38`; `0` fallos.
- Verificación cruzada estática: `132` invocaciones `assert_*` + `1` incremento manual = `133` tests, consistente con el reporte; `remote/lib.sh` no contiene `eval`/`source`/`gh`/`git`/`jq`/`python3` en código; `tests/test_remote_poller.sh` es ejecutable (`100755`).
- Índice: `2` archivos nuevos exactos (`A`), `worktree == index`, `0` *untracked*, `.minisprints/` ignorado.
- Recomendaciones no bloqueantes para `MS2`/`MS3`: parseo atómico de config (locals → globals) y directiva explícita `comment-only`/no-write en `remote_build_pr_prompt`.

**Estado tras MS1:** librería de contrato lista y certificada; pendientes `MS2` (motor `remote/poller.sh` + `README.md`) y `MS3` (spike headless + cuota Jules). `ADR-008` permanece `en implementación`.

---

## 4. Motivo y alternativas descartadas

- **GitHub Actions + API keys / VPS externo:** descartado por costo recurrente e infraestructura innecesaria frente a suscripciones locales ya pagadas.
- **n8n + webhooks + túnel público:** descartado por superficie de ataque y complejidad operativa frente a un *poller* saliente con `gh`.
- **Inferencia de veredicto por substring libre:** descartada por vulnerabilidad a falsos aprobados por citas/eco de datos no confiables (`I2`); reemplazada por marcador único `VERDICT:`.
- **Integración con `systemd --user` o `install.sh` en `008`:** pospuesta hasta superar el spike y confirmar la viabilidad operativa sin comprometer el instalador maduro.

---

## 5. Consecuencias

**Positivas:**
- Frontera de seguridad real por mínimo privilegio (`env -u GH_TOKEN -u GITHUB_TOKEN`, `stdin`, sin `eval`), veredicto determinista, idempotencia ante crashes y verificación de `FETCH_HEAD == HEAD_BEFORE`.
- Despeja los riesgos técnicos principales (headless real + cuota Jules) antes de construir el loop completo en `Sprint 009`–`010`.
- Cero impacto sobre `install.sh`, `.minisprints/` y el flujo local existente.

**Restricciones y riesgos:**
- En `Sprint 008` el `@Revisor Técnico` remoto opera solo en modo comentario (sin push de `ADR-<NNN>` ni atención a Issues `MSx`).
- Dependencia de PC local encendida y `gh` autenticado para ejecutar los ticks manuales (`--once`).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Implementado (`MS1`) — librería pura de contrato y seguridad |
| `remote/poller.sh` | Pendiente (`MS2`) — runner `--once`/`--dry-run`/`--strict` |
| `tests/test_remote_poller.sh` | Implementado (`MS1`, `133` tests) — suite sociable `GIVEN/WHEN/THEN/WHY`; ampliación en `MS2` |
| `README.md` | Pendiente (`MS2`) — `Repository Layout` y `Validation` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/lib.sh` y suite sociable inicial en `tests/test_remote_poller.sh` verificados en verde.
- [ ] `MS2`: `remote/poller.sh`, pruebas con dobles de frontera + test de inyección y `README.md` verificados en verde.
- [ ] `MS3`: spike real `--once` completado sobre PR de prueba con `opencode` headless y cuota real Google AI Pro / Jules medida y documentada en `§3.3`.
- [ ] Las 4 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) permanecen en verde sin regresiones.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Librería pura `remote/lib.sh` + suite sociable inicial `tests/test_remote_poller.sh` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Motor `remote/poller.sh` + tests de frontera/inyección + `README.md` | Pendiente de implementación y registro |
| MS3 | Spike real `--once` (`opencode` headless) + medición empírica cuota Jules | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

**MS1 (registrado):**

- Librería pura `remote/lib.sh` con contrato de configuración segura, validación de labels, extracción determinista de `VERDICT:`, idempotencia, truncado UTF-8-safe, resolución de la skill `arquitecto-revisor` y ensamblado de prompt con frontera de confianza; suite sociable `tests/test_remote_poller.sh` (`133` tests `GIVEN/WHEN/THEN/WHY`).

---

## 10. Fuera del incremento actual

- Push automático de `ADR-<NNN>` (`## 3.X`) a la rama del PR (`Sprint 009`).
- Loop de Issues `MSx`, bloque `Prompt Copy/Paste para Jules` y Plan B `run:ingeniero` (`Sprint 009`).
- Iteración remota de PDR/ADR vía `run:arquitecto` y cierre remoto `O5` (`Sprint 010`).
- `systemd --user` timers, integración con `install.sh`, notificaciones push ligeras e identidad bot separada (`Sprint 009`/`011`).

---

## Historial

- **2026-12-04 — `Arquitecto`**: inicialización de `ADR-008` tras aprobar `PDR-008` `v1` (con `I1`–`I8` y `M1`–`M5` integrados); estado `en implementación`.
- **2026-12-06 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`2` archivos nuevos; `133/133` lib, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked). Recomendaciones no bloqueantes para `MS2`/`MS3`: parseo de config atómico y directiva `comment-only` en el prompt. `ADR-008` permanece `en implementación` (pendientes MS2–MS3).
