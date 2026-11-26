# Guía Operativa de `arquitecto-sprint`

## 1. Cuándo abrir un PDR funcional frente a un PDR técnico

- Abrir o actualizar `pdr-<feature>.md` con [functional-pdr-template.md](../assets/functional-pdr-template.md) cuando la iniciativa nazca de entrevistas, volcados de negocio o múltiples frentes que requieran alinear alcance, métrica norte, criterios de abandono (*kill criterion*) y mapa de sprints antes de bajar a código.
- Pasar directo a `pdr-<NNN>-<sprint-slug>.md` con [pdr-template.md](../assets/pdr-template.md) cuando el cambio sea puramente técnico, acotado a un único sprint o ya exista un PDR funcional aprobado que lo enmarque.

## 2. Topología `docs/sprints/`, numeración y autonomía de slugs

- **Topología compacta (iniciativa única):**
  - Funcional: `docs/sprints/pdr-<feature>.md`
  - Técnico y ADR: `docs/sprints/<NNN>/pdr-<NNN>-<sprint-slug>.md` y `docs/sprints/<NNN>/adr-<NNN>-<sprint-slug>.md`
- **Topología multi-iniciativa:**
  - Funcional: `docs/sprints/<feature>/pdr-<feature>.md`
  - Técnico y ADR: `docs/sprints/<feature>/<NNN>/pdr-<NNN>-<sprint-slug>.md` y `docs/sprints/<feature>/<NNN>/adr-<NNN>-<sprint-slug>.md`
- **Numeración global:** asignar `<NNN>` de forma correlativa global (`001`..`999`, extensible a `1000+` si se supera) para que cada par PDR/ADR tenga un identificador único en todo el repositorio.
- **Autonomía de `<sprint-slug>`:** elegir un slug descriptivo del objetivo técnico del sprint sin acoplarlo al nombre del producto. En repositorios *brownfield* con estructura previa consolidada, respetar la convención existente.

## 3. Ciclo de vida del buzón efímero `.minisprints/`

1. Comprobar que `.minisprints/` esté ignorado (`git check-ignore -q .minisprints/`) y que `docs/sprints/` esté confirmado en Git antes de emitir la orden.
2. Escribir la orden usando [minisprint-order-template.md](../assets/minisprint-order-template.md) en `.minisprints/pdr-<NNN>-ms<X>.md`.
3. Someter la orden a revisión de `@Revisor Técnico` y actualizarla *in-place* si solicita ajustes.
4. Una vez aprobada (`GO`), entregar la ruta `.minisprints/pdr-<NNN>-ms<X>.md` a `@Ingeniero`.
5. Si el usuario rechaza explícitamente usar `.gitignore`, emitir la orden por pantalla como respaldo sin persistir archivos rastreables.

## 4. Registro incremental simétrico en `ADR-<NNN>`

- Inicializar `adr-<NNN>-<sprint-slug>.md` con [adr-template.md](../assets/adr-template.md) tras aprobar el PDR técnico.
- Al recibir `APROBADO para merge` de `@Revisor Técnico` para cualquier `MSX` (`X=1..N`), anexar de inmediato:
  - `## 3.X Registro incremental: Mini-Sprint X`
  - `### 3.X.1 [Detalles técnicos y contratos implementados]`
  - `### 3.X.2 Cobertura revisada en código`
- Registrar adaptaciones menores de implementación dentro de `## 3.X` sin reabrir el PDR sellado. Reservar un delta o nueva versión del PDR únicamente cuando cambie la arquitectura fundamental o las fronteras de dominio acordadas.

## 5. Bloques de traspaso `agy`-safe

Todo bloque de traspaso para Human-in-the-Loop debe usar cerca ```` ```text ```` en columna 1, contener solo ASCII imprimible (`0x20`–`0x7E`), sin sangría inicial ni líneas mayores a 100 bytes, y referenciar la ruta en disco correspondiente (`docs/sprints/` o `.minisprints/`).

Handoff hacia `@Revisor Técnico` para auditar un PDR, ADR u orden de mini-sprint:

```text
@Revisor Tecnico: auditar el siguiente artefacto en disco antes de continuar.
- Artefacto: docs/sprints/002/pdr-002-ejemplo.md
- Orden asociada (si aplica): .minisprints/pdr-002-ms1.md
- Criterio: verificar contratos, fronteras y ausencia de falsos positivos.
```

Handoff hacia `@Ingeniero` tras obtener `GO` en la orden de mini-sprint:

```text
@Ingeniero: ejecutar la orden aprobada en disco.
- Orden: .minisprints/pdr-002-ms1.md
- Referencia normativa: docs/sprints/002/pdr-002-ejemplo.md
- Cierre: dejar cambios en staging (git add -- ...) sin git commit y reportar verificacion.
```
