# Ciudad Lumen: servidor

<details><summary><b>Read this in English</b></summary>

Authoritative server for **Ciudad Lumen**, an original property-trading board game set in a fictional city, played online with play money only (lumens, `L`). The server owns the dice, the decks, the cash and every rule; the Godot client only sends intents and shows the results.

This repository currently holds the pure rules engine in `internal/reglas`: the 36-square board, 24 streets and 4 stations with their price and rent table, cryptographically secure dice that tests can replace, movement and the Start payment (L 150 minus property tax), buying, rent (a complete district doubles base rent), even building, buildings, the police station and the 32 cards.

```bash
go vet ./...
go test -count=1 ./...
```

Requires Go 1.27.4. No network, database or third-party modules yet.

</details>

Servidor autoritativo de **Ciudad Lumen**, un juego de tablero propio de comprar calles en una ciudad ficticia, en línea y solo con dinero de juego (lúmenes, `L`). El servidor tira los dados, baraja las cartas, guarda el dinero y aplica cada regla; el cliente Godot solo pide acciones y muestra lo que pasa.

## Qué hay

El motor de reglas en `internal/reglas`, sin red ni base de datos:

| Archivo | Qué decide |
|---|---|
| `tablero.go` | Las 36 casillas, las 24 calles en 8 barrios y las 4 estaciones con precio, arriendos, casa e hipoteca |
| `azar.go` | Dados y barajas con `crypto/rand`; las pruebas inyectan valores fijos |
| `partida.go` | Jugadores (2 a 6, L 2.000 cada uno), banco (36 casas y 12 edificios), predial, patrimonio, deudas y cambio de turno |
| `turno.go` | Tirar, dobles, tres dobles, Salida (L 150 menos predial) y la Comisaría |
| `propiedades.go` | Comprar y cobrar arriendo; barrio completo dobla la base y las estaciones suben de 30 a 240 |
| `construir.go` | Casas de forma pareja, máximo 4, y edificio que devuelve las 4 casas al banco |
| `cartas.go`, `mazos.go` | Las 16 cartas Sorpresa y las 16 de Caja Vecinal |
| `eventos.go` | Lista ordenada de lo que pasó, para que el cliente lo anime |

## Cómo probar

Requiere Go 1.27.4.

```bash
go vet ./...
go test -count=1 ./...
```

En cada PR, GitHub Actions corre formato, `go vet`, pruebas con `-race`, govulncheck y CodeQL (`security-and-quality`).

## Dinero de juego

Los lúmenes no se compran, no se venden y no salen de la partida. Ganar no da premio. Así el juego queda fuera de los juegos de suerte y azar de la Ley 643 de 2001.
