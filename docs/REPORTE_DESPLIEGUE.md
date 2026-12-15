# Reporte del despliegue de Monitor de Red (4 de diciembre de 2026)

Qué se hizo para dejar monitor-red corriendo en el servidor AlmaLinux,
cómo se probó y qué falta. Las instrucciones paso a paso para repetirlo desde cero
están en [deploy/podman-compose/GUIA_PASO_A_PASO.md](../deploy/podman-compose/GUIA_PASO_A_PASO.md).

## Resumen

- monitor-red corre en una máquina virtual **AlmaLinux 9.9** (VMware Workstation) con
  **Podman + podman-compose**: Nginx reparte las visitas entre **app1** y **app2**,
  que guardan los datos en **PostgreSQL** y las sesiones en **Redis**.
- Se entra por **dos dominios con HTTPS** (certificado autofirmado), y lo que llega
  por http se manda solo a https.
- Desde fuera de la red se entra con un **link público** (túnel de Cloudflare).
- Se probaron todos los requisitos en el servidor real, incluido iniciar sesión,
  agregar/editar/borrar equipos, que se caiga una app y reiniciar el servidor.
  **Todo pasó sin errores.**
- El código está en `main` (commits `38be1f7` y `70293b4`).

## Cómo entrar

| Desde dónde | Dirección | Aviso del navegador |
|---|---|---|
| La laptop donde vive la VM (o cualquier PC de la misma red con los dominios registrados) | https://monitor.red.ar.com · https://monitor.areyrom.com · https://192.168.126.50 | Sí, una vez (certificado autofirmado): "Avanzado → Continuar" |
| Cualquier lugar con internet (Arely desde su casa, el profe desde su celular) | Link del túnel, hoy https://myth-friendly-aid-bacon.trycloudflare.com | No (Cloudflare pone un certificado válido) |

El link del túnel **cambia cada vez que se reinicia el servidor**. Para ver el de
ese momento, desde la laptop: `ssh rom@192.168.126.50 pulso-url`.

## ¿Por qué los dominios solo abren en nuestra red?

Es lo esperado en la práctica, no una falla:

1. **Son dominios de laboratorio.** La práctica pide dos dominios con un
   certificado **autofirmado**. Un certificado autofirmado no lo reconoce internet
   (por eso el navegador avisa), así que esos dominios están pensados para la red
   del laboratorio, igual que en clase: cada computadora los conoce porque se
   registran en su archivo `hosts` (`deploy/windows/registrar-dominios.ps1`) o
   porque el servidor les da el DNS de la red.
2. **No son nuestros en internet.** `ar.com` ya tiene dueño, así que
   `monitor.red.ar.com` nunca podría publicarse. `areyrom.com` está libre, pero no
   se ha comprado.
3. **La VM vive dentro de la laptop.** Está en una red privada de VMware
   (192.168.126.x), así que desde otra casa no hay forma de llegar a ella, aunque
   se registren los dominios.

**Para la revisión del profe** hay tres opciones:

- Mostrarlo desde la laptop donde vive la VM, con los dos dominios y la IP.
- En el salón, conectar la VM a la red del salón (adaptador "puente") y registrar
  los dominios en la computadora del profe con el script de Windows
  (guía, sección f).
- Usar el link del túnel desde cualquier computadora o celular.

**Si se quiere un nombre fijo en internet:** comprar `areyrom.com` (unos 11 dólares
al año en Cloudflare) y cambiar el túnel rápido por uno con nombre. Entonces
`https://monitor.areyrom.com` abriría para todos, sin aviso del navegador y con el
mismo link siempre.

## Cómo quedó armado

```
navegador ── https://monitor.red.ar.com  (dominio 1) ─┐
          └─ https://monitor.areyrom.com (dominio 2) ─┤   (+ túnel de Cloudflare)
                                                      ▼
                    monitor-red-nginx   puertos 80 → 443   (least_conn)
                           │                        │
                app1 10.89.50.11:8080      app2 10.89.50.12:8080
                (con monitoreo)            (sin monitoreo)
                           └───────────┬────────────┘
              monitor-red-postgres (datos)    monitor-red-redis (sesiones)
              red privada monitor-red-net 10.89.50.0/24, sin puertos publicados
```

| Contenedor | Qué hace |
|---|---|
| `monitor-red-nginx` | Único con puertos abiertos (80 y 443). Redirige http→https, reparte con `least_conn`, limita intentos de login y agrega las cabeceras `X-Servido-Por` (app1/app2) y `X-Dominio` (dominio-1/dominio-2/ip). |
| `app1`, `app2` | El mismo programa Go (Fiber v3) con el frontend Vue incluido. Solo app1 corre el monitoreo periódico de equipos, para no revisar dos veces ni duplicar alertas. |
| `monitor-red-postgres` | Base de datos (PostgreSQL 18), con volumen para que los datos no se pierdan. |
| `monitor-red-redis` | Sesiones (Redis 8, con contraseña y volumen). Como las dos apps leen ahí la sesión, da igual a cuál te mande Nginx. |

Todo arranca solo al prender el servidor. Las contraseñas de la base y de Redis se
generan al instalar y viven solo en el servidor (`~/monitor-red/.env`, no se suben
a Git).

## Requisitos de la práctica

| Requisito | Cómo se cumple | ¿Probado en el servidor? |
|---|---|---|
| Nginx balanceando dos apps con `least_conn` | `nginx/monitor-red.conf`, `upstream` con app1 y app2 | Sí: las respuestas se alternan app1/app2 |
| Dos dominios con HTTPS | `dominios.txt` + certificado autofirmado con los dos nombres y la IP | Sí: cada dominio responde con su `X-Dominio` |
| Redirección 80 → 443 | `return 301 https://…` | Sí: http responde 301 |
| Sesiones en Redis | Cookie `HttpOnly`, `Secure`, `SameSite=Lax`; la sesión vive en Redis | Sí: después de entrar, app1 y app2 reconocen la misma sesión |
| Middleware (login, permisos, CSRF) | El backend exige sesión, rol admin para cambios y la cabecera anti-CSRF | Sí: sin sesión 401; sin cabecera anti-CSRF 403; origen ajeno 403 |
| CRUD | Dispositivos: crear, leer, editar, borrar | Sí: 201 → 200 → 200 → 204 → 404, visto desde ambas apps, y queda en la bitácora |
| Persistencia | Volúmenes de PostgreSQL y Redis | Sí: se apagó y prendió todo y los datos siguieron ahí |
| PostgreSQL y Redis sin puertos publicados | Solo están en la red interna | Sí: 5432 y 6379 cerrados desde fuera |
| Solo una instancia monitorea | `MONITOR_ENABLED=false` en app2 (gana sobre el archivo de entorno) | Sí: app1 `true`, app2 `false` |

## Qué se hizo, en orden

1. **Primer despliegue (madrugada del 4 de diciembre).** Se instaló monitor-red en la VM
   con Podman "quadlets" y el Nginx del sistema (`deploy/almalinux`), los dos
   dominios con DNS en la red y el túnel de Cloudflare para que Arely entrara
   desde su casa. Commits `291a525`, `2b13eb2` y `d2ff8a3`.
2. **Despliegue con podman-compose, como en clase** (`deploy/podman-compose`):
   - Se revisó contra el código: variables que lee el backend, cómo valida el
     origen del login, el límite de intentos y los comandos `migrate` y
     `bootstrap-admin`.
   - Se escribieron `podman-compose.yml`, la configuración de Nginx,
     `instalar.sh` (instala todo, genera contraseñas y certificado, construye la
     imagen, migra la base y levanta los contenedores) y `crear-admin.sh`.
   - Se validó con `bash -n`, `podman-compose config` y `nginx -t`, y se compiló
     con `./build.sh` (Git Bash, Go 1.27.1, Node 24.15.0).
   - Antes de tocar el servidor, se simuló la instalación completa en un
     AlmaLinux 9 dentro de Docker.
   - Se escribió la guía paso a paso (secciones a–l) con las salidas reales.
   - Commit `38be1f7`.
3. **Instalación en el servidor real** (VM ALMA-PLATAFORMA, 192.168.126.50):
   - Se respaldó la base del primer despliegue.
   - Se apagó ese despliegue **sin borrarlo**. Está guardado en `/root/respaldo-pulso`
     y la guía (sección l) explica cómo regresar a él.
   - Se instaló el nuevo (tardó 1 min 26 s) y se pasaron los datos: se entra con
     el mismo usuario de antes.
4. **Pruebas en el servidor real**, con dos fallas encontradas y arregladas (abajo).
   Commit `70293b4`.
5. **Prueba con sesión iniciada:**
   - Se creó un administrador temporal y se probó todo con él.
   - Después se borró, junto con el equipo de prueba. Solo quedan tres registros
     a nombre de "Prueba Claude" en la bitácora, porque la bitácora no se edita.

## Fallas encontradas y cómo se arreglaron

| Falla | Causa | Arreglo |
|---|---|---|
| Al apagar una app, una petición respondía error 502 antes de pasarse a la otra | Nginx volvía a buscar las apps por nombre y el cambio cortaba el reintento | Nginx apunta a las IP fijas de app1 y app2. Si una no contesta en 1 s, la petición pasa a la otra y esa app queda fuera 10 s. Resultado: cero errores. |
| Después de reiniciar el servidor, los contenedores no levantaban | Al arrancar, el túnel recreaba los contenedores al mismo tiempo que Podman los encendía | El túnel ya no toca los contenedores: solo guarda su link. Nginx acepta el login que viene del link del túnel. Se reinició otra vez y todo levantó solo. |
| La instalación se detenía en AlmaLinux | Instalar `curl` choca con `curl-minimal`, que ya viene en el sistema | Solo se instala si falta |
| Mensajes "no such container" en la primera instalación | Se pedía recrear contenedores que aún no existían | Se borran de forma explícita antes de crearlos |

## Pruebas en el servidor real

| Prueba | Resultado |
|---|---|
| http → https | 301 |
| Reparto entre apps | app1, app2, app1, app2… |
| Dominio 1, dominio 2 e IP | Responden, cada uno con su `X-Dominio`; el certificado incluye los tres |
| Sin sesión | 401 |
| Login correcto / incorrecto | 200 / 401 |
| Sesión compartida (6 consultas) | 200 en las 6, alternando app1 y app2 |
| Crear → leer → editar → borrar equipo | 201 → 200 → 200 → 204 → 404 |
| Cambio sin cabecera anti-CSRF | 403 |
| Tablero, alertas, tickets, topología, reportes, usuarios, configuración | 200 en todas |
| Cerrar sesión | 204, y después 401 en las dos apps |
| Login por el dominio 2 y por el túnel | 200 |
| Login desde un sitio ajeno o desde otro túnel | 403 |
| Apagar app1 con visitas en curso | 0 errores; Nginx arranca aunque falte una app |
| Apagar y prender todo | Los datos siguen ahí |
| Reiniciar el servidor | Todo levanta solo, con link nuevo del túnel |
| Puertos 5432 y 6379 desde fuera | Cerrados |

## Dónde está cada cosa

- `deploy/podman-compose/`
  - `podman-compose.yml`: los cinco contenedores, la red y los volúmenes.
  - `nginx/monitor-red.conf` y `nginx/monitor-red-comun.inc`: balanceo, HTTPS,
    redirección y límite de intentos de login.
  - `instalar.sh`: instala o actualiza.
  - `crear-admin.sh`: crea el primer administrador.
  - `tunel-url.sh`: guarda el link del túnel.
  - `dominios.txt`: los dos dominios.
  - `GUIA_PASO_A_PASO.md`: guía completa.
  - `README.md`: resumen.
- `deploy/windows/registrar-dominios.ps1`: registra los dominios en una PC con
  Windows.
- `deploy/almalinux/`: el primer despliegue (quadlets). Se conserva y no se tocó.
- En el servidor:
  - `~/monitor-red`: el despliegue que está corriendo.
  - `/root/respaldo-pulso`: respaldo del primer despliegue.
  - `pulso-url`: comando que muestra el link del túnel.

## Pendientes

1. **Usuario para Arely:** en la base solo está el administrador que ya existía.
   Se le crea uno desde la pantalla de Administración.
2. **Link fijo en internet** (opcional): comprar `areyrom.com` y pasar a un túnel
   con nombre.
3. **Monitoreo de equipos reales:** el router CSR1000v de GNS3 está en la
   computadora de Arely y el servidor no lo alcanza. Para la demo hay que poner
   el router en una red que el servidor vea, o monitorear equipos de la red de
   la VM.
4. **Recorrido final (fase F9):** probar con admin y con lector en celular y en
   escritorio, y provocar una caída real (alerta → ticket automático → se
   resuelve sola).
5. **Documento técnico**, que está haciendo Arely. Las capturas que pide la
   práctica están listadas en la guía, sección h.

## Versiones

AlmaLinux 9.9 · Podman 5.8 · podman-compose 1.5.0 (EPEL) · Nginx 1.31 (alpine) ·
PostgreSQL 18 · Redis 8 · Go 1.27.1 · Node 24.15.0 · VMware Workstation.
