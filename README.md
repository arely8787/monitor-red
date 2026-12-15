# monitor-red

Monitoreo de red: panel web para visualizar dispositivos, alertas, tickets y reportes.

## Stack

| Parte | Tecnologia |
|-------|-----------|
| Backend | Go 1.27, [Fiber v3](https://gofiber.io) |
| Frontend | Vue 3, TypeScript, [Vite](https://vite.dev), [Vuetify](https://vuetifyjs.com) |
| Graficos | ECharts (via `vue-echarts`) |
| Paquetes | yarn 4 (Berry) |

## Estructura

```
monitor-red/
├── backend/
│   └── cmd/              punto de entrada del servidor
├── frontend/             SPA de Vue 3 + Vuetify
│   ├── src/
│   │   ├── pages/        paginas (Dashboard, Dispositivos, Alertas, ...)
│   │   ├── components/   componentes reutilizables
│   │   ├── plugins/      configuracion de Vuetify, i18n
│   │   └── styles/       estilos globales y tema
│   ├── public/           archivos estaticos
│   └── .yarn/releases/   binario de yarn 4 (requerido por .yarnrc.yml)
├── internal/web/dist/    build del frontend (generado, no se versiona)
├── build.sh              compila monitor-red para Linux amd64 en ./app
└── go.mod                modulo Go (raiz)
```

## Requisitos

- Go >= 1.27
- Node.js >= 22
- yarn 4 (ya incluido en `frontend/.yarn/releases/`, no hace falta instalarlo global)

## Roles y acceso

En **Administración → Usuarios**, asigna uno o más roles al crear o editar
una cuenta. La tabla muestra todas las asignaciones y permite filtrar por rol.
Mantén al menos un administrador activo. Cambiar los roles cierra las sesiones
de esa cuenta.

Con un solo rol entras directamente. Con varios, tienes dos minutos para
elegir uno tras enviar tus credenciales. Solo se aplican los permisos de esa
elección. En el menú de usuario y en **Mi perfil** puedes consultar el rol
activo y las demás opciones. Cierra sesión y vuelve a entrar para cambiar.

- **Lector** consulta la red, alertas y tickets, exporta reportes y gestiona sus propios avisos.
- **Operador** también prueba conectividad, resuelve alertas, crea, asigna y comenta tickets y atiende el historial de WhatsApp de todos.
- **Administrador** tiene todos los permisos, incluidos usuarios, configuración, bitácora, gestión de dispositivos y enlaces, consulta del usuario RESTCONF y eliminación de registros de WhatsApp.

Consulta la [matriz de permisos y el flujo de autenticación](docs/API_CONTRACT.md#permisos-por-rol-activo).

## Producción

Desde la raíz, compila Vue y el binario Linux amd64 con un solo comando.
Go incorpora la salida de Vite dentro de `app`.

```bash
./build.sh
go test -tags pulso_web ./...
podman build -f Dockerfile.backend -t pulso:local .
```

En producción, el binario atiende la aplicación web, la API y las sondas por
el mismo puerto. Node y Vite se usan durante la compilación. Consulta la guía
para configurar PostgreSQL, Redis, el proxy HTTPS y el primer administrador.
[Despliegue de Monitor de Red en AlmaLinux](docs/DEPLOY_ALMALINUX.md)

## Notificaciones por WhatsApp

monitor-red puede avisar por WhatsApp cuando una alerta se abre y cuando se resuelve
sola. Usa la WhatsApp Cloud API de Meta con una plantilla aprobada. Sin
credenciales no envía nada: escribe los mensajes en el log y los guarda en el
historial, así se puede probar todo lo demás.

- Cada persona registra su número y activa sus avisos en **Mi perfil**, donde
  también hay un botón para enviarse un mensaje de prueba.
- El admin enciende o apaga los avisos, elige los niveles y ajusta el anti-spam
  en **Administración → Configuración**.
- **Historial WhatsApp** muestra cada mensaje con su estado de envío.

Las credenciales van en las variables `WHATSAPP_*` del `.env`, nunca en el
repositorio. La guía completa, desde la cuenta de Meta hasta los errores
comunes, está en [docs/WHATSAPP.md](docs/WHATSAPP.md).

## Desarrollo

### Frontend

```bash
cd frontend
node .yarn/releases/yarn-4.14.1.cjs install --immutable
node .yarn/releases/yarn-4.14.1.cjs dev  # http://localhost:3000
```

Otros comandos:

```bash
yarn build        # type-check + build a ../internal/web/dist
yarn build-only   # solo el build
yarn type-check   # vue-tsc
yarn lint         # eslint
yarn lint:fix
```

### Backend

Prepara una instancia PostgreSQL de desarrollo separada de la recuperación.
Copia `backend/.env.example` a `backend/.env` y completa
`POSTGRES_PASSWORD` y `DATABASE_URL` para el servicio local `postgres`.
Si la contraseña contiene caracteres reservados, codifícala para el componente
de contraseña de la URL. Conserva el archivo fuera de Git.

Desde la raíz del repositorio, compila solo la API y ejecuta la migración
explícita antes del primer arranque HTTP en una base nueva.

```bash
./build.sh --backend-only
podman-compose --env-file backend/.env up -d postgres redis
# Espera a que PostgreSQL y Redis estén saludables.
podman-compose --env-file backend/.env build backend
podman-compose --env-file backend/.env run --rm --no-deps backend migrate
podman-compose --env-file backend/.env up -d backend
```

El servidor ya puede iniciarse con `./dev.sh` después de preparar el esquema.
La API se publica por defecto en `127.0.0.1:8081`. PostgreSQL y Redis permanecen
en la red de Compose sin puertos publicados. `GET /healthz` comprueba el
proceso y `GET /readyz` comprueba PostgreSQL y Redis. Readiness comprueba
conectividad. La versión del esquema se comprueba con la migración explícita.

Redis usa `REDIS_URL=redis://redis:6379/0` por defecto en Compose.
`SESSION_TTL` admite entre `1s` y `168h`, con valor predeterminado `8h`.
Para desarrollo HTTP local usa `SESSION_COOKIE_SECURE=false` y navega a
monitor-red y a la API con el mismo hostname, por ejemplo `localhost`. En producción
usa HTTPS, `SESSION_COOKIE_SECURE=true`, una lista exacta de orígenes y Redis
privado con ACL y TLS cuando cruce una red. El servidor HTTP requiere Redis.
Los comandos de migración y bootstrap solo requieren PostgreSQL.
El límite de login usa la IP de la conexión. Si hay un proxy inverso, sus
peticiones pueden compartir el mismo límite. Configura un control de tráfico
en el proxy y revisa la identificación de clientes antes de exponer el login.

### Pruebas

`go test ./...` desde la raíz corre las pruebas unitarias. Las pruebas de
`backend/internal/storage` que necesitan PostgreSQL se saltan salvo que
definas `TEST_DATABASE_URL` con un usuario que pueda crear bases, por ejemplo
`postgres://monitor_red:<contraseña>@127.0.0.1:5432/postgres?sslmode=disable`.
Cada prueba crea una base temporal `monitor_red_test_…`, le aplica las
migraciones y la borra al terminar; no toca la base de la URL.

### Primer administrador

Después de migrar, suministra `BOOTSTRAP_ADMIN_EMAIL`,
`BOOTSTRAP_ADMIN_NAME` y `BOOTSTRAP_ADMIN_PASSWORD` al proceso temporal desde
un gestor de secretos o el entorno de tu sesión. Evita escribir el valor de la
contraseña en el historial de la consola, `.env.example` o archivos versionados.

```bash
podman-compose --env-file backend/.env run --rm --no-deps \
  -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_NAME -e BOOTSTRAP_ADMIN_PASSWORD \
  backend bootstrap-admin
unset BOOTSTRAP_ADMIN_PASSWORD
```

El comando rechaza la operación si ya existe un administrador. El login
admite hashes bcrypt válidos con costo de 4 a 14. Si la base
recuperada contiene administradores con hashes de otro formato, hay que
acordar un procedimiento de recuperación autorizado antes de habilitar el login.

Consulta [Migraciones PostgreSQL](docs/POSTGRES_MIGRATIONS.md) y el
[contrato de la API](docs/API_CONTRACT.md).

### Preparación de monitoreo

Suministra `RESTCONF_ENCRYPTION_KEY` desde un gestor de secretos como 32 bytes
aleatorios codificados en Base64. Consérvala entre despliegues. Si se cambia,
hay que reconfigurar las contraseñas. Los valores recuperados en un formato
anterior requieren ingresar una contraseña nueva. El backend permite inventario
sin clave y rechaza guardar contraseñas RESTCONF hasta configurarla.

Las pruebas quedan bloqueadas mientras `MONITOR_ALLOWED_CIDRS` esté vacío.
Configura únicamente subredes de gestión autorizadas y excluye las de
infraestructura mediante `MONITOR_DENIED_CIDRS`. `MONITOR_RESTCONF_PORTS`
acepta una lista de puertos HTTPS autorizados, con valor inicial `443`.
`MONITOR_TIMEOUT` limita cada prueba, incluidos DNS y TLS. Su valor inicial
es `5s`. La sonda evita redirecciones y proxies, verifica todas las respuestas
DNS y conecta a una IP validada. Bloquea metadatos de nube, direcciones del
propio backend y los hosts configurados de PostgreSQL y Redis. Aplica también
restricciones de egreso en la red de producción y mantén los servicios
sensibles fuera de las subredes de gestión.

Para equipos RESTCONF con certificados de una CA privada (como la del
laboratorio GNS3, ver `docs/PRUEBAS_GNS3.md`), define en `backend/.env`
`RESTCONF_CA_FILE` con la ruta absoluta, en el host, al certificado PEM de esa
CA. Compose lo monta de solo lectura en `/etc/pulso/restconf-ca` y el backend
lo suma a las CA del sistema mediante `SSL_CERT_DIR`, sin reemplazarlas. La
verificación TLS sigue siendo obligatoria; no hay modo inseguro. Monta solo el
certificado de la CA, nunca su llave privada, y guárdalo fuera del repositorio.
Sin la variable se monta `/dev/null` y solo cuentan las CA del sistema.

En hosts con SELinux activo, como AlmaLinux, el volumen de la CA necesita la
opción `:Z` para que el contenedor pueda leerlo. En `docker-compose.yml`,
cambia `:ro` por `:ro,Z` en el montaje de `restconf-ca.crt` (EndeavourOS no
usa SELinux y no la necesita).

El colector de disponibilidad reutiliza las sondas Ping y RESTCONF. En los
equipos RESTCONF disponibles mide además CPU (`one-minute`), memoria (pool
`Processor`) e interfaces físicas con los modelos operativos de IOS-XE; ver
`docs/API_CONTRACT.md`. Cada modelo se consulta con su propio plazo de
`MONITOR_TIMEOUT`. Para
activarlo, aplica antes la migración 00007 en una base autorizada y configura
`MONITOR_ENABLED=true`, `MONITOR_DEVICE_IDS` con IDs positivos separados por
comas y `MONITOR_ALLOWED_CIDRS` con las redes de gestión correspondientes.
El valor inicial de `MONITOR_ENABLED` es `false`. La lista de IDs es obligatoria
al activar el colector. Un dispositivo fuera de la lista queda fuera del ciclo.
SNMP todavía carece de sonda de disponibilidad.

`MONITOR_INTERVAL` indica la espera tras cada ciclo. Su valor inicial es
`60s` y admite entre `1s` y `24h`. `MONITOR_TIMEOUT` aplica también al colector.
`MONITOR_CONCURRENCY` permite entre 1 y 4 trabajadores, con valor inicial 2.
Las sondas manuales y periódicas comparten un máximo de cuatro pruebas y
exclusión por dispositivo dentro del proceso. Activa el colector en una sola
instancia de backend por inventario. El apagado cancela las sondas en curso.

Las alertas automáticas se confirman después de
`MONITOR_ALERT_FAILURE_THRESHOLD` fallos consecutivos. El valor inicial
es 3 y admite de 2 a 100. Se requiere una muestra disponible anterior
del colector para abrir una caída. El estado, la muestra y la alerta se
guardan en una transacción. Las muestras y alertas persistidas conservan
la racha y el episodio entre reinicios. Cambiar la configuración del
dispositivo requiere una nueva muestra disponible para abrir otro episodio.

CPU y memoria dependen de los OID SNMP o modelos YANG que expongan fabricante,
firmware y modelo. Interfaces requiere identificadores estables y estado
operativo. El tráfico se obtiene de dos lecturas de contadores de octetos
y del intervalo, considerando reinicios y rollover. SNMP requerirá selección
de versión, credenciales y MIB por plataforma. Esta fase almacena solo muestras
de disponibilidad. La retención y agregación de datos quedan pendientes.

## Configuracion de git

Los hooks y el `.env` no se versionan. Si necesitas variables de entorno,
copia un ejemplo y renombralo:

```bash
cp backend/.env.example backend/.env
```

## Convenciones

- Frontend en TypeScript salvo que se indique lo contrario
- Usa `yarn` para correr comandos del frontend
- `.env` nunca se sube al repositorio