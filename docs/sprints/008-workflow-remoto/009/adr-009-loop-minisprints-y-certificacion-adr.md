# ADR-009 — Loop Completo de Mini-Sprints (`run:ingeniero` Primario) y Certificación de ADR

| Campo | Valor |
|---|---|
| **ID** | ADR-009 |
| **Título** | Loop Completo de Mini-Sprints (`run:ingeniero` Primario) y Certificación de ADR |
| **Estado** | `en implementación — MS1 registrado; pendiente MS2–MS5` |
| **Fecha** | 2026-12-07 |
| **PDR de origen** | [`pdr-009-loop-minisprints-y-certificacion-adr.md`](pdr-009-loop-minisprints-y-certificacion-adr.md), aprobado tras re-auditoría `v1` e integración `v1.1` (`N1`–`N3`, `M-b`–`M-f`) |
| **Decisiones relacionadas** | [`../pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.1`, `aprobado limpio`); [`../008/adr-008-contrato-remoto-y-spike-headless.md`](../008/adr-008-contrato-remoto-y-spike-headless.md) (`implementado`, sin cambios) |

---

## 1. Contexto

`ADR-008` (`implementado`, `bdbeb09`) estableció la base del flujo remoto GitHub-first (`remote/lib.sh`, `remote/poller.sh` y `230` pruebas sociables) y cerró `M4` promoviendo **Plan B (`run:ingeniero` local)** a ejecutor primario tras la deprecación de Jules (`Plan A`). El PDR Funcional [`pdr-workflow-remoto.md`](../pdr-workflow-remoto.md) (`v4.1`, `aprobado limpio`) y el PDR Técnico [`pdr-009-loop-minisprints-y-certificacion-adr.md`](pdr-009-loop-minisprints-y-certificacion-adr.md) (`v1.1`, `aprobado`) formalizan el loop completo de mini-sprints sobre 1 repositorio *opt-in* con `opencode` headless como objetivo validado para `ENGINEER_CMD` (manteniendo el adaptador configurable).

El diseño particiona la entrega en **5 mini-sprints (`MS1`–`MS5`)** que integran los endurecimientos heredados de `ADR-008` (`@base64` por comentario, reintento único acotado ante veredicto inválido con `rc=0`) y cierran los vectores de privilegios entre los agentes headless y el *poller* gatekeeper (`C1`–`C4`, `N1`–`N3`).

---

## 2. Decisión

Se extiende el runner local `remote/lib.sh` + `remote/poller.sh` (preservando el 100% de compatibilidad con `ADR-008`) para completar el ciclo de mini-sprints bajo el principio **`poller.sh` como único gatekeeper de Git/GitHub**:

1. **Veredicto unificado (`VERDICT:`):** `pr` (`APPROVED`/`NEEDS_CHANGES`), `order` (`GO`/`GO_WITH_ADJUSTMENTS`/`NO_GO`) y `engineer` (`DONE`/`BLOCKED`), fail-closed ante cualquier anomalía.
2. **Defensa en profundidad (`C1`–`C4`, `N1`–`N3`):**
   - Doble frontera fail-closed para `@Ingeniero` (denylist dura + bloque `ALLOWED_PATHS:` obligatorio, cubriendo *untracked* y renombres).
   - Integridad `.git` (snapshot `sha256` de `.git/config`/`.gitattributes`/`.git/hooks/*`, `core.hooksPath=/dev/null`, `--no-verify`, `TRUSTED_REMOTE_URL` explícita con `-c credential.helper='!gh auth git-credential'`).
   - Marcadores de control válidos únicamente si `author.login ∈ TRUSTED_ACTORS`.
   - `env -i` + `AGENT_HOME`/`XDG_*` efímero (`AGENT_CONFIG_SEED`, `AGENT_SANDBOX_CMD` opcional), `remote_sanitize_output` (`gh[pousr]_`, `github_pat_`, claves) y `remote_scan_diff_secrets` pre-push.
   - Revisor 100% solo-lectura en certificación de ADR (`N1`): emite el bloque `<<<ADR_CONTENT_START>>>`..`<<<ADR_CONTENT_END>>>` y `poller.sh` valida `realpath` (`I8`), escribe, commitea y pushea con `CERTIFIED_SHA`.
   - Rollback *best-effort* de `origin/ms/issue-<N>` si `gh pr create` falla tras el push (`N2`).
3. **Entrega incremental en `MS1`–`MS5`:** `MS1` librería pura `remote/lib.sh`; `MS2` hardening `008` + auditoría de Issues `MSx`; `MS3` certificación controlada de `ADR-<NNN>`; `MS4` ejecutor primario `run:ingeniero` + `README.md`; `MS5` validación real en caliente con `opencode` headless sobre repo descartable.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.5` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar `MS5`.

<!-- Los registros incrementales ## 3.1 .. ## 3.5 serán anexados por @Revisor Técnico tras cada APROBADO para merge. -->

### 3.1. MS1 — Extensión de librería pura `remote/lib.sh` y suite sociable (2026-12-07)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`2` archivos: `remote/lib.sh` y `tests/test_remote_poller.sh`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar suites ni builds).

**3.1.1 Construido:**

- `remote/lib.sh` (`1160` líneas): config atómica de 16 claves con rangos, `VERDICT:` unificado (`pr`/`order`/`engineer`), resolver de `ingeniero-sprint`, `ADR:` con `realpath`/anti-symlink, extracción de bloque ADR (N1), `ALLOWED_PATHS` + denylist/frontera (C1/I3/I4), saneo y secret-scan (C4), hash/marcadores/trust (C3) y prompts endurecidos (N1/I3/I4/I5). Pura (sin `gh`/`git`/`eval`/`source`/`jq`/`python3`).
- `tests/test_remote_poller.sh` (`1742` líneas, `100755`): `230` tests previos intactos + `161` nuevos (`391` totales) `GIVEN/WHEN/THEN/WHY`, cubriendo rangos, frontera, ADR symlink/escape, secretos, marcadores y neutralización.

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte de `@Ingeniero`: `bash -n` por archivo OK; `./tests/test_remote_poller.sh` `391/391`; `validate_skills.sh` `3` paquetes; `43/43`; `39/39`; `38/38`; suites desde `/tmp` verdes; librería pura.
- Cruce estático: `352` sitios de `assert_*` + expansiones de loops + incrementos manuales ≈ `391`; `remote/lib.sh` sin `gh`/`git`/`eval`/`source`/`jq`/`python3` ejecutables; `worktree == index`; `0` untracked; `.minisprints/` ignorado; `docs/sprints/**`/`skills/**`/`install.sh`/`remote/poller.sh` intactos.
- Observaciones no bloqueantes para `MS2`/futuro: `AGENT_CONFIG_SEED` con `realpath` (symlinks), `.git-credentials`/`.netrc` en denylist y delimitación de un segundo `ALLOWED_PATHS:`.

**Estado tras MS1:** librería extendida y certificada; pendientes `MS2`–`MS5`. `ADR-009` permanece `en implementación`.

---

## 4. Motivo y alternativas descartadas

- **Dar `GH_TOKEN` / `git push` a `@Ingeniero` o `@Revisor Técnico`:** descartado por violar mínimo privilegio (`I1`); `poller.sh` centraliza toda operación Git/GitHub.
- **Perfil write-capable para `@Revisor Técnico` al certificar ADR:** descartado frente a la opción (a) de `N1` (revisor read-only emitiendo bloque estructurado; `poller.sh` único escritor), que reutiliza el perfil ya validado en `ADR-008` y elimina superficie de escritura del revisor.
- **Exclusión silenciosa de archivos prohibidos:** descartada (`I3`); toda violación de frontera es fail-closed (`state:blocked`, sin push).
- **`agy` headless y `systemd --user` timers en `009`:** pospuestos; `opencode` ya está validado y `ENGINEER_CMD` queda desacoplado para futuros CLIs.

---

## 5. Consecuencias

**Positivas:**
- Completa el ciclo de mini-sprints 100% operable desde GitHub web/App sin copy/paste móvil y sin depender de Jules.
- Garantiza *1 commit MSX = implementación + ADR* en `main` mediante certificación controlada y `Squash & Merge` con `CERTIFIED_SHA`.
- Cierra los vectores de escalada de privilegios entre agente headless y poller (`C1`–`C4`, `N1`–`N3`).

**Restricciones y riesgos:**
- Cada orden `MSx` en Issue debe declarar explícitamente `ALLOWED_PATHS:`.
- Sin `AGENT_SANDBOX_CMD` (p. ej. `bwrap`), `AGENT_HOME` protege frente a lecturas implícitas de `$HOME` pero no aísla rutas absolutas legibles por el UID.
- `remote_scan_diff_secrets` es una defensa heurística de texto plano (no inspecciona binarios ni secretos partidos/codificados).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `remote/lib.sh` | Implementado (`MS1`) — config ampliada, `VERDICT:`, `ADR:`, `ALLOWED_PATHS`, denylist/secret-scan, saneo, `issue_hash` y prompts |
| `remote/poller.sh` | Pendiente (`MS2`–`MS4`) — `@base64` + `TRUSTED_ACTORS`, `env -i`/`AGENT_HOME`, integridad `.git`, Issues `run:revisor`, certificación `ADR` y `run:ingeniero` |
| `tests/test_remote_poller.sh` | Implementado (`MS1`, `391` tests) — ampliación sociable en `MS2`–`MS4` |
| `README.md` | Pendiente (`MS4`) — documentación del flujo `run:ingeniero`, `ALLOWED_PATHS`, `ENGINEER_CMD` y certificación `ADR` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `remote/lib.sh` pura ampliada y suite sociable verificadas en verde.
- [ ] `MS2`: endurecimientos `008` (`@base64`, `TRUSTED_ACTORS`, `env -i`/`AGENT_HOME`, `REVIEWER_MAX_ATTEMPTS`) y auditoría de Issues `MSx` verificados en verde.
- [ ] `MS3`: certificación controlada de `ADR-<NNN>` (revisor read-only `N1`, integridad `.git` `C2`, `realpath` `I8`, `CERTIFIED_SHA`) verificada en verde.
- [ ] `MS4`: ejecutor primario `run:ingeniero` (Issue y PR, doble frontera `C1`, rollback `N2`, presupuesto `1..2`) y `README.md` verificados en verde.
- [ ] `MS5`: validación real en caliente (`--once --strict` con `opencode` headless) del ciclo completo Issue → PR → certificación `ADR` → `Squash & Merge` sobre repo descartable + verificación de aislamiento.
- [ ] Las 4 suites previas del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`) y `tests/test_remote_poller.sh` pasan al 100% desde la raíz y desde `/tmp`.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Extensión de librería pura `remote/lib.sh` + suite sociable | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Hardening `008` (`@base64`, `TRUSTED_ACTORS`, `env -i`/`AGENT_HOME`, retry) + auditoría de Issues `MSx` | Pendiente de implementación y registro |
| MS3 | Certificación controlada de `ADR-<NNN>` (revisor read-only `N1`, integridad `.git`, `CERTIFIED_SHA`) | Pendiente de implementación y registro |
| MS4 | Ejecutor primario `run:ingeniero` (Issue y PR, doble frontera `C1`, rollback `N2`, presupuesto `1..2`) + `README.md` | Pendiente de implementación y registro |
| MS5 | Validación real en caliente (`opencode` headless) sobre repo descartable + cierre | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de certificación incremental por `@Revisor Técnico` en `MS2`–`MS5`.)*

**MS1 (registrado):**

- `remote/lib.sh` extendida: config atómica (16 claves + rangos), `VERDICT:` unificado (`pr`/`order`/`engineer`), resolver de `ingeniero-sprint`, `ADR:` con `realpath`/anti-symlink y extracción de bloque (N1), `ALLOWED_PATHS` + denylist/frontera (C1/I3/I4), saneo/secret-scan (C4), hash/marcadores/trust (C3) y prompts endurecidos; `391` tests sociables.

---

## 10. Fuera del incremento actual

- Iteración remota de PDR/ADR vía `run:arquitecto` (`Sprint 010`).
- Operación multi-repo *opt-in* concurrente y `systemd --user` timers / integración con `install.sh` (`Sprint 010`/`011`).
- Notificaciones push ligeras e identidad bot separada (`Sprint 011`).

---

## Historial

- **2026-12-07 — `Arquitecto`**: inicialización de `ADR-009` tras aprobar `PDR-009` `v1.1` (con `C1`–`C4`, `I1`–`I9`, `N1`–`N3` y `M-a`–`M-f` integrados) y sellar `pdr-workflow-remoto.md` `v4.1` (`aprobado limpio`); estado `en implementación`.
- **2026-12-07 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`2` archivos; `391/391` lib+poller, `43/43`, `39/39`, `38/38`; `worktree == index`; `0` untracked). Ajustes `I1`–`I7`/`M1`–`M8` verificados. Observaciones no bloqueantes para `MS2`: `realpath` del `AGENT_CONFIG_SEED` (symlinks) y `.git-credentials`/`.netrc` en denylist. `ADR-009` permanece `en implementación` (pendientes MS2–MS5).
