# Protocolo WebSocket (versión 2)

Contrato entre el servidor y el cliente del juego (la web de `JUEGO 2D/diseno` o Godot). Se basa en la sección 4 de `multijugador-wifi.md`. Esta versión cubre salas en memoria con personas y máquinas, sin reconexión; lo que falta está en "Fuera de esta versión".

Cambios desde la versión 1: el tipo de casilla va en texto; la foto trae `pares_seguidos` y `ultima_carta`; los eventos de plata traen `a` y `fin` trae `motivo`; cada error del motor tiene su código; nombre, personaje, color y ficha siguen las reglas de `inicio.html`; la sala trae `habilidades`; sin personas en juego la partida se cierra por patrimonio.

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
| `hola` | `{"version": 2}` | Primero, en menos de 5 s. Se acepta 1 o 2: la versión 2 solo agregó campos y cambió el tipo de casilla a texto. |
| `crear_sala` | `{"nombre": "Ana"}` | Crea la sala y sienta al anfitrión en el puesto 0. |
| `unirse` | `{"codigo": "K7M2QX", "nombre": "Leo"}` | Entra a una sala en espera con su código. |
| `elegir` | `{"personaje": "gato", "color": "#30a46c", "ficha": "torre"}` | En la sala de espera. Los tres son opcionales: se cambia lo que venga. |
| `agregar_maquina` | `{"nivel": "facil"}` | Solo el anfitrión. `facil`, `normal` o `dificil`. |
| `quitar_maquina` | `{"puesto": 3}` | Solo el anfitrión. |
| `empezar` | `{}` | Solo el anfitrión, con 2 a 6 puestos. |
| `accion` | `{"accion": "tirar", ...}` | Ya en partida. Ver la tabla de acciones. |
| `latido` | `{}` | Opcional; el servidor no responde. |

Reglas de los datos:

- `nombre`: la misma regla de `inicio.html`. Se juntan los espacios y se quitan los de los bordes. Debe tener de 2 a 16 caracteres, solo letras, números, espacio, punto, guion o guion bajo. No se aceptan enlaces ni groserías: el filtro busca con y sin letras repetidas juntadas, así que "perra" o "kkk" no pasan. No puede parecerse al nombre de otra persona de la sala (sin tildes, mayúsculas ni números disfrazados).
- `personaje`: `gato`, `perro`, `senor`, `abuela`, `paloma` o `llama`.
- `ficha`: `torre`, `chiva`, `bici`, `taza`, `paraguas` o `llave`.
- `color`: uno de `#e5484d`, `#f76b15`, `#ffc53d`, `#30a46c`, `#12a594`, `#0090ff`, `#3e63dd`, `#8e4ec6`, `#d6409f`, `#8b5a2b` (sin importar mayúsculas).
- Personaje, color y ficha no se repiten entre personas. Las máquinas toman el primer valor libre de cada lista y lo ceden si una persona lo elige.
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
    {"puesto": 0, "nombre": "Ana", "personaje": "gato", "color": "#30a46c", "ficha": "torre", "maquina": false, "nivel": "", "conectado": true},
    {"puesto": 1, "nombre": "Máquina 1 (Difícil)", "personaje": "perro", "color": "#e5484d", "ficha": "chiva", "maquina": true, "nivel": "dificil", "conectado": true}
  ],
  "ventajas": ["Calcula dónde se cae más...", "Empiezas con L 1500; las máquinas con L 2000."],
  "habilidades": false
}
```

- `ventajas` son los textos del nivel más alto de las máquinas de la sala, para mostrarlos antes de empezar. Si hay una máquina difícil, las personas juegan con las condiciones del modo Difícil.
- `habilidades` es `false`: los personajes todavía no tienen habilidad en el juego, y la interfaz no debe prometerla.
- `yo` es el puesto de quien recibe el mensaje. Al quitar una máquina o salir alguien, los puestos se renumeran.

### `foto`

```json
{
  "casillas": [
    {"nombre": "Calle del Muelle", "tipo": "calle", "barrio": 1, "precio": 100, "casa": 60, "hipoteca": 50, "arriendos": [8, 40, 120, 260, 330, 400]}
  ],
  "barrios": ["Puerto Viejo", "Barrio Jardín"],
  "jugadores": [
    {"nombre": "Ana", "puesto": 0, "maquina": false, "conectado": true, "personaje": "gato", "color": "#30a46c", "ficha": "torre",
     "efectivo": 1500, "posicion": 0, "en_comisaria": false, "intentos_comisaria": 0, "fianzas": 0, "quebrado": false, "patrimonio": 1500}
  ],
  "duenos": {"4": 1},
  "niveles": {"4": 2},
  "hipotecadas": [6],
  "turno": 0,
  "fase": "tirar",
  "otra_tirada": false,
  "pares_seguidos": 0,
  "ultima_carta": null,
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
- `tipo` de casilla, con los nombres del tablero: `salida`, `calle`, `estacion`, `caja_vecinal`, `sorpresa`, `comisaria`, `parque` o `a_la_comisaria`. No hay casillas de impuesto ni de servicios. `barrio` 0 es "sin barrio"; el nombre está en `barrios[barrio - 1]`.
- `arriendos`: índice 0 sin casas, 1 a 4 con casas y 5 con edificio. En estaciones va vacío; el cobro depende de cuántas tiene el dueño.
- `duenos` solo trae las casillas compradas. `niveles` solo las que tienen construcciones (1 a 4 casas, 5 edificio). `hipotecadas` es una lista de casillas.
- `fase`: `tirar`, `comprar`, `final`, `subasta` o `terminada`.
- `pares_seguidos`: pares de este turno; con 3 va a la Comisaría.
- `ultima_carta`: la última carta que salió en la partida, igual que el evento `carta` (`jugador`, `carta`, `texto`, `mazo`), o `null`.
- `pendiente`: la casilla que se puede comprar en la fase `comprar`; si no, -1.
- `subasta`: `{"casilla": 5, "oferta": 120, "postor": 2, "retirados": [0], "segundos": 8}`. `postor` -1 mientras nadie puja. `segundos` es el reloj que se reinicia con cada puja; se cierra al llegar a cero o cuando todos, menos quien va ganando, se retiraron o ya no les alcanza para pujar. Retirarse es para toda esa subasta.
- `deudas`: `[{"deudor": 1, "acreedor": -1, "monto": 200}]`. Acreedor -1 es el banco. Mientras alguien debe, nadie termina el turno.
- `ganador`: índice del ganador cuando `fase` es `terminada`; si no, -1. El `patrimonio` de cada jugador sirve de tabla final (1.18).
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
| `construir` | `casilla` | Su turno, en fase `tirar` o `final` (antes de tirar y después de moverse, 1.4), sin deudas suyas, barrio completo y parejo. Trae `casillas`: `{"6": 50}`, casilla y lo que cuesta. |
| `vender` | `casilla` | Vende una construcción. En su turno (fases `tirar` o `final`) o, fuera de él, si debe. `casillas` trae lo que recibe. |
| `hipotecar` | `casilla` | Igual que `vender`, con el barrio sin construcciones. `casillas` trae lo que recibe. |
| `deshipotecar` | `casilla` | Su turno, fases `tirar` o `final`, sin deudas. `casillas` trae lo que cuesta (hipoteca más 10 %). |
| `pagar_fianza` | — | En la comisaría, antes de tirar. Trae `monto`. |
| `usar_carta` | — | En la comisaría, antes de tirar, con carta de fianza. |
| `pagar_deuda` | — | Tiene deudas y le alcanza para todas: se pagan juntas, a propósito (1.17). Trae `monto`. |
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

Una acción con casillas solo aparece si hay al menos una casilla válida. Estar en la Comisaría no impide construir, vender ni hipotecar.

## Eventos

Cada evento: `{"tipo": "...", "jugador": 0, "casilla": 0, "monto": 0, "dados": [3, 4], "carta": 0, "texto": "", "mazo": "", "a": 1, "motivo": ""}`. `monto`, `dados`, `carta`, `texto`, `mazo`, `a` y `motivo` solo vienen cuando aplican. `a` es quien recibe la plata; -1 es el banco.

| `tipo` | Qué pasó | Campos |
|---|---|---|
| `dados` | Tiró los dados | `dados` |
| `movimiento` | La ficha llegó a una casilla | `casilla` |
| `salida` | Pasó o cayó en Salida y cobró | `monto` (neto, ya sin predial ni impuesto) |
| `compra` | Compró | `casilla`, `monto` |
| `sin_compra` | No quiso comprar | `casilla` |
| `subasta` | Se abrió la subasta | `casilla` |
| `puja` | Subió la oferta | `casilla`, `monto` |
| `retiro` | Se retiró de la subasta (lo pone la sala, no el reglamento) | `casilla` |
| `subasta_ganada` | Ganó la subasta | `casilla`, `monto` |
| `subasta_desierta` | Nadie pujó; sigue del banco | `casilla` |
| `arriendo` | Pagó arriendo | `casilla`, `monto`, `a` (el dueño) |
| `carta` | Sacó una carta | `carta` (id), `texto`, `mazo` (`sorpresa` o `caja_vecinal`) |
| `comisaria` | Fue a la comisaría | `casilla` |
| `libre` | Salió de la comisaría | `casilla` |
| `construccion` | Construyó | `casilla`, `monto` |
| `venta` | Vendió una construcción | `casilla`, `monto` |
| `hipoteca` | Hipotecó | `casilla`, `monto` |
| `deshipoteca` | Deshipotecó | `casilla`, `monto` |
| `pago` | Pagó (multa, carta, deuda, arriendo) | `monto`, `a` |
| `cobro` | Cobró del banco | `monto` |
| `deuda` | Quedó debiendo | `monto`, `a` |
| `quiebra` | Quebró | `a` (quien hereda) |
| `fin` | Terminó la partida | `jugador` es el ganador; `motivo` es `ultimo_en_pie` o `patrimonio` (y `monto` su patrimonio) |
| `turno` | Empieza el turno de `jugador` | — |

Para los sonidos por casilla, el tipo de la casilla de `movimiento` sale de `casillas[casilla].tipo`. En `subasta` el `jugador` es quien no compró; en `subasta_desierta`, quien tiene el turno.

Cuando ya no queda ninguna persona sin quebrar, la sala cierra la partida por patrimonio enseguida: no se deja a las máquinas jugando solas.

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
| `nombre_rechazado` | Nombre que no cumple la regla o se parece a otro de la sala. |
| `personaje_ocupado` | Otra persona ya lo eligió. |
| `color_ocupado` | Otra persona ya lo eligió. |
| `ficha_ocupada` | Otra persona ya la eligió. |
| `no_eres_anfitrion` | Solo el anfitrión puede hacerlo. |
| `puesto_invalido` | `quitar_maquina` sobre un puesto que no es máquina. |
| `pocos_jugadores` | `empezar` con menos de 2 puestos. |
| `no_es_tu_turno` | Acción fuera de su turno. |
| `sin_fondos` | No le alcanza. |
| `partida_terminada`, `fase_invalida`, `deuda_pendiente` | La partida ya terminó, la acción no va en esta fase del turno o hay deudas en la mesa. |
| `no_es_calle`, `no_es_tuya`, `barrio_incompleto`, `barrio_hipotecado`, `tope_construccion`, `construccion_dispareja`, `banco_sin_casas`, `banco_sin_edificios` | Construir. |
| `sin_construccion`, `venta_dispareja`, `no_hipotecable`, `ya_hipotecada`, `no_hipotecada`, `barrio_construido`, `sin_deudas` | Vender, hipotecar, deshipotecar y deudas. |
| `sin_subasta`, `no_puede_pujar`, `puja_invalida`, `ya_vas_ganando`, `retirado` | Subasta. |
| `no_esta_en_comisaria`, `sin_carta_fianza` | Salir de la Comisaría. |
| `accion_invalida` | Cualquier otro rechazo del motor (no debería pasar). |
| `demasiados_pedidos` | Más de 20 por segundo. |
| `servidor_lleno` | Ya hay 200 salas abiertas. |
| `sala_cerrada` | Nadie hizo nada en 30 minutos; la sala se cierra y se corta la conexión. Llega sin `n`. |

El `texto` va en palabras del jugador.

## Desconexión

- En la sala de espera, quien se va pierde su puesto. Si era el anfitrión, el puesto de anfitrión pasa a la persona más antigua; si no queda nadie, la sala se cierra.
- En partida, el puesto queda `conectado: false` y lo juega una máquina normal hasta el final. Si ya no queda ninguna persona conectada, la sala se cierra.
- La reconexión con token llega en otro PR.

## Fuera de esta versión

- Tratos entre jugadores (1.16).
- Habilidades de los personajes: el personaje es solo de aspecto (`habilidades: false`).
- Modo rápido por rondas o por tiempo, y relojes de turno.
- Piloto automático de 2.4: hoy, quien se desconecta queda en manos de una máquina normal que sí puede ganar.
- Reconexión con token.
- Pagar una sola de varias deudas: `pagar_deuda` paga todas o ninguna.

## Desarrollo

Solo con `DIRECCION` en `127.0.0.1` (si no, el servidor no arranca):

- `SEMILLA_DESARROLLO=42`: dados, mazos y orden de juego repetibles, para las pruebas de punta a punta.
- `REGISTRO_EVENTOS=eventos.jsonl`: cada evento que se manda queda en una línea JSON `{"sala": "...", "evento": {...}}`.
