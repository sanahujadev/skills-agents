# PDR-001 — Cimientos del Repositorio y Portabilidad de Skills

> Propuesta de Decisión de Diseño. Documento previo al ADR-001.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (la decisión está cerrada; la implementación debe seguir los contratos y gates definidos aquí y documentarse posteriormente en el ADR-001)
> Fecha de propuesta: 2026-11-26
> Última iteración: 2026-11-26
> Requerimientos relacionados: [`../pdr-profesionalizacion-repo.md`](../pdr-profesionalizacion-repo.md)

---

## Contexto

El repositorio `skills-agents` almacena actualmente las skills `arquitecto-sprint` y `arquitecto-revisor` directamente en su directorio raíz, carece de licencia explícita (`LICENSE`), documentación base (`README.md`) y pruebas automatizadas, y mantiene 10 enlaces Markdown acoplados a la ruta local del autor (`file:///home/zitrojj/.agents/skills/...`) repartidos entre `arquitecto-sprint/SKILL.md` (8 ocurrencias) y `arquitecto-revisor/SKILL.md` (2 ocurrencias). Asimismo, en el entorno Fedora 41 verificado están disponibles `bash` (5.2.32), `git` (2.47.1) y copias oficiales locales de `Apache-2.0` bajo `/usr/share/licenses/`, mientras que no existen utilidades externas como `shellcheck`, `bats` ni `shfmt`.

Para habilitar los Sprints `002` (evolución semántica de la tríada de agentes) y `003` (motor del instalador `install.sh` sobre el Hub `~/.agents/skills`), es indispensable establecer primero un árbol de directorios canónico, erradicar cualquier dependencia de rutas de máquina local sin alterar todavía la semántica funcional de las skills existentes, formalizar los archivos base del proyecto público y blindar mediante un validador automatizado determinista y sin dependencias externas que ningún cambio futuro reintroduzca acoplamientos locales ni paquetes de skill malformados.

---

## Decisión propuesta

1. **Reubicación canónica bajo `skills/<skill-slug>/` preservando historial Git**: mover `arquitecto-sprint/` a `skills/arquitecto-sprint/` y `arquitecto-revisor/` a `skills/arquitecto-revisor/` mediante `git mv`, prohibiendo la existencia de archivos `SKILL.md` fuera de `skills/<slug>/SKILL.md` (ni en raíz ni anidados en subdirectorios internos).
2. **Desacoplamiento quirúrgico de rutas sin cambio semántico**: reemplazar únicamente los 10 destinos `file:///home/zitrojj/.agents/skills/<skill>/assets/<archivo>.md` en ambos `SKILL.md` por rutas relativas confinadas al paquete (`assets/<archivo>.md`), posponiendo toda modificación de reglas de negocio, versión de frontmatter o estructura LLM-first al Sprint `002`.
3. **Normalización de higiene Git, licencia verificable offline y documentación pública base**:
   - Incorporar `.gitignore` en la raíz excluyendo explícitamente `.atl/`, `.minisprints/`, `.vscode/`, `.idea/` y archivos temporales de edición (`*~`, `*.swp`, `.DS_Store`).
   - Incorporar en `LICENSE` el texto íntegro oficial sin modificaciones de `Apache License, Version 2.0` (enero 2004), tomado de la fuente local del sistema (`/usr/share/licenses/google-crosextra-caladea-fonts/LICENSE-2.0.txt` o equivalente idéntico) y verificado contra el hash SHA-256 canónico `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`.
   - Crear `README.md` inicial en inglés declarando la identidad del repositorio (*personal-first AI skill dotfiles*, *Linux-only by design*, *no-support SLA*), la estructura de carpetas, el catálogo actual de skills, una guía temporal de enlace manual hacia `~/.agents/skills` (hasta completar `install.sh` en los Sprints `003`–`004`) y la sección de comandos de validación local.
4. **Validador estructural determinista en Bash puro (`tests/validate_skills.sh`) y suite de auto-pruebas independiente del `cwd` (`tests/test_validate_skills.sh`)**: implementar en Bash 5+ con `export LC_ALL=C`, `set -euo pipefail`, resolución de rutas relativa a `"${BASH_SOURCE[0]}"`, recorrido ordenado (`LC_ALL=C sort`), patrón explícito de acumulación sin aborto prematuro y herramientas POSIX estándar (`grep -IEn`, `sed`, `awk`, `find`, `mktemp`), acompañado de una batería de pruebas aisladas en directorios temporales.

---

## Especificaciones Técnicas

### 1. Estructura de Sistema de Archivos y Configuración

Al concluir el Sprint `001`, el árbol versionado del repositorio debe ajustarse exactamente a la siguiente topología:

```text
skills-agents/
├── .gitignore
├── LICENSE
├── README.md
├── docs/
│   └── sprints/
│       ├── pdr-profesionalizacion-repo.md
│       └── 001/
│           ├── pdr-001-cimientos-portabilidad.md
│           └── adr-001-cimientos-portabilidad.md
├── skills/
│   ├── arquitecto-revisor/
│   │   ├── SKILL.md
│   │   └── assets/
│   │       ├── adr-review-template.md
│   │       └── diff-review-template.md
│   └── arquitecto-sprint/
│       ├── SKILL.md
│       └── assets/
│           ├── adr-template.md
│           ├── minisprint-order-template.md
│           └── pdr-template.md
└── tests/
    ├── test_validate_skills.sh
    └── validate_skills.sh
```

### 2. Dominio de Paquetes de Skill e Invariantes (`R1`–`R6`)

El validador opera exclusivamente sobre el dominio de paquetes de skills (`R1`–`R6`) con `export LC_ALL=C` activo desde el arranque y enumeración lexicográfica estable (`find ... | LC_ALL=C sort`). La existencia y contenido de `LICENSE` y `README.md` se verifican en la aceptación del Mini-Sprint 1 (incluyendo `sha256sum` sobre `LICENSE`) y no forman parte de `validate_skills.sh`.

| ID | Invariante | Regla determinista de validación |
|---|---|---|
| **R1** | **Integridad de contenedor `skills/`** | `<root>/skills` debe existir como directorio real, contener al menos un subdirectorio inmediato y **cero entradas que no sean directorios reales** bajo `<root>/skills/*` (incluyendo ocultos: se rechazan archivos regulares sueltos, enlaces simbólicos sueltos o enlaces rotos). |
| **R2** | **Identificador kebab-case y unicidad de `SKILL.md` por paquete** | Cada subdirectorio inmediato `<root>/skills/<slug>` debe cumplir `^[a-z0-9]+(-[a-z0-9]+)*$` (bajo `LC_ALL=C`), contener un archivo regular legible y no vacío `<slug>/SKILL.md`, y **no contener ningún otro archivo llamado `SKILL.md` en subdirectorios anidados** (`<slug>/**/SKILL.md`) para prevenir registros duplicados en escaneos recursivos. |
| **R3** | **Frontmatter YAML íntegro y simétrico** | `SKILL.md` debe iniciar en su línea 1 con `---` y cerrar el bloque frontmatter con otra línea exacta `---`. Dentro del bloque deben existir claves de primer nivel no vacías `name:`, `description:` y `license:`, y el valor de `name` (sin comillas simples o dobles envolventes) debe ser idéntico a `<slug>`. |
| **R4** | **Ausencia de acoplamiento a usuario/máquina local** | Ningún archivo de texto bajo `<root>/skills/**` puede contener el esquema `file://` ni rutas absolutas de directorios personales (`/home/...`, `/Users/...`, `/root`), evaluado con `grep -IEn` (ignorando eventuales binarios sin ruido en `stderr`) usando la expresión ERE definida abajo. *(Decisión deliberada: la notación `~/` en prosa o ejemplos de comandos —como `~/.agents/skills`— es portable, no codifica usuario y es legítima bajo `R4`, quedando únicamente prohibida como destino de enlace Markdown en `SKILL.md` por `R5`).* |
| **R5** | **Confinamiento y existencia de enlaces en `SKILL.md`** | Todo destino de enlace Markdown dentro de `SKILL.md` situado fuera de bloques de código cercados (```` ``` ````) —tanto en formato *inline* `[texto](destino)` como en definiciones por referencia `^[[:space:]]*\[[^]]+\]:[[:space:]]*<?destino>?`— que no inicie con `http://`, `https://`, `mailto:` ni `#`: (a) no debe iniciar con `/` ni `~`, (b) no debe contener segmentos `..` (confinamiento dentro de `<slug>/`), y (c) tras retirar cualquier sufijo `#...`, debe resolver a un archivo o directorio existente dentro de `<root>/skills/<slug>/<destino>`. *(Las plantillas en `assets/*.md` quedan exentas de `R5` por usar marcadores posicionales como `pdr-[NUM]-[slug].md`, pero sí se auditan con `R4`).* |
| **R6** | **Ausencia de skills huérfanas fuera de `skills/`** | Ningún archivo llamado `SKILL.md` puede existir dentro de `<root>` fuera de `<root>/skills/`, podando explícitamente el conjunto alineado con `.gitignore`: `.git`, `.atl`, `.minisprints`, `.vscode` y `.idea`. |

Expresión regular ERE exacta para **R4** (motor `grep -IEn`, bajo `LC_ALL=C`, sin escapes de tabla):

```regex
(file://|(^|[^[:alnum:]_])(/home/[[:alnum:]._-]+|/Users/[[:alnum:]._-]+|/root(/|$)))
```

### 3. Contrato de Interfaz CLI y Manejo de Errores (`tests/validate_skills.sh`)

Patrón obligatorio de compatibilidad con `set -euo pipefail`:
- El script declara `set -euo pipefail` y `export LC_ALL=C`, resuelve su ubicación mediante `SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"`, mantiene un contador global `FAILURES=0` y define `report_failure "<rule>" "<path>" "<detail>"` que escribe `[FAIL][<rule>] <path>: <detail>` en `stderr` e incrementa `FAILURES=$((FAILURES + 1))`.
- Ninguna invocación de `grep`, `awk` o `test` cuya salida distinta de `0` represente ausencia o presencia de infracciones puede ejecutarse como sentencia suelta; todas deben evaluarse dentro de `if grep -IEq ...; then ...; fi` o capturarse explícitamente (distinguiendo `rc=1` de errores `rc=2`) para garantizar recorrido completo sin aborto temprano por `set -e`.
- Al concluir todas las reglas, retorna `0` si `FAILURES == 0` o `1` si `FAILURES > 0`.

| Operación / Invocación | Entrada | Salida y Códigos de Retorno |
|---|---|---|
| `./tests/validate_skills.sh` | Sin argumentos: infiere `<root>` como `$(cd "$SCRIPT_DIR/.." && pwd)`. | `0` si `R1`–`R6` pasan (resumen determinista en `stdout`); `1` si `FAILURES > 0` (listado completo ordenado en `stderr`). |
| `./tests/validate_skills.sh --root <dir>` | `<dir>`: directorio raíz a auditar. | `0` si `<dir>` cumple `R1`–`R6`; `1` ante infracciones de `R1`–`R6`; `2` si falta `<dir>`, no es un directorio existente o se recibe una bandera desconocida. |
| `./tests/validate_skills.sh --help` | Bandera `-h` o `--help`. | `0`, imprimiendo sinopsis de uso en inglés en `stdout`. |

Contrato de la suite `tests/test_validate_skills.sh`:
- Ejecutable desde **cualquier directorio de trabajo (`cwd`)** resolviendo `SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"` y `REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"`, cero dependencias externas y limpieza garantizada con `trap ... EXIT`.
- Verifica sintaxis estática **archivo por archivo** (`for script in "$SCRIPT_DIR/validate_skills.sh" "$SCRIPT_DIR/test_validate_skills.sh"; do bash -n "$script"; done`).
- Cubre con *fixtures* aislados:
  1. Árbol real del repositorio (`"$REPO_ROOT"`, `exit 0`).
  2. *Fixture* válido completo incluyendo en `SKILL.md` enlaces exentos (`https://example.com`, `http://example.com`, `mailto:dev@example.com`, `#anchor`), mención en prosa a `~/.agents/skills`, un enlace inválido dentro de bloque cercado ```` ``` ````, un enlace por referencia válido `[ref]: assets/tpl.md` y un marcador `[doc](pdr-[NUM].md)` dentro de `assets/tpl.md` (`exit 0`).
  3. `skills/` ausente, vacío, con archivo regular suelto o con symlink suelto (`R1`, `exit 1`).
  4. Directorio con mayúsculas/guion bajo, sin `SKILL.md` o con `SKILL.md` anidado en `assets/SKILL.md` (`R2`, `exit 1`).
  5. Frontmatter ausente, sin cierre `---`, clave faltante o `name` distinto al directorio (`R3`, `exit 1`).
  6. Detección de `file://`, `/home/alice/x`, `/Users/bob/x` y `/root/x` tanto en `SKILL.md` como en `assets/tpl.md` (`R4`, `exit 1`).
  7. Enlace roto *inline* `[x](assets/no-existe.md)`, enlace roto por referencia `[r]: assets/no-existe.md`, ruta absoluta `/etc/hosts`, `~/x` como destino de link y escape `../otra/file.md` fuera de bloques cercados en `SKILL.md` (`R5`, `exit 1`).
  8. `SKILL.md` huérfano en raíz detectado (`R6`, `exit 1`) y `SKILL.md` dentro de `.atl/` o `.minisprints/` ignorado (`exit 0`).
  9. Bandera inválida o `--root` inexistente (`exit 2`).

### 4. Flujos Asíncronos

No aplica (ejecución local síncrona en línea de comandos).

### Secuencias Normativas

#### Caso de Uso 1: Migración y Desacoplamiento sin Pérdida de Trazabilidad (MS1)
1. Crear `skills/` y ejecutar `git mv arquitecto-sprint skills/arquitecto-sprint` y `git mv arquitecto-revisor skills/arquitecto-revisor`.
2. Sustituir en ambos `SKILL.md` los 10 prefijos `file:///home/zitrojj/.agents/skills/<skill>/` por `assets/...`, comprobando que no exista ningún cambio semántico adicional.
3. Escribir `.gitignore`, copiar `LICENSE` verificando el SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`, crear `README.md` en inglés (con nota temporal de validación hasta MS2) y dejar el índice listo con `git add -A` para auditoría limpia de `git diff --cached`.

#### Caso de Uso 2: Ejecución de Validación Estructural y Auto-Pruebas (MS2)
1. Ejecutar `tests/test_validate_skills.sh` (desde la raíz o desde otro `cwd`).
2. El *runner* valida sintaxis con `bash -n` sobre cada script individualmente, ejecuta la batería de *fixtures* positivos/negativos comprobando código de retorno e identificador `[FAIL][R#]`, y corre `validate_skills.sh` sobre `"$REPO_ROOT"`.
3. El `trap` remueve el directorio temporal al salir.

### Gates de Migración y Dependencias

- **Separación estricta con el Sprint `002`**: prohibido reescribir `arquitecto-revisor/SKILL.md` a LLM-first, crear `ingeniero-sprint` o cambiar reglas funcionales de `arquitecto-sprint/SKILL.md` en este sprint.
- **Árbol limpio previo a cada Mini-Sprint**: cualquier ajuste documental en `docs/sprints/**` debe quedar confirmado en Git antes de ejecutar un mini-sprint para no mezclar documentos de diseño en el `git diff` del incremento.
- **No intervención sobre `$HOME`**: este sprint opera únicamente dentro del repositorio clonado.

### Criterios de Aceptación

- [ ] `arquitecto-sprint` y `arquitecto-revisor` residen bajo `skills/` vía `git mv`, con exactamente un `SKILL.md` por paquete y ningún `SKILL.md` fuera de `skills/` (`R2`, `R6`).
- [ ] Cero infracciones de `R4` (`file://`, `/home/...`, `/Users/...`, `/root`) en todo `skills/**`, preservando `~/` como notación portable permitida en prosa.
- [ ] Verificación de archivos base: `.gitignore` excluye `.atl/`, `.minisprints/`, `.vscode/`, `.idea/`, `*~`, `*.swp` y `.DS_Store`; `LICENSE` coincide exactamente con el SHA-256 oficial `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`; `README.md` en inglés declara postura *personal-first / Linux-only / no-support* y comandos de validación (validación documental/manual y por hash).
- [ ] `./tests/validate_skills.sh` retorna `0` sobre el repositorio con salida determinista bajo `LC_ALL=C`.
- [ ] `./tests/test_validate_skills.sh` funciona independientemente del `cwd`, verifica `bash -n` archivo por archivo y retorna `0` cubriendo todos los casos positivos, exenciones y fallos de `R1`–`R6` (incluyendo `SKILL.md` anidado y enlaces por referencia) y código `2`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Migración física a `skills/<slug>/` (`git mv`), reemplazo de los 10 enlaces a `assets/...`, normalización de `.gitignore`, incorporación de `LICENSE` (Apache-2.0 con SHA-256 verificado) y `README.md` base en inglés. | PDR-001 aprobado, árbol `docs/sprints/` limpio e inicialización de ADR-001. |
| **MS2** | Implementación de `tests/validate_skills.sh` (`R1`–`R6`, `LC_ALL=C`, `grep -IEn`, enlaces *inline* y por referencia, prohibición de `SKILL.md` anidados) y `tests/test_validate_skills.sh` independiente de `cwd`, más actualización final de la sección de validación en `README.md`. | MS1 completado, auditado y registrado en ADR-001. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Implementar el validador en **Python 3** (`PyYAML`) | Rechazada | Requiere dependencias no incluidas en stdlib o reimplementar igualmente el parseo de delimitadores; Bash 5+ unifica el stack con el futuro `install.sh` y funciona de serie en Fedora. |
| Exigir **Bats + `shellcheck`** | Rechazada | Ausentes en el entorno Fedora 41 verificado; contradice el requisito de cero paquetes externos. |
| Invocar `bash -n archivo1 archivo2` en un solo comando | Rechazada | Verificado empíricamente en Bash 5.2 que solo analiza el primer argumento e ignora errores sintácticos en el segundo; se fija bucle individual por archivo. |
| Prohibir `~/` en `R4` | Rechazada | `~/` es portable en entornos POSIX y necesario en ejemplos legítimos de documentación (`~/.agents/skills`); solo se prohíbe como destino de enlace Markdown local en `R5`. |
| Auditar enlaces Markdown dentro de `assets/*-template.md` con `R5` | Rechazada | Las plantillas usan marcadores posicionales (`pdr-[NUM]-[slug].md`) que producirían falsos positivos. |
| Normalizar `arquitecto-revisor` a LLM-first en este sprint | Rechazada | Degrada la detección de renombres de `git mv` y mezcla cimientos de repo con rediseño de prompts (alcance del Sprint `002`). |

---

## Consecuencias

**Positivas:**
- Repositorio inmediatamente portable, licenciado con hash verificable y libre de acoplamientos al entorno del autor.
- Los invariantes `R2` (sin `SKILL.md` anidados) y `R5` (enlaces *inline* y por referencia confinados) aseguran que cada carpeta `skills/<slug>` sea un paquete autocontenido y libre de duplicados al materializarse en `~/.agents/skills/<slug>` en el Sprint `003`.
- Determinismo e independencia del directorio actual de trabajo garantizados mediante `LC_ALL=C`, ordenamiento explícito y `BASH_SOURCE[0]`.

**Negativas o restricciones:**
- La lista de directorios podados en `R6` (`.git`, `.atl`, `.minisprints`, `.vscode`, `.idea`) debe mantenerse sincronizada si en el futuro se agregan nuevos directorios locales a `.gitignore`.
- El analizador de frontmatter valida delimitadores y claves planas requeridas sin actuar como parser YAML completo.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `skills/arquitecto-sprint/` | Movido desde raíz (`git mv`) y desacoplado de URIs `file://` en `SKILL.md` |
| `skills/arquitecto-revisor/` | Movido desde raíz (`git mv`) y desacoplado de URIs `file://` en `SKILL.md` |
| `.gitignore` | Modificado / consolidado (exclusiones `.atl/`, `.minisprints/`, IDEs y temporales) |
| `LICENSE` | Nuevo (Apache License 2.0 oficial verificada por SHA-256) |
| `README.md` | Nuevo (documentación base en inglés con postura de producto y validación) |
| `tests/validate_skills.sh` | Nuevo (validador CLI determinista `R1`–`R6`) |
| `tests/test_validate_skills.sh` | Nuevo (batería de pruebas automatizadas independiente de `cwd`) |

---

## Historial de revisión

- [2026-11-26] `Arquitecto`: v0 inicial sometida a revisión técnica.
- [2026-11-26] `Revisor Técnico`: v0 — `Aprobado con condiciones` — MS1 desbloqueado; observaciones I1–I7 y M1–M7.
- [2026-11-26] `Arquitecto`: v1 — Incorporadas I1–I7 y M1–M7; documento sellado en `aprobado`.
- [2026-11-26] `Revisor Técnico` + `Arquitecto`: v1.1 — Refinamiento no bloqueante previo a implementación incorporando N1–N5 (`SKILL.md` anidados prohibidos en `R2`, enlaces por referencia en `R5`, independencia de `cwd` en suite, `grep -IEn` en `R4` y decisión explícita sobre `~/`).
