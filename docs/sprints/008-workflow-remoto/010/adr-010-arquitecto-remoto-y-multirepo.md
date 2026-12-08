# ADR-010 — Iteración Remota de PDR/ADR (`run:arquitecto`) y Soporte Multi-Repo *Opt-In*

| Campo | Valor |
|---|---|
| **ID** | ADR-010 |
| **Título** | Iteración Remota de PDR/ADR (`run:arquitecto`) y Soporte Multi-Repo *Opt-In* |
| **Estado** | `en implementación — MS1–MS3 registrados; pendiente MS4` |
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

### 3.1. MS1 — Extensión de librería pura `remote/lib.sh` para `run:arquitecto` (2026-12-08)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`2` archivos: `remote/lib.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.1.1 Construido:**

- `remote/lib.sh`: config atómica ampliada a `18` claves (preservando `ARCHITECT_CMD`) con `ARCHITECT_SKILL_DIR` (default vacío) y `ARCHITECT_TIMEOUT_SEC` (`60..3600`, default `480`); `remote_extract_verdict_token`/`_token_file` con superficie `architect` (`WAITING_HUMAN`/`READY_FOR_REVIEW`/`BLOCKED`) y `remote_extract_verdict*` delegando a token + mapeo `state:*` preservando `rc=0/1/2` (`C3`/`N2`); `remote_resolve_architect_skill` (espejo del de ingeniero, fail-fast); `remote_check_architect_boundary` (solo `.md` bajo `docs/sprints/`, con `adr-*.md` exento del denylist global únicamente aquí, `C2`); `remote_is_sealed_adr_file` (detección de `| **Estado** | \`implementado\` |`, case/space tolerante, `C1`); `remote_architect_turn_hash` con delimitador NUL (`A1`) + `remote_architect_turn_marker`; `remote_build_architect_prompt` (`I4`). Pureza semántica preservada.
- `tests/test_remote_poller.sh` (`+232`): `+93` tests (`731` totales) sociables `GIVEN/WHEN/THEN/WHY` cubriendo config 18 claves/atomicidad, tokens y mapeo `rc`, resolución de skill, frontera con exención `adr-*.md` (y confirmación de que `remote_is_denied_path` sigue denegándolos para `@Ingeniero`), sellado `case/space`, hash resistente a colisión por `\n`, marcador y neutralización de prompt.

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` OK; `./tests/test_remote_poller.sh` `731/731`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; `/tmp`; `worktree == index`; `0` untracked; `remote/poller.sh`/`README.md`/`docs/sprints/**`/`skills/**`/`install.sh` intactos.
- Verificación: `N2` (delegación `remote_extract_verdict*` preserva `state:*` y `rc=0/1/2`; `engineer BLOCKED`→`rc=0`), `A1` (NUL, sin colisión por `\n`), `A2` (`_token_file` ausente→`BLOCKED`/`rc=1`), `M1` (`IMPLEMENTADO`/espacios), `M3` (`18` claves), `C1`/`C2`/`C3`/`I1`/`I4` integrados; pura.
- Observaciones no bloqueantes: la regex de sellado exige la celda `implementado` exacta (aceptable; prefijo como mejora futura); el test end-to-end de `C4` (re-disparo real) corresponde a `MS2`.

**Estado tras MS1:** librería extendida y certificada; pendientes `MS2`–`MS4`. `ADR-010` permanece `en implementación`.

### 3.2. MS2 — Motor `run:arquitecto` (Issue/PR) + `fetch_comments_split` 3 campos (2026-12-08)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS2 (`2` archivos: `remote/poller.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.2.1 Construido:**

- `remote/poller.sh` (`+1006/−92`): `fetch_comments_split` a `<id>\x1f<author.login>\x1f<body_b64>` (`N1`) con `LAST_TRUSTED_COMMENT_ID` que excluye los comentarios propios del poller (`<!-- remote-triad:`, `C4`), preservando `trusted_comments_file`, `trusted_last_comments_file` y `context_comments_file`; `architect_cmd_validate`/`architect_skill_resolve` (resolución perezosa); `validate_architect_output_and_commit` (`C1` sellado contra `git show "$base_sha:<p>"`, cubriendo edición/“des-sellado”/borrado/renombre; `C2` frontera; `C4` secret-scan multi-commit + *untracked*; `Co-Authored-By`; commit con identidad fallback); `process_issue_architect` y `process_pr_architect` (`WAITING_HUMAN`/`READY_FOR_REVIEW`, rama `arch/issue-<N>` + PR `Refs #<N>` **sin `ADR:`** `I1`, rollback `N2`, sin push a `default_branch`, idempotencia por turno `C4`/`I3`); retiro de `state:waiting-human` en `process_pr` (ambas ramas de aprobación, cierre `MS6`); loop de 6 superficies con dedup por repo y `usage()`.
- `tests/test_remote_poller.sh` (`+411`): `+75` tests (`806` totales) cubriendo feedback del ingeniero (`trusted_last_comments_file`), `WAITING_HUMAN`/`READY_FOR_REVIEW` (Issue/PR), idempotencia + “Turno 2” + attacker, dirty tree, ADR sellado (editar/borrar), frontera, symlink, rollback `N2`, actualización de PR existente, default/cross, dry-run y retiro de `state:waiting-human`.

**3.2.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` OK; `./tests/test_remote_poller.sh` `806/806`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; `/tmp`; `worktree == index`; `0` untracked; `remote/lib.sh`/`README.md`/`docs/sprints/**`/`skills/**`/`install.sh` intactos.
- Verificación: `C4`/`N1` (3 campos, ids `cid_<n>` deterministas/únicos, exclusión de marcadores), `C1` (blob base; editar/borrar/renombrar sellado → `SEALED_ADR`), `C2` (solo `.md` bajo `docs/sprints/`), `I1` (PR `Refs #<N>` sin `ADR:` → auditoría comment-only), `N2` (rollback), `fetch_comments_split` preserva `trusted_last_comments_file` (test `FEEDBACK_MARKER_XYZ`), loop 6 superficies, `state:waiting-human` retirado en aprobación.
- Observación no bloqueante (advisory para MS4/PDR): el hash de turno del PR incluye `head_before`; el push propio de `READY_FOR_REVIEW` cambia el head, por lo que un re-add sin nuevo input no hace `IDEMPOTENT-SKIP` en el PR (el flujo de Issue sí es idempotente). Fiel al PDR `v1.1`; se difiere su evaluación a MS4.

**Estado tras MS2:** motor `run:arquitecto` (Issue/PR) y migración a 3 campos certificados; pendientes `MS3`–`MS4`. `ADR-010` permanece `en implementación`.

### 3.3. MS3 — Multi-repo *opt-in* (`process_repo` aislado) + `README.md` (2026-12-08)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS3 (`3` archivos: `remote/poller.sh`, `tests/test_remote_poller.sh`, `README.md`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.3.1 Construido:**

- `remote/poller.sh` (`+148`): refactor del loop a `process_repo "$repo_slug"` con `local -A seen_items=()` y claves `${repo_slug}:pr:<num>`/`:issue:<num>` (`M1`), orden determinista de 6 superficies (`M6`), `_repo_surface_error` para fallos de `list`/superficie que incrementan `blocked_count` y **no abortan el tick**, invocación externa defensiva `if ! process_repo` (contención `set -e`, `A1`), `repo_processed` (ítems despachados) y resumen `[REPO <slug>]` solo en modo real (`M1`); en `process_pr_architect` `READY_FOR_REVIEW` se emiten **ambos** marcadores de turno (`head_before` + `new_head_sha`), haciendo idempotente el re-disparo en PR sin nuevo input (cierre advisory `MS2`).
- `tests/test_remote_poller.sh` (`+300`): `+26` tests (`832` totales) con routing opt-in del mock por `--repo` (`MOCK_GH_MULTI`, sin romper los `806` de 1 repo): 2 bare repos simultáneos (mismo `#1`), fallo de `list` aislado, fallo **intra-superficie** (`fail_view`), dry-run multi-repo (`REPO-ERROR` sin `[REPO ...]`) e idempotencia del PR arquitecto tras `READY_FOR_REVIEW`.
- `README.md` (`+3`): documentación de `run:arquitecto` (`ARCHITECT_*`, frontera `docs/sprints/**/*.md`, ADRs sellados) y `REMOTE_REPOS` multi-repo con aislamiento de clones/baselines/dedup/fallos, preservando `T7`/`#36`.

**3.3.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` OK; `./tests/test_remote_poller.sh` `832/832`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39` (T7); `38/38` (#36); `/tmp`; `worktree == index`; `0` untracked; `remote/lib.sh`/`docs/sprints/**`/`skills/**`/`install.sh` intactos.
- Verificación: `M1` (`seen_items` local, claves por repo), `M6` (orden 6 superficies), `A1` (fallos aislados list/intra-superficie + contención `set -e`), `A2` (doble marcador; `IDEMPOTENT-SKIP` sin segundo push/comentario/agente), `M2` (README con `T7`/`#36` intactos).
- Observaciones no bloqueantes: el resumen `[REPO ...]` se omite si falla el primer `list` del repo (traza por `log`); `errexit` desactivado dentro de `process_repo` (las superficies manejan sus errores).

**Estado tras MS3:** multi-repo aislado y `README.md` certificados; pendiente `MS4`. `ADR-010` permanece `en implementación`.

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
| `remote/lib.sh` | Implementado (`MS1`) — `ARCHITECT_*`, `remote_extract_verdict_token*`, frontera `docs/sprints/**/*.md` (exención `adr-*.md`), `remote_is_sealed_adr_file`, `arch_turn_hash`/`marker`, `remote_build_architect_prompt` |
| `remote/poller.sh` | Implementado (`MS2`–`MS3`) — `fetch_comments_split` 3 campos (`C4`/`N1`), `validate_architect_output_and_commit`, `process_issue_architect`, `process_pr_architect` (doble marcador de turno), retiro de `state:waiting-human`, y `process_repo` multi-repo aislado |
| `tests/test_remote_poller.sh` | Implementado (`MS1`–`MS3`, `832` tests) — incluye 2 bare repos simultáneos y fallos aislados |
| `README.md` | Implementado (`MS3`) — documentación de `run:arquitecto`, `ARCHITECT_CMD` y `REMOTE_REPOS` multi-repo (preservando `T7`/`#36`) |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/lib.sh` pura ampliada y suite sociable verificadas en verde.
- [x] `MS2`: `run:arquitecto` en Issues y PRs (`C1`/`C4`/`I1`–`I3`/`N1`) + retiro de `state:waiting-human` en aprobación verificados en verde.
- [x] `MS3`: multi-repo *opt-in* (`process_repo` aislado + 2 bare repos simultáneos) y `README.md` (`T7`/`#36`) verificados en verde.
- [ ] `MS4`: validación real en caliente (`opencode` headless: `remote-arquitecto` + `remote-revisor`) de iteración remota de PDR y tick multi-repo *opt-in* + aislamiento verificado.
- [ ] Las 4 suites previas (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) y `tests/test_remote_poller.sh` pasan al 100% desde raíz y `/tmp`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Extensión de librería pura `remote/lib.sh` (`architect` + `verdict_token`) + suite sociable | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Motor `remote/poller.sh` (`fetch_comments_split` 3 campos + `run:arquitecto` Issue/PR + retiro `state:waiting-human`) + tests | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2` |
| MS3 | Multi-repo *opt-in* (`process_repo` aislado + 2 bare repos) + `README.md` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.3` |
| MS4 | Validación real en caliente (`remote-arquitecto` + `remote-revisor` + multi-repo) y cierre | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de certificación incremental por `@Revisor Técnico` en `MS4`.)*

**MS1 (registrado):**

- `remote/lib.sh`: config `ARCHITECT_SKILL_DIR`/`ARCHITECT_TIMEOUT_SEC` (18 claves), `remote_extract_verdict_token*` (`architect` + delegación con `rc=0/1/2`), `remote_resolve_architect_skill`, `remote_check_architect_boundary` (exención `adr-*.md` `C2`), `remote_is_sealed_adr_file` (`C1`), `remote_architect_turn_hash`/`marker` (NUL `A1`) y `remote_build_architect_prompt` (`I4`); `731` tests sociables.

**MS2 (registrado):**

- `remote/poller.sh`: `fetch_comments_split` 3 campos `<id>\x1f<author>\x1f<body>` con `LAST_TRUSTED_COMMENT_ID` excluyendo marcadores del poller (`C4`); `validate_architect_output_and_commit` (`C1` sellado base-blob, `C2`, `C4`); `process_issue_architect`/`process_pr_architect` (`WAITING_HUMAN`/`READY_FOR_REVIEW`, PR `Refs #<N>` sin `ADR:` `I1`, rollback `N2`, sin push a `default_branch`); retiro de `state:waiting-human` en aprobación (cierre `MS6`); loop de 6 superficies; `806` tests sociables. Advisory: idempotencia PR tras `READY_FOR_REVIEW` (self-push en el hash) para MS4/PDR.

**MS3 (registrado):**

- `remote/poller.sh`: `process_repo` multi-repo aislado (`seen_items` local por repo, orden de 6 superficies, aislamiento de fallos list/intra-superficie sin abortar el tick, `[REPO ...]` resumen) y doble marcador de turno en `process_pr_architect READY_FOR_REVIEW` (`head_before`+`new_head_sha`, cierre advisory MS2). `README.md`: docs de `run:arquitecto` + `REMOTE_REPOS` (preservando `T7`/`#36`). `832` tests sociables (2 bare repos, fallos aislados, idempotencia PR tras push).

---

## 10. Fuera del incremento actual

- `systemd --user` timers e integración con `install.sh` (`Sprint 011`).
- Notificaciones push ligeras e identidad bot separada (`Sprint 011`).

---

## Historial

- **2026-12-08 — `Arquitecto`**: inicialización de `ADR-010` tras aprobar `PDR-010` `v1.1` (con `C1`–`C4`, `I1`–`I4`, `M1`–`M6` y `N1`–`N2` integrados); estado `en implementación`.
- **2026-12-08 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `731/731`, `43/43`, `39/39`, `38/38`, `3` paquetes; `worktree == index`; `0` untracked). Verificados `C3`/`N2` (delegación preserva `state:*` y `rc=0/1/2`), `C2` (exención `adr-*.md` solo en `remote_check_architect_boundary`; `remote_is_denied_path` intacto para `@Ingeniero`), `C1` (`remote_is_sealed_adr_file` case/space), `A1` (hash NUL anti-`\n`), `A2` (`_token_file` ausente→`BLOCKED`/`rc=1`), `M1`/`M3` y `I1`/`I4`; pureza preservada. Observaciones no bloqueantes: regex de sellado con celda exacta; test e2e `C4` en `MS2`. `ADR-010` permanece `en implementación` (pendientes MS2–MS4).
- **2026-12-08 — `Revisor Técnico`**: certificación `## 3.2` de **MS2** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `806/806`, `43/43`, `39/39`, `38/38`, `3` paquetes; `worktree == index`; `0` untracked). Verificados `C4`/`N1` (3 campos, ids `cid_<n>` deterministas/únicos, exclusión de marcadores), `C1` (sellado base-blob; editar/borrar/renombrar → `SEALED_ADR`), `C2` (frontera), `I1` (PR `Refs #<N>` sin `ADR:`), `N2` (rollback), preservación de `trusted_last_comments_file` (test de feedback), loop de 6 superficies y retiro de `state:waiting-human`. Observación advisory para MS4/PDR: idempotencia de PR tras `READY_FOR_REVIEW` (el push propio cambia `head_before`). `ADR-010` permanece `en implementación` (pendientes MS3–MS4).
- **2026-12-08 — `Revisor Técnico`**: certificación `## 3.3` de **MS3** tras `APROBADO para merge` del `git diff --cached` (`3` archivos; `832/832`, `43/43`, `39/39`, `38/38`, `3` paquetes; `worktree == index`; `0` untracked). Verificados `process_repo` (seen_items local por repo, orden 6 superficies), `A1` (fallos list/intra-superficie aislados + contención `set -e`), `A2` (doble marcador de turno; `IDEMPOTENT-SKIP` sin segundo push/comentario/agente), `M1`/`M2` (resumen por repo; README con `T7`/`#36` intactos). Observaciones no bloqueantes: resumen `[REPO ...]` omitido si falla el primer `list`; `errexit` desactivado dentro de `process_repo`. `ADR-010` permanece `en implementación` (pendiente MS4).
