# Aprendizajes

Errores que ya pasaron en este repo y cómo evitarlos. Una línea por caso, con fecha.

- 2026-12-04: `go test -race` necesita cgo y en el PC con Windows no hay gcc → en local se corre `go test` sin `-race`; el detector de carreras corre en el CI (Linux).
- 2026-12-04: `Tablero.Comprable` con un índice fuera del tablero entraba en pánico → toda acción que recibe una casilla valida el rango antes de indexar.
- 2026-12-04: entre una acción y su respuesta llegan fotos de las máquinas; actuar con una foto vieja manda acciones que ya no valen → la foto y los eventos que responden a una acción traen su `n`, y el cliente espera ese `n` antes de ofrecer botones.
- 2026-12-04: una sala que se cierra debe salir del registro dentro del mismo paso, no después de responder, o quien pregunta enseguida todavía la ve abierta.
- 2026-12-04: en Windows `gofmt -l` marca todos los archivos por los CRLF del checkout → antes de subir correr `gofmt -w` en lo tocado (el CI en Linux sí detecta alineación de structs).
