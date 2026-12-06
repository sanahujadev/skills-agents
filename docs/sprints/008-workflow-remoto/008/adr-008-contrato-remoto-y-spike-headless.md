# ADR-008 — Contrato Remoto GitHub-first y Spike Headless Mínimo

| Campo | Valor |
|---|---|
| **ID** | ADR-008 |
| **Título** | Contrato Remoto GitHub-first y Spike Headless Mínimo |
| **Estado** | `implementado` |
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

### 3.2. MS2 — Motor `remote/poller.sh`, tests de frontera/inyección y `README.md` (2026-12-06)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` en re-auditoría del `git diff --cached` de MS2 (`4` archivos: `README.md`, `remote/lib.sh`, `remote/poller.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.2.1 Construido:**

- `remote/poller.sh` (`467` líneas, `100755`): runner `--once`/`--dry-run`/`--strict`/`--config`/`--help`; preflight de entorno (`gh`/`git`/`flock`/`timeout`/`base64`, config atómica, `REVIEWER_CMD`, resolución de skill, `gh auth`); `flock -n`; `gh --jq --limit`; clon aislado con assert `FETCH_HEAD == HEAD_BEFORE`; fail-closed en clone/fetch/base/diff; revalidación `HEAD_AFTER`; ejecución headless con `env -u GH_TOKEN -u GITHUB_TOKEN -u GH_HOST`, `GH_CONFIG_DIR` vacío, `timeout` y prompt por `stdin` (sin `eval`/`bash -c`); parseo de metadata con separador US (`0x1f`) + `@base64` (campos vacíos y tabs/newlines preservados); últimos `N` comentarios por registro US; idempotencia y transición única de labels; `--strict` → `3`.
- `remote/lib.sh`: config atómica (`locals → globals`), trim previo a comillas, `remote_extract_verdict_file` y directiva `comment-only`/no-write en `remote_build_pr_prompt`.
- `tests/test_remote_poller.sh` (`1365` líneas, `100755`): `230` tests `GIVEN/WHEN/THEN/WHY` con dobles de frontera `gh`/`REVIEWER_CMD`, bare repo offline, inyección/mínimo privilegio, dry-run sin efectos, body/título vacíos, tabs en body, últimos `N` comentarios, fail-closed de diff (`C2`), clone/fetch/base, concurrencia, idempotencia, conflictos, timeout, `--strict` y lock.
- `README.md`: `remote/` en *Repository Layout* y `./tests/test_remote_poller.sh` en *Validation*.

**3.2.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte de `@Ingeniero`: `bash -n` OK; `./tests/test_remote_poller.sh` `230/230`; `validate_skills.sh` `3` paquetes; `test_validate_skills.sh` `43/43`; `test_triad_skills.sh` `39/39`; `test_install.sh` `38/38`; suite desde `/tmp` verde; `0` fallos.
- Verificación cruzada estática: `226` invocaciones `assert_*` + `4` incrementos manuales = `230` tests; `worktree == index`; `0` *untracked*; `.minisprints/` ignorado; `remote/poller.sh` y test `100755`; `docs/sprints/**`/`skills/**`/`install.sh` intactos. Re-auditoría: `C1` (parseo US + `@base64`) y `C2` (fail-closed de `git diff`) corregidos y cubiertos; `I1`–`I5`/`M1`–`M7` del review de orden integrados.
- Observación no bloqueante para `MS3`: el carácter US (`0x1f`) inyectable en un body de comentario podría alterar el slice de últimos `N` comentarios (solo contexto); blindaje opcional con base64 por body.

**Estado tras MS2:** runner y librería listos y certificados; pendiente `MS3` (spike headless real + cuota Jules) y el cierre manual/local del sprint. `ADR-008` permanece `en implementación`.

### 3.3. MS3 — Spike headless real, idempotencia y medición de cuota (2026-12-06)

> Evidencia del spike real validada **estáticamente** por `@Revisor Técnico` (no re-ejecutada por red). Gate de spike, idempotencia y `M4` (cuota Google AI Pro / Jules) registrados; `ADR-008` se sella en `implementado`.

**3.3.1 Spike ejecutado (repo descartable `sanahujadev/sanahuja-dev-web`, PR #1 cerrado):**

- Validación de `opencode` en entorno restringido (`env -u GH_TOKEN -u GITHUB_TOKEN -u GH_HOST`, `GH_CONFIG_DIR=<tmp>`, prompt por `stdin`): `rc=0`, stdout `VERDICT: APPROVED`.
- `--once --dry-run --config "$CONF"`: `rc=0`, `[DRY-RUN] AUDIT …#1`, sin `DATA_DIR` ni clones.
- `--once --strict` corrida 1: `rc=3`, `state:blocked` por veredicto inválido (**fallo transitorio del modelo**; el fail-closed funcionó como se diseñó), 36 s.
- `--once --strict` corrida 2 (head nuevo `3194343…`): `rc=0`, comentario con encabezado + `head_sha` + marcador `<!-- remote-triad:pr=1:sha=3194343… -->`, `state:approved`, 35 s.
- Idempotencia (re-`run:revisor`, mismo `head_sha`): `rc=0`, 4 s, sin segundo comentario, `run:revisor` retirado.
- Aislamiento: checkout interactivo con `git status --porcelain` vacío; clon solo bajo `…/skills-agents-remote/repos/`; `.minisprints/` intacto.
- PR final: labels `["state:approved"]`, `run:revisor`/`state:running` retirados; PR cerrado tras capturar la evidencia.

**3.3.2 No regresión (auditada estáticamente):**

- `230/230` (poller), `3` paquetes, `43/43`, `39/39`, `38/38`, desde raíz y `/tmp`; `0` fallos.
- `0` cambios de código; árbol limpio sobre `af9e68a`; `worktree == index`; `0` untracked; `docs/sprints/**`/`skills/**`/`install.sh` intactos.

**3.3.3 Hallazgos y `M4` (cuota Google AI Pro / Jules y decisión Plan A/B):**

- **Hallazgo de robustez:** el reviewer headless devolvió una vez un veredicto inválido (fail-closed → `state:blocked`). Comportamiento correcto de seguridad, pero señal para `Sprint 009` (reintento acotado o endurecimiento del prompt, dentro del presupuesto de 2 corridas).
- **`M4` — datos aportados por el autor (operación, 2026-12-06):**
  - Límite **diario** de **100 tareas** (plan gratuito 15; Ultra 300); **sin techo mensual separado** y **no acumulable** entre días.
  - **Concurrencia máxima: 15 tareas simultáneas** (gratuito 3; Ultra 60); en planes familiares las cuotas son individuales y no se comparten.
  - **Renovación:** ventana móvil de **24 h** (cada cupo se libera 24 h después de la ejecución); al llegar a 15 activas, la tarea 16 **queda en cola**; al tope diario aplica un **hard cap** (sin degradación ni pago extra).
  - **Contexto externo (reportado por el autor):** Google habría anunciado el **cierre de Jules** — modo **solo lectura desde 2026-11-11** (sin nuevas tareas) y **apagado total el 2026-12-31**, unificando funciones en **Google Antigravity**. *(Dato externo no verificado por `@Revisor Técnico`; se registra como aporte del autor.)*
- **Decisión para `Sprint 009`:** **Plan B (`run:ingeniero` local / Antigravity) asciende a ejecutor primario**; Plan A (Jules) queda **deprecado** para ejecución activa. Antes de fin de año conviene exportar scripts/configs de Jules hacia el pipeline `run:ingeniero`/Antigravity.

**Estado tras MS3:** spike real, idempotencia y `M4` certificados; `§7` completo; `ADR-008` sellado en `implementado`.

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
| `remote/poller.sh` | Implementado (`MS2`) — runner `--once`/`--dry-run`/`--strict` |
| `tests/test_remote_poller.sh` | Implementado (`MS1`–`MS2`, `230` tests) — suite sociable `GIVEN/WHEN/THEN/WHY` |
| `README.md` | Implementado (`MS2`) — `Repository Layout` y `Validation` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/lib.sh` y suite sociable inicial en `tests/test_remote_poller.sh` verificados en verde.
- [x] `MS2`: `remote/poller.sh`, pruebas con dobles de frontera + test de inyección y `README.md` verificados en verde.
- [x] `MS3`: spike real `--once` completado sobre PR de prueba con `opencode` headless y cuota real Google AI Pro / Jules medida y documentada en `§3.3` (`M4`: límites/concurrencia y decisión Plan B primario).
- [x] Las 4 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) permanecen en verde sin regresiones.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Librería pura `remote/lib.sh` + suite sociable inicial `tests/test_remote_poller.sh` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Motor `remote/poller.sh` + tests de frontera/inyección + `README.md` | Implementado; auditado `APROBADO para merge` (re-auditoría); registrado en `## 3.2` |
| MS3 | Spike real `--once` (`opencode` headless) + medición empírica cuota Jules | Implementado; `M4` registrado (Plan B primario); `ADR-008` sellado `implementado`; registrado en `## 3.3` |

---

## 9. Features resueltos en este incremento

**MS1 (registrado):**

- Librería pura `remote/lib.sh` con contrato de configuración segura, validación de labels, extracción determinista de `VERDICT:`, idempotencia, truncado UTF-8-safe, resolución de la skill `arquitecto-revisor` y ensamblado de prompt con frontera de confianza; suite sociable `tests/test_remote_poller.sh` (`133` tests `GIVEN/WHEN/THEN/WHY`).

**MS2 (registrado):**

- Motor `remote/poller.sh` GitHub-first con aislamiento, `flock`, `gh --jq`, mínimo privilegio, assert `FETCH_HEAD`, fail-closed de diff, idempotencia y transiciones de labels; parseo robusto (US + `@base64`) de metadata con campos vacíos; `230` tests sociables; `README.md` actualizado.

**MS3 (registrado):**

- Spike real sobre repo descartable: `opencode` headless en entorno restringido, `--dry-run` sin efectos, `--once --strict` con comentario + `state:approved` y re-ejecución idempotente sin duplicado; aislamiento del checkout y `0` cambios de código. `M4` registrado (100 tareas/día, 15 concurrentes, ventana móvil 24 h) con decisión **Plan B (`run:ingeniero`) primario** y Plan A (Jules) deprecado; `ADR-008` sellado `implementado`.

---

## 10. Fuera del incremento actual

- Push automático de `ADR-<NNN>` (`## 3.X`) a la rama del PR (`Sprint 009`).
- Loop de Issues `MSx`, bloque `Prompt Copy/Paste para Jules` y Plan B `run:ingeniero` (`Sprint 009`).
- Iteración remota de PDR/ADR vía `run:arquitecto` y cierre remoto `O5` (`Sprint 010`).
- `systemd --user` timers, integración con `install.sh`, notificaciones push ligeras e identidad bot separada (`Sprint 009`/`011`).
- **Cambio de producto (`Sprint 009`):** con Jules en solo lectura (2026-11-11) y apagado (2026-12-31), el **PDR funcional `pdr-workflow-remoto.md` debe actualizarse** (Plan A deprecado, Plan B primario). Acción de `@Arquitecto`, fuera de `ADR-008`.

---

## Historial

- **2026-12-04 — `Arquitecto`**: inicialización de `ADR-008` tras aprobar `PDR-008` `v1` (con `I1`–`I8` y `M1`–`M5` integrados); estado `en implementación`.
- **2026-12-06 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`2` archivos nuevos; `133/133` lib, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked). Recomendaciones no bloqueantes para `MS2`/`MS3`: parseo de config atómico y directiva `comment-only` en el prompt. `ADR-008` permanece `en implementación` (pendientes MS2–MS3).
- **2026-12-06 — `Revisor Técnico`**: primer dictamen de **MS2** en `REQUIERE AJUSTES` (C1: parseo TSV con `IFS=$'\t'` colapsaba campos vacíos; C2: fail-open de `git diff`). Tras corrección, re-auditoría `APROBADO para merge` (`230/230`, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked) y certificación `## 3.2`: parseo US (`0x1f`) + `@base64`, diff fail-closed, últimos `N` comentarios por registro, directiva `comment-only`. `ADR-008` permanece `en implementación` (pendiente MS3).
- **2026-12-06 — `Revisor Técnico`**: certificación **parcial** de `## 3.3` (**MS3**) sobre evidencia estática del spike real: `opencode` headless restringido, `--dry-run` sin efectos, `--once --strict` con `state:approved` (corrida 2; corrida 1 falló cerrada por veredicto inválido transitorio) e idempotencia sin duplicado; `230/43/39/38` en verde; `0` cambios de código. **Certificación parcial:** `M4` (cuota y decisión Plan A/B) aún pendiente en ese momento.
- **2026-12-06 — `Revisor Técnico`**: registro de **`M4`** con datos aportados por el autor (100 tareas/día, 15 concurrentes, ventana móvil 24 h) y contexto de cierre de Jules (solo lectura 2026-11-11, apagado 2026-12-31, unificación en Antigravity). **Decisión: Plan B (`run:ingeniero`) primario**, Plan A (Jules) deprecado. `§7` completo (`MS3 [x]`, 4 suites `[x]`) y **`ADR-008` sellado en `implementado`**. `git rm` de `pdr-008-ms1.md` queda a cargo del humano en el commit de cierre.
