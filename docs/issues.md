# Issues conocidos

## ISSUE-001: Antigravity App no descubre skills globales instaladas en `~/.gemini/antigravity/skills/`

- **Estado**: Abierto
- **Fecha**: 2026-11-27
- **Componente afectado**: `install.sh` (`antigravity-app`), `README.md`, `tests/test_install.sh`, `docs/sprints/004/pdr-004-motor-instalador.md`

### Síntoma

Tras instalar las skills del repositorio, al solicitar a Antigravity App que cargue una skill instalada (por ejemplo `ingeniero-sprint`), la aplicación no la detecta ni en el workspace ni en la configuración global, aunque los symlinks existan correctamente en `~/.gemini/antigravity/skills/<slug> -> ~/.agents/skills/<slug>`.

### Causa raíz

- El catálogo actual de `install.sh` (línea 60) define la ruta destino de `antigravity-app` como `.gemini/antigravity/skills` (con marcador `$HOME/.gemini/antigravity`).
- Sin embargo, `~/.gemini/antigravity/` corresponde al directorio interno de runtime/datos de Antigravity (`brain/`, `builtin/skills/`, etc.).
- Según la documentación interna de customizaciones de Antigravity (`agy-customizations/SKILL.md`, secciones *Discovery Locations* y *Loading Priority and Precedence*), el descubrimiento global de customizaciones lee desde **`~/.gemini/config/`**, por lo que las skills globales deben residir en:

  ```text
  ~/.gemini/config/skills/<slug>/SKILL.md
  ```

  (ya sea como directorio o como symlink hacia `~/.agents/skills/<slug>`). Si la skill también existe en el workspace (`.agent/skills/` o `.agents/skills/`), el workspace tiene precedencia sobre global.

### Workaround temporal

Crear manualmente el symlink en `~/.gemini/config/skills/`:

```bash
ln -s "$HOME/.agents/skills/<slug>" "$HOME/.gemini/config/skills/<slug>"
```

### Siguiente paso propuesto

1. Validar si `antigravity-app` debe migrar su `tool_skills_dir` a `.gemini/config/skills` (y verificar si `antigravity-ide` o `agy` también comparten `~/.gemini/config/skills` o mantienen sus rutas dedicadas).
2. Actualizar `install.sh`, `tests/test_install.sh`, `README.md` y la matriz de herramientas correspondiente si se cambia la ruta objetivo.
