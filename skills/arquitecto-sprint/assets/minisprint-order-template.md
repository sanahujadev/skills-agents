# Mini-Sprint [X] (PDR-<NNN> / ADR-<NNN>): [Título del Mini-Sprint]

> **Buzón efímero local (no versionar en Git):** `.minisprints/pdr-<NNN>-ms<X>.md`
> **Origen normativo:** `docs/sprints/<NNN>/pdr-<NNN>-<sprint-slug>.md` y `docs/sprints/<NNN>/adr-<NNN>-<sprint-slug>.md`

**Objetivo:** [Propósito exacto y valor técnico del incremento en 1 o 2 líneas concretas]

---

### 0. Precondiciones de Entorno y Git (Obligatorias antes de tocar código)
1. Verificar árbol limpio (`test -z "$(git status --porcelain)"`) y `docs/sprints/` confirmado en Git; detenerse si existen cambios previos sin confirmar.
2. Confirmar que el buzón está ignorado (`git check-ignore -q .minisprints/pdr-<NNN>-ms<X>.md`).
3. **Gobernanza condicional:** comprobar si existen `AGENTS.md` y `docs/technical-notes.md`. Si existen, acatar sus wrappers, convenciones y líneas rojas prohibidas; si no existen, continuar sin fallar con los estándares de la tríada.
4. **Ajustes de revisión (`GO con ajustes`):** leer `.minisprints/pdr-<NNN>-ms<X>-review.md` desde disco (o las observaciones `🟡/🟢` en pantalla como respaldo), integrar directamente las no decisionales y reportarlas en el cierre.
5. Ejecutar la línea base de pruebas del repositorio antes de editar.

---

### 1. Alcance y Orden de Ejecución (Contratos y Decisiones Técnicas)
> **Principio para el Arquitecto:** No describas solo el "qué"; debes comprometerte y definir el "CÓMO". Modela las decisiones técnicas concretas (firmas exactas, semántica operativa, reglas de dominio y límites de frontera) para que el dueño/auditor pueda analizarlas y debatirlas antes de que el implementador toque código.

1. **Contratos, Interfaces y Firmas Explícitas:**
   - [Definir las firmas exactas de métodos/funciones nuevas o extendidas: nombre, parámetros tipados, retornos y excepciones tipadas lanzadas.]
   - [Semántica operativa e idempotencia: qué ocurre si el recurso ya está en el estado meta (no-op), qué ocurre si falla una llamada externa y cómo se garantiza la consistencia.]
   - [Límites y fronteras de módulo: qué tipos de datos cruzan el puerto y cuáles permanecen estrictamente internos al módulo (evitar leaky abstractions).]

2. **Modelo de Dominio, Invariantes y Reglas de Negocio:**
   - [Reglas y algoritmos de negocio deterministas: fórmulas exactas, resolución de casos de borde (ej. zonas horarias, orden cronológico, gaps/overlaps, redondeos).]
   - [Invariantes inmutables que jamás deben violarse y excepciones de dominio correspondientes.]

3. **Capa de Aplicación y Secuencia de Orquestación:**
   - [Secuencia de ejecución en los casos de uso: orden fail-fast, validaciones tempranas vs defensivas, y revalidaciones previas a I/O sensible.]
   - [Estrategia de compensación o rollback si una operación posterior falla.]
   - [Consumo granular de contexto: extraer solo los datos requeridos por cada puerto colaborador sin acoplamientos indebidos.]

4. **Infraestructura, Adaptadores y Persistencia:**
   - [Mappers, persistencia, consultas y sanitización de datos externos.]
   - [Compatibilidad histórica: cómo se tratan campos ausentes o nulos en registros previos sin romper lectura ni forzar fallbacks peligrosos.]

5. **Entrada, Controladores y API (si aplica):**
   - [Rutas, DTOs, verbos, formatos de entrada y mapping explícito de códigos de estado / excepciones.]
   - [Coexistencia de contratos públicos vs administrativos o internos.]

---

### 2. Pruebas de Aceptación (Matriz de Casos y Comportamiento Esperado)
| Caso / Escenario | Entrada / Condición | Resultado Esperado |
|---|---|---|
| [Escenario de éxito 1] | [Condición de entrada o estado] | [Comportamiento, estado final o respuesta exacta] |
| [Escenario de éxito 2] | [Condición de entrada o estado] | [Comportamiento, estado final o respuesta exacta] |
| [Caso Borde / Regla de negocio] | [Valor límite, horario crítico o transición] | [Comportamiento determinista esperado] |
| [Caso de Error / Rechazo] | [Dato inválido o infracción temporal/dominio] | [Excepción tipada / código HTTP / mensaje seguro] |
| [Fallo de Servicio Externo] | [Error de red / rechazo de gateway externo] | [Compensación ejecutada / error controlado sin fugas] |

---

### 3. Archivos Principales
*(Rutas relativas completas de los archivos a crear o modificar en el repositorio)*
- `[ruta/al/archivo-existente-1.ext]` — [Modificación: qué cambia y qué contratos respeta]
- `[ruta/al/archivo-nuevo-2.ext]` (Nuevo) — [Propósito y responsabilidad arquitectónica]

---

### 4. Pruebas a Extender o Crear
*(Archivos de test específicos y escenarios que deben verificar)*
- `[ruta/al/archivo-test-existente.ext]` — [Nuevos casos de prueba a cubrir]
- `[ruta/al/archivo-test-nuevo.ext]` (Nuevo) — [Cobertura de invariantes, casos borde y matriz de aceptación]

---

### 5. Riesgos a Observar, Anti-Patrones y Peligros Ocultos
- [Trampas de acoplamiento, suposiciones no verificadas o dependencias circulares a evitar]
- [Riesgos de concurrencia, estados intermedios o llamadas asíncronas no idempotentes]
- [Posibles regresiones con callers existentes del sistema]

---

### 6. Fuera de Alcance (Este Mini-Sprint NO Resuelve)
- [Lo que explícitamente se difiere a mini-sprints posteriores para evitar scope creep y mantener la frontera acotada]

---

### 7. Verificación Prevista y Cierre en Staging
*(Adaptar según el stack tecnológico del proyecto; usar banderas explícitas de fallo en bucles, `bash -n` archivo por archivo en scripts shell y distinción explícita de `rc=0/1/2` en `grep` para evitar falsos positivos)*
- **Tests focalizados:** `[Comando para correr solo las pruebas de este incremento]`
- **Suite completa:** `[Comando de suite general del proyecto]`
- **Formateo y linter:** `[Comando de linter/formateador del proyecto]`
- **Staging explícito preventivo:** `git add -- <archivos principales y tests declarados>`
- **Higiene Git final:** verificar `test -z "$(git ls-files --others --exclude-standard)"` y `test -z "$(git diff --name-only)"` (`worktree == index`).
- **Criterio de cierre:** prohibido ejecutar `git commit` o `git push`; reportar resultados reales y entregar bloque `text` ASCII plano para auditoría de `git diff --cached` con `@Revisor Técnico`.
