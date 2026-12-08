# ADR-010 — Iteración Remota de PDR/ADR (`run:arquitecto`) y Soporte Multi-Repo *Opt-In*

| Campo | Valor |
|---|---|
| **ID** | ADR-010 |
| **Título** | Iteración Remota de PDR/ADR (`run:arquitecto`) y Soporte Multi-Repo *Opt-In* |
| **Estado** | `en implementación` |
| **Fecha** | 2026-12-08 |
| **PDR de origen** | [`pdr-010-arquitecto-remoto-y-multirepo.md`](pdr-010-arquitecto-remoto-y-multirepo.md), aprobado tras re-auditoría `v1` e integración `v1.1` (`C1`–`C4`, `I1`–`I4`, `M1`–`M6`, `N1`–`N2`) |
| **Decisiones relacionadas** | [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.2`, `aprobado limpio`); [`../009/adr-009-loop-minisprints-y-certificacion-adr.md`](../009/adr-009-loop-minisprints-y-certificacion-adr.md) (`implementado`, sin cambios) |

---

## 1. Contexto

`ADR-008` (`bdbeb09`) y `ADR-009` (`b2de35e`) completaron y validaron en caliente el loop remoto de mini-sprints sobre 1 repositorio *opt-in* (`run:revisor`, `run:ingeniero`, certificación controlada de `ADR` con `CERTIFIED_SHA` y `638/638` tests sociables). El PDR Técnico [`pdr-010-arquitecto-remoto-y-multirepo.md`](pdr-010-arquitecto-remoto-y-multirepo.md) (`v1.1`, `aprobado`) formaliza las dos capacidades restantes del mapa de `Sprint 010`:
1. **`[RF-04]` Iteración remota de PDR y ADR vía `run:arquitecto`** (entrevista en Issue + apertura/actualización de PR de documentación sobre `docs/sprints/`, sin `push` a `default_branch`).
2. **`[RF-14]` Operación multi-repo *opt-in*** con aislamiento de estado y fallos por repositorio (`process_repo`), manteniendo `systemd --user` timers y notificaciones para `Sprint 011`.

---

## 2. Decisión

Se extiende `remote/lib.sh` y `remote/poller.sh` preservando 100% de compatibilidad con `ADR-008`/`ADR-009` en **4 mini-sprints (`MS1`–`MS4`)**:

1. **Veredicto unificado con distinción por token (`C3`, `N2`):** `remote_extract_verdict_token*` soporta `pr|order|engineer|architect` (`WAITING_HUMAN`, `READY_FOR_REVIEW`, `BLOCKED`) y `remote_extract_verdict*` delega preservando `rc=0/1/2`.
2. **Frontera estricta de `@Arquitecto` (`C1`, `C2`, `I1`):** solo `.md` bajo `docs/sprints/`, eximiendo `adr-*.md` en borrador del denylist global y bloqueando cualquier edición, "des-sellado", borrado o renombre de un ADR sellado (`implementado`) evaluado contra el blob de `$base_sha`. El PR creado usa `Refs #<N>` sin línea `ADR:` para garantizar auditoría *comment-only* de `@Revisor Técnico`, y nunca pushea a `default_branch`.
3. **Idempotencia por turno confiable (`C4`, `I2`, `I3`, `N1`):** `fetch_comments_split` captura `<id>\x1f<author.login>\x1f<body_b64>` y calcula `LAST_TRUSTED_COMMENT_ID` excluyendo comentarios propios del poller (`<!-- remote-triad:`), evitando bucles de re-ejecución bajo cuenta compartida (`RF-15`).
4. **Multi-repo *opt-in* (`M1`, `M6`) y pulido `MS6`:** refactor a `process_repo` con `local -A seen_items` escopado por `<repo_slug>:<surface>:<N>`, orden determinista de las 6 superficies, aislamiento de fallos por repo y retiro de `state:waiting-human` al aprobar PRs.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.4` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar `MS4`.

<!-- Los registros incrementales ## 3.1 .. ## 3.4 serán anexados por @Revisor Técnico tras cada APROBADO para merge. -->

---

## 4. Motivo y alternativas descartadas

- **Evaluar ADR sellado sobre el worktree post-agente:** descartado (`C1`) porque permite "des-sellar" o borrar el archivo; se evalúa contra el blob en `$base_sha`.
- **Incluir comentarios propios del poller en `LAST_TRUSTED_COMMENT_ID`:** descartado (`C4`) porque rompe la idempotencia bajo cuenta compartida (`RF-15`); se excluyen comentarios con `<!-- remote-triad:`.
- **Incluir línea `ADR:` en PRs de `@Arquitecto`:** descartado (`I1`) para evitar activar la certificación `N1` del revisor sobre ADRs en borrador.
- **Incluir `systemd --user` timers en `Sprint 010`:** pospuesto explícitamente a `Sprint 011`.

---

## 5. Consecuencias

**Positivas:**
- Completa los 3 roles de la tríada en remoto (`run:arquitecto`, `run:revisor`, `run:ingeniero`) 100% operables desde GitHub web/App.
- Protege determinísticamente los ADRs sellados y aísla fallos/estado entre múltiples repositorios *opt-in*.

**Restricciones y riesgos:**
- Disparo manual `--once` hasta `Sprint 011`.
- Sin presupuesto numérico para `run:arquitecto` (loop conversacional controlado por labels humanos).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Pendiente (`MS1`) — `ARCHITECT_*`, `remote_extract_verdict_token*`, frontera `docs/sprints/**/*.md` (exención `adr-*.md`), `remote_is_sealed_adr_file`, `arch_turn_hash`/`marker`, `remote_build_architect_prompt` |
| `remote/poller.sh` | Pendiente (`MS2`–`MS3`) — `fetch_comments_split` 3 campos (`C4`/`N1`), `process_issue_architect`, `process_pr_architect`, `process_repo` multi-repo y retiro de `state:waiting-human` en aprobación |
| `tests/test_remote_poller.sh` | Pendiente (`MS1`–`MS3`) — cobertura sociable completa de `architect`, sellado `$base_sha`, idempotencia `C4` y multi-repo (2 bare repos) |
| `README.md` | Pendiente (`MS3`) — documentación de `run:arquitecto`, `ARCHITECT_CMD` y `REMOTE_REPOS` multi-repo (preservando `T7`/`#36`) |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `remote/lib.sh` pura ampliada y suite sociable verificadas en verde.
- [ ] `MS2`: `run:arquitecto` en Issues y PRs (`C1`/`C4`/`I1`–`I3`/`N1`) + retiro de `state:waiting-human` en aprobación verificados en verde.
- [ ] `MS3`: multi-repo *opt-in* (`process_repo` aislado + 2 bare repos simultáneos) y `README.md` (`T7`/`#36`) verificados en verde.
- [ ] `MS4`: validación real en caliente (`opencode` headless: `remote-arquitecto` + `remote-revisor`) de iteración remota de PDR y tick multi-repo *opt-in* + aislamiento verificado.
- [ ] Las 4 suites previas (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) y `tests/test_remote_poller.sh` pasan al 100% desde raíz y `/tmp`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Extensión de librería pura `remote/lib.sh` (`architect` + `verdict_token`) + suite sociable | Pendiente de implementación y registro |
| MS2 | Motor `remote/poller.sh` (`fetch_comments_split` 3 campos + `run:arquitecto` Issue/PR + retiro `state:waiting-human`) + tests | Pendiente de implementación y registro |
| MS3 | Multi-repo *opt-in* (`process_repo` aislado + 2 bare repos) + `README.md` | Pendiente de implementación y registro |
| MS4 | Validación real en caliente (`remote-arquitecto` + `remote-revisor` + multi-repo) y cierre | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de certificación incremental por `@Revisor Técnico` en `MS1`–`MS4`.)*

---

## 10. Fuera del incremento actual

- `systemd --user` timers e integración con `install.sh` (`Sprint 011`).
- Notificaciones push ligeras e identidad bot separada (`Sprint 011`).

---

## Historial

- **2026-12-08 — `Arquitecto`**: inicialización de `ADR-010` tras aprobar `PDR-010` `v1.1` (con `C1`–`C4`, `I1`–`I4`, `M1`–`M6` y `N1`–`N2` integrados); estado `en implementación`.
