# Guía paso a paso: Monitor de Red en AlmaLinux 9 con Podman y podman-compose

Esta guía lleva el proyecto desde la laptop con Windows hasta una VM de
AlmaLinux 9 en VMware Workstation, con todo lo que pide la práctica:

- Nginx como balanceador `least_conn` hacia **dos** contenedores de la app: `app1` y `app2`.
- Dos dominios por HTTPS (certificado autofirmado) y redirección 80 → 443:
  `monitor.red.ar.com` (dominio 1) y `monitor.areyrom.com` (dominio 2).
- Sesiones en Redis (cualquiera de las dos apps reconoce al usuario), middleware
  que valida la sesión en cada endpoint, CRUD y persistencia en PostgreSQL.
- PostgreSQL y Redis **sin puertos publicados**, solo en la red interna `monitor-red-net`.

```
navegador ── https://monitor.red.ar.com  (dominio 1) ─┐
          └─ https://monitor.areyrom.com (dominio 2) ─┤
                                                      ▼
                    monitor-red-nginx  :80 → :443   (least_conn)
                        │                        │
                 app1 10.89.50.11:8080    app2 10.89.50.12:8080    ← mismo binario Go (Fiber v3 + Vue embebido)
                        └───────────┬────────────┘
          monitor-red-postgres:5432        monitor-red-redis:6379 (sesiones)
              red interna monitor-red-net (10.89.50.0/24), sin puertos publicados
```

En los ejemplos, la VM tiene la IP **192.168.1.50** y el usuario **admin**.
Cámbialos por los tuyos en cada comando.

> **Despliegue real del equipo (4 de diciembre de 2026):** VM `ALMA-PLATAFORMA`
> en VMware Workstation, AlmaLinux 9.9, IP **192.168.126.50**, usuario `rom`,
> carpeta `~/monitor-red`. Ese servidor ya tenía el despliegue anterior
> (`deploy/almalinux`); cómo se pasó a este está en la sección l).

---

## a) Preparar la laptop Windows

### 1. Programas

Abre **PowerShell** (no hace falta que sea como administrador; si `winget` pide
permiso, acepta) e instala lo que falte:

```powershell
winget install --id Git.Git -e
```
```powershell
winget install --id GoLang.Go -e
```
```powershell
winget install --id OpenJS.NodeJS.LTS -e
```

- **Git para Windows** trae **Git Bash**, que es donde se compila (`build.sh` es un script de bash).
- **Go 1.27.1 o más nuevo** (lo pide `go.mod`).
- **Node.js 22.12 o más nuevo**; se probó con **Node 24 LTS**. Yarn no se instala:
  viene dentro del repo (`frontend/.yarn/releases/yarn-4.14.1.cjs`).
- **VMware Workstation** (se usó la versión 26; es gratis para uso personal y se
  descarga del sitio de Broadcom). La virtualización (VT-x/AMD-V) debe estar
  activada en la BIOS.

> ¿Git Bash o WSL? **Git Bash**. Así se probó (Git Bash 5.3, Go 1.27.1, Node 24.15).
> WSL también sirve, pero dentro de WSL tendrías que instalar Go y Node aparte;
> los de Windows no cuentan ahí.

Cierra y vuelve a abrir Git Bash para que reconozca los programas nuevos, y comprueba:

```bash
git --version
go version          # go1.27.1 o más nuevo
node --version      # v22.12 o más nuevo (v24.x recomendado)
```

### 2. Bajar la última versión del proyecto

En **Git Bash** (las comillas son por el espacio en "Monitor de Red"):

```bash
cd ~/Desktop/"Monitor de Red"
git checkout main
git pull
```

### 3. Descargar AlmaLinux 9

En <https://almalinux.org/get-almalinux/> descarga la ISO **x86_64 → Minimal**
(`AlmaLinux-9-latest-x86_64-minimal.iso`, unos 2 GB).

---

## b) Crear la VM en VMware Workstation e instalar AlmaLinux

### Crear la máquina

1. VMware Workstation → **Archivo → Nueva máquina virtual…** → **Típica (recomendada)** → Siguiente.
2. **Archivo de imagen de disco del instalador (iso)**: Examinar → la ISO de AlmaLinux → Siguiente.
3. **Sistema operativo invitado**: Linux; Versión: **Red Hat Enterprise Linux 9 64 bits**
   (AlmaLinux es compatible) → Siguiente.
4. **Nombre**: `AlmaLinux-monitor-red`; deja la ubicación propuesta → Siguiente.
5. **Disco**: **30 GB**, *Dividir el disco virtual en varios archivos* → Siguiente.
6. **Personalizar hardware…**:
   - Memoria: **4096 MB**.
   - Procesadores: **2**.
   - Adaptador de red: **Puente (Bridged): conectado directamente a la red física**.
     Si tu laptop usa Wi-Fi, marca también *Replicar el estado de la conexión física*.
   - Cerrar.
7. Deja marcado **Encender esta máquina virtual después de crearla** → **Finalizar**.

Si la VM no recibe IP con el puente: **Editar → Editor de red virtual → Cambiar
configuración** (pide permiso de administrador) → `VMnet0` → *Puente a:* elige tu
tarjeta Wi-Fi o Ethernet en lugar de *Automático* → Aceptar.

> Con VirtualBox es igual: Máquina → Nueva, mismos 2 CPU / 4 GB / 30 GB, marca
> *Omitir instalación desatendida* y en Configuración → Red pon **Adaptador puente**.

### Instalar AlmaLinux

1. En el menú de arranque elige **Install AlmaLinux 9** (Enter).
2. Idioma: **Español → Español (México)** → Continuar.
3. En el **Resumen de la instalación**:
   - **Teclado**: agrega *Español (Latinoamérica)* si tu teclado es latino.
   - **Fecha y hora**: América / Ciudad de México.
   - **Destino de la instalación**: selecciona el disco de 30 GB, almacenamiento **Automático** → Hecho.
   - **Red y nombre de equipo**: enciende la tarjeta (interruptor en **Encendido**),
     nombre de equipo `alma-monitor-red` → **Aplicar** → Hecho. Anota la IP que aparece.
   - **Selección de software**: **Instalación mínima**.
   - **Contraseña de root**: pon una (puedes dejar la cuenta root bloqueada).
   - **Creación de usuario**: nombre completo `Administrador`, usuario `admin`,
     ✔ **Hacer que este usuario sea administrador** (grupo *wheel*, permite `sudo`),
     y una contraseña.
   - **Perfil de seguridad**: no apliques ninguno (SELinux queda en *enforcing*, que es lo que queremos).
4. **Comenzar la instalación** → al terminar, **Reiniciar el sistema**. Si vuelve a
   salir el instalador, en VMware: **VM → Configuración → CD/DVD** → desmarca
   *Conectado* y reinicia.
5. Entra en la consola de la VM con `admin` y su contraseña.

---

## c) Configurar la VM

Todo esto en la **consola de la VM** (todavía no por SSH, porque vas a cambiar la IP).

### 1. Actualizar

```bash
sudo dnf -y update
sudo reboot
```

### 2. IP fija

Primero mira los datos actuales:

```bash
nmcli -t -f NAME,DEVICE connection show --active   # p. ej. enp0s3:enp0s3
ip -4 addr show enp0s3                             # IP actual, p. ej. 192.168.1.50/24
ip route | grep default                            # puerta de enlace, p. ej. via 192.168.1.1
```

Fíjala con **nmcli** (usa una IP libre de tu red; la que te dio el router suele servir):

```bash
sudo nmcli connection modify enp0s3 ipv4.method manual \
  ipv4.addresses 192.168.1.50/24 ipv4.gateway 192.168.1.1 ipv4.dns "1.1.1.1 8.8.8.8"
sudo nmcli connection up enp0s3
ip -4 addr show enp0s3
```

O con **nmtui** (menús): `sudo nmtui` → *Editar una conexión* → `enp0s3` →
*Configuración IPv4*: **Manual** → *Mostrar* → Direcciones `192.168.1.50/24`,
Puerta de enlace `192.168.1.1`, Servidores DNS `1.1.1.1` → **Aceptar** → Atrás →
*Activar una conexión* → desactiva y vuelve a activar `enp0s3` → Salir.

Comprueba que hay internet: `ping -c 3 almalinux.org`.

### 3. SSH, firewall y SELinux

```bash
systemctl is-active sshd            # active
sudo firewall-cmd --state           # running
sudo firewall-cmd --list-services   # debe incluir ssh
getenforce                          # Enforcing
```

### 4. Entrar por SSH desde Windows

En **Git Bash** de la laptop:

```bash
ssh admin@192.168.1.50
```

La primera vez pregunta por la huella del servidor: escribe `yes` y luego la
contraseña de `admin`. Sal con `exit`.

Opcional, para no escribir la contraseña cada vez:

```bash
ssh-keygen -t ed25519          # Enter en todo
ssh-copy-id admin@192.168.1.50
```

---

## d) Compilar y copiar a la VM

En **Git Bash**, en la raíz del repo:

```bash
cd ~/Desktop/"Monitor de Red"
./build.sh
```

Tarda alrededor de un minuto y termina con `Compilado en ./app`. El archivo
`app` (unos 33 MB) es Linux amd64 y ya trae el frontend adentro.

Copia a la VM (desde la raíz del repo las rutas no tienen espacios):

```bash
IP=192.168.1.50
ssh admin@$IP 'mkdir -p ~/monitor-red'
scp -r app Dockerfile.backend deploy/podman-compose/* admin@$IP:monitor-red/
```

Si lo haces desde otra carpeta, pon la ruta completa entre comillas:

```bash
scp "$HOME/Desktop/Monitor de Red/app" admin@$IP:monitor-red/
```

Desde PowerShell sería igual, con rutas de Windows:

```powershell
scp "$HOME\Desktop\Monitor de Red\app" admin@192.168.1.50:monitor-red/
```

---

## e) Instalar en la VM

```bash
ssh admin@192.168.1.50
cd ~/monitor-red
ls          # app  crear-admin.sh  Dockerfile.backend  dominios.txt  GUIA_PASO_A_PASO.md  instalar.sh  nginx  podman-compose.yml  README.md
sudo bash instalar.sh
```

(Se usa `sudo bash ...` porque al copiar desde Windows los scripts pueden perder
el permiso de ejecución.)

`instalar.sh` hace, en orden: instala Podman y podman-compose (de EPEL), abre
http/https en firewalld, activa `podman-restart.service` (arranque automático),
crea `.env` con contraseñas aleatorias y `monitoreo.env`, genera el certificado
para los dos dominios y la IP, construye la imagen `localhost/monitor-red:v1.0.0`,
levanta PostgreSQL y Redis, corre las migraciones y levanta app1, app2 y Nginx.

Después de crear `.env` pregunta `¿Conectar WhatsApp con Meta ahora?`. Presiona
**Enter** si todavía no tienes las credenciales: la app funciona igual y los
mensajes solo quedan en el log. Cómo obtenerlas y conectarlo después:
`docs/WHATSAPP.md` del repositorio.

La primera vez tarda de 2 a 6 minutos (descarga paquetes e imágenes); en el
servidor del equipo tardó 1 min 26 s. Salida esperada:

```
== Paquetes, firewall y SELinux
Importando llave GPG 0x3228467C:                                 ← solo la primera vez (EPEL)
 ID usuario: "Fedora (epel9) <epel@fedoraproject.org>"
 ...
== Variables de entorno (.env)
== Certificado autofirmado (dominios + IP)
== Imagen localhost/monitor-red:v1.0.0
== Base de datos y Redis
Trying to pull mirror.gcr.io/library/postgres:18-alpine...      ← solo la primera vez
...
== Migraciones
2026/12/04 18:16:42 OK   00001_create_devices.sql (12.31ms)
...                                                              ← 16 migraciones
2026/12/04 18:16:42 goose: successfully migrated database to version: 16
2026/12/04 18:16:42 migraciones al día
== Túnel de Cloudflare                                           ← solo si el servidor ya lo tiene
monitor-red en internet: https://xxxx.trycloudflare.com
== app1, app2 y Nginx
monitor-red-postgres	Up 20 seconds (healthy)
monitor-red-redis	Up 19 seconds (healthy)
app1	Up 1 second (healthy)
app2	Up 1 second (healthy)
monitor-red-nginx	Up 1 second

Listo en: https://monitor.red.ar.com,https://monitor.areyrom.com,https://192.168.1.50
Instalación nueva: crea el administrador con  sudo bash crear-admin.sh
```

Crea el primer administrador (solo una vez):

```bash
sudo bash crear-admin.sh
```

```
Correo del administrador: tu_correo@ejemplo.com
Nombre completo: Tu Nombre
Contraseña (mínimo 12 caracteres):        ← no se ve al escribir
Repite la contraseña:
2026/12/04 18:09:26 administrador inicial creado
```

Si lo corres otra vez responde `ya existe un administrador` (es lo correcto: los
demás usuarios se crean desde la app).

---

## f) Registrar los dominios en tu computadora

Los dominios no son públicos: cada computadora que quiera usarlos debe saber
que apuntan a la IP de la VM.

### Windows

Abre **PowerShell como administrador** (clic derecho en Inicio → *Terminal (Administrador)*):

```powershell
cd "$HOME\Desktop\Monitor de Red"
```
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\deploy\windows\registrar-dominios.ps1 -Ip 192.168.1.50
```

`-ExecutionPolicy Bypass` permite correr el script solo esta vez, sin cambiar la
configuración del equipo. Debe mostrar:

```
monitor.red.ar.com -> 192.168.1.50
monitor.areyrom.com -> 192.168.1.50
Listo. Esta ventana se cierra en 5 segundos.
```

> Esto reemplaza cualquier registro anterior de esos nombres en tu laptop (por
> ejemplo, el del servidor 192.168.126.50). Para regresar, corre el mismo
> comando con la otra IP.

### Linux (otra computadora de la red)

```bash
echo "192.168.1.50  monitor.red.ar.com monitor.areyrom.com" | sudo tee -a /etc/hosts
getent hosts monitor.red.ar.com
```

### Primer acceso en el navegador

Abre <https://monitor.red.ar.com>. Como el certificado es autofirmado, el
navegador avisa *"La conexión no es privada"*: **Configuración avanzada →
Continuar a monitor.red.ar.com (no seguro)**. Haz lo mismo con
<https://monitor.areyrom.com>.

Opcional, para quitar el aviso en tu laptop: copia el certificado y agrégalo a
las raíces de confianza (PowerShell como administrador):

```powershell
scp admin@192.168.1.50:monitor-red/certs/monitor-red.crt "$HOME\Downloads\"
```
```powershell
Import-Certificate -FilePath "$HOME\Downloads\monitor-red.crt" -CertStoreLocation Cert:\LocalMachine\Root
```

Cierra y abre el navegador. Si después reinstalas y el certificado se rehace
(por ejemplo, cambió la IP), repite estos dos pasos.

---

## g) Pruebas de cada requisito

Las pruebas con `curl` se corren en **Git Bash** de la laptop. Prepara estas
variables una vez por ventana:

```bash
cd ~/Desktop/"Monitor de Red"
D1=https://monitor.red.ar.com
D2=https://monitor.areyrom.com
H=(-H 'Content-Type: application/json' -H 'X-CSRF-Protection: 1' -H "Origin: $D1")
```

### 1. Login y cookie de sesión

**Navegador**: entra a <https://monitor.red.ar.com>, inicia sesión, abre las
herramientas (F12) → **Aplicación → Cookies → https://monitor.red.ar.com**: debe
existir `monitor_red_session` con **HttpOnly** ✔, **Secure** ✔ y **SameSite Lax**.

**curl** (la contraseña no se ve ni queda en el historial):

```bash
read -rp 'Correo: ' CORREO; read -rsp 'Contraseña: ' CLAVE; echo
curl -sk -c cookies.txt -D - -o /dev/null "${H[@]}" \
  -d "{\"email\":\"$CORREO\",\"password\":\"$CLAVE\"}" $D1/api/auth/login
```

Esperado:

```
HTTP/1.1 200 OK                 (o HTTP/2 200)
Set-Cookie: monitor_red_session=...; max-age=28800; path=/; HttpOnly; secure; SameSite=Lax
X-Servido-Por: app2
X-Dominio: dominio-1
```

### 2. Sin sesión → 401 (middleware)

```bash
curl -sk -i $D1/api/dispositivos
```

Esperado: `HTTP/1.1 401 Unauthorized` (o `HTTP/2 401`) y `{"message":"inicia sesión para continuar"}`.
Con la cookie sí responde:

```bash
curl -sk -b cookies.txt $D1/api/auth/me
```

### 3. CRUD (dispositivos)

```bash
# Crear (201)
curl -sk -b cookies.txt "${H[@]}" -d '{"nombre":"Router prueba","ip":"192.0.2.10","tipo":"router","ubicacion":"Lab","metodo":"ping","descripcion":"demo"}' $D1/api/dispositivos
# Anota el "id" que regresa, por ejemplo 1
ID=1
# Leer
curl -sk -b cookies.txt $D1/api/dispositivos/$ID
# Actualizar
curl -sk -b cookies.txt -X PUT "${H[@]}" -d '{"nombre":"Router editado","ip":"192.0.2.10","tipo":"router","ubicacion":"Lab 2","metodo":"ping","descripcion":"demo"}' $D1/api/dispositivos/$ID
# Borrar (204)
curl -sk -b cookies.txt -X DELETE "${H[@]}" -o /dev/null -w '%{http_code}\n' $D1/api/dispositivos/$ID
# Listar
curl -sk -b cookies.txt $D1/api/dispositivos
```

También desde la app: menú **Dispositivos** → agregar, editar y eliminar.

### 4. Persistencia tras reiniciar los contenedores

Crea un dispositivo que se quede:

```bash
curl -sk -b cookies.txt "${H[@]}" -o /dev/null -w '%{http_code}\n' -d '{"nombre":"Persistente","ip":"192.0.2.20","tipo":"switch","ubicacion":"Lab","metodo":"ping","descripcion":"no borrar"}' $D1/api/dispositivos
```

En la **VM** baja y sube todo (los volúmenes se conservan):

```bash
cd ~/monitor-red
sudo podman-compose down
sudo podman-compose up -d          # espera a que PostgreSQL y Redis estén sanos (~15 s)
sudo podman ps
```

En la laptop, el dispositivo sigue ahí y **la sesión también** (Redis guarda en disco):

```bash
curl -sk -b cookies.txt $D1/api/dispositivos
```

### 5. Balanceo (cabecera X-Servido-Por)

```bash
for i in 1 2 3 4 5 6; do curl -sk -o /dev/null -D - $D1/healthz | grep -i x-servido-por; done
```

Esperado: se reparten `app1` y `app2` (a veces dos seguidas de la misma, es normal en `least_conn`):

```
x-servido-por: app2
x-servido-por: app1
x-servido-por: app1
x-servido-por: app2
...
```

Con sesión, cualquiera de las dos te reconoce:

```bash
for i in 1 2 3 4 5 6; do curl -sk -b cookies.txt -o /dev/null -D - $D1/api/auth/me | grep -iE '^HTTP|x-servido-por' | tr -d '\r' | tr '\n' ' '; echo; done
```

En el navegador: F12 → **Red** → recarga → clic en una petición → **Encabezados
de respuesta** → `X-Servido-Por`.

### 6. Apagar app1 y que siga funcionando

En la **VM**:

```bash
sudo podman stop app1
```

En la laptop, una petición por segundo:

```bash
for i in $(seq 8); do curl -sk -b cookies.txt -o /dev/null -D - -w '%{http_code} %{time_total}s\n' $D1/api/auth/me | grep -iE 'x-servido-por|^[0-9]{3} '; sleep 1; done
```

Esperado: todas responden `200` desde `app2` y la sesión sigue válida; ninguna
falla. Mientras app1 está apagada, cada ~10 s una petición tarda ~1 s (Nginx
vuelve a probar app1 y pasa a app2). Así se vio en el servidor real:

```
X-Servido-Por: app2 401 1.047428s
X-Servido-Por: app2 401 0.048010s
X-Servido-Por: app2 401 0.045614s
...
```

(Ese ejemplo es sin sesión, por eso 401; con la cookie sale 200.) También puedes
reiniciar Nginx con app1 apagada (`sudo podman restart monitor-red-nginx`): arranca
normal y atiende con app2.

Vuelve a prenderla y en unos 10 s regresa al reparto sola:

```bash
sudo podman start app1
```

### 7. Los dos dominios (cabecera X-Dominio) y 80 → 443

```bash
curl -sk -o /dev/null -D - $D1/healthz | grep -i x-dominio     # x-dominio: dominio-1
curl -sk -o /dev/null -D - $D2/healthz | grep -i x-dominio     # x-dominio: dominio-2
curl -sk -o /dev/null -D - https://192.168.1.50/healthz | grep -i x-dominio   # x-dominio: ip
curl -s  -o /dev/null -D - http://monitor.red.ar.com/ | grep -iE '^HTTP|^location'
# HTTP/1.1 301 Moved Permanently
# Location: https://monitor.red.ar.com/
```

### 8. PostgreSQL y Redis sin puertos publicados

En la **VM**:

```bash
sudo podman port -a                          # solo monitor-red-nginx: 80 y 443
sudo ss -ltn | grep -E ':(5432|6379)\b'      # no debe mostrar nada
```

Desde **PowerShell** en Windows:

```powershell
Test-NetConnection 192.168.1.50 -Port 5432 | Select-Object TcpTestSucceeded   # False
```
```powershell
Test-NetConnection 192.168.1.50 -Port 443 | Select-Object TcpTestSucceeded    # True
```

### 9. Solo app1 corre el monitoreo

```bash
sudo podman exec app1 printenv MONITOR_ENABLED    # true
sudo podman exec app2 printenv MONITOR_ENABLED    # false
```

### 10. Reinicio de la VM

```bash
sudo reboot
```

Espera 1–2 minutos, vuelve a entrar y revisa:

```bash
systemctl is-enabled podman-restart.service     # enabled
sudo podman ps                                  # los 5 contenedores "Up", apps "(healthy)"
```

Repite las pruebas 5 y 7 desde la laptop, y la lista de dispositivos: todo sigue igual.

### 11. SELinux activo

```bash
getenforce                         # Enforcing
ls -Zd ~/monitor-red/nginx ~/monitor-red/certs   # ...container_file_t... (lo pone el :Z)
```

---

## h) Capturas para el reporte

1. VMware: configuración de la VM (2 CPU, 4 GB, 30 GB, adaptador de red).
2. Instalador de AlmaLinux: resumen con red encendida y usuario administrador.
3. `ip -4 addr` con la IP fija y `getenforce` = Enforcing.
4. Conexión SSH desde Git Bash.
5. `./build.sh` terminando en `Compilado en ./app`.
6. `scp` copiando los archivos.
7. Salida completa de `sudo bash instalar.sh` (desde `== Paquetes` hasta `Listo en:`).
8. `sudo bash crear-admin.sh` → `administrador inicial creado`.
9. `sudo podman ps` con los 5 contenedores y `sudo podman port -a`.
10. `podman-compose.yml` (servicios app1/app2, red sin puertos para BD/Redis) y `nginx/monitor-red.conf` (`least_conn`).
11. Registro de dominios en Windows (salida de `registrar-dominios.ps1`).
12. Navegador en <https://monitor.red.ar.com> y <https://monitor.areyrom.com> con la app abierta.
13. Cookie `monitor_red_session` en F12 → Aplicación (HttpOnly, Secure).
14. `401` sin sesión.
15. CRUD con `curl` o en la pantalla de Dispositivos.
16. Bucle de `X-Servido-Por` alternando app1/app2.
17. `podman stop app1` + bucle respondiendo solo desde app2, y luego `podman start app1`.
18. `X-Dominio`: dominio-1, dominio-2, ip; y la redirección 301.
19. `Test-NetConnection` a 5432 en False.
20. Datos presentes después de `podman-compose down/up` y después de `sudo reboot`.

---

## i) Actualizar a una versión nueva

En **Git Bash** (laptop):

```bash
cd ~/Desktop/"Monitor de Red"
git pull
./build.sh
scp -r app Dockerfile.backend deploy/podman-compose/* admin@192.168.1.50:monitor-red/
```

En la **VM**:

```bash
cd ~/monitor-red
sudo VERSION=v1.0.1 bash instalar.sh
sudo podman ps --format '{{.Names}}  {{.Image}}'
```

Construye `localhost/monitor-red:v1.0.1`, corre las migraciones nuevas y
**solo recrea app1, app2 y Nginx**; PostgreSQL, Redis, sus datos, las
contraseñas y las sesiones se quedan. Las siguientes versiones: `v1.0.2`, etc.
A un `.env` anterior a las notificaciones de WhatsApp le agrega las variables
`WHATSAPP_*` vacías, sin tocar las demás.

Regresar a la versión anterior (su imagen sigue guardada; las migraciones no se deshacen):

```bash
cd ~/monitor-red
sudo sed -i 's/^VERSION=.*/VERSION=v1.0.0/' .env
sudo podman-compose up -d --force-recreate --no-deps app1 app2 nginx
```

---

## j) Solución de problemas

**`podman-compose: command not found`**
```bash
sudo dnf -y install epel-release && sudo dnf -y install podman-compose
podman-compose --version        # podman-compose version 1.5.0 (o más nuevo)
```

**Puerto 80 o 443 ocupado** (`address already in use` en `podman logs monitor-red-nginx`)
```bash
sudo ss -ltnp | grep -E ':(80|443)\b'
sudo systemctl disable --now httpd nginx 2>/dev/null
sudo bash instalar.sh
```
No instales esto en el mismo servidor del otro despliegue (`deploy/almalinux`): los dos usan 80/443.

**SELinux** (`Permission denied` en los logs de Nginx)
```bash
sudo ausearch -m avc -ts recent | tail
ls -Zd ~/monitor-red/nginx ~/monitor-red/certs
sudo podman-compose up -d --force-recreate --no-deps nginx   # vuelve a aplicar :Z
```
No apagues SELinux: el `:Z` de los volúmenes es la forma correcta.

**Nginx no arranca o da 502**
```bash
sudo podman logs --tail 30 monitor-red-nginx
ls -l ~/monitor-red/certs            # deben existir monitor-red.crt y monitor-red.key
sudo podman network inspect monitor-red-net --format '{{range .Subnets}}{{.Subnet}} {{.Gateway}}{{end}}'
# Debe ser 10.89.50.0/24 10.89.50.1; si no, sudo bash instalar.sh la recrea.
sudo podman run --rm -v ./nginx:/etc/nginx/conf.d:ro,Z -v ./certs:/etc/nginx/certs:ro,Z \
  mirror.gcr.io/library/nginx:alpine nginx -t      # (desde ~/monitor-red) revisa la sintaxis
sudo podman ps                       # ¿app1 y app2 "healthy"? Si no: sudo podman logs app1
```

**`solicitud CSRF rechazada` (403) o error de CORS**: entraste con un nombre o IP
que no está en la lista de orígenes permitidos (por ejemplo, la VM cambió de IP o
usaste `http://`). Revisa y vuelve a generar:
```bash
sudo grep CORS ~/monitor-red/.env
cd ~/monitor-red && sudo bash instalar.sh
```
Un dominio nuevo se agrega en `dominios.txt` **y** en `nginx/monitor-red.conf` (`server_name` y el `map $host`).

**Error 429 (demasiadas solicitudes)**: protección del login. La app acepta
5 intentos por minuto con el mismo correo (aciertos o no) y Nginx 10 por minuto
por computadora (con ráfaga de 5). Como la app ve todas las peticiones llegar desde
Nginx, además hay un tope de 20 inicios de sesión por minuto entre todos: si
todo el salón entra a la vez, algunos verán 429. Espera un minuto y vuelve a intentar.

**La IP de la VM cambió**
1. Fíjala otra vez (paso c.2).
2. Si cambió de red (otro router o salón), borra la configuración de monitoreo
   para que se regenere con la red nueva: `sudo rm ~/monitor-red/monitoreo.env`.
3. `cd ~/monitor-red && sudo bash instalar.sh` (rehace el certificado y CORS con la IP nueva).
4. En Windows, `registrar-dominios.ps1 -Ip <IP nueva>` (paso f).

**El adaptador puente no recibe IP** (algunas redes Wi-Fi de escuela lo bloquean):
prueba otra red (por ejemplo, el hotspot del celular) o cambia el adaptador de la
VM a **NAT** (así está la VM del equipo, 192.168.126.x). Con NAT tu laptop sí
entra a la VM, pero otras computadoras no: para ellas usa el túnel de la sección l).

**La VM va lenta**: Windows puede estar usando Hyper-V (por ejemplo, Docker Desktop
o WSL) y VMware corre más despacio encima. Funciona igual; cierra Docker Desktop
mientras usas la VM si quieres más velocidad.

**Los mensajes de WhatsApp no llegan**: ver "Solución de problemas" en `docs/WHATSAPP.md`.

**Una app queda `unhealthy`**
```bash
sudo podman logs --tail 30 app1
sudo podman exec monitor-red-postgres pg_isready -h 127.0.0.1 -U monitor_red
```

**Empezar de cero (borra TODOS los datos, no se puede deshacer)**
```bash
cd ~/monitor-red
sudo podman-compose down -v
sudo rm -f .env monitoreo.env
sudo bash instalar.sh && sudo bash crear-admin.sh
```

---

## k) Capas vistas en clase → archivos de este proyecto

| Capa (clase) | En este proyecto | Qué hace |
|---|---|---|
| `cmd/main` | `backend/cmd/main.go` | Carga la configuración, abre PostgreSQL y Redis, arma el router y arranca Fiber en `:8080`. También tiene los comandos `migrate` y `bootstrap-admin`. |
| config | `backend/internal/config/config.go` | Lee y valida las variables de entorno (`DATABASE_URL`, `REDIS_URL`, `CORS_ALLOW_ORIGINS`, `SESSION_TTL`, `MONITOR_*`…). |
| database / apuntador | `backend/internal/storage/storage.go` → `storage.Connect` | Devuelve el apuntador `*pgxpool.Pool` que comparten los repositorios. Las tablas salen de `backend/internal/storage/migrations/*.sql`. |
| Redis (sesiones) | `backend/internal/auth/session.go` → `RedisSessions` | Crea, lee y borra sesiones en Redis; por eso app1 y app2 reconocen la misma cookie. |
| router | `backend/internal/http/app.go` → `api.New` | Define los endpoints y grupos `/api/dispositivos`, `/api/alertas`, `/api/tickets`, `/api/usuarios`… |
| middleware | `backend/internal/http/auth.go` → `require`, `adminOnly`, `csrf`; `app.go` → `cors`, `logger`, `recover` | Valida la sesión en cada endpoint protegido (401), el rol de administrador (403) y el origen en las escrituras. |
| handlers | `backend/internal/http/*.go` (`app.go`, `alerts.go`, `tickets.go`, `auth.go`…) | Reciben la petición, validan los datos y responden JSON. |
| repositorio | `backend/internal/storage/*.go` (`devices.go` → `DeviceStore`, `users.go` → `UserStore`, `alerts.go`, `tickets.go`…) | Consultas SQL a PostgreSQL. |
| dominios (structs) | `backend/internal/devices/devices.go` (`Device`, `Input`), `auth/users.go` (`User`), `alerts/alerts.go` (`Alert`), `tickets/tickets.go` (`Ticket`) | Modelos y reglas de validación de cada entidad. |
| dominios (DNS) | `deploy/podman-compose/dominios.txt`, `nginx/monitor-red.conf`, `deploy/windows/registrar-dominios.ps1` | `monitor.red.ar.com` y `monitor.areyrom.com` por HTTPS. |
| frontend | `frontend/` (Vue 3 + Vuetify) → compilado en `internal/web/dist`, servido por `internal/web/web.go` (`web.Register`) | La interfaz va dentro del mismo binario `app` (go:embed). |
| balanceador | `deploy/podman-compose/nginx/` | `least_conn` entre app1 y app2, HTTPS y 80 → 443. |
| contenedores | `Dockerfile.backend`, `deploy/podman-compose/podman-compose.yml` | Imagen de la app y los 5 servicios con su red interna. |

Notas: el proyecto usa **PostgreSQL 18** en lugar de Firebird y por ahora no
tiene carga de archivos.

---

## l) Pasar desde el despliegue anterior y túnel de Cloudflare

Esto es lo que se hizo en el servidor del equipo (192.168.126.50), que ya tenía el
despliegue anterior con quadlets (`deploy/almalinux`): Nginx del sistema en 80/443,
`pulso`, `pulso-postgres`, `pulso-redis` y el túnel `cloudflared-pulso`.

1. **Respaldo de la base anterior** (en la VM):
   ```bash
   sudo install -d -m 700 /root/respaldo-pulso /root/respaldo-pulso/quadlets
   sudo podman exec pulso-postgres pg_dump -U postgres -d pulso --no-owner --no-privileges -Fc      | sudo tee /root/respaldo-pulso/pulso-2026-12-04.dump >/dev/null
   ```
2. **Apagar el despliegue anterior sin borrarlo** (sus datos y su imagen se quedan):
   ```bash
   sudo systemctl stop pulso.service pulso-postgres.service pulso-redis.service
   sudo mv /etc/containers/systemd/pulso*.container /etc/containers/systemd/pulso.network /root/respaldo-pulso/quadlets/
   sudo systemctl daemon-reload
   sudo systemctl disable --now nginx.service       # libera 80/443
   ```
3. **Instalar este despliegue**: pasos d) y e) (`sudo bash instalar.sh`).
4. **Pasar los datos** (usuarios, dispositivos…) a la base nueva:
   ```bash
   cd ~/monitor-red
   sudo podman stop app1 app2
   sudo podman exec monitor-red-postgres psql -U monitor_red -d monitor_red -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
   sudo cat /root/respaldo-pulso/pulso-2026-12-04.dump      | sudo podman exec -i monitor-red-postgres pg_restore -U monitor_red -d monitor_red --no-owner --no-privileges
   sudo podman start app1 app2
   ```
   Con esto no hace falta `crear-admin.sh`: se entra con el mismo usuario de antes.

Para regresar al despliegue anterior: `sudo podman-compose down` (en `~/monitor-red`),
devolver los archivos de `/root/respaldo-pulso/quadlets/` a `/etc/containers/systemd/`,
`sudo systemctl daemon-reload`, `sudo systemctl start pulso.service` y
`sudo systemctl enable --now nginx.service`.

### Túnel de Cloudflare (para abrirlo desde internet)

Si el servidor ya tiene `cloudflared-pulso.service`, `instalar.sh` lo detecta y
lo engancha (sección "== Túnel de Cloudflare"). La dirección es gratuita, del tipo
`https://xxxx.trycloudflare.com`, y **cambia cada vez que el servidor se reinicia**.
Para verla, desde la laptop:

```powershell
ssh rom@192.168.126.50 pulso-url
```

Nginx acepta el login que llega desde esa dirección (una petición cuyo `Origin` es
la misma página del túnel) y sigue rechazando las de otros sitios, así que no hay
que tocar `.env` ni reiniciar contenedores cuando la dirección cambia.

---

## Comandos útiles (en la VM, dentro de `~/monitor-red`)

```bash
sudo podman-compose ps
sudo podman logs -f app1                  # o app2, monitor-red-nginx, monitor-red-postgres
sudo podman-compose restart app1 app2     # no relee .env; para eso:
sudo podman-compose up -d --force-recreate --no-deps app1 app2 nginx
sudo podman-compose down                  # para todo; los datos se conservan
sudo podman-compose up -d                 # vuelve a levantar todo
```
