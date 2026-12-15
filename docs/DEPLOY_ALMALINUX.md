# Despliegue de Monitor de Red en AlmaLinux

El proxy inverso del host termina HTTPS y envía todas las rutas al mismo
proceso Go. monitor-red publica su puerto HTTP en loopback. PostgreSQL 18 y Redis 8
se ejecutan como servicios independientes en una red privada.

## Compilar y empaquetar

En un entorno de compilación con Go 1.27, Node y Podman, desde la raíz:

```bash
./build.sh
go test -tags pulso_web ./...
podman build --platform linux/amd64 -f Dockerfile.backend -t pulso:local .
```

El script ejecuta `install --immutable` y `build` con Yarn 4.14.1 incluido
en el repositorio. Vite vuelve a generar `internal/web/dist` y Go lo incorpora
a `app` mediante `go:embed`. El Dockerfile copia ese binario a la imagen
de ejecución. Para publicar un resultado nuevo, ejecuta la construcción de
la imagen cuando termine correctamente la compilación. Ambos artefactos
generados permanecen fuera de Git.

En desarrollo, `./build.sh --backend-only` y `./dev.sh` generan una API sin
frontend y `go test ./...` funciona sin `dist`. Vite atiende en
`http://localhost:3000` y reenvía la API a `127.0.0.1:8081` por defecto.
Usa `SESSION_COOKIE_SECURE=false` exclusivamente para el desarrollo HTTP.
La imagen de producción contiene el binario con el frontend y funciona sin Node.

## Servicios privados y entorno

Los comandos de ejemplo presuponen una red Podman privada llamada
`pulso-privada`, con los servicios de datos ya aprovisionados y accesibles
desde el contenedor. Mantén PostgreSQL y Redis sin puertos públicos.

- PostgreSQL debe usar autenticación SCRAM, reglas `pg_hba.conf` acotadas a
  la red autorizada y roles sin privilegios globales. Otorga al proceso web
  los permisos de ejecución requeridos sobre el esquema y los datos. Usa un
  rol con permisos sobre el esquema durante la migración. Para conexiones
  TLS usa `sslmode=verify-full` y una CA de confianza para PostgreSQL.
- Redis debe usar una cuenta ACL dedicada por aplicación, con acceso a las
  operaciones y claves de sesión y límite de login. Configura `rediss://`
  con verificación del servidor para conexiones TLS. Si los servicios de
  datos usan una CA privada, instala su certificado de confianza en el
  cliente correspondiente o monta la CA según lo requiera cada cliente.

Suministra los valores desde un gestor de secretos. El ejemplo supone un
archivo de entorno fuera del repositorio, `/etc/pulso/pulso.env`, con
permisos de lectura limitados a la cuenta que ejecuta Podman.

| Variable | Valor o función |
|---|---|
| `PORT` | `8080`, puerto del contenedor en este ejemplo. |
| `DATABASE_URL` | URL PostgreSQL del rol de ejecución. Codifica los caracteres reservados de las credenciales para su uso en la URL. |
| `REDIS_URL` | URL privada de Redis con cuenta ACL y credenciales suministradas por el gestor de secretos. |
| `SESSION_COOKIE_SECURE` | `true` con HTTPS. |
| `SESSION_TTL` | Opcional, `8h` por defecto. |
| `CORS_ALLOW_ORIGINS` | El origen HTTPS real, sin ruta ni barra final. `https://pulso.example.test` es ilustrativo. |
| `RESTCONF_ENCRYPTION_KEY` | 32 bytes aleatorios codificados en Base64. Conserva la misma clave entre despliegues y resguarda una copia en el gestor de secretos. |
| `MONITOR_ALLOWED_CIDRS` | Lista separada por comas de las redes de gestión autorizadas. |
| `MONITOR_DENIED_CIDRS` | Redes de infraestructura que se deben excluir. |
| `MONITOR_RESTCONF_PORTS` | Puertos HTTPS autorizados en los equipos, `443` por defecto. |
| `MONITOR_ENABLED` y `MONITOR_DEVICE_IDS` | Colector apagado por defecto. Para habilitarlo, indica los IDs autorizados y configura los CIDR. |

Mantén el encabezado `X-CSRF-Protection: 1` en las operaciones que lo
requieren, incluido el login. El proxy debe conservar `Origin`, la cabecera
CSRF y las cookies. Limita el egreso del backend a los servicios y destinos
de gestión autorizados.

## Migrar y arrancar

En una instalación nueva, espera a que PostgreSQL esté disponible. Exporta
`DATABASE_URL` con el rol de migración desde el gestor de secretos. Para
crear el administrador inicial, suministra también
`BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_NAME` y `BOOTSTRAP_ADMIN_PASSWORD`.

```bash
podman run --rm --network pulso-privada -e DATABASE_URL pulso:local migrate
podman run --rm --network pulso-privada -e DATABASE_URL \
  -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_NAME -e BOOTSTRAP_ADMIN_PASSWORD \
  pulso:local bootstrap-admin
unset BOOTSTRAP_ADMIN_EMAIL BOOTSTRAP_ADMIN_NAME BOOTSTRAP_ADMIN_PASSWORD DATABASE_URL
```

Si PostgreSQL usa una CA privada, ambos comandos temporales también necesitan
acceso al certificado de confianza, por ejemplo mediante un montaje dedicado
y `sslrootcert` en la URL de conexión. Ejecuta `bootstrap-admin` solo para
una instalación nueva. La migración es explícita en instalaciones y actualizaciones.

El siguiente arranque monta el certificado público PEM de la CA privada de
RESTCONF. `SSL_CERT_DIR` suma esa CA a las del sistema, con verificación TLS
obligatoria. Si los equipos usan una CA pública, omite este montaje y la
variable `SSL_CERT_DIR`.

```bash
podman run -d --name pulso --network pulso-privada \
  --env-file /etc/pulso/pulso.env -p 127.0.0.1:8081:8080 \
  --sysctl 'net.ipv4.ping_group_range=101 101' \
  -e SSL_CERT_DIR=/etc/ssl/certs:/etc/pulso/restconf-ca \
  -v /etc/pulso/restconf-ca.crt:/etc/pulso/restconf-ca/restconf-ca.crt:ro,Z \
  pulso:local
```

Con SELinux en modo enforcing, usa `:ro,Z` para un archivo dedicado a un
contenedor y `:ro,z` si varios contenedores deben compartirlo. Da permiso de
lectura al usuario del contenedor y evita reetiquetar directorios del sistema
o `/dev/null`. Monta el certificado PEM de la CA y conserva su clave privada
fuera del servidor de aplicación. [Montajes y etiquetas SELinux de Podman](https://docs.podman.io/en/stable/markdown/podman-run.1.html)

## Proxy inverso HTTPS y verificación

Ejemplo con Nginx en el host. Sustituye el nombre ilustrativo y las rutas
de certificados por los del despliegue. Publica HTTPS en el firewall y
conserva el upstream en loopback. Si SELinux bloquea al Nginx del host al
conectar a loopback, confirma la denegación en el registro de auditoría y
habilita el acceso de proxy mediante la política del host.

```nginx
server {
    listen 443 ssl;
    server_name pulso.example.test;

    ssl_certificate     /ruta/ilustrativa/fullchain.pem;
    ssl_certificate_key /ruta/ilustrativa/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8081;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Conserva las respuestas de error del upstream. Aplica un límite por cliente
en el proxy para el login. El límite de la aplicación usa la IP de la
conexión y las peticiones del proxy pueden compartir ese límite.

```bash
curl -fsS http://127.0.0.1:8081/healthz
curl -fsS http://127.0.0.1:8081/readyz

base=https://pulso.example.test  # Sustituye por el dominio desplegado.
curl -fsSI "$base/"
curl -fsSI "$base/favicon.svg"
curl -fsSI "$base/layers.css"
curl -fsS "$base/" -o /tmp/pulso-index.html
curl -fsS "$base/dispositivos/1" | cmp /tmp/pulso-index.html -
curl -i "$base/api/no-existe"
curl -i "$base/api/configuracion"
```

`/healthz` confirma que Fiber responde. `/readyz` devuelve 200 si PostgreSQL
y Redis responden o 503 si alguna dependencia falla. Verifica la migración
por separado. La ruta Vue devuelve el mismo HTML que la raíz. La API
inexistente devuelve 404 JSON y la protegida devuelve 401 sin sesión.

## Instalación del laboratorio con `deploy/almalinux`

La carpeta `deploy/almalinux` automatiza esta guía en un AlmaLinux 9 con
Podman rootful (quadlets de systemd), Nginx y firewalld. Desde la raíz del
repositorio, en una máquina con Go y Node:

```bash
./build.sh
ssh <usuario>@<servidor> 'mkdir -p ~/pulso-despliegue'
scp app Dockerfile.backend deploy/almalinux/* <usuario>@<servidor>:pulso-despliegue/
ssh -t <usuario>@<servidor> 'cd ~/pulso-despliegue && sudo ./instalar.sh'
```

`instalar.sh` se puede repetir para actualizar. Conserva lo que ya existe en
`/etc/pulso`:

- `secretos.env`: contraseñas de PostgreSQL y Redis y `RESTCONF_ENCRYPTION_KEY`, generadas una sola vez.
- `pulso.env`: se regenera; los orígenes HTTPS son las IP del servidor.
- `monitoreo.env`: se crea una vez con las redes conectadas al servidor, sus
  propias IP excluidas e IDs 1 a 50 autorizados (los que no existen se
  ignoran). Edítalo y ejecuta `sudo systemctl restart pulso` para cambiarlo.

PostgreSQL y Redis corren en la red privada `pulso-privada` sin puertos
publicados; la aplicación usa el rol `pulso` (dueño de la base, sin
privilegios globales) y la cuenta ACL `pulso` de Redis (usuario `default`
deshabilitado). monitor-red publica `127.0.0.1:8081` y Nginx sirve HTTPS con un
certificado autofirmado con los dominios y las IP (`/etc/pki/tls/certs/pulso.crt`) y redirige el 80.
Todo arranca solo al encender el servidor.

### Dominios y DNS de la red

`deploy/almalinux/dominios.txt` lista los nombres de monitor-red
(`monitor.red.ar.com` como principal y `monitor.areyrom.com`). El instalador
los agrega al certificado y a `CORS_ALLOW_ORIGINS`, y monta `dnsmasq` en el
servidor como DNS de las redes conectadas: responde esos nombres con la IP de
la red por la que llega la consulta y reenvía el resto al DNS del servidor.
Los demás equipos entran por nombre si usan la IP del servidor como DNS
(manual o por DHCP). En Windows, sin cambiar el DNS, también sirve
`deploy/windows/registrar-dominios.ps1`, que los agrega al archivo hosts.

En una base nueva crea el primer administrador con
`sudo /usr/local/sbin/pulso-crear-admin`, que pide correo, nombre y
contraseña sin mostrarla.

Para monitorear equipos RESTCONF con CA privada, copia su `ca.crt` a
`/etc/pulso/restconf-ca.crt`, descomenta las dos líneas indicadas en
`/etc/containers/systemd/pulso.container` y ejecuta
`sudo systemctl daemon-reload && sudo systemctl restart pulso`.

### Publicación en internet (túnel rápido de Cloudflare)

El instalador agrega el repositorio oficial de Cloudflare, instala
`cloudflared` y deja el servicio `cloudflared-pulso` (sin privilegios), que
abre un túnel saliente hacia Cloudflare y publica Nginx en una dirección
`https://<palabras>.trycloudflare.com` con certificado válido. No requiere
cuenta ni abrir puertos en el módem, pero la dirección cambia cada vez que el
servicio o el servidor se reinician y Cloudflare no garantiza su
disponibilidad. Para verla:

```bash
ssh <usuario>@<servidor> pulso-url
```

Al arrancar, `pulso-tunel-url` lee la dirección, la agrega a
`CORS_ALLOW_ORIGINS` en `/etc/pulso/tunel.env` y reinicia monitor-red. Nginx toma la
IP real del visitante de `CF-Connecting-IP` para el límite del login. Para una
dirección fija se necesita un dominio propio en Cloudflare y un túnel con
nombre; entonces el dominio se agrega a `dominios.txt`.
