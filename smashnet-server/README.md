# SmashNet — servidor

Servidor online alternativo para **Super Smash Bros. Ultimate** (versión 13.0.5), pensado para
el emulador Citron de este repositorio. Sustituye a los servidores NEX de Nintendo / Nextendo.

> Estado: **versión 0.7 (pruebas)**. Smash entra al menú online. Funcionan el login con cuenta
> automática, la conexión segura, la prueba de NAT y una **primera versión de las salas**
> (crear, buscar, unirse, salir, cambio de dueño/anfitrión, avisos), probada con dos clientes
> simulados. Lo que el juego pida y no esté implementado se apunta en el log como `[FALTA]`.

## Arrancarlo

```
smashnet-server -public-ip TU.IP.PUBLICA
```

| Opción | Para qué |
| --- | --- |
| `-public-ip` | IP con la que los jugadores llegan al servidor (obligatorio fuera de pruebas locales) |
| `-secondary-ip` | Segunda IP pública opcional (mejora la detección de NAT) |
| `-nex-version` | Versión de NEX anunciada (por defecto `4.0.0`; el log dice cuál usa el juego) |
| `-data` | Carpeta de datos: cuentas, certificado y logs (por defecto `smashnet-data`) |
| `-verbose` | Registra el contenido completo de cada llamada (para depurar) |

Puertos que hay que abrir: **TCP 443** (NEX), **TCP 80** (prueba de conexión) y **UDP 10025 y 10125** (prueba de NAT).

En el emulador: **Emulación → Configurar → Red**, pon la IP del servidor en los dos campos de
Nextendo (servidor y NAT) y activa la redirección en el menú **NexTendo**.

## Cómo funciona

1. Citron redirige los dominios de Nintendo a este servidor.
2. El juego hace login (NEX `TicketGranting`) con su PID. Si es nuevo, se crea la cuenta sola.
3. Recibe un ticket Kerberos y entra al servidor seguro (mismo puerto, `sid=2`).
4. Registra sus direcciones y hace la prueba de NAT.
5. Salas en memoria (`matchmaking.go`): `MatchmakeExtension`, `MatchMaking`, `MatchMakingExt`
   y avisos (`Notifications`). Se pierden al reiniciar el servidor.

## Parche en `vendor/` de nex-go

`vendor/github.com/PretendoNetwork/nex-go/v2/websocket_server.go` está modificado: confirma el
subprotocolo WebSocket `NEX` (los clientes de Switch lo exigen), nunca negocia HTTP/2 y registra
las conexiones y errores TLS/WebSocket. No ejecutes `go mod vendor` sin volver a aplicarlo.

## Compilar

Todas las dependencias están en `vendor/`, no hace falta internet:

```
go build -mod=vendor -o smashnet-server .
```

## Pruebas sin el juego

`tests/` contiene pruebas con el cliente de referencia
[NintendoClients](https://github.com/kinnay/NintendoClients) (`pip install nintendoclients`):

```
python3 tests/test_login.py
python3 tests/test_register_nat.py
python3 tests/test_ws_subprotocol.py
python3 tests/test_arenas.py      # dos jugadores: crear, buscar, unirse, salir
```

## Licencia

**AGPL-3.0**, porque se basa en las librerías de [Pretendo Network](https://github.com/PretendoNetwork)
(`nex-go`, `nex-protocols-go`, y partes de `nex-protocols-common-go` en `internal/`), que son AGPL-3.0.
Si ofreces este servidor modificado a otras personas, tienes que ofrecerles también su código fuente.

Datos de referencia del protocolo: wiki de [NintendoClients](https://github.com/kinnay/NintendoClients/wiki).

No contiene código, claves ni archivos de Nintendo.
