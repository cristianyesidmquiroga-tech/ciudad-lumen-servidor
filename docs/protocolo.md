# Protocolo WebSocket (versión 1)

Contrato entre el servidor y el cliente Godot. Se basa en la sección 4 de `multijugador-wifi.md`; esta versión cubre el juego en local: una sala en memoria, personas y máquinas, sin reconexión.

## Transporte

- En local, `ws://127.0.0.1:8080/ws`; el servidor solo escucha en `127.0.0.1`. Publicado, `wss://<dominio del servidor>/ws` detrás del proxy (ver `docs/DESPLIEGUE.md`).
- Origen permitido: en local, `localhost` y `127.0.0.1` en cualquier puerto; publicado, solo los de la variable `ORIGENES`. En local, un cliente que no manda `Origin` (juego de escritorio) se acepta; publicado, se rechaza con HTTP 403.
- 12 conexiones abiertas por IP y 200 salas en total; al pasar, la conexión se rechaza con HTTP 429 o `crear_sala` responde `servidor_lleno`.
- Un mensaje de texto JSON por cuadro, en UTF-8, de 4 KiB como máximo; si pasa, se cierra la conexión.
- 20 mensajes por segundo con ráfaga de 40. Diez errores en un minuto cierran la conexión.

## Sobre

```json
{"t": "tipo", "n": 12, "d": {}}
```

- `t`: tipo del mensaje. `n`: número que pone el cliente; el servidor lo devuelve en el `error` de ese pedido y en los `eventos` y la `foto` que responden a una `accion`. `d`: datos.
- Lo que no cumple el formato recibe `error` y no cambia nada.

## Del cliente al servidor

| `t` | `d` | Quién y cuándo |
|---|---|---|
| `hola` | `{"version": 1}` | Primero, en menos de 5 s. |
| `crear_sala` | `{"nombre": "Ana"}` | Crea la sala y sienta al anfitrión en el puesto 0. |
| `unirse` | `{"codigo": "K7M2QX", "nombre": "Leo"}` | Entra a una sala en espera con su código. |
| `elegir` | `{"personaje": "gato", "color": "#2f9c95", "ficha": "farol"}` | En la sala de espera. Los tres son opcionales: se cambia lo que venga. |
| `agregar_maquina` | `{"nivel": "facil"}` | Solo el anfitrión. `facil`, `normal` o `dificil`. |
| `quitar_maquina` | `{"puesto": 3}` | Solo el anfitrión. |
| `empezar` | `{}` | Solo el anfitrión, con 2 a 6 puestos. |
| `accion` | `{"accion": "tirar", ...}` | Ya en partida. Ver la tabla de acciones. |
| `latido` | `{}` | Opcional; el servidor no responde. |

Reglas de los datos:

- `nombre`: de 1 a 24 caracteres, sin saltos de línea; único en la sala.
- `personaje` y `ficha`: de 1 a 24 caracteres `a-z`, `0-9`, `_` o `-`. El personaje no se repite en la sala.
- `color`: `#rrggbb`.
- El puesto del jugador sale de la conexión. Ningún mensaje lleva "quién soy".

## Del servidor al cliente

| `t` | `d` | Cuándo |
|---|---|---|
| `bienvenida` | `{"puesto": 0, "codigo": "K7M2QX"}` | Después de `crear_sala` o `unirse`. |
| `sala` | ver abajo | Cada vez que cambia la sala de espera. |
| `eventos` | `{"eventos": [ ... ]}` | Lo que pasó por una acción, en orden, para animarlo. |
| `foto` | ver abajo | Después de cada `eventos` y al empezar. Es la verdad: el dinero, los dueños y las construcciones se toman de aquí. |
| `latido` | `{}` | Cada 20 s. Si el cliente pasa 45 s sin recibir nada, la conexión se da por perdida. |
| `error` | `{"codigo": "no_es_tu_turno", "texto": "Todavía no es tu turno."}` | Con el `n` del pedido que falló. |

Cada acción produce primero `eventos` (si pasó algo) y luego `foto`. Las máquinas hacen una acción cada 800 ms, y cada una llega igual, con `n` 0.

Entre el clic y la respuesta pueden llegar fotos de las máquinas. Después de mandar una `accion` con número `n`, el cliente no ofrece botones nuevos hasta recibir la `foto` con ese `n` o el `error` con ese `n`.

### `sala`

```json
{
  "codigo": "K7M2QX",
  "anfitrion": 0,
  "yo": 0,
  "puestos": [
    {"puesto": 0, "nombre": "Ana", "personaje": "gato", "color": "#2f9c95", "ficha": "farol", "maquina": false, "nivel": "", "conectado": true},
    {"puesto": 1, "nombre": "Máquina 1 (Difícil)", "personaje": "", "color": "", "ficha": "", "maquina": true, "nivel": "dificil", "conectado": true}
  ],
  "ventajas": ["Calcula dónde se cae más...", "Empiezas con L 1500; las máquinas con L 2000."]
}
```

- `ventajas` son los textos del nivel más alto de las máquinas de la sala, para mostrarlos antes de empezar. Si hay una máquina difícil, las personas juegan con las condiciones del modo Difícil.
- `yo` es el puesto de quien recibe el mensaje. Al quitar una máquina o salir alguien, los puestos se renumeran.

### `foto`

```json
{
  "casillas": [
    {"nombre": "Calle del Muelle", "tipo": 1, "barrio": 1, "precio": 100, "casa": 60, "hipoteca": 50, "arriendos": [8, 40, 120, 260, 330, 400]}
  ],
  "barrios": ["Puerto Viejo", "Barrio Jardín"],
  "jugadores": [
    {"nombre": "Ana", "puesto": 0, "maquina": false, "conectado": true, "personaje": "gato", "color": "#2f9c95", "ficha": "farol",
     "efectivo": 1500, "posicion": 0, "en_comisaria": false, "intentos_comisaria": 0, "fianzas": 0, "quebrado": false, "patrimonio": 1500}
  ],
  "duenos": {"4": 1},
  "niveles": {"4": 2},
  "hipotecadas": [6],
  "turno": 0,
  "fase": "tirar",
  "otra_tirada": false,
  "pendiente": -1,
  "subasta": null,
  "deudas": [],
  "banco": {"casas": 36, "edificios": 12},
  "ganador": -1,
  "yo": 0,
  "acciones_posibles": [{"accion": "tirar"}]
}
```

- El índice de `jugadores` es el `jugador` de los eventos, de `duenos` y de `turno`. **No es el puesto**: el servidor baraja el orden de juego al empezar. `puesto` dice a qué puesto de la sala corresponde y `yo` es el índice de quien recibe la foto.
- `tipo` de casilla: 0 Salida, 1 calle, 2 estación, 3 Caja Vecinal, 4 Sorpresa, 5 Comisaría, 6 Parque Central, 7 ¡A la comisaría!. `barrio` 0 es "sin barrio"; el nombre está en `barrios[barrio - 1]`.
- `arriendos`: índice 0 sin casas, 1 a 4 con casas y 5 con edificio. En estaciones va vacío; el cobro depende de cuántas tiene el dueño.
- `duenos` solo trae las casillas compradas. `niveles` solo las que tienen construcciones (1 a 4 casas, 5 edificio). `hipotecadas` es una lista de casillas.
- `fase`: `tirar`, `comprar`, `final`, `subasta` o `terminada`.
- `pendiente`: la casilla que se puede comprar en la fase `comprar`; si no, -1.
- `subasta`: `{"casilla": 5, "oferta": 120, "postor": 2, "retirados": [0], "segundos": 8}`. `postor` -1 mientras nadie puja. `segundos` es el reloj que se reinicia con cada puja; se cierra al llegar a cero o cuando todos, menos quien va ganando, se retiraron o ya no les alcanza para pujar. Retirarse es para toda esa subasta.
- `deudas`: `[{"deudor": 1, "acreedor": -1, "monto": 200}]`. Acreedor -1 es el banco. Mientras alguien debe, nadie termina el turno.
- `ganador`: índice del ganador cuando `fase` es `terminada`; si no, -1.
- `acciones_posibles`: lo que `yo` puede hacer ahora. El servidor las calcula con las mismas reglas que aplica, así que el cliente solo muestra botones de esta lista. Vacía cuando no le toca nada.

## Acciones

Se mandan como `{"t": "accion", "n": 7, "d": {"accion": "construir", "casilla": 6}}`.

| `accion` | Datos | Cuándo aparece en `acciones_posibles` |
|---|---|---|
| `tirar` | — | Su turno, fase `tirar`, sin deudas. |
| `comprar` | — | Fase `comprar` y le alcanza. Trae `casilla` y `precio`. |
| `no_comprar` | — | Fase `comprar`. Abre la subasta. |
| `pujar` | `monto` (oferta total) | Subasta abierta, no va ganando, no se ha retirado y le alcanza. Trae `montos`: las ofertas válidas (oferta + 10, 50 o 100). |
| `retirarse` | — | Subasta abierta, no va ganando y no se ha retirado. |
| `construir` | `casilla` | Trae `casillas`: `{"6": 50}`, casilla y lo que cuesta. |
| `vender` | `casilla` | Vende una construcción. `casillas` trae lo que recibe. |
| `hipotecar` | `casilla` | `casillas` trae lo que recibe. |
| `deshipotecar` | `casilla` | `casillas` trae lo que cuesta (hipoteca más 10 %). |
| `pagar_fianza` | — | En la comisaría, antes de tirar. Trae `monto`. |
| `usar_carta` | — | En la comisaría, antes de tirar, con carta de fianza. |
| `pagar_deuda` | — | Tiene deudas y le alcanza para todas. Trae `monto`. |
| `quebrar` | — | Tiene deudas. Entrega todo al acreedor y sale de la partida. |
| `terminar_turno` | — | Su turno, fase `final`, sin deudas en la mesa. |

Formas exactas en `acciones_posibles`:

```json
[
  {"accion": "tirar"},
  {"accion": "comprar", "casilla": 5, "precio": 250},
  {"accion": "no_comprar"},
  {"accion": "pujar", "montos": [130, 170, 220]},
  {"accion": "retirarse"},
  {"accion": "construir", "casillas": {"6": 50, "7": 50}},
  {"accion": "vender", "casillas": {"6": 25}},
  {"accion": "hipotecar", "casillas": {"11": 70}},
  {"accion": "deshipotecar", "casillas": {"11": 77}},
  {"accion": "pagar_fianza", "monto": 50},
  {"accion": "usar_carta"},
  {"accion": "pagar_deuda", "monto": 200},
  {"accion": "quebrar"},
  {"accion": "terminar_turno"}
]
```

Una acción con casillas solo aparece si hay al menos una casilla válida.

## Eventos

Cada evento: `{"tipo": "...", "jugador": 0, "casilla": 0, "monto": 0, "dados": [3, 4], "carta": 0, "texto": "", "mazo": ""}`. `monto`, `dados`, `carta`, `texto` y `mazo` solo vienen cuando aplican.

| `tipo` | Qué pasó | Campos |
|---|---|---|
| `dados` | Tiró los dados | `dados` |
| `movimiento` | La ficha llegó a una casilla | `casilla` |
| `salida` | Pasó o cayó en Salida y cobró | `monto` (neto, ya sin predial ni impuesto) |
| `compra` | Compró | `casilla`, `monto` |
| `sin_compra` | No quiso comprar | `casilla` |
| `subasta` | Se abrió la subasta | `casilla` |
| `puja` | Subió la oferta | `casilla`, `monto` |
| `retiro` | Se retiró de la subasta | `casilla` |
| `subasta_ganada` | Ganó la subasta | `casilla`, `monto` |
| `subasta_desierta` | Nadie pujó; sigue del banco | `casilla` |
| `arriendo` | Pagó arriendo | `casilla`, `monto` |
| `carta` | Sacó una carta | `carta` (id), `texto`, `mazo` (`sorpresa` o `caja_vecinal`) |
| `comisaria` | Fue a la comisaría | `casilla` |
| `libre` | Salió de la comisaría | `casilla` |
| `construccion` | Construyó | `casilla`, `monto` |
| `venta` | Vendió una construcción | `casilla`, `monto` |
| `hipoteca` | Hipotecó | `casilla`, `monto` |
| `deshipoteca` | Deshipotecó | `casilla`, `monto` |
| `pago` | Pagó (multa, carta, impuesto, deuda) | `monto` |
| `cobro` | Cobró del banco | `monto` |
| `deuda` | Quedó debiendo | `monto` |
| `quiebra` | Quebró | — |
| `fin` | Terminó la partida | `jugador` es el ganador |
| `turno` | Empieza el turno de `jugador` | — |

Para los sonidos por casilla, el tipo de la casilla de `movimiento` sale de `casillas[casilla].tipo`.

## Errores

| `codigo` | Cuándo |
|---|---|
| `version_vieja` | `hola` con otra versión. |
| `sin_hola` | Otro mensaje antes de `hola`. |
| `formato` | JSON roto, tipo desconocido o datos que no cumplen las reglas. |
| `sala_no_existe` | Código que no está. |
| `sala_llena` | Ya hay 6 puestos. |
| `ya_empezo` | La partida ya empezó. |
| `ya_tienes_sala` | `crear_sala` o `unirse` estando ya en una. |
| `sin_sala` | Mensaje de sala o de partida sin estar en una. |
| `nombre_rechazado` | Nombre vacío, largo o repetido. |
| `personaje_ocupado` | Otro jugador ya lo eligió. |
| `no_eres_anfitrion` | Solo el anfitrión puede hacerlo. |
| `puesto_invalido` | `quitar_maquina` sobre un puesto que no es máquina. |
| `pocos_jugadores` | `empezar` con menos de 2 puestos. |
| `no_es_tu_turno` | Acción fuera de su turno. |
| `accion_invalida` | La acción no va en este momento o con esa casilla. El `texto` dice por qué. |
| `sin_fondos` | No le alcanza. |
| `demasiados_pedidos` | Más de 20 por segundo. |
| `servidor_lleno` | Ya hay 200 salas abiertas. |
| `sala_cerrada` | Nadie hizo nada en 30 minutos; la sala se cierra y se corta la conexión. Llega sin `n`. |

El `texto` va en palabras del jugador.

## Desconexión

- En la sala de espera, quien se va pierde su puesto. Si era el anfitrión, el puesto de anfitrión pasa a la persona más antigua; si no queda nadie, la sala se cierra.
- En partida, el puesto queda `conectado: false` y lo juega una máquina normal hasta el final. Si ya no queda ninguna persona conectada, la sala se cierra.
- La reconexión con token llega en otro PR.
