# PDR Funcional — Ergonomía del Flujo Remoto (`zpoller`, TUI de `remote.conf` y `--with-remote`)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `aprobado limpio — implementación completa (017–018)` (`v2.2` — actualizado tras cierre de `ADR-018` `implementado`, `71dc7da`)
> **Fecha de creación:** 2026-12-11
> **Última actualización:** 2026-12-11
> **Cliente / Product Owner:** `zitrojj` (`sanahujadev` en GitHub)
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** la capa de **ergonomía operativa** sobre el flujo remoto asíncrono (`remote/poller.sh` y `remote/lib.sh`, implementados en `ADR-008`–`010`), compuesta por: (1) un **asistente guiado de configuración** para crear, editar y validar `remote.conf` sin edición manual propensa a errores; (2) la fachada CLI **`zpoller`** para programar, controlar e inspeccionar el *poller* periódico apoyándose en el servicio de usuario del sistema (`systemd --user` + `journald`); y (3) la integración ***opt-in* no bloqueante (`--with-remote`)** en `install.sh` siguiendo la misma postura zero-deps de `ADR-016`.
- **Para quién es:** para el autor (`sanahujadev`), operando en Linux/Fedora cuando desea configurar repositorios *opt-in*, dejar el *poller* observando GitHub cada N minutos en segundo plano, consultar estado/errores rápidamente y pausar o reanudar la automatización sin memorizar comandos de administración ni editar archivos de configuración a mano.
- **Métrica norte:**
  - Configurar o editar `remote.conf` con validación garantizada en **< 60 segundos** mediante `zpoller config`, sin errores de sintaxis ni claves desconocidas.
  - Activar, pausar, reanudar, disparar manualmente o inspeccionar errores del *poller* periódico en **1 comando corto** (`zpoller init/status/pause/resume/run/log/uninstall`).
  - Ofrecer el bootstrap remoto y el alias `zpoller` de forma *opt-in* desde `install.sh` (`--with-remote`) degradando limpiamente (`exit 0`) si falta `gh` o `gh auth`, manteniendo el **100% de compatibilidad zero-deps** en el flujo por defecto.

---

## 1. Resumen Ejecutivo

La iniciativa `008-workflow-remoto` (`ADR-008`–`ADR-010`) entregó un motor sólido y probado (`remote/lib.sh` + `remote/poller.sh`, `840/840` tests), pero su operación cotidiana todavía exige tres pasos manuales con fricción alta:

1. **Creación manual de `remote.conf` (`R-003`):** si `~/.config/skills-agents/remote.conf` no existe, `remote/poller.sh` falla y el usuario debe escribir a mano un archivo `KEY=VALUE` recordando hasta 18 claves válidas.
2. **Disparo manual de cada tick (`R-001`):** hoy el usuario debe ejecutar `./remote/poller.sh --once` manualmente o armar a mano la programación periódica del sistema (incluyendo la pérdida de `PATH` en servicios de usuario no interactivos).
3. **Instalación desconectada de `install.sh` (`R-003`):** al igual que ocurría con `skills-memory` antes de `ADR-016`, el instalador principal no ofrece un punto de entrada *opt-in* para verificar prerrequisitos remotos, guiar el bootstrap de `remote.conf` y habilitar el alias `zpoller`.

Esta iniciativa promueve **`R-003`** (completo) y la automatización periódica de **`R-001`** desde [`docs/roadmap.md`](../../roadmap.md) en **dos sprints cortos (`017`–`018`)**, delegando scheduling y rotación de logs al sistema operativo y reutilizando el contrato normativo de `remote/lib.sh`.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **Sin asistente guiado para `remote.conf`** | Crear o ajustar repositorios, actores confiables y comandos de agente a mano genera errores evitables y bloquea el primer `--dry-run`. |
| **Ejecución periódica manual** | Tener que recordar ejecutar cada tick a mano (o mantener un bucle abierto en una terminal) rompe la promesa de operar desde fuera de la PC. |
| **Entorno mínimo en ejecuciones en segundo plano** | Un servicio de usuario en Fedora no hereda `~/.bashrc` ni rutas de usuario como `~/.local/share/pnpm` (`opencode`), provocando fallos silenciosos si no se preserva explícitamente el entorno operativo. |
| **Sin acceso rápido a estado y logs de errores** | Consultar la última corrida, la próxima ejecución o filtrar fallos/`state:blocked` exige memorizar comandos largos del sistema. |
| **Desconexión con `install.sh`** | No existe un flujo *opt-in* (`--with-remote`) que verifique `gh`/`gh auth`, ofrezca bootstrap de `remote.conf` y configure el alias `zpoller` con limpieza garantizada en `uninstall`. |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Principios Rectores (Invariantes de Producto)

1. **Sin daemons ni rotación artesanal:** la ejecución periódica y el almacenamiento/rotación de logs descansan 100% en las capacidades nativas del sistema (`systemd --user` + `journald` en Linux/Fedora); `zpoller` es únicamente la fachada ergonómica en Bash puro.
2. **Una sola fuente de verdad del contrato `remote.conf`:** el asistente reutiliza el validador normativo de `remote/lib.sh` (nunca duplica reglas de parsing ni permite guardar un archivo que `poller.sh` rechazaría).
3. **Cero ruptura de `011 RF-08` (flujo por defecto zero-deps de `install.sh`):** sin `--with-remote` en modo no interactivo, `install.sh` conserva comportamiento idéntico sin depender de `gh` ni de `systemd`.
4. **Prohibida la edición silenciosa de configuraciones externas:** ni el asistente ni `install.sh` modifican configuraciones de clientes de agentes ni el rc de shell sin confirmación explícita o bandera *opt-in*.
5. **Seguridad y control humano preservados:** `zpoller` nunca introduce auto-encadenamiento ni altera los gates `run:*` / `state:*` de `ADR-008`–`010`.

### 3.2 Asistente Guiado de Configuración de `remote.conf` (`R-003`)

- **[RF-01] Flujo guiado canónico y modo scriptable para `remote.conf` (`zpoller config`):**
  - Permite crear desde cero o editar un archivo `remote.conf` existente (ubicado en `${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf` por defecto, configurable), precargando valores actuales y preservando claves avanzadas no editadas.
  - En terminal interactiva (TTY), guía al usuario en modo canónico por las claves principales (repositorios *opt-in* con ayuda de detección del repo Git actual, actores confiables, comandos headless por rol y parámetros operativos con defaults seguros de `remote/lib.sh`).
  - Soporta operación no interactiva por argumentos y modo de solo validación (verificar un archivo existente sin editarlo).
- **[RF-02] Validación pre-guardado, backup y escritura atómica (`0600`):**
  - Antes de persistir cambios, valida el archivo candidato contra `remote/lib.sh`; si es inválido, rechaza el guardado explicando el error sin corromper el archivo previo.
  - Soporta vista previa sin escritura, crea backup al sobrescribir una configuración existente y escribe de forma atómica con permisos restrictivos (`0600`).

### 3.3 Fachada Operativa `zpoller` (`R-001`)

- **[RF-03] Inicialización y programación periódica (`zpoller init`):**
  - Valida precondiciones (`remote.conf` válido, `gh` disponible y autenticado, servicio de usuario operativo).
  - Configura la ejecución periódica apuntando al *poller* del repositorio con intervalo configurable (default `5m`), preservando el entorno `PATH` necesario para resolver los CLIs locales en segundo plano, y avisa (sin ejecutar `sudo`) si conviene habilitar persistencia sin sesión iniciada (*linger*).
- **[RF-04] Control operativo del ciclo de vida (`status`, `pause`, `resume`, `run`, `log`, `uninstall`):**
  - **`status`:** resume si la automatización está activa, pausada o no inicializada, última/próxima ejecución y repositorios habilitados.
  - **`pause` / `resume`:** detiene o reanuda la ejecución periódica sin borrar la programación ni `remote.conf`.
  - **`run`:** dispara un tick inmediato (en modo real dejando trazabilidad en el log del sistema, o en modo simulación sin mutar GitHub).
  - **`log`:** consulta la bitácora del servicio con seguimiento en vivo, ventana temporal y filtro de errores (`state:blocked` / fallos).
  - **`uninstall`:** detiene y elimina la programación periódica preservando intacto `remote.conf` del usuario.

### 3.4 Integración *Opt-In* en `install.sh` y Función Interactiva `zpoller` (`R-003`, `I2`, `I3`)

- **[RF-05] Activación explícita *opt-in* y bootstrap de `remote.conf` en `install.sh` (`I2`):**
  - Incorpora `--with-remote` (y `--with-zpoller-alias`, que requiere `--with-remote`) más una oferta opcional post-TUI en modo canónico (misma postura que `--with-memory` en `ADR-016`).
  - Ejecuta pre-checks *fail-fast* no bloqueantes de existencia/ejecutabilidad de `remote/zpoller.sh`, disponibilidad de `gh`, `gh auth status` y `systemd --user`; si alguno falla, explica qué falta y degrada con **`exit 0`** sin afectar las skills instaladas.
  - **Bootstrap de `remote.conf` (`I2`):** tras superar los pre-checks, si `remote.conf` ya existe lo valida sin sobrescribirlo (advirtiendo si es inválido sin bloquear); si **no existe**, en modo interactivo (TTY, sin `--yes`) ofrece ejecutar `zpoller config` para crearlo en el momento, y en modo no interactivo (`--yes`, `--dry-run` o sin TTY) no inventa repositorios e imprime la instrucción exacta para crearlo (`zpoller config`), terminando con **`exit 0`**.
- **[RF-06] Función de shell interactiva `zpoller` ligada al repo y limpieza en `uninstall` (`I3`):**
  - La función interactiva `zpoller` se escribe en bloque delimitado e idempotente en el rc detectado por `$SHELL` (`bash`/`zsh`/`fish`, mismo patrón de `ADR-016`) apuntando a la **ruta absoluta real `<repo>/remote/zpoller.sh`** resuelta por `install.sh` (ligada explícitamente a la ubicación del repositorio clonado, documentado para el usuario). Nunca se escribe en silencio.
  - `install.sh uninstall` limpia el bloque delimitado `zpoller` del rc de forma **idempotente y no bloqueante** (aunque nunca se haya instalado), **sin borrar `remote.conf` ni deshabilitar/eliminar units de `systemd --user`** (gestionados exclusivamente por `zpoller uninstall`).

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Notificaciones push externas (`ntfy`/email) e identidad bot separada con branch protection:** permanecen diferidas en [`docs/roadmap.md`](../../roadmap.md) (`R-001`) hasta observar fricción real.
- **Daemon propio en Go/Python o archivos de log artesanales con rotación manual:** descartados; `systemd --user` + `journald` ya proveen scheduling, lock y rotación en Fedora/Linux.
- **TUI raw-mode compleja para 18 claves:** descartada; se adopta flujo guiado canónico con preservación de claves avanzadas.
- **Autoeditar configuraciones de clientes (`opencode.json`, etc.) o ejecutar `sudo`:** prohibido.
- **Soporte no-Linux / sistemas sin `systemd --user` para la programación periódica:** fuera de alcance (`zpoller config` y `zpoller run --dry-run` operan sin `systemd`, mientras `init`/`pause`/`resume` reportan el pre-check fallido).

---

## 5. Mapa de Sprints Planificados

> Convención de carpetas vigente: `docs/sprints/017-remote-ergonomia/<NNN>/` con numeración global única continuando tras `ADR-016`. Promueve `R-003` (completo) y los timers de `R-001` en [`docs/roadmap.md`](../../roadmap.md); los embeddings opcionales de [`014-memoria-portable`](../014-memoria-portable/pdr-memoria-portable.md) (`v2.5`) quedan renumerados al **`Sprint 019` opcional**.

| Sprint | Ruta normativa | Objetivo funcional | Estado |
|---|---|---|---|
| **`017`** | `docs/sprints/017-remote-ergonomia/017/` | **Asistente de `remote.conf` y fachada `zpoller` (`systemd --user` + `journald`):** `remote/zpoller.sh` con `config` (flujo guiado canónico + validación contra `remote/lib.sh` + backup/atómico `0600`), `init` (`--every`, preservación de `PATH`), `status`, `pause`, `resume`, `run`, `log` y `uninstall`, más suite sociable aislada `tests/test_zpoller.sh`. | `implementado` (`ADR-017`, `92c0bf2`) |
| **`018`** | `docs/sprints/017-remote-ergonomia/018/` | **Integración *opt-in* en `install.sh` (`--with-remote`, `--with-zpoller-alias`):** pre-checks fail-fast no bloqueantes (`gh`/`gh auth`/`systemctl --user`), oferta de bootstrap `zpoller config` (`I2`), prompt post-TUI canónico, función interactiva `zpoller` apuntando a `<repo>/remote/zpoller.sh` con limpieza en `uninstall` (`I3`), tests en `tests/test_install.sh` y actualización de `README.md`. | `implementado` (`ADR-018`, `71dc7da`) |

---

## 6. Criterios de Éxito

- [x] `zpoller config` permite crear/editar `~/.config/skills-agents/remote.conf` en modo guiado canónico (y validar/simular sin mutar) garantizando que el archivo resultante pasa `remote_load_config` de `remote/lib.sh` con permisos `0600` (`ADR-017`, `457d85c`).
- [x] `zpoller init` valida precondiciones, programa el timer con `PATH` operativo y permite operar el ciclo completo (`status`, `pause`, `resume`, `run`, `log`, `uninstall`) sin editar units ni memorizar flags de `systemctl`/`journalctl` (`ADR-017`, `92c0bf2`).
- [x] `./install.sh` sin `--with-remote` conserva el 100% de su postura zero-deps; con `--with-remote` valida pre-checks, ofrece bootstrap de `remote.conf` (`I2`), instala la función `zpoller` (`<repo>/remote/zpoller.sh`) si se solicita, limpia el bloque en `uninstall` sin tocar `remote.conf`/units (`I3`) y degrada limpiamente (`exit 0`) si falta `gh` o `gh auth` (`ADR-018`, `85a96e5`/`71dc7da`).
- [x] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh` `50/50`, `test_remote_poller.sh` `840/840`, `tests/test_zpoller.sh` `26/26`, `memory/scripts/test_install_memory.sh` `83/83` y `cd memory && go test ./...` `9/9`) pasan al 100% sin regresiones (`ADR-018`, `71dc7da`).

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Desajuste de `PATH` en servicios de usuario:** si la programación periódica no captura las rutas donde viven `opencode`/`gh`/`git`, los ticks fallarán en segundo plano aunque `--once` funcione en terminal.
  - **Tests acoplados al `systemd` del host:** la suite `tests/test_zpoller.sh` debe correr 100% aislada con dobles de frontera (`MOCK_BIN`), sin tocar el `systemd` real.
  - **Reubicación del clon local:** al apuntar la función `zpoller` a `<repo>/remote/zpoller.sh`, mover la carpeta del repositorio exige re-ejecutar el registro del alias (documentado explícitamente).
- **Kill Criterion (medible):** la iniciativa se recorta o detiene si:
  - `zpoller init` falla al ejecutar `poller.sh` en segundo plano por pérdida de `PATH`/entorno en Fedora sin solución determinista.
  - La integración `--with-remote` introduce alguna regresión en los 44 tests previos de `tests/test_install.sh` o rompe la garantía zero-deps del flujo por defecto.

---

## 8. Preguntas Abiertas para el Cliente

*Sin preguntas bloqueantes abiertas: la renumeración de embeddings (`017` → `019`), la promoción de `R-003`/`R-001` en `docs/roadmap.md`, el bootstrap guiado dentro de `--with-remote` (`I2`) y el target absoluto `<repo>/remote/zpoller.sh` (`I3`) quedan cerrados en esta v2.*

---

## 9. Historial de Iteraciones

- **2026-12-11 — v1 (`Arquitecto` + `zitrojj`)**: levantamiento inicial promoviendo `R-003` (TUI/bootstrap de `remote.conf` + `install.sh --with-remote`) y timers `systemd --user` de `R-001` bajo `017-remote-ergonomia` (`Sprints 017`–`018`).
- **2026-12-11 — v1 (`Revisor Técnico`)**: `Aprobado con condiciones` (`.minisprints/pdr-remote-ergonomia-review.md`, sin `🔴`). Condiciones `I1` (aplicar renumeración `017→019` y `promoted` en roadmap en el mismo cambio), `I2` (definir bootstrap de `remote.conf` en `--with-remote`) e `I3` (ruta absoluta `<repo>/remote/zpoller.sh` + limpieza en `uninstall`), más `M1`–`M7`.
- **2026-12-11 — v2 (`Arquitecto`)**: integración completa de `I1` (renumeración aplicada en `014-memoria-portable` `v2.5`, `011-memoria-arquitectonica-mcp` `v2.5` y `docs/roadmap.md`), `I2` (oferta/validación de `zpoller config` en `--with-remote`), `I3` (función `zpoller` apuntando a `<repo>/remote/zpoller.sh` + limpieza en `uninstall` sin borrar `remote.conf`/units) y `M7` (detalles técnicos derivados a `PDR-017` `v0`). Lista para cierre junto a `PDR-017` `v0`.
- **2026-12-11 — v2 (`Revisor Técnico`)**: `Aprobado limpio` (`.minisprints/pdr-remote-ergonomia-review.md`, Re-auditoría v2). Luz verde para sellar `PDR-017` y abrir `ADR-017`.
- **2026-12-11 — v2.1 (`Arquitecto`)**: actualización post-cierre de `ADR-017` (`implementado`, `92c0bf2`): Sprint `017` marcado `implementado`, criterios `§6` de `zpoller` tildados y Sprint `018` pasado a `en planificación` (`PDR-018` `v0`).
- **2026-12-11 — v2.2 (`Arquitecto`)**: cierre de la iniciativa `017-remote-ergonomia` (`017`–`018`) tras sellar `ADR-018` (`implementado`, `71dc7da`): Sprint `018` marcado `implementado` y `4/4` criterios de éxito de `§6` completados con todas las suites del repositorio en verde (`test_install.sh` `50/50`, `test_zpoller.sh` `26/26`, `test_remote_poller.sh` `840/840`, `test_install_memory.sh` `83/83`, `go test ./...` `9/9`).
