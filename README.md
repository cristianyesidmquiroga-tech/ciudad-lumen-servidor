# Ciudad Lumen: servidor

<details><summary><b>Read this in English</b></summary>

Authoritative server for **Ciudad Lumen**, an original property-trading board game set in a fictional city, played online with play money only (lumens, `L`). The server owns the dice, the decks, the cash and every rule; the Godot client only sends intents and shows the results.

The repository holds the pure rules engine in `internal/reglas`, the computer player in `internal/maquina` and a local WebSocket server (`go run ./cmd/api`, `ws://127.0.0.1:8080/ws`, protocol in `docs/protocolo.md`) with in-memory rooms where people and computer players can play a full game. The board is data, not code: `internal/reglas/tableros/lumen.json` (36 squares, 24 streets in 8 districts, 4 stations, 32 cards) is embedded and validated on load, and the engine plays any valid board. It covers the price and rent table, cryptographically secure dice that tests can replace, movement and the Start payment (L 250 minus property tax), buying, the mandatory auction when a player does not buy (bids of L 10, L 50 or L 100, cash only, highest bid pays the bank), rent (a complete district doubles base rent), even building, buildings, the police station and the 32 cards.

```bash
go vet ./...
go test -count=1 ./...
```

Requires Go 1.27.4. No database yet; the only module is `github.com/coder/websocket`.

</details>

Servidor autoritativo de **Ciudad Lumen**, un juego de tablero propio de comprar calles en una ciudad ficticia, en línea y solo con dinero de juego (lúmenes, `L`). El servidor tira los dados, baraja las cartas, guarda el dinero y aplica cada regla; el cliente Godot solo pide acciones y muestra lo que pasa.

## Qué hay

El motor de reglas en `internal/reglas`, sin red ni base de datos:

| Archivo | Qué decide |
|---|---|
| `tableros/lumen.json` | El tablero de ejemplo: 36 casillas, 24 calles en 8 barrios, 4 estaciones, banco y las 32 cartas |
| `tablero.go`, `cargar.go` | Lee el tablero de datos (al menos 8 casillas y múltiplo de 4, para que cierre en cuadrado) y rechaza lo que el motor no sabe jugar; nada del tamaño queda fijo en el código |
| `azar.go` | Dados y barajas con `crypto/rand`; las pruebas inyectan valores fijos |
| `partida.go` | Jugadores (2 a 6, L 2.000 cada uno), banco según el tablero, predial, patrimonio, deudas y cambio de turno |
| `turno.go` | Tirar, par, tres pares seguidos, Salida (L 250 menos predial) y la Comisaría |
| `propiedades.go` | Comprar o abrir la subasta, y cobrar arriendo; barrio completo dobla la base y las estaciones suben de 30 a 240 |
| `subasta.go` | Subasta obligatoria cuando el jugador no compra: pujan todos los activos de a L 10, L 50 o L 100 y solo con su efectivo; la más alta paga al banco y se queda la calle. El reloj de 8 segundos lo lleva la red |
| `construir.go` | Casas de forma pareja, máximo 4, y edificio que devuelve las 4 casas al banco |
| `cartas.go` | Mazos de Sorpresa y Caja Vecinal y el efecto de cada carta |
| `eventos.go` | Lista ordenada de lo que pasó, para que el cliente lo anime |

## Jugar en local

```bash
go run ./cmd/api
```

Para publicarlo en Coolify, ver [`docs/DESPLIEGUE.md`](docs/DESPLIEGUE.md). En local, el servidor escucha solo en `ws://127.0.0.1:8080/ws` y solo acepta páginas de `localhost` o `127.0.0.1` (o el juego de escritorio, que no manda origen). Las salas viven en memoria: una persona crea la sala, agrega máquinas (fácil, normal o difícil) y empieza. El contrato con el cliente está en [`docs/protocolo.md`](docs/protocolo.md). Se apaga con Ctrl+C.

| Carpeta | Qué hace |
|---|---|
| `internal/maquina` | Jugador máquina de tres niveles y mesas de personas con máquinas |
| `internal/sala` | Sala de espera, partida, fotos con las acciones posibles y turnos de las máquinas |
| `internal/api` | WebSocket: saludo, origen, límites y reparto de mensajes |
| `cmd/api` | Arranque y apagado |

## Cómo probar

Requiere Go 1.27.4.

```bash
go vet ./...
go test -count=1 ./...
```

Las reglas se prueban en el tablero de ejemplo y en tableros generados de 20, 40, 48 y 64 casillas.

En cada PR, GitHub Actions corre formato, `go vet`, pruebas con `-race`, govulncheck y CodeQL (`security-and-quality`).

## Dinero de juego

Los lúmenes no se compran, no se venden y no salen de la partida. Ganar no da premio. Así el juego queda fuera de los juegos de suerte y azar de la Ley 643 de 2001.
