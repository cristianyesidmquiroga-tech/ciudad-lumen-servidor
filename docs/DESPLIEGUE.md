# Despliegue en Coolify

Muestra del juego: una sola instancia, salas en memoria y sin base de datos. Si se reinicia el contenedor, se pierden las partidas abiertas.

## App en Coolify

| Campo | Valor |
|---|---|
| Tipo | Aplicación desde el repo de GitHub, build pack **Dockerfile** |
| Rama | `main` |
| Carpeta base | `/` |
| Ruta del Dockerfile | `/docker/Dockerfile` |
| Puerto expuesto | `8080` (no publicar puertos al host; entra solo por el proxy) |
| Dominio | `https://servidor.<dominio>`; Traefik pone el TLS y deja pasar el WebSocket sin configurar nada más |
| Healthcheck | Desactivado en Coolify: la imagen trae su `HEALTHCHECK` (`/servidor -salud`, que consulta `GET /salud`), porque no tiene curl ni wget. Si se quiere el de Coolify: ruta `/salud`, puerto `8080`, respuesta `200` |
| Recursos | 256 MB de memoria y 0,5 CPU alcanzan para la muestra |

## Variables

Las de `docker/.env.example`:

| Variable | Valor en Coolify |
|---|---|
| `ORIGENES` | El dominio de la web del juego, por ejemplo `https://juego.<dominio>`. Obligatoria: sin ella solo pasan páginas de localhost |
| `DIRECCION` | No hace falta: la imagen ya trae `0.0.0.0:8080` |
| `PROXY_CONFIABLE` | No hace falta: la imagen ya trae `true`, porque el contenedor solo recibe tráfico de Traefik |

El cliente se conecta a `wss://servidor.<dominio>/ws`.

## Límites ya activos

- Con `ORIGENES` puesta, se rechaza toda conexión sin `Origin` o con otro origen.
- 12 conexiones abiertas por IP (cada conexión abre como mucho una sala) y 200 salas en total. IPv6 se cuenta por red /64, que es lo que tiene una casa.
- Con Cloudflare delante (proxy naranja), la IP del jugador sale de `CF-Connecting-IP`, solo si la conexión llega desde los rangos publicados de Cloudflare (`internal/api/ip.go`). Sin Cloudflare se usa la que pone Traefik. Si Cloudflare cambia sus rangos (cloudflare.com/ips), se actualiza esa lista.
- Una sala en la que ninguna persona hace nada durante 30 minutos se cierra.
- Por conexión: `hola` en 5 s, mensajes de 4 KiB, 20 por segundo y diez errores por minuto.

## Volver atrás

Coolify guarda las imágenes anteriores. Si un despliegue falla, se vuelve a la anterior desde "Deployments" o se despliega el commit bueno anterior de `main`. No hay datos que migrar.

## Probar la imagen en el PC

```bash
docker build -f docker/Dockerfile -t ciudad-lumen-servidor .
docker run --rm -p 127.0.0.1:8080:8080 -e PROXY_CONFIABLE=false ciudad-lumen-servidor
```

El puerto queda solo en `127.0.0.1`. Al terminar se apaga con Ctrl+C.
