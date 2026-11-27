# Guía Operativa de `ingeniero-sprint`

## 1. Protocolo de Preflight Git

1. Ejecutar `git status --porcelain`:
   - **Arranque de mini-sprint nuevo:** debe devolver cadena vacía (`""`). Si hay cambios previos sin confirmar en `docs/sprints/**` o archivos ajenos al incremento, detenerse y pedir al usuario regularizar el repositorio antes de editar.
   - **Ronda de ajustes tras `REQUIERE AJUSTES`:** solo se permiten cambios pertenecientes al mini-sprint en curso.
2. Confirmar que el buzón local está ignorado mediante `git check-ignore -q .minisprints/` antes de operar con órdenes en disco.
3. Ejecutar la línea base de pruebas del repositorio indicada en la orden antes de introducir cambios.

## 2. Disciplina de Implementación y Escalamiento

- Leer la orden en `.minisprints/pdr-<NNN>-ms<X>.md` y contrastarla con el `PDR-<NNN>` y `ADR-<NNN>` en `docs/sprints/`.
- Implementar estrictamente por capas siguiendo las firmas, tipos, invariantes y rutas declaradas.
- Si aparece una contradicción entre la orden y el código real, falta un prerequisito del entorno o se requiere cambiar un contrato público, detenerse sin improvisar y escalar a `@Arquitecto` con la evidencia exacta observada.

## 3. Staging Explícito Preventivo y Cierre

- Nunca ejecutar `git commit`, `git push` ni cambios de rama sin orden explícita del usuario.
- Indexar exclusivamente las rutas declaradas en la orden con `git add -- <rutas>` (y `git rm -- <ruta>` si la orden pide bajas o renombres).
- Verificar antes de entregar el reporte usando [execution-report-template.md](../assets/execution-report-template.md):
  1. `git check-ignore -q .minisprints/` (si existe `.minisprints/`).
  2. `test -z "$(git ls-files --others --exclude-standard)"` (cero archivos *untracked*).
  3. `test -z "$(git diff --name-only)"` (*worktree* idéntico al índice).
  4. `git diff --cached --name-status` restringido a las rutas de la orden.

## 4. Bloques de Traspaso `agy`-safe

Todo bloque de traspaso debe abrirse con ```` ```text ```` en columna 1, usar solo ASCII imprimible (`0x20`–`0x7E`), sin sangría inicial ni líneas mayores a 100 bytes, y referenciar `.minisprints/`, `docs/sprints/` o `git diff --cached`.

Handoff hacia `@Revisor Técnico` al entregar un mini-sprint listo en *staging*:

```text
@Revisor Tecnico: auditar git diff --cached del incremento completado.
- Orden: .minisprints/pdr-002-ms2.md
- Estado: checks en verde, worktree igual al indice y archivos staged segun la orden.
```

Handoff hacia `@Arquitecto` cuando se detecta un bloqueo o contradicción técnica:

```text
@Arquitecto: ejecucion detenida por bloqueo tecnico o contradiccion de contrato.
- Orden: .minisprints/pdr-002-ms2.md
- Referencia: docs/sprints/002/pdr-002-workflow-triada-agentes.md
- Detalle: revisar evidencia adjunta antes de reanudar implementacion.
```
