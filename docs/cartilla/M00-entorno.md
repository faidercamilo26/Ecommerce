# M00 — Entorno de trabajo

## 🎯 Objetivo
Tener Go, Git, Docker y tu editor listos, y entender cómo está organizado el repo.

## 🧠 Conceptos

### Módulos y workspace de Go
- Un **módulo** es una carpeta con `go.mod`: define el nombre importable (`module github.com/orbita/catalog`) y sus dependencias.
- Este repo es un **monorepo**: varios módulos (`katas/`, `services/catalog/`, más adelante `services/order/`, …). Cada servicio es independiente — se compila, se versiona y se despliega solo.
- El archivo `go.work` en la raíz une esos módulos para que tu editor (gopls) y `go test` funcionen desde la raíz sin publicar nada.

```text
go.work            ← "estos módulos trabajan juntos en mi máquina"
katas/go.mod       ← módulo github.com/orbita/katas
services/catalog/go.mod
```

### Comandos que vas a usar todo el tiempo
```bash
go test ./...              # corre todos los tests del módulo actual
go test -run TestMoney -v  # solo los tests cuyo nombre coincide, con detalle
go test -race ./...        # detecta condiciones de carrera (lo usaremos mucho)
go vet ./...               # análisis estático básico
gofmt -l .                 # lista archivos mal formateados (gofmt -w . los arregla)
```

## 🛠️ TODOs

### TODO(M00.1) — Instala Go (última versión estable, ≥ 1.25)
Hoy **no tienes Go instalado**. Descárgalo de https://go.dev/dl/ (tarball de Linux) e instálalo en `/usr/local/go`:

```bash
# reemplaza X.Y.Z por la versión que descargaste
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf goX.Y.Z.linux-amd64.tar.gz
```
Luego agrega a tu `~/.bashrc`:
```bash
export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin
```
✅ Verifica: `go version` y `go env GOPATH`.

### TODO(M00.2) — Editor
VS Code (o el que uses) + extensión oficial **Go** (instala `gopls`, `dlv`). Abre la carpeta raíz del repo; gracias a `go.work` el autocompletado funciona en todos los módulos.

### TODO(M00.3) — Git
El repo aún no es un repositorio Git. Inicialízalo, revisa qué va a entrar (ya hay un `.gitignore`) y haz tu primer commit en la rama `main`.

> Ejemplo de flujo parecido (en otro proyecto):
> ```bash
> git init -b main && git add . && git status   # ¡lee lo que vas a commitear!
> git commit -m "chore: estructura inicial"
> ```
> Convención de mensajes que usaremos: **Conventional Commits** (`feat:`, `fix:`, `test:`, `chore:`, `docs:`). Los pipelines de CI (M18) dependerán de ella.

### TODO(M00.3b) — Sube el repo a GitHub (público)
Crea un repositorio **público** en GitHub y sube `main`. ¿Por qué público? Los repos públicos tienen minutos **ilimitados** de GitHub Actions y GHCR gratis para imágenes públicas: es la base de todo el CI/CD real de la fase 4 (desplegaremos en tu propio PC).

> ⚠️ **Público significa que cualquiera lo lee, para siempre** (aunque borres un commit, puede quedar en forks o cachés). Desde hoy: ningún `.env`, contraseña, token ni llave privada en Git. El `.gitignore` ya excluye `.env`. Antes de cada commit, revisa `git status` y `git diff --staged`.

Sugerencia: trabaja cada módulo en una rama (`git switch -c m01-go-esencial`) y haz merge a `main` cuando esté verde. Así practicas el flujo real.

### TODO(M00.4) — Docker
Ya tienes Docker 29. Asegúrate de poder usarlo sin `sudo`:
```bash
docker run --rm hello-world
```
Si falla por permisos: `sudo usermod -aG docker $USER` y vuelve a iniciar sesión.

### TODO(M00.5) — Comprueba que todo está en ROJO
```bash
make check-m01
```
Deben **fallar** muchos tests: es lo esperado. Esa es tu lista de trabajo. 🚦

## 🤔 Preguntas
1. ¿Por qué cada microservicio tiene su propio `go.mod` en vez de uno solo para todo el repo?
2. ¿Qué pasaría en CI si `go.work` se usara para compilar las imágenes de producción? (pista: `GOWORK=off`)

## 📣 Cuando termines
Escríbeme *"terminé M00"* y arrancamos M01.
