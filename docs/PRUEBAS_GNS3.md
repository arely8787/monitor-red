# Pruebas reales de Monitor de Red con GNS3

Fecha: 27 de noviembre de 2026. Las horas de los eventos se expresan en UTC.

Entorno: EndeavourOS, GNS3 3.1.0a6, proyecto aislado, nodo Cisco CSR1000v con IOS XE 16.08.01a. Backend, PostgreSQL y Redis del entorno aislado de Podman.

## Conectividad del laboratorio

- `GigabitEthernet1` tenía una IP de laboratorio y estaba `down/down`. Cloud1 enlazaba el puerto de QEMU a `virbr0` y la interfaz TAP estaba en estado `forwarding`.
- Se cambió el modelo de los cuatro adaptadores del nodo de `virtio-net-pci` a `vmxnet3`, como indica la plantilla del CSR, y se reinició el nodo. IOS XE recuperó la IP guardada, la interfaz subió a `up/up` y Linux recibió 4 de 4 respuestas por `virbr0`.
- PostgreSQL respondió a consultas de la base `monitor_red`, Redis devolvió `PONG` y el backend devolvió HTTP 200 en `/healthz` y `/readyz`.

## Permisos ICMP del backend

El backend abre sockets ICMP de datagrama. El contenedor ejecutaba el proceso con UID 100 y GID 101. El rango efectivo anterior, `0 0`, excluía a ese grupo y el ping fallaba por permisos.

Se agregó este bloque bajo `services.backend` en `docker-compose.yml`:

```yaml
    sysctls:
      net.ipv4.ping_group_range: "101 101"
```

Tras recrear solo el backend, el grupo 101 pudo enviar ICMP con `CapEff` en cero. El contenedor recibió 4 de 4 respuestas del router, con latencia media de 1.210 ms. El ajuste se aplica en el espacio de red del contenedor, sin modo privilegiado, capacidades adicionales ni cambios globales en Linux.

Para verificar el ajuste, comprobar el GID efectivo en la imagen y el rango aplicado al contenedor. Luego ejecutar la prueba ICMP de la API contra el router del laboratorio.

## Monitoreo de disponibilidad

El inicio de sesión y `PUT /api/dispositivos/1` devolvieron HTTP 200. Se actualizó la IP de laboratorio del router R1. `POST /api/dispositivos/1/conectividad` devolvió HTTP 200 con `method: ping`, `ok: true` y `code: ok`.

| Parámetro efectivo | Valor |
| --- | --- |
| `MONITOR_ALLOWED_CIDRS` | IP del router de laboratorio con prefijo `/32` |
| `MONITOR_ENABLED` | `true` |
| `MONITOR_DEVICE_IDS` | `1` |
| `MONITOR_INTERVAL` | `15s` |
| `MONITOR_ALERT_FAILURE_THRESHOLD` | `3` |

Las tres primeras muestras exitosas del dispositivo se verificaron en PostgreSQL y en `/estado`, `/metricas/ultima` y `/metricas?limit=3`, bajo `/api/dispositivos/1`. La separación observada fue de 15.024 s y 15.042 s. En PostgreSQL, CPU y RAM quedaron en `NULL` e interfaces en `{}`. Las muestras midieron disponibilidad mediante ICMP.

## Caída controlada y recuperación

| Evento | Hora UTC | Evidencia |
| --- | --- | --- |
| Línea base | 20:01:09.096 | R1 `online`, muestras #20–22 exitosas y cero alertas y tickets. Se comprobó la consola privilegiada. |
| `shutdown` | 20:01:19.219 | La consola confirmó `administratively down` en `GigabitEthernet1`. |
| Primer fallo | 20:01:29.104 | Muestra #23 con `timeout`. API y PostgreSQL mostraron `offline`, 9.885 s después de `shutdown`. |
| Segundo fallo | 20:01:49.113 | Muestra #24 con `timeout`. Todavía no había alerta ni ticket. |
| Tercer fallo | 20:02:09.121 | Muestra #25 con `timeout`. Se generó la alerta crítica #1 (`caida_disponibilidad`) a los 49.902 s. Se creó el ticket #1, prioridad `Alta`, estado `Abierto`, vinculado mediante `alertId: 1`. |
| Cuarto y quinto fallos | 20:02:29.134 y 20:02:49.145 | Muestras #26 y #27 con `timeout`. Se mantuvo una sola alerta y un solo ticket. |
| `no shutdown` | 20:02:49.682 | La consola confirmó `up/up` a las 20:02:56.928, 7.246 s después. |
| Último fallo registrado | 20:03:09.152 | La muestra #28 aún registró `timeout`. |
| Recuperación | 20:03:24.161 | Muestra #29 con `ok`. R1 volvió a `online`, 34.479 s después de `no shutdown`. La alerta #1 se resolvió en ese mismo instante y el ticket #1 quedó `Abierto`. |

Se cotejaron `devices`, `metric_samples`, `alerts` y `tickets` con los endpoints de estado, métricas, `/api/alertas/1` y `/api/tickets/1`. La prueba manual de conectividad volvió a responder tras la recuperación. La caída fue inducida desde la consola. Los sondeos, las muestras, la alerta y el ticket fueron generados por el backend.

## Cierre y reanudación

Se creó un respaldo SQL de la base de pruebas con permisos `600`. Se detuvieron los tres contenedores de pruebas conservando contenedores y volúmenes. Los contenedores de inspección seguían en ejecución. Se retiró el archivo temporal de autenticación de la API. IOS XE confirmó `write memory` con `[OK]` y GNS3 confirmó que el nodo CSR quedó detenido.

1. Abrir el proyecto de laboratorio en GNS3 e iniciar el nodo CSR. Esperar a que `GigabitEthernet1` muestre `up/up` y que el router responda desde Linux.
2. Iniciar PostgreSQL y Redis con la configuración local del proyecto de pruebas.
3. Iniciar el backend de pruebas y comprobar `/readyz`. El monitoreo del dispositivo 1 se reanudará cada 15 s al iniciar el backend.
4. Para pruebas autenticadas, iniciar una nueva sesión mediante la API. El ticket #1 queda abierto para seguimiento.

## Conectividad del CSR1000v tras reiniciar la laptop

El CSR1000v recuperó su IP de NVRAM, pero `GigabitEthernet1` quedó `down/down`. Linux envió cuatro pings por `virbr0` y perdió los cuatro. El puente tenía portadora y el TAP de Cloud1 estaba en estado `forwarding`.

La topología conservaba los cuatro adaptadores `vmxnet3` y el proceso QEMU 11.1.3 los estaba usando. La MAC de `GigabitEthernet1` coincidía con la de `gns3-0`, el adaptador 0 de QEMU. Los túneles de uBridge enlazaban ese adaptador con el puerto 7 de Cloud1, asignado a `virbr0`. El enlace estaba activo en la topología. Se respaldó el archivo `.gns3` antes de editar el nodo.

La replicación del estado de los enlaces estaba desactivada. Un ciclo de enlace en el monitor de QEMU y un arranque con la replicación activada dejaron la interfaz caída. La consola de IOS XE registró que al invitado le faltaban SSSE3, SSE4.1, POPCNT y AES-NI, disponibles en el host. Con `-cpu host` y `vmxnet3`, un arranque dejó la interfaz `up/up` y se obtuvieron cuatro respuestas ICMP de cuatro. El siguiente arranque, con las mismas opciones, reprodujo `down/down`. El fallo de inicialización de la interfaz virtual era intermitente y se reprodujo incluso exponiendo las extensiones de CPU del host. [Modelos de CPU de QEMU/KVM](https://www.qemu.org/docs/master/system/qemu-cpu-models.html)

## Configuración del CSR1000v para RESTCONF con TLS verificado

Fecha: 4 de diciembre de 2026, horas en UTC. Nodo R1, IOS XE 16.08.01a, IP de laboratorio `192.168.122.187`, consola por telnet en el puerto que asigna GNS3.

### Estado configurado

| Elemento | Configuración |
| --- | --- |
| RESTCONF | `restconf` activo, servido por el servidor HTTPS de IOS XE en el puerto 443. |
| Autenticación | `ip http authentication local`. Usuario local `pulso` con `privilege 15`. La contraseña no se documenta. |
| HTTPS | `ip http secure-server` con `ip http secure-trustpoint PULSO-TLS`. TLS 1.0 a 1.2. Entre los cifrados está `ecdhe-rsa-aes-gcm-sha2`, que acepta el cliente TLS de Go del backend. |
| Trustpoint `PULSO-TLS` | `enrollment terminal pem`, `revocation-check none` y llave RSA importada con el nombre `PULSO-TLS`. |
| CA | CA propia del laboratorio, `CN=Pulso Lab CA`, RSA 2048, SHA-256, vigente hasta el 1 de diciembre de 2036. |
| Certificado del router | `CN=192.168.122.187` con SAN `IP:192.168.122.187`, uso `serverAuth`, RSA 2048, SHA-256, vigente del 4 de diciembre de 2026 al 5 de enero de 2028. |

También sigue activo `ip http server`, el HTTP sin cifrar de IOS XE. El backend no lo usa.

El certificado autofirmado del router no sirvió: `crypto pki enroll PULSO-TLS` devolvía `status = FAIL` sin indicar la causa. Por eso se usa una CA propia y el certificado se importa ya firmado.

La CA, el certificado y las llaves viven fuera del repositorio, en una carpeta del equipo del laboratorio con las llaves en permisos `600`. Nunca se versionan llaves, certificados ni contraseñas.

### Arranque: Gi1 sin `down/down`

`GigabitEthernet1` puede quedar `down/down` tras arrancar el nodo (ver la sección anterior). Lo que ha funcionado en el laboratorio es arrancar el router con el enlace hacia Cloud1 ya conectado en la topología de GNS3, en lugar de conectar el cable con el nodo encendido. Después del arranque hay que comprobar `show ip interface brief` y un ping desde Linux antes de iniciar el monitoreo.

### Regenerar la CA y el certificado

Hace falta cuando el certificado vence (5 de enero de 2028), cambia la IP del router o se pierde la llave. Los comandos se ejecutan en una carpeta fuera del repositorio, con `umask 077`:

```bash
# Extensiones
printf 'basicConstraints = critical, CA:TRUE, pathlen:0\nkeyUsage = critical, keyCertSign, cRLSign\nsubjectKeyIdentifier = hash\n' > ca.ext
printf 'basicConstraints = critical, CA:FALSE\nkeyUsage = critical, digitalSignature, keyEncipherment\nextendedKeyUsage = serverAuth\nsubjectAltName = IP:192.168.122.187\nsubjectKeyIdentifier = hash\nauthorityKeyIdentifier = keyid\n' > csr1000v.ext

# CA (solo si hay que rehacerla; si se conserva ca.key y ca.crt, saltar este bloque)
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out ca.key
openssl req -new -key ca.key -subj "/O=Pulso Laboratorio/CN=Pulso Lab CA" -out ca.csr
openssl x509 -req -in ca.csr -signkey ca.key -sha256 -days 3650 -extfile ca.ext -out ca.crt

# Certificado del router
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out csr1000v.key
openssl req -new -key csr1000v.key -subj "/O=Pulso Laboratorio/CN=192.168.122.187" -out csr1000v.csr
openssl x509 -req -in csr1000v.csr -CA ca.crt -CAkey ca.key -CAcreateserial -sha256 -days 397 -extfile csr1000v.ext -out csr1000v.crt
openssl verify -CAfile ca.crt csr1000v.crt

# Formatos que acepta IOS XE 16.8 por terminal
openssl rand -base64 18 | tr -d '/+=' > import-passphrase
openssl rsa -in csr1000v.key -pubout -out csr1000v-pub.pem
openssl rsa -in csr1000v.key -traditional -des3 -passout file:import-passphrase -out csr1000v-key-ios.pem
```

Si cambia la IP del router, se actualizan el `CN` y el `subjectAltName` de `csr1000v.ext`.

### Importar en el router

Por la consola, pegando cada archivo y terminando cada bloque con una línea `quit`:

1. Revisar `show clock`. La hora debe ser posterior al inicio de validez del certificado; si no, ajustarla con `clock set` en UTC.
2. En `configure terminal`, quitar el trustpoint y la llave anteriores: `no crypto pki trustpoint PULSO-TLS` y `crypto key zeroize rsa PULSO-TLS`. Las dos piden confirmación con `yes`.
3. `crypto key import rsa PULSO-TLS pem terminal <contenido de import-passphrase>`. Pegar `csr1000v-pub.pem` y luego `csr1000v-key-ios.pem`. Debe responder `Key pair import succeeded`.
4. Configurar el trustpoint:
   ```
   crypto pki trustpoint PULSO-TLS
    enrollment terminal pem
    revocation-check none
    rsakeypair PULSO-TLS
    exit
   ```
5. `crypto pki authenticate PULSO-TLS`. Pegar `ca.crt` y aceptar con `yes` solo si la huella coincide con `openssl x509 -in ca.crt -noout -fingerprint -sha1`.
6. `crypto pki import PULSO-TLS certificate`. Pegar `csr1000v.crt`. Debe responder `Router Certificate successfully imported`.
7. Asignar el trustpoint antes de encender HTTPS, para que IOS XE no intente crear su propio autofirmado:
   ```
   ip http secure-trustpoint PULSO-TLS
   ip http secure-server
   ip http authentication local
   end
   write memory
   ```
8. Borrar `csr1000v-key-ios.pem` e `import-passphrase` del equipo; ya no se necesitan.

Se verifica con `show crypto pki certificates PULSO-TLS` y `show ip http server secure status`.

### Verificación desde Linux sin `-k`

Las credenciales se leen de un archivo `netrc` con permisos `600` para que no queden en el historial:

```bash
curl --cacert ca.crt --netrc-file netrc -H 'Accept: application/yang-data+json' \
  https://192.168.122.187/restconf/data/Cisco-IOS-XE-process-cpu-oper:cpu-usage/cpu-utilization/one-minute
```

El 4 de diciembre de 2026 las tres consultas que usa el backend respondieron HTTP 200 con el certificado verificado:

- `Cisco-IOS-XE-process-cpu-oper:cpu-usage/cpu-utilization/one-minute`
- `Cisco-IOS-XE-memory-oper:memory-statistics`, con los pools `Processor` y `lsmpi_io`
- `ietf-interfaces:interfaces-state`, con `GigabitEthernet1` a `4` y `Control Plane`

El contenedor completo `cpu-utilization` pesa unos 184 KB porque incluye la lista de procesos; pidiendo solo `one-minute` son 52 bytes.
