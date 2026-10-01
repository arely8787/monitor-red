# Notas de trabajo

Notas internas del equipo. **No es documentación para terceros** — el
`README.md` es lo que lee quien arranca el proyecto.

## 2026-10-01 — Setup inicial y subida a GitHub

### Qué se hizo

Se subió el proyecto a `github.com/arely8787/monitor-red` (privado) para
trabajar en pareja. Repo creado con `gh`, Auth: `arely8787`.

### Decisiones de configuración

**Se conserva `frontend/.yarn/releases/yarn-4.14.1.cjs` en git.**
Es contraintuitivo (3 MB de binario minificado), pero `.yarnrc.yml` lo
declara en `yarnPath`. Sin ese archivo, `yarn install` falla en cualquier
clon nuevo. Si lo borran, Romina no puede instalar nada.

**Se ignora `internal/web/dist/`.**
Vite compila ahí (`outDir` en `vite.config.mts`), pero la carpeta queda
*fuera* de `frontend/`, así que el `.gitignore` de frontend no la cubre.
Hace falta la regla en la raíz.

**`build.sh` apunta a `backend/cmd/main.go`.**
Antes decía `cmd/main.go`, ruta que no existe.

### Pendientes

- **El backend no tiene código.** `go.mod` declara Fiber v3 y las
  dependencias, pero `backend/cmd/` está vacío y no hay ningún `.go`.
  Falta escribir `main.go`. Mientras tanto `build.sh` falla con un mensaje
  explícito.
- **Node.js** — el proyecto apunta a Node >= 22 (`@tsconfig/node22`).

### Deuda técnica

- **Bundle del frontend pesaba** ~1.16 MB JS / 837 KB CSS sin minificar
  al momento del build inicial. Vite avisa sobre chunks > 500 KB. Se puede
  optimizar con code splitting si molesta la carga.
- **Peer dependencies** — `yarn install` avisa que `eslint` 9.39.5 no
  satisface lo que `@eslint/js` (vía `eslint-config-vuetify`) pide (`^10`).
  No rompe nada, pero ensucia la salida. Se arregla actualizando eslint.

### Cambios en la máquina de Arely

- **`gh` instalado sin sudo** en `~/.local/bin/gh` (binario estático
  v2.102.0). Quedó fuera de pacman: no se actualiza con `pacman -Syu`, hay
  que re-descargarlo del release de GitHub.
- **Se quitó `credential.helper = store`** del config global de git. Ahora
  GitHub usa `gh auth git-credential`, que maneja el token desde el keyring
  en vez de guardarlo en texto plano en `~/.git-credentials`.
  **Ojo:** si usan GitLab u otro host, ese host ya no tiene helper de
  credenciales y git va a pedir autenticación. Se arregla con:
  ```bash
  git config --global --add credential.helper store
  ```
  O mejor, solo para ese host:
  ```bash
  git config --global --add credential.https://gitlab.com.helper store
  ```
- Quedó un `~/.git-credentials` viejo (sin usar, inerte). Se puede borrar.

### Colaboradores

- `24300690-blip` (Romina) — invitado como colaborador con permiso
  `write`, pendiente de aceptar la invitación.