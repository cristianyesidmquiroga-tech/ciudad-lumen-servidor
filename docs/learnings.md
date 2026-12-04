# Aprendizajes

Errores que ya pasaron en este repo y cómo evitarlos. Una línea por caso, con fecha.

- 2026-12-04: `go test -race` necesita cgo y en el PC con Windows no hay gcc → en local se corre `go test` sin `-race`; el detector de carreras corre en el CI (Linux).
- 2026-12-04: `Tablero.Comprable` con un índice fuera del tablero entraba en pánico → toda acción que recibe una casilla valida el rango antes de indexar.
- 2026-12-04: en Windows `gofmt -l` marca todos los archivos por los CRLF del checkout → antes de subir correr `gofmt -w` en lo tocado (el CI en Linux sí detecta alineación de structs).
