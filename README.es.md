# MailDatos

[English](README.md) | **Español**

**Un servidor de correo completo construido alrededor del API de [Resend](https://resend.com).**

Resend es muy bueno en la parte difícil del correo: lograr que los mensajes lleguen y recibirlos desde el resto de internet. Lo que no ofrece es un servidor de correo. No hay buzones, no hay IMAP, no hay un lugar donde tu equipo pueda abrir Thunderbird u Outlook y leer su bandeja de entrada.

MailDatos es esa mitad que falta. Es un único binario en Go que convierte una cuenta de Resend en correo corporativo de verdad: usuarios y buzones, IMAP y SMTP para cualquier cliente de correo, webmail y un panel de administración para manejarlo todo. Resend mueve el correo por internet. MailDatos lo guarda, lo sirve y lo administra.

Tienes tu propio servidor de correo sin operar el puerto 25, sin calentar una IP y sin pelear con listas negras.

Hecho por [BlueDatos](https://bluedatos.com). Código abierto bajo la [licencia Apache 2.0](LICENSE).

> MailDatos es un proyecto independiente. No está afiliado a Resend, Inc. ni cuenta con su respaldo. Tú aportas tu propia cuenta de Resend, y su uso se rige por los términos de Resend.

## Cómo funciona

```text
   Thunderbird, Outlook, Apple Mail, K-9      Navegador (panel) / Roundcube
        │ SMTP 587          │ IMAP 993                  │ HTTP / HTTPS
        ▼                   ▼                           ▼
   ┌──────────────────────────────────────────────────────────────┐
   │               maildatos  (un solo binario en Go)             │
   │      envío SMTP · IMAP · REST API · panel de administración  │
   └───────────────┬──────────────────────────────┬───────────────┘
                   │                              │
          ┌────────▼─────────┐            ┌───────▼────────┐
          │      Resend      │            │ PostgreSQL 16+ │
          │  API de envío    │            │ buzones, cola, │
          │  webhook entrada │            │ configuración  │
          └────────┬─────────┘            └────────────────┘
                   │
            el resto de internet
```

**Envío.** El usuario envía desde su cliente de correo a MailDatos por el puerto 587. MailDatos lo autentica, aplica cuotas y límites diarios, guarda una copia en Enviados y pone el mensaje en una cola persistente. Un worker lo entrega al API de Resend, con reintentos y backoff si Resend no responde.

**Recepción.** El MX de tu dominio apunta a Resend. Cuando llega un correo, Resend llama a un webhook firmado en tu servidor MailDatos. MailDatos verifica la firma, descarga el mensaje, resuelve alias, grupos, catch-all y reglas de reenvío, y lo guarda en los buzones correctos. Los usuarios lo leen por IMAP o webmail.

**Seguimiento.** Los eventos de entrega, rebote y fallo vuelven por el mismo webhook y aparecen en el panel junto al mensaje que los originó.

**Configuración.** Cuando agregas un dominio, MailDatos lo registra en Resend por medio del API, te muestra los registros DNS exactos que debes crear y los sigue revisando hasta que todo esté en verde.

## Funcionalidades

- **Dominios:** hosting, alias de dominio, registro automático en Resend, verificación de DNS, API keys de Resend por dominio
- **Personas:** usuarios y buzones, super admins, admins por dominio, grupos, alias, direcciones catch-all
- **Políticas:** cuotas, límites diarios de envío, tamaño máximo de mensaje, reenvío, respuestas automáticas
- **Protocolos:** envío SMTP en el 587 e IMAP en el 993, compatibles con cualquier cliente de correo estándar
- **Entrega:** cola de salida persistente, reintentos exponenciales, avisos de rebote, recuperación de trabajos abandonados
- **Webhooks:** verificación de firma, idempotencia, procesamiento de entrada seguro ante reintentos
- **Panel de administración:** aplicación React incluida en el binario, con REST API y referencia Swagger
- **Webmail:** Roundcube opcional, instalado y conectado por el instalador
- **Seguridad:** contraseñas con Argon2id, sesiones HttpOnly SameSite, autorización en dos niveles, bloqueos automáticos en API/SMTP/IMAP, fail2ban, registro de auditoría, unidad systemd endurecida
- **Actualizaciones:** el esquema, las migraciones y los stored procedures van dentro del binario y se aplican bajo un advisory lock

### Modo directo

Resend es la opción por defecto y la razón de ser de MailDatos, pero no es una dependencia obligatoria. Cualquier dominio puede pasarse al transporte **directo**, en el que MailDatos recibe por el puerto 25 y envía por su cuenta, con llaves DKIM por dominio y verificación de SPF/DKIM/DMARC en el correo entrante. En ese modo el DNS inverso, el acceso al puerto 25, el manejo de abuso y la reputación de la IP corren por tu cuenta. El transporte se elige por dominio, así que ambos pueden convivir en el mismo servidor.

## Requisitos

- Ubuntu 22.04 o 24.04, o un servidor compatible de la familia Debian con systemd
- PostgreSQL 16 o superior (el instalador puede preparar una instancia local)
- Un dominio y acceso a su DNS
- Una cuenta de Resend con un API key de **acceso completo** y un signing secret de webhook
- Acceso en el firewall a los puertos 587 y 993, más 80/443 para el panel y el webhook
- Certificados TLS de confianza pública para SMTP/IMAP, y HTTPS para el panel y el webmail, antes de usarlo en producción

El modo directo necesita además el puerto 25 abierto en ambos sentidos, una IP pública estable y DNS directo e inverso que coincidan.

## Instalación

En un servidor Ubuntu o Debian recién instalado, un solo comando hace todo:

```bash
curl -fsSL https://raw.githubusercontent.com/dn2182/MailDatos/main/get.sh | sudo bash
```

Detecta la arquitectura (x86-64 o arm64), descarga el release más reciente, verifica su checksum e inicia un asistente guiado que hace unas pocas preguntas. Presiona Enter para aceptar los valores por defecto.

Las opciones del instalador van después de `bash -s --`. Por ejemplo, para incluir webmail:

```bash
curl -fsSL https://raw.githubusercontent.com/dn2182/MailDatos/main/get.sh | sudo bash -s -- --with-roundcube
```

El bundle se descomprime en `/usr/local/src/maildatos-<version>-linux-<arch>/`. Su carpeta `scripts/` contiene `install.sh` y `uninstall.sh`, que son los que usan los comandos de más abajo.

### Instalación manual

Si prefieres no pasar un script directo a un shell, descarga el bundle de tu arquitectura desde la página de [Releases](https://github.com/dn2182/MailDatos/releases) y ejecuta los mismos pasos a mano:

```bash
sha256sum -c maildatos-<version>-linux-amd64.tar.gz.sha256
tar xzf maildatos-<version>-linux-amd64.tar.gz
cd maildatos-<version>-linux-amd64
sudo bash ./scripts/install.sh
```

### Qué hace el instalador

El asistente instala en `/opt/MailDatos`, aplica las migraciones de base de datos incluidas en el binario, crea un usuario de sistema restringido y un servicio systemd endurecido, configura fail2ban, crea el primer administrador y ofrece configurar TLS para el correo y Roundcube.

Al terminar, el panel queda en `http://<ip-del-servidor>/` y el webmail en `http://<ip-del-servidor>/webmail/`. Para llegar hasta ahí no hace falta dominio, DNS ni certificado. HTTPS es opcional:

```bash
sudo bash ./scripts/install.sh --admin-proxy=ssl --admin-host admin.example.com
```

El servidor no necesita Go, Node, una copia del repositorio ni archivos SQL aparte.

### Otros comandos del instalador

Ejecútalos desde la carpeta del bundle descomprimido:

```bash
sudo bash ./scripts/install.sh --dry-run
sudo bash ./scripts/install.sh --reconfigure
sudo bash ./scripts/install.sh --with-roundcube
sudo bash ./scripts/install.sh --roundcube-only
sudo bash ./scripts/install.sh --webmail-host webmail.example.com --webmail-proxy=ssl
sudo bash ./scripts/install.sh --admin-proxy=none
sudo bash ./scripts/install.sh --help
```

`--admin-proxy=http` es el valor por defecto. `--admin-proxy=none` omite nginx y expone la aplicación directamente en `MD_HTTP_ADDR`. Sin `--webmail-host`, el webmail queda solo en `/webmail/`, que es el punto de partida recomendado cuando todavía no hay DNS.

Cuando se agrega HTTPS, el hostname se sirve en el 443 y la entrada HTTP por IP sigue disponible. Restringe el puerto 80 en tu firewall si no quieres que sea público. Ver [docs/TLS.md](docs/TLS.md).

### Reinstalación

Para una reinstalación completa, ejecuta primero el desinstalador incluido:

```bash
sudo bash ./scripts/uninstall.sh
```

La desinstalación segura conserva los datos de PostgreSQL, `/opt/MailDatos/etc/.env` y las copias de los certificados. `--purge` descarta la base de datos y la configuración, y pide confirmación. Una actualización normal o un `--reconfigure` no son una reinstalación y no requieren este paso.

## Primeros pasos

Los nombres en negrita son los del panel, que está en inglés.

1. Inicia sesión con el administrador que creó el instalador.
2. Abre **Integrations** y guarda tu API key de Resend. La llave siempre se guarda; si en ese momento no se puede contactar a Resend para verificarla, el panel muestra una advertencia y lo intenta de nuevo más tarde.
3. Agrega tu dominio. MailDatos lo registra en Resend y muestra los registros DNS que debes crear. Si el dominio existía antes que la llave, usa **Register with Resend** en la página del dominio.
4. Crea los registros DNS y ejecuta **DNS Check** hasta que el dominio aparezca como funcional.
5. En Resend, crea un webhook que apunte a `https://<admin-host>/webhooks/resend`, suscríbelo a los eventos de recibido, entregado, rebotado y fallido, y guarda su signing secret en **Integrations**.
6. Crea usuarios, y luego alias, grupos, cuotas y reenvíos según haga falta.
7. Conecta un cliente de correo y prueba en ambos sentidos antes de incorporar a las personas.

Configuración del cliente de correo:

| Servicio | Host | Puerto | Seguridad | Usuario |
|---|---|---:|---|---|
| IMAP | `imap.example.com` | 993 | SSL/TLS | Dirección de correo completa |
| SMTP | `smtp.example.com` | 587 | STARTTLS | Dirección de correo completa |

La guía completa está en [docs/RESEND_SETUP.md](docs/RESEND_SETUP.md).

## Operación

```bash
maildatos version
maildatos db-ping
maildatos db-migrate
maildatos seed-admin --email admin@example.com --password 'usa-una-contraseña-larga'
systemctl status maildatos
journalctl -u maildatos -f
```

- **Actualizaciones:** haz un backup de PostgreSQL, descomprime el bundle nuevo y vuelve a ejecutar su `install.sh`. Solo se aplican las migraciones faltantes, y los stored procedures se actualizan.
- **Backup y restauración:** [docs/BACKUP.md](docs/BACKUP.md)
- **Health check:** `GET /healthz`. El estado operativo se muestra en el panel de administración.
- **Referencia del API:** `/api/docs/index.html` en tu servidor, o [docs/API.md](docs/API.md). Los clientes del API usan bearer tokens; el panel en el navegador usa una cookie HttpOnly.

## Notas de seguridad

- Los webhooks de Resend sin firma se rechazan. `MD_ALLOW_UNSIGNED_WEBHOOKS=true` existe solo para desarrollo local.
- Si falta el API key o el signing secret, la integración reporta el problema en lugar de aceptar datos sin verificar.
- El panel en el navegador nunca guarda el secreto de sesión en `localStorage`.
- Un admin de dominio administra solo las cuentas normales de su propio dominio, y no puede ver ni modificar ninguna cuenta de administrador.
- El TLS del correo y el HTTPS del navegador son certificados distintos. Configura ambos para producción.
- En modo directo, pasar las verificaciones no crea reputación de IP ni garantiza que los servidores remotos acepten tu correo.

Para reportar una vulnerabilidad, usa el reporte privado de vulnerabilidades de GitHub en este repositorio en lugar de abrir un issue público.

## Documentación

Las guías están en inglés.

| Guía | Contenido |
|---|---|
| [Configuración de Resend](docs/RESEND_SETUP.md) | Cuenta de Resend, registros DNS, webhook, primer buzón |
| [TLS](docs/TLS.md) | Certificados para correo y web, reverse proxies |
| [Roundcube](docs/ROUNDCUBE.md) | Instalación y configuración del webmail |
| [Backup](docs/BACKUP.md) | Backup y restauración |
| [API](docs/API.md) | Resumen del REST API |
| [Estructura del repositorio](docs/STRUCTURE.md) | Arquitectura en Go, modelo de base de datos, pruebas de integración |

## Compilar desde el código fuente

Necesitas la versión de Go declarada en [api/go.mod](api/go.mod), Node.js 22.12 o superior y pnpm 10.

```sh
cd api
make test lint build
./bin/maildatos version
```

Para desarrollo local, copia `api/.env.example` a `api/.env`, apunta `MD_DB_URL` a una base de datos PostgreSQL de desarrollo, ejecuta `make db-init` y luego `make dev`.

Para generar un bundle de release para Linux desde la raíz del repositorio:

```sh
make deploy                                # carpeta del instalador en dist/maildatos/
VERSION=v1.0.0 scripts/make_release.sh     # tarball versionado y checksum
```

Ambos incluyen el binario, el instalador, las guías de operación, la licencia y los avisos de terceros.

## Contribuir

Los issues y pull requests son bienvenidos. Dos reglas mantienen el código consistente:

- **Nada de SQL dinámico en el backend.** Todo acceso a la base de datos es un stored procedure con un único wrapper en Go. Ver [docs/STRUCTURE.md](docs/STRUCTURE.md).
- **Ejecuta las verificaciones antes de abrir un pull request:** `make test lint build` en `api/` y `pnpm build` en `www/`.

## Licencia

MailDatos se distribuye bajo la [licencia Apache 2.0](LICENSE). Las dependencias incluidas conservan sus propias licencias, listadas en [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).
