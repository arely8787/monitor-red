# Despliegue de Pulso (Monitor de Red) con podman-compose en AlmaLinux

**Instrucciones completas, desde cero y con pruebas: [GUIA_PASO_A_PASO.md](GUIA_PASO_A_PASO.md).**
Esto es el resumen.

Arquitectura (igual que en clase, con Podman en lugar de Docker):

```
cliente ── https://monitor.red.ar.com  (dominio 1) ─┐
        └─ https://monitor.areyrom.com (dominio 2) ─┤
                                                    ▼
                         monitor-red-nginx  :80 → :443 (least_conn)
                              │                      │
                   app1 10.89.50.11:8080     app2 10.89.50.12:8080   ← mismo binario Go (Fiber v3 + front embebido)
                              └──────────┬───────────┘
                     monitor-red-postgres:5432   monitor-red-redis:6379 (sesiones)
                       (red privada monitor-red-net 10.89.50.0/24, sin puertos publicados)
```

- Las sesiones están en Redis, así que da igual si Nginx manda la petición a app1 o app2.
- Solo **app1** corre el colector de monitoreo; app2 lo tiene apagado (`MONITOR_ENABLED=false`
  en `environment`, que gana sobre el `env_file`).
- Nginx agrega `X-Servido-Por` (app1 o app2) y `X-Dominio` (dominio-1, dominio-2 o ip).
- Nginx apunta a app1 y app2 por su IP fija: arranca aunque una esté apagada, si una
  se cae manda todo a la otra sin errores y la retoma sola cuando regresa.
- Si el servidor ya tiene el túnel rápido de Cloudflare (`deploy/almalinux`),
  `instalar.sh` lo engancha y `pulso-url` muestra la dirección pública (sección l
  de la guía).

## 1. Compilar (laptop, Git Bash, raíz del repo)

```bash
./build.sh            # genera ./app (Linux amd64, con el frontend embebido)
```

## 2. Copiar a la VM

```bash
ssh usuario@IP_VM 'mkdir -p ~/monitor-red'
scp -r app Dockerfile.backend deploy/podman-compose/* usuario@IP_VM:monitor-red/
```

## 3. Instalar (en la VM)

```bash
cd ~/monitor-red
sudo bash instalar.sh
sudo bash crear-admin.sh      # solo la primera vez
```

`instalar.sh` instala podman-compose (EPEL), abre 80/443 en firewalld, genera
`.env` con contraseñas aleatorias, crea un certificado autofirmado para los dos
dominios y la IP, construye `localhost/monitor-red:v1.0.0`, levanta PostgreSQL y
Redis, migra la base y levanta app1, app2 y Nginx. Al reiniciar la VM todo
arranca solo (`podman-restart.service`).

También pregunta si quieres conectar **WhatsApp** con Meta. Con Enter lo deja sin
conectar: la app funciona igual y los mensajes solo quedan en el log. Se puede
conectar después; ver [docs/WHATSAPP.md](../../docs/WHATSAPP.md).

## 4. Dominios en la máquina cliente

Windows (PowerShell como administrador, en la raíz del repo):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\deploy\windows\registrar-dominios.ps1 -Ip 192.168.X.X
```

Linux: agrega a `/etc/hosts`  →  `192.168.X.X  monitor.red.ar.com monitor.areyrom.com`

El navegador avisará del certificado autofirmado: acepta el riesgo y continúa.

## 5. Comprobar

```bash
sudo podman ps                                    # 5 contenedores arriba
for i in 1 2 3 4; do curl -sk -o /dev/null -D - https://monitor.red.ar.com/healthz | grep -i x-servido; done
curl -sk -o /dev/null -D - https://monitor.areyrom.com/healthz | grep -i x-dominio
curl -sk -i https://monitor.red.ar.com/api/dispositivos   # 401 sin sesión (middleware)
```

## Comandos útiles

```bash
sudo podman-compose ps
sudo podman logs -f app1            # o app2, monitor-red-nginx
sudo podman-compose restart app1 app2
sudo podman-compose down            # para todo (los volúmenes se conservan)
```

Nueva versión: recompila `app`, cópialo y ejecuta `sudo VERSION=v1.0.1 bash instalar.sh`.

Notas: el proyecto usa **PostgreSQL 18** en lugar de Firebird 5 y aún no tiene
carga de archivos. No lo instales en la misma VM donde está el despliegue con
quadlets (`deploy/almalinux`): ambos usan 80/443. La tabla de capas vistas en
clase está en la sección k) de la guía.
