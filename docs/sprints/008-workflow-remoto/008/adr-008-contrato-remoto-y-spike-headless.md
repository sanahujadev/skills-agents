# ADR-008 — Contrato Remoto GitHub-first y Spike Headless Mínimo

| Campo | Valor |
|---|---|
| **ID** | ADR-008 |
| **Título** | Contrato Remoto GitHub-first y Spike Headless Mínimo |
| **Estado** | `en implementación — inicializado; pendiente de MS1` |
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

<!-- Para mini-sprints certificados por @Revisor Técnico, añadir aquí:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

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
| `remote/lib.sh` | Pendiente (`MS1`) — librería pura de contrato y seguridad |
| `remote/poller.sh` | Pendiente (`MS2`) — runner `--once`/`--dry-run`/`--strict` |
| `tests/test_remote_poller.sh` | Pendiente (`MS1`–`MS2`) — suite sociable `GIVEN/WHEN/THEN/WHY` |
| `README.md` | Pendiente (`MS2`) — `Repository Layout` y `Validation` |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `remote/lib.sh` y suite sociable inicial en `tests/test_remote_poller.sh` verificados en verde.
- [ ] `MS2`: `remote/poller.sh`, pruebas con dobles de frontera + test de inyección y `README.md` verificados en verde.
- [ ] `MS3`: spike real `--once` completado sobre PR de prueba con `opencode` headless y cuota real Google AI Pro / Jules medida y documentada en `§3.3`.
- [ ] Las 4 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) permanecen en verde sin regresiones.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Librería pura `remote/lib.sh` + suite sociable inicial `tests/test_remote_poller.sh` | Pendiente de implementación y registro |
| MS2 | Motor `remote/poller.sh` + tests de frontera/inyección + `README.md` | Pendiente de implementación y registro |
| MS3 | Spike real `--once` (`opencode` headless) + medición empírica cuota Jules | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*Pendiente de registro en `MS1`–`MS3` por `@Revisor Técnico`.*

---

## 10. Fuera del incremento actual

- Push automático de `ADR-<NNN>` (`## 3.X`) a la rama del PR (`Sprint 009`).
- Loop de Issues `MSx`, bloque `Prompt Copy/Paste para Jules` y Plan B `run:ingeniero` (`Sprint 009`).
- Iteración remota de PDR/ADR vía `run:arquitecto` y cierre remoto `O5` (`Sprint 010`).
- `systemd --user` timers, integración con `install.sh`, notificaciones push ligeras e identidad bot separada (`Sprint 009`/`011`).

---

## Historial

- **2026-12-04 — `Arquitecto`**: inicialización de `ADR-008` tras aprobar `PDR-008` `v1` (con `I1`–`I8` y `M1`–`M5` integrados); estado `en implementación`.
