# ADR-013 — Integración del Contrato MCP en la Tríada (`v4.3`) y Validación Cross-Repo

| Campo | Valor |
|---|---|
| **ID** | ADR-013 |
| **Título** | Integración del Contrato MCP en la Tríada (`v4.3`) y Validación Cross-Repo |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-09 |
| **PDR de origen** | [`pdr-013-integracion-trinidad-y-validacion-cross-repo.md`](pdr-013-integracion-trinidad-y-validacion-cross-repo.md), aprobado tras auditoría `v0` e integración `v1` (`C1`–`C3`, `D1`) |
| **Decisiones relacionadas** | [`../pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2.2`, `aprobado limpio`); [`../011/adr-011-nucleo-datos-e-ingestor-go.md`](../011/adr-011-nucleo-datos-e-ingestor-go.md) (`implementado`, `e2dd8f9`); [`../012/adr-012-servidor-mcp-stdio-y-curacion.md`](../012/adr-012-servidor-mcp-stdio-y-curacion.md) (`implementado`, `05f2474`) |

---

## 1. Contexto

Con `ADR-011` (`e2dd8f9`) y `ADR-012` (`05f2474`) sellados `implementado`, el subpaquete aislado `memory/` expone el servidor MCP `stdio` `skills-memory` con rol inmutable server-side (`architect`=8 tools, `reviewer`=9 tools, `human`=10 tools), instalador *opt-in* fuera de `$PATH` y plantillas para `opencode` y Antigravity.

El PDR Técnico [`pdr-013-integracion-trinidad-y-validacion-cross-repo.md`](pdr-013-integracion-trinidad-y-validacion-cross-repo.md) (`v1`, `aprobado`) integra el contrato MCP con **degradación elegante** en `arquitecto-sprint` (`v4.3`) y `arquitecto-revisor` (`v4.3`), mantiene `ingeniero-sprint` (`v2.1`) sin acceso al MCP (`RF-03`/`RF-08`), actualiza `tests/test_triad_skills.sh` y `README.md` raíz preservando `T3`–`T7` y `#36`, y valida en caliente el escenario cross-repo + drift + degradación sin binario MCP en **2 mini-sprints (`MS1`–`MS2`)**.

---

## 2. Decisión

1. **Divulgación progresiva estricta (`v4.3` / `v4.3` / `v2.1`):**
   - `skills/arquitecto-sprint/SKILL.md` (`4375` B) y `skills/arquitecto-revisor/SKILL.md` (`4486` B, margen `14` B) suben a `v4.3`, compactando redacción redundante hacia sus guías existentes para quedar **`<= 4450` bytes (`LC_ALL=C`) y `120..600` palabras (`C3`)**, preservando los `6` encabezados H2 y todos los literales `T6-c` previos + `references/memory-mcp.md`.
   - El protocolo detallado vive en `skills/arquitecto-sprint/references/memory-mcp.md` y `skills/arquitecto-revisor/references/memory-mcp.md`, cumpliendo `T4` (`C1`), `T5` *link confinement* (`C2`) y `T6` en bloques `text` (`C3`).
   - `skills/ingeniero-sprint/SKILL.md` permanece intacta en `v2.1` (`RF-03`).
2. **Proyecciones y degradación elegante (`RF-03`, `RF-08`, `I2`, `I5`, `D1`):**
   - `@Arquitecto` opera contra `skills-memory-architect`: lee/escribe exclusivamente Capa 3 en gates de decisión, más `memory_repos` (metadatos `slug`/`last_ingested_sha` sin `root_path`, admisible conforme a `ADR-012` sin violar `RF-03`, `D1`).
   - `@Revisor Técnico` opera contra `skills-memory-reviewer`: lee Capas 1–3, inyecta el bloque obligatorio `Invariantes de Capa 2` en toda auditoría de orden `MSx` (incluso `GO` limpio, `I2`), escribe Capa 2 solo en `APROBADO para merge` o bloqueo/incidente confirmado, y permanece solo-lectura en PRs de documentación (`I5`).
   - Si el MCP no está instalado o no responde, ambas skills degradan elegantemente (*no-op* sin bloqueo ni error).
3. **Tests y documentación raíz:**
   - `tests/test_triad_skills.sh` valida `T2` (`4.3`/`4.3`/`2.1`), `38` literales `T6-c` (`references/memory-mcp.md` en `arquitecto-sprint` y `arquitecto-revisor`) y caso negativo `#40`.
   - `README.md` raíz documenta `v4.3`/`v4.3`/`v2.1` y una sección breve *opt-in* apuntando a `memory/README.md`, preservando los `7` tokens `T7` y `#36` de `test_install.sh`.
4. **Validación cross-repo en caliente (`MS2`):**
   - Cero cambios de código; prueba real sobre DB/repos temporales (`cross_repo_contract`, `Invariantes de Capa 2`, drift `active -> needs_review -> active`), degradación sin `skills-memory` en `$PATH` y no-regresión completa.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1` y `## 3.2` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar `MS2`.

<!-- Los registros incrementales ## 3.1 .. ## 3.2 serán anexados por @Revisor Técnico tras cada APROBADO para merge. -->

---

### 3.1. MS1 — Integración MCP en `arquitecto-sprint`/`arquitecto-revisor` (`v4.3`) (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`6` archivos). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.1.1 Construido:**

- `skills/arquitecto-sprint/SKILL.md` y `skills/arquitecto-revisor/SKILL.md` → `v4.3`: compactación *in-place* de prosa no normativa (`LC_ALL=C`: sprint `4415` B/`527` palabras; revisor `4236` B/`568` palabras), regla breve de memoria MCP con puntero literal `references/memory-mcp.md`, `6` H2 y todos los literales `T6-c` preservados; `## References` permanece en cada `SKILL.md`; `ingeniero-sprint` (`v2.1`, `3620` B) intacta.
- `skills/arquitecto-sprint/references/memory-mcp.md` (nuevo): `@Arquitecto` sobre `skills-memory-architect` (Capa 3 + `memory_repos` `D1`), escritura solo en gates de decisión con `source`, degradación elegante (`RF-08`); limpio `T4`/`T5`/`T6`.
- `skills/arquitecto-revisor/references/memory-mcp.md` (nuevo): `@Revisor Técnico` sobre `skills-memory-reviewer` (lectura L1–L3, escritura L2 solo en cierre/bloqueo), inyección obligatoria `Invariantes de Capa 2` (`I2`), solo-lectura en PRs de doc (`I5`), degradación (`RF-08`); limpio `T4`/`T5`/`T6`.
- `tests/test_triad_skills.sh`: `T2` (`4.3`/`4.3`/`2.1`), `T6-c` `38` literales (`13/12/13`), caso negativo `#40` (quitar `references/memory-mcp.md` falla `T6`); suite `40/40`.
- `README.md` raíz: `Available Skills` `v4.3`/`v4.3`/`v2.1` (notas MCP; ingeniero sin acceso) + sección `Optional Architectural Memory (memory/)`; `T7` (`7` tokens) y `#36` preservados.

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: 5 suites Bash `3`/`43`/`40`/`38`/`840` desde raíz y `/tmp` (rutas absolutas); `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; instalador `31/31`; `bash -n`; `git diff` de `skills/ingeniero-sprint`, `install.sh` y `memory/` vacío; `worktree == index`; `0` untracked; 6 rutas; sin `commit`/`push`.
- Verificación: `T3` (`≤4450` B, `120..600` palabras, 6 H2), `T4`/`T5`/`T6` en `references/memory-mcp.md`, `T6-c` `38`, `T7` `7`, `#36`, `D1`, `I2`, `I5`, `RF-08`. Observación no bloqueante: el reporte dice `workflow-guide 2` bloques ` ```text ` (real: 3); sin impacto en gates.

**Estado tras MS1:** integración MCP y documentación certificadas; pendiente `MS2` (validación cross-repo + sellado). `ADR-013` permanece `en implementación`.

---

### 3.2. MS2 — Validación cross-repo en caliente y cierre (2026-12-10)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el reporte de validación cross-repo en caliente de MS2 (`0` cambios de código). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites). `ADR-013` sellado `implementado`.

**3.2.1 Construido (validación, sin código):**

- Aislamiento: DB real (`~/.local/share/skills-agents-memory/memory.db`) ausente antes/después; todo en `mktemp -d`; binario aislado `10,466,321 B`, `0755`, fuera de `$PATH`.
- Ingesta Capa 1 (reviewer): `sanahujadev/skills-agents` `59` commits/`266` files/`26` docs y `local/demo-api` `1` commit/`1` file; `Incomplete=false`; `memory_repos` sin `root_path` (`I2`/`D1`).
- Cross-repo (`architect`, Capa 3): `contract-640a17e0c72772be` (SLUG_A) y `contract-412eac418336dc30` (SLUG_B) enlazados con `cross_repo_contract`; `context_pack(ID_C1)` muestra la arista en `cross_repo_edges` con `0` invariants/gotchas/related_docs; `impact("src/email.go")` sin `layer1`/`layer2`.
- `@Revisor Técnico` (`I3`): `invariant-6cfc92aaf3c1f49f` `active` con `verified_commit=aa3fa4e`; nuevo commit `f0f78d0` sobre `src/email.go` → re-ingesta `drift_marked=1` → `needs_review` con marcador `[needs_review]`; `memory_status` `active` con `verified_commit=f0f78d0` → vuelve a `active` sin marcador.
- Degradación (`RF-08`, proxy de no dependencia): sin `skills-memory` en `$PATH`; `./install.sh --dry-run` `0`; `XDG` vacío; 5 suites `3`/`43`/`40`/`38`/`840` (raíz + `/tmp`).

**3.2.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: Go `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; instalador `31/31` (raíz+`/tmp`); 5 suites `3`/`43`/`40`/`38`/`840` (raíz+`/tmp`); `git status`/`git diff --cached`/untracked vacíos; `ADR-013` intacto por `@Ingeniero`; sin `commit`/`push`.
- Verificación: `ADR-013 §7` completo (`MS1`–`MS2`); `cross_repo_contract` L3→L3, drift `I3` (`isCommitAfter`), re-verificación `needs_review→active`, `I2`/`D1`, `RF-08` y `0` regresiones.

**Estado tras MS2:** `ADR-013` **`implementado`** (Sprint 013 cerrado; completa los 5 criterios del PDR Funcional `§6` y habilita el *kill criterion* de 3 semanas).

---

## 4. Motivo y alternativas descartadas

- **Incrustar el protocolo MCP completo en `SKILL.md`:** descartado porque excedería el techo duro `T3 <= 4500` bytes (`arquitecto-revisor` tiene solo `14` bytes de margen) y cargaría tokens innecesarios en repos sin MCP.
- **Dar acceso MCP a `ingeniero-sprint`:** descartado (`RF-03`/`C1`); `@Ingeniero` recibe invariantes curados vía `@Revisor Técnico` (`I2`).
- **Acoplar `install.sh` raíz al binario `skills-memory`:** descartado (`RF-08`); `memory/` permanece *opt-in*.

---

## 5. Consecuencias

**Positivas:**
- Completa los 5 criterios de éxito del PDR Funcional (`pdr-memoria-arquitectonica-mcp.md` `§6`) y habilita las 3 semanas de uso real del *kill criterion*.
- Mantiene `T3 <= 4450` bytes, degradación elegante verificada y `0` impacto en `install.sh`.

**Restricciones y riesgos:**
- Tras mergear `MS1`, re-ejecutar `./install.sh` para sincronizar `v4.3` en el Hub `~/.agents/skills/`.
- `Sprint 014` (embeddings locales) permanece opcional sujeto a las métricas reales tras 3 semanas de uso.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `skills/arquitecto-sprint/` | Implementado (`MS1`) — `SKILL.md` `v4.3` (`<= 4450` B), `references/memory-mcp.md`, `references/workflow-guide.md` |
| `skills/arquitecto-revisor/` | Implementado (`MS1`) — `SKILL.md` `v4.3` (`<= 4450` B), `references/memory-mcp.md`, `references/review-criteria.md` |
| `tests/test_triad_skills.sh` | Implementado (`MS1`) — `T2` (`4.3`/`4.3`/`2.1`), `T6-c` (`38` literales) y caso negativo `#40` |
| `README.md` | Implementado (`MS1`) — `Available Skills` (`v4.3`/`v4.3`/`v2.1`) + sección *opt-in* `memory/`, preservando `T7`/`#36` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `arquitecto-sprint` (`v4.3`) y `arquitecto-revisor` (`v4.3`) integrados con `references/memory-mcp.md` (`<= 4450` B, `120..600` palabras, `T4`/`T5`/`T6`), `ingeniero-sprint` (`v2.1`) intacta, `tests/test_triad_skills.sh` (`40/40`) y `README.md` raíz (`T7`/`#36` intactos).
- [x] `MS2`: validación cross-repo real en caliente (2 repos Git, `cross_repo_contract`, `Invariantes de Capa 2`, drift `needs_review` + re-verificación), prueba de degradación elegante sin binario MCP y `0` regresiones en Go + instalador + 5 suites Bash.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Integración MCP en `arquitecto-sprint`/`arquitecto-revisor` (`v4.3`), `references/memory-mcp.md`, `tests/test_triad_skills.sh` (`40/40`) y `README.md` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Validación cross-repo en caliente + degradación elegante + no-regresión + sellado | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2`; ADR sellado `implementado` |

---

## 9. Features resueltos en este incremento

*(Certificación incremental completa: `MS1`–`MS2`. `ADR-013` sellado `implementado`.)*

**MS1 (registrado):**

- `arquitecto-sprint` (`v4.3`): `SKILL.md` compactado in-place (`4415` B/`527` palabras, 6 H2, `T6-c` preservados) + `references/memory-mcp.md` (Capa 3 + `memory_repos` `D1`, `RF-08`). `arquitecto-revisor` (`v4.3`): `SKILL.md` (`4236` B/`568` palabras) + `references/memory-mcp.md` (L1–L3 lectura, L2 escritura en cierre, `I2`/`I5`, `RF-08`). `ingeniero-sprint` `v2.1` intacta. `tests/test_triad_skills.sh` `40/40` (`T2` `4.3`, `T6-c` `38`, `#40`). `README.md` `v4.3`/`v4.3`/`v2.1` + sección opt-in (`T7`/`#36` intactos). Sin cambios de código.

**MS2 (registrado — cierre):**

- Validación cross-repo real en caliente (cero cambios de código) sobre `sanahujadev/skills-agents` + `local/demo-api` con DB/`XDG` temporales (DB real ausente): `cross_repo_contract` L3→L3 entre dos `contract`, `0` fugas L1/L2 en `architect`; `invariant` en `src/email.go` con `verified_commit=SHA_INIT`, drift `active→needs_review` (`drift_marked=1`) y re-verificación `needs_review→active` con `verified_commit=SHA_NEW` (`I3`); bloque `Invariantes de Capa 2` (`I2`); degradación `RF-08` (proxy de no dependencia) y `0` regresiones (Go 6 + vet; instalador `31/31`; 5 suites `3/43/40/38/840` raíz+`/tmp`). **`ADR-013` sellado `implementado`.**

---

## 10. Fuera del incremento actual

- Embeddings locales opcionales y auditoría asistida de vigencia (`Sprint 014`, sujeto al *kill criterion* tras 3 semanas de uso real).

---

## Historial

- **2026-12-09 — `Arquitecto`**: inicialización de `ADR-013` tras aprobar `PDR-013` `v1` (integradas condiciones `C1`–`C3` y clarificación `D1`); estado `en implementación`.
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`6` archivos; `worktree == index`; `0` untracked; fronteras `ingeniero-sprint`/`install.sh`/`memory/` intactas). Verificados `T3` (`LC_ALL=C`: sprint `4415` B/`527` palabras; revisor `4236` B/`568` palabras; 6 H2), `T4`/`T5`/`T6` en `references/memory-mcp.md` (x2), `T6-c` `38` (`13/12/13`), caso `#40`, `T7` (`7`) y `#36`; 5 suites `3`/`43`/`40`/`38`/`840` (raíz+`/tmp`); Go 6 paquetes + `go vet`; instalador `31/31`; `D1`/`I2`/`I5`/`RF-08`. Observación no bloqueante: reporte dice `workflow-guide 2` bloques `text` (real 3). `ADR-013` permanece `en implementación` (pendiente MS2).
- **2026-12-10 — `Revisor Técnico`**: cierre `## 3.2` y **sellado `implementado`** de `ADR-013` tras `APROBADO para merge` de la validación cross-repo en caliente de **MS2** (`0` cambios de código). Evidencia: `sanahujadev/skills-agents` (`59c/266f/26d`) + `local/demo-api` (`1c/1f`), `Incomplete=false`; `cross_repo_contract` entre `contract-640a17e0c72772be`/`contract-412eac418336dc30` con `0` fugas L1/L2 en `architect`; `invariant-6cfc92aaf3c1f49f` (`active`, `verified_commit=aa3fa4e`) → drift `drift_marked=1` → `needs_review` → re-verificación `active` con `verified_commit=f0f78d0` (`I3`); bloque `Invariantes de Capa 2` (`I2`); degradación `RF-08` (proxy no-dependencia); Go 6 + `go vet`; instalador `31/31`; 5 suites `3/43/40/38/840` (raíz+`/tmp`); DB real ausente; `git`/índice limpios; sin `commit` de código. `ADR-013` **`implementado`** (`Sprint 013` cerrado; última etapa obligatoria de la iniciativa).
