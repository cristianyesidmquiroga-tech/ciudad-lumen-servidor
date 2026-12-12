# Reglas del repositorio

Servidor autoritativo de Ciudad Lumen: decide dados, cartas, dinero y reglas. El cliente Godot (`ciudad-lumen-juego`) solo pide acciones y muestra lo que el servidor manda.

## Bases de datos (regla número uno, por encima de todas)

- Jamás se borra una base de datos: ni producción, ni staging, ni local, ni la de pruebas. Nada de `DROP DATABASE`, `DROP TABLE`, `TRUNCATE`, `DELETE` sin `WHERE`, `docker compose down -v`, `docker volume rm`, `supabase db reset`, `flyway clean`, borrar un archivo `.sqlite` ni migraciones que eliminen tablas o columnas con datos. Si una tarea parece necesitarlo, se para y se le pregunta al dueño del repo; nada más lo autoriza.
- Migraciones, datos nuevos y CRUD completo se prueban solo en una base de pruebas aparte: mismo esquema (aplicando las migraciones) y llena solo con datos inventados. Nada de datos reales, ni copias de ellos, ni datos parecidos. Si algo falla ahí, a la base original no le pasa nada.
- Las pruebas nunca se conectan a la base real: usan una base en memoria o su propia variable de conexión de pruebas, y fallan si esa variable falta.
- Antes de cualquier cambio de esquema en una base real, respaldo verificado.

## Comandos

- Probar todo: `go vet ./... && go test -count=1 ./...` (obligatorio antes de cada commit; en el CI corre además `-race` y govulncheck)
- Prender el servidor para jugar en local: `go run ./cmd/api` (escucha solo en `ws://127.0.0.1:8080/ws`; se apaga con Ctrl+C)
- Imagen: `docker build -f docker/Dockerfile -t ciudad-lumen-servidor .`; despliegue en Coolify en `docs/DESPLIEGUE.md`
- Entregar: `node "D:/NITRO 5/Skills/git/entregar.js" "tipo: descripcion" --probar "go test -count=1 ./..."`

## Reglas

- Leer `docs/learnings.md` antes de empezar y anotar ahí cada error que se repita.
- Una funcionalidad por rama y por PR; commits `tipo: descripción` en español.
- Nada de force, reset --hard, amend ni rebase sobre lo publicado; se corrige con `git revert`.
- Sin atribución a herramientas de IA en commits, PRs ni archivos.
- Archivos de código de máximo 700 líneas y funciones de máximo 50.
- El `.env` real no se sube; cada variable nueva va documentada en `docker/.env.example`.
- Una tarea solo se cierra con las pruebas en verde y su salida pegada en el PR.
- Antes de fusionar: CodeQL `security-and-quality` en verde y la skill `security-audit` sin hallazgos críticos ni altos.

## Reglas del juego

- Cada número o regla del reglamento que cambie se cambia aquí con su prueba; los comentarios citan la sección (1.15, 1.18).
- `internal/reglas` es puro: sin red, sin base de datos, sin reloj y sin logs. Todo lo aleatorio entra por la interfaz `Azar` (`AzarSeguro` usa `crypto/rand`; las pruebas usan `azarFijo`).
- El cliente nunca manda resultados (dados, cartas, montos), solo intenciones. Cada acción valida turno y fase antes de tocar el estado.
- El índice del jugador sale de la conexión (su asiento), nunca del mensaje del cliente.
- Lo que va al cliente se arma aparte: nunca se serializa `Partida` entera, porque el orden de los mazos es secreto.
- El tablero es un dato (`internal/reglas/tableros/*.json`), no código: número de casillas, tipos, barrios, precios, banco y cartas salen de ahí. Nada en Go supone 36 casillas, 8 barrios ni 4 estaciones.
- Toda regla nueva se prueba con `enCadaTablero` además del tablero de ejemplo. Un tipo de casilla sin reglas (servicios) se rechaza al cargar hasta que tenga su PR.
- Los textos, precios y arriendos del tablero solo existen aquí; el cliente los recibe del servidor.
- Las condiciones por jugador (`reglas.Condiciones`: efectivo inicial, pago de Salida, impuesto y rescate de dados) son el modo Difícil contra la máquina; en cero valen las del reglamento. Los dados siguen siendo `crypto/rand`; el rescate solo repite una tirada.
- La máquina nunca lee el orden de los mazos ni el azar de la partida. Las simulaciones con semilla (`internal/maquina/simulacion_test.go`) deben correr 200 partidas sin errores del motor.
- Nada de premios en dinero real, apuestas ni cajas de botín (Ley 643 de 2001); los lúmenes no salen de la partida.
- Ningún nombre, texto, casilla ni arte de otro juego del género.

## Dependencias

- Go 1.27.4 (`go.mod`) y `github.com/coder/websocket` v1.8.15. Cuando llegue la base de datos: `github.com/jackc/pgx/v5` v5.13.0. Nada de `gorilla/websocket` (GO-2026-6278 sin versión arreglada).
- Ninguna dependencia con vulnerabilidad conocida: govulncheck en cada PR y Dependabot semanal.

## Estructura

- `internal/reglas/`: motor de reglas puro (carga del tablero, dados, turno, compra, subasta, arriendo, construcción, comisaría, cartas, deudas, hipoteca y quiebra), con sus pruebas al lado.
- `internal/reglas/tableros/`: tableros en JSON embebidos con `go:embed`.
- `internal/maquina/`: jugador máquina (Fácil, Normal, Difícil) que solo usa las acciones públicas de `reglas` y ve lo mismo que un jugador; `Mesa` arma mesas mixtas de 1 a 5 personas con máquinas.
- `internal/sala/`: salas en memoria. Cada sala vive en su propia goroutine y todo cambio pasa por ella; arma la sala de espera, la partida, las fotos con `acciones_posibles` (probadas sobre una copia de la partida) y los turnos de las máquinas.
- `internal/sala/nombres.go`: regla de nombres y listas cerradas de personajes, fichas y colores, iguales a las de `JUEGO 2D/diseno`; si el diseño cambia una lista, se cambia aquí en el mismo PR.
- `internal/api/`: WebSocket en `/ws` con `coder/websocket`: sobre, `hola`, origen, límites de tamaño, ritmo y errores. El puesto sale de la conexión.
- `cmd/api/main.go`: arranque (por defecto en `127.0.0.1:8080`), `-salud` para el HEALTHCHECK y apagado ordenado.
- `internal/config/`: `DIRECCION`, `ORIGENES` y `PROXY_CONFIABLE`, y solo en desarrollo `SEMILLA_DESARROLLO` y `REGISTRO_EVENTOS`, documentadas en `docker/.env.example`; un valor que no sirve frena el arranque.
- `docker/`: `Dockerfile` multi-etapa (distroless, sin root, base con digest) y su `.dockerignore`.
- `docs/`: `protocolo.md` (contrato con el cliente; cambia en el mismo PR que el código) y `learnings.md` con errores ya vividos.
- `.github/`: workflows (`pruebas.yml`, `codeql.yml`, `calidad.yml`), Dependabot y plantilla de PR.
- Cuando llegue la base de datos: `internal/db` según la skill `estructura-go`.
