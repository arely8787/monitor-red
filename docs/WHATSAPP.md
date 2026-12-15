# Notificaciones por WhatsApp

Cómo conectar monitor-red con la WhatsApp Cloud API de Meta: crear la app, agregar
destinatarios, crear la plantilla, llenar el `.env` y resolver los errores
comunes.

> **El repositorio es público.** El token, el Phone Number ID y los números de
> teléfono van solo en el `.env` del servidor o en la base de datos. Los datos
> de esta guía son inventados.

Meta cambia seguido los nombres de sus menús. Si algo no coincide, la referencia
es su [guía de inicio](https://developers.facebook.com/documentation/business-messaging/whatsapp/get-started).

## Cómo funciona

1. El monitoreo abre una alerta, o la da por resuelta, y deja un mensaje en la
   cola para cada persona con número registrado y avisos activos.
2. app1 y app2 revisan la cola cada 5 segundos. Cada mensaje lo envía solo una.
3. Si Meta lo rechaza, se reintenta a los 30 segundos y luego a los 60. Después
   del tercer intento queda como **fallido**, con el motivo en el historial.

| Nivel | Cuándo | De fábrica |
|---|---|---|
| 🔴 Crítico | Un equipo dejó de responder | Encendido |
| 🟠 Medio | CPU o memoria muy alta, o una interfaz caída | Encendido |
| 🟡 Bajo | CPU o memoria alta | Apagado |
| 🟢 Estable | La alerta se resolvió sola | Encendido |

El aviso estable solo llega a quien se le avisó la apertura. Si una persona
resuelve la alerta a mano, no se manda.

Mientras no haya credenciales se usa el proveedor `log`: el mensaje se escribe en
el log de la app y en el historial aparece como **enviado**, pero no llega a
ningún teléfono.

## 1. Crear la app en Meta

Necesitas una cuenta de Facebook y un teléfono con WhatsApp.

1. Regístrate como desarrollador en <https://developers.facebook.com/async/registration/>.
2. En <https://developers.facebook.com/apps> elige **Crear app**. Escribe un nombre y tu correo.
3. Elige el caso de uso **Conectar con clientes por WhatsApp** (*Connect with customers through WhatsApp*).
4. Selecciona un portafolio comercial o crea uno, y termina con **Crear app**.
5. En la página de inicio rápido elige **Empezar a usar la API** (*Start using the API*).
   Se abre **Configuración de la API** (*API Setup*).
6. Conecta una cuenta de WhatsApp Business, o crea una ahí mismo.

## 2. Número de prueba

En **Configuración de la API**, Meta ofrece un número de prueba en el campo
**De** (*From*). Debajo aparece su **Phone Number ID**. Ese identificador, y no el
número de teléfono, es el que va en `WHATSAPP_PHONE_NUMBER_ID`.

Para usar un número propio, agrégalo desde la misma lista. Conviene que sea una
línea que nadie use en la app normal de WhatsApp.

## 3. Agregar destinatarios

El número de prueba solo puede escribir a una lista corta de teléfonos
autorizados:

1. En **Configuración de la API**, abre la lista **Para** (*To*) y elige administrar los números.
2. Agrega cada teléfono con su clave de país (México: +52).
3. Cada persona recibe un código en su WhatsApp. Escríbelo para confirmar.
4. Elige **Generar token de acceso** y luego **Enviar mensaje** para probar con
   la plantilla `hello_world` de Meta.

Si este paso falla, el problema está en la cuenta de Meta y no en monitor-red.

Después, en monitor-red, cada persona registra ese mismo número en **Mi perfil** y
activa **Recibir alertas por WhatsApp**. También puede hacerlo el admin en
**Administración → Usuarios**.

## 4. Crear la plantilla

Meta solo permite iniciar una conversación con una plantilla aprobada. En el
[Administrador de WhatsApp](https://business.facebook.com/latest/whatsapp_manager),
en **Plantillas de mensajes**, crea una:

- **Categoría:** Utilidad (*Utility*). Son avisos de un servicio, no publicidad.
- **Nombre:** el que quieras, en minúsculas y con guiones bajos. Por ejemplo, `aviso_de_red`.
- **Idioma:** Español (México), que es `es_MX`.
- **Tipo de variables:** número. monitor-red las manda por posición, sin nombre.
- **Encabezado, pie y botones:** ninguno con variables.

Texto sugerido para el cuerpo:

```text
Aviso de monitoreo de red.

Nivel: {{1}}
Dispositivo: {{2}}
Descripción: {{3}}
Hora: {{4}}
Recomendación: {{5}}

Mensaje automático de monitor-red. Revisa el detalle en la aplicación.
```

La plantilla debe tener **exactamente cinco variables y en este orden**:

| Variable | Contenido | Ejemplo para Meta |
|---|---|---|
| `{{1}}` | Nivel | 🔴 Crítico |
| `{{2}}` | Dispositivo e IP | Router-Ejemplo (192.0.2.10) |
| `{{3}}` | Qué pasó | El dispositivo no responde. |
| `{{4}}` | Fecha y hora del centro de México | 01/01/2026 08:30 |
| `{{5}}` | Recomendación | Verifica la alimentación eléctrica y el enlace físico del equipo. |

Meta pide un ejemplo de cada variable para revisar la plantilla. No pongas datos
reales. Deja texto fijo al principio y al final del cuerpo, como en el sugerido:
Meta suele rechazar las plantillas que empiezan o terminan con una variable.

Espera a que su estado sea **Aprobada**. Antes de eso los envíos fallan.

## 5. Token permanente

El token que genera **Configuración de la API** es temporal y vence pronto: sirve
para probar, no para el servidor. Para uno duradero:

1. En la [configuración del negocio](https://business.facebook.com/latest/settings) abre **Usuarios del sistema** y agrega uno.
2. En **Asignar activos**, dale control total de la app y de la cuenta de WhatsApp.
3. Elige **Generar token**, selecciona la app y marca los permisos que pide Meta:
   `business_management`, `whatsapp_business_messaging` y `whatsapp_business_management`.
4. Copia el token y guárdalo en un gestor de contraseñas.

Quien tenga el token puede enviar mensajes a nombre de la cuenta. No lo mandes
por chat ni lo dejes en capturas. Si se filtra, revócalo en Meta y genera otro.

## 6. Configurar el servidor

### Variables

| Variable | Valor |
|---|---|
| `WHATSAPP_PROVEEDOR` | `log` (no envía) o `meta` (envía de verdad). |
| `WHATSAPP_TOKEN` | Token del paso 5. Secreto. |
| `WHATSAPP_PHONE_NUMBER_ID` | Identificador del paso 2, solo números. |
| `WHATSAPP_PLANTILLA` | Nombre exacto de la plantilla aprobada. |
| `WHATSAPP_IDIOMA` | Idioma de la plantilla. Vacía usa `es_MX`. |
| `WHATSAPP_API_VERSION` | Versión de la Graph API, con el formato `v00.0`. Vacía usa la que trae el programa. |
| `WHATSAPP_RETENCION_DIAS` | Días que se guarda el historial, de 1 a 365. Vacía usa 90. |

Si eliges `meta` y falta el token o el Phone Number ID, la app avisa en el log y
sigue funcionando con `log`. En cambio, un proveedor desconocido o una retención
fuera de rango impiden que arranque.

### Con podman-compose

`instalar.sh` pregunta si quieres conectar WhatsApp cuando faltan las
credenciales. Responde `s` y escribe los datos; el token no se ve al escribirlo.
Con **Enter** lo deja sin conectar.

Para conectarlo después, o para cambiar el token, en la VM:

```bash
cd ~/monitor-red
sudo nano .env        # llena las variables WHATSAPP_*
sudo podman-compose up -d --force-recreate --no-deps app1 app2 nginx
```

`podman-compose restart` no basta, porque no vuelve a leer `.env`.

El servidor necesita salida a internet por HTTPS hacia `graph.facebook.com`.

Estas instrucciones son para `deploy/podman-compose`. El despliegue anterior
(`deploy/almalinux`) no incluye las variables de WhatsApp: ahí la app usa `log`.

### En desarrollo

`docker-compose.yml`, el que usa `./dev.sh`, no pasa las variables `WHATSAPP_*`
al contenedor. Por eso en desarrollo siempre se usa `log`, aunque `backend/.env`
tenga credenciales, y no se mandan mensajes reales por accidente.

## 7. Comprobar que funciona

1. Revisa con qué proveedor arrancó, sin mostrar el token:

   ```bash
   sudo podman exec app1 printenv WHATSAPP_PROVEEDOR
   sudo podman logs app1 2>&1 | grep -i whatsapp
   ```

   Si aparece `el proveedor meta requiere…`, falta una credencial.
2. En **Administración → Configuración**, confirma que las notificaciones por WhatsApp estén activas.
3. En **Mi perfil**, guarda tu número y elige **Enviar mensaje de prueba**. Se
   permite uno por minuto.
4. Busca el mensaje en **Historial WhatsApp**.

**Enviado** quiere decir que Meta aceptó el mensaje. monitor-red no recibe la
confirmación de entrega, así que la prueba definitiva es verlo en el teléfono.

## Solución de problemas

El motivo de cada fallo está en **Historial WhatsApp**, al abrir el mensaje.

| Mensaje en el historial | Qué hacer |
|---|---|
| `token vencido o inválido` | Genera un token permanente (paso 5), cámbialo en `.env` y recrea las apps. |
| `número de destino no autorizado` | Agrega el teléfono a los destinatarios (paso 3). |
| `plantilla no aprobada o inexistente para el idioma configurado` | Revisa que esté aprobada y que el nombre y el idioma sean idénticos a los de `.env`. |
| `plantilla pausada o deshabilitada por Meta` | Revisa su calidad en el Administrador de WhatsApp. Si está pausada, edítala; si quedó deshabilitada, crea otra. |
| `no se pudo conectar con Meta` o `se agotó el tiempo de espera` | Revisa la salida a internet y el DNS del servidor. |
| `las notificaciones por WhatsApp estaban desactivadas` | El switch global estaba apagado. Enciéndelo en Configuración. |
| `Meta rechazó el envío (HTTP …, código …)` | Busca el código en la tabla siguiente. |

| Código | Causa | Qué hacer |
|---|---|---|
| 100 | Un dato de la solicitud no es válido | Revisa el Phone Number ID y la versión de la API. |
| 130429, 131056 | Demasiados mensajes en poco tiempo | Espera. Sube los minutos de anti-spam o apaga niveles. |
| 131005 | El token no tiene permisos | Genera otro con los permisos del paso 5 y los activos asignados. |
| 131026 | No se pudo entregar | Confirma que el número tenga WhatsApp actualizado y los términos aceptados. |
| 131031 | Cuenta restringida o deshabilitada | Revisa los avisos en el Administrador de WhatsApp. |
| 131042 | Problema con el método de pago | Revisa la facturación de la cuenta. |
| 132000 | El número de variables no coincide | La plantilla debe tener las cinco variables del paso 4. |
| 132012 | Formato de variables incorrecto | Usa variables de tipo número, no con nombre. |
| 133010 | El número que envía no está registrado | Registra el número en Meta. |

La lista completa está en los [códigos de error de Meta](https://developers.facebook.com/documentation/business-messaging/whatsapp/support/error-codes).

**No aparece nada en el historial.** No se creó ningún mensaje. Revisa, en orden:

1. Que el switch global esté encendido y el nivel de la alerta esté marcado.
2. Que la persona tenga número guardado y **Recibir alertas por WhatsApp** activo.
3. Que no sea una repetición dentro del tiempo de anti-spam.
4. Si esperabas el aviso estable, que se haya avisado la apertura y que la alerta
   se haya resuelto sola.

**Dice «enviado», pero no llega.** Confirma que `WHATSAPP_PROVEEDOR` sea `meta`:
con `log` también aparece como enviado. Si ya es `meta`, revisa que el número
guardado en Mi perfil sea el correcto y que no haya bloqueado al remitente.

## Privacidad

- El historial se borra solo después de `WHATSAPP_RETENCION_DIAS`.
- Los teléfonos salen enmascarados en los logs y el token nunca se escribe en ellos.
- Cada persona ve solo sus propios mensajes; el admin ve todos.
