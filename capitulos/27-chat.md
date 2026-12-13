---
title: 'Proyecto: un chat en directo'
subtitle: el cantador del pase
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En una cocina grande, en pleno servicio, nadie se habla de partida a partida. Hay alguien en el **pase**, el cantador, que recibe las comandas de la sala y las **canta** en voz alta: «¡Marchando dos de bravas y una de croquetas!». Lo oyen todas las partidas a la vez, y cada una contesta «¡oído!». Si la plancha tiene algo que decir, se lo dice al cantador, y él lo canta para todos. Quien entra a mitad de servicio empieza a oír desde ese momento; quien se va deja de oír.

Un **chat** es eso. Cada persona se conecta desde su ordenador, y lo que escribe una lo leen todas. Nadie habla con nadie directamente: todo pasa por una goroutine en medio, la **sala**, que lo repite. Y hay un problema que cualquier cantador conoce: si una partida no contesta nunca, ¿se queda el cantador esperándola, con toda la cocina parada?

## La pregunta

¿Cómo se hace un programa que atiende a la vez a varias personas conectadas por la red, que escriben cuando quieren, sin saber cuántas van a ser ni cuándo van a llegar o a irse? ¿Y cómo se evita que una sola persona lenta pare a todas las demás?

## La idea

| | En la cocina | En Go |
|---|---|---|
| **el cantador** | recibe y canta para todos | una goroutine, `sala`, con un `select` (capítulo 17) |
| **lo que le llega** | comandas, quien entra, quien se va | tres canales: `mensajes`, `entran` y `salen` |
| **las partidas que oyen** | su lista, en la cabeza | un slice de canales, uno por persona, que solo toca `sala` |
| **cada persona** | oír y hablar a la vez | dos goroutines: una lee lo que escribe, otra le escribe lo que se canta |
| **la puerta** | entra quien llega | `net.Listen` y `Accept`: una conexión por persona |
| **la partida sorda** | el cantador se queda esperando | un canal sin búfer bloquea a `sala`; con búfer y `select` con `default`, no |

La lista de quién está la guarda **una sola goroutine**, la `sala`, y nadie más la toca: no hace falta ningún candado (capítulo 18). Las demás le piden cosas por canales. Es el patrón del capítulo 20 llevado a un programa entero: no comunicarse compartiendo memoria, sino compartir memoria comunicándose.

El diseño es el del servidor de chat de *The Go Programming Language*, de Donovan y Kernighan (capítulo 8), el libro clásico de Go, en castellano y con la cocina.

## Construcción

### 1 · La sala

:::{tip} Predice
Ana y Luis entran en la sala, y después cada uno escribe una cosa. ¿Quién lee qué? ¿En qué orden salen las cuatro líneas?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

type Mensaje struct {
	De, Texto string
}

func sala(entran <-chan chan string, mensajes <-chan Mensaje) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case m := <-mensajes:
			linea := m.De + ": " + m.Texto
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func pantalla(nombre string, c <-chan string) {
	for linea := range c {
		fmt.Println("[" + nombre + "] " + linea)
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	entran := make(chan chan string)
	mensajes := make(chan Mensaje)
	go sala(entran, mensajes)
	ana, luis := make(chan string), make(chan string)
	go pantalla("Ana", ana)
	go pantalla("Luis", luis)
	entran <- ana
	entran <- luis
	mensajes <- Mensaje{"Ana", "¿quedan croquetas?"}
	mensajes <- Mensaje{"Luis", "dos"}
	time.Sleep(time.Second)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/27-chat-1.json", "config": {"etiqueta": "sala", "idea": "Una goroutine que lo recibe todo y lo repite a todos.", "titulo": "El cantador", "nombres": {"pantalla": "pantalla de Ana", "pantalla 2": "pantalla de Luis"}}}
```

Los dos leen las dos líneas, también la suya: la sala repite a **todos**. Las de Ana salen primero porque en el visualizador hay un solo fogón: cuando la sala le pasa la línea a la pantalla de Ana, esta se pone en marcha y la escribe, y la de Luis espera su turno (capítulo 21). Con varios fogones, el orden entre pantallas no está prometido; el de las líneas de una misma pantalla, sí.

Fíjate en lo que **no** hay. La lista `clientes` es una variable de `sala`, y nadie más la ve: entrar es mandar tu canal por `entran`, y hablar, mandar un `Mensaje` por `mensajes`. El `select` atiende lo que llegue primero, una cosa cada vez, así que la lista nunca la tocan dos goroutines a la vez. Sin candado y sin carrera.

Cada pantalla es una goroutine que recorre su canal con `for … range` y escribe lo que le llega. Y como `sala` no acaba nunca (un `for` sin condición), `main` espera un segundo antes de acabar, para que las pantallas escriban.

### 2 · Entrar y salir

:::{tip} Predice
Ahora Luis sale de la sala **antes** de que Ana escriba. ¿Qué escribe la pantalla de Luis? ¿Lee la pregunta de Ana?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
)

func sala(entran, salen <-chan chan string, mensajes <-chan string) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case c := <-salen:
			clientes = slices.DeleteFunc(clientes, func(x chan string) bool { return x == c })
			close(c)
		case linea := <-mensajes:
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func pantalla(nombre string, c <-chan string) {
	for linea := range c {
		fmt.Println("[" + nombre + "] " + linea)
	}
	fmt.Println("[" + nombre + "] (fuera)")
}

func main() {
	runtime.GOMAXPROCS(1)
	entran, salen := make(chan chan string), make(chan chan string)
	mensajes := make(chan string)
	go sala(entran, salen, mensajes)
	ana, luis := make(chan string), make(chan string)
	go pantalla("Ana", ana)
	go pantalla("Luis", luis)
	entran <- ana
	entran <- luis
	salen <- luis
	mensajes <- "Ana: ¿quedan croquetas?"
	time.Sleep(time.Second)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/27-chat-2.json", "config": {"etiqueta": "salen", "idea": "Quien se va deja de oír, y su pantalla se apaga.", "titulo": "Quien se va", "nombres": {"pantalla": "pantalla de Ana", "pantalla 2": "pantalla de Luis"}}}
```

Luis no lee la pregunta: cuando Ana escribe, ya no está en la lista. Su pantalla escribe `(fuera)` y acaba. Al recibir el canal de Luis por `salen`, la sala hace dos cosas. Lo quita de la lista con `slices.DeleteFunc` (comparando canales: dos canales son iguales si son el mismo). Y lo **cierra**: el `for … range` de la pantalla de Luis acaba, y la goroutine con él (capítulo 16).

Cierra la sala, y no Luis, por la regla del capítulo 16: un canal lo cierra quien entrega por él. Si lo cerrara Luis y la sala le mandara una línea justo después, sería un pánico (`send on closed channel`). Como solo la sala entrega y solo la sala cierra, no puede pasar.

`time.Sleep` del final: el reloj del visualizador salta al segundo 1 cuando ya nadie tiene nada que hacer (capítulo 15).

### 3 · Una conexión, en memoria

:::{tip} Predice
`net.Pipe` da los dos extremos de una conexión, sin red. ¿Por qué `atender` pone en marcha otra goroutine, `escribir`, en vez de escribir ella misma?
:::

Un eco: lo que escribe el cliente, el servidor se lo devuelve.

```go
package main

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
)

func escribir(conn net.Conn, sale <-chan string) {
	for linea := range sale {
		fmt.Fprintln(conn, linea)
	}
}

func atender(conn net.Conn) {
	sale := make(chan string)
	go escribir(conn, sale)
	lector := bufio.NewScanner(conn)
	for lector.Scan() {
		texto := lector.Text()
		sale <- "eco: " + texto
	}
	close(sale)
}

func main() {
	runtime.GOMAXPROCS(1)
	servidor, cliente := net.Pipe()
	go atender(servidor)
	fmt.Fprintln(cliente, "hola")
	respuesta := bufio.NewScanner(cliente)
	respuesta.Scan()
	fmt.Println(respuesta.Text())
	cliente.Close()
}
```

Escribe `eco: hola`. Una persona conectada hace dos cosas **a la vez** y sin orden fijo: escribe cuando quiere, y le llegan líneas cuando otros escriben. Una sola goroutine no puede esperar las dos cosas: si está esperando a que la persona escriba (`lector.Scan()`), no puede escribirle lo que dicen los demás. Así que cada conexión lleva dos. `atender` **lee**: cada línea que llega por la conexión. `escribir` **escribe**: todo lo que le llegue por su canal `sale`. Entre las dos, el canal.

Una conexión de red, en Go, es un `net.Conn`: algo de lo que se puede leer y en lo que se puede escribir, como un archivo. `net.Pipe()` da los dos extremos de una conexión **en memoria**, sin red: lo que se escribe en uno se lee en el otro. Así se puede probar sin red. Con una conexión de verdad, el código de `atender` y `escribir` es exactamente el mismo: no sabe si al otro lado hay un `Pipe` o una persona en otro continente.

`bufio.NewScanner(conn)` lee la conexión línea a línea (`Scan` espera a que llegue una entera y `Text` la da sin el salto de línea), y `fmt.Fprintln(conn, …)` escribe en ella, como `Println` en la pantalla. Cuando el otro lado cierra (`cliente.Close()`), `Scan` devuelve `false` y el `for` acaba.

### 4 · El chat entero

:::{tip} Predice
Con las tres piezas, ¿cuántas goroutines tiene el chat con tres personas conectadas?
:::

Siete: `main`, que abre la puerta, la `sala`, y dos por persona. El programa completo:

```go
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"slices"
)

var (
	entran   = make(chan chan string)
	salen    = make(chan chan string)
	mensajes = make(chan string)
)

func sala() {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case c := <-salen:
			clientes = slices.DeleteFunc(clientes, func(x chan string) bool { return x == c })
			close(c)
		case linea := <-mensajes:
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func escribir(conn net.Conn, sale <-chan string) {
	for linea := range sale {
		fmt.Fprintln(conn, linea)
	}
}

func atender(conn net.Conn) {
	defer conn.Close()
	sale := make(chan string)
	go escribir(conn, sale)
	fmt.Fprintln(conn, "¿Cómo te llamas?")
	lector := bufio.NewScanner(conn)
	if !lector.Scan() {
		close(sale)
		return
	}
	quien := lector.Text()
	entran <- sale
	mensajes <- quien + " ha entrado"
	for lector.Scan() {
		mensajes <- quien + ": " + lector.Text()
	}
	salen <- sale
	mensajes <- quien + " se ha ido"
}

func main() {
	puerta, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}
	go sala()
	for {
		conn, err := puerta.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go atender(conn)
	}
}
```

`net.Listen("tcp", "localhost:8000")` abre la **puerta**: el puerto 8000 de tu ordenador. `Accept` espera a que llegue alguien y da su conexión; `main` lanza una goroutine para atenderla y vuelve a la puerta en seguida. Si dos personas llegan a la vez, la segunda no espera a que acabe la primera: cada una tiene sus goroutines (capítulo 15).

Para probarlo: `go run chat.go` en una terminal, y en otras dos, `nc localhost 8000` (o `telnet localhost 8000`). Escribe tu nombre, y después lo que quieras. En las comprobaciones del libro, un programa hace de tres personas a la vez, por la red de verdad (en `127.0.0.1`), y esto es lo que lee cada una:

```text
Ana:   ¿Cómo te llamas? | Ana ha entrado | Luis ha entrado | Ana: ¿quedan croquetas? | Luis: dos | Luis se ha ido
Luis:  ¿Cómo te llamas? | Luis ha entrado | Ana: ¿quedan croquetas? | Luis: dos
Marta: ¿Cómo te llamas?   (y se va sin decir su nombre)
```

Marta se conecta y cierra sin escribir nada: `Scan` devuelve `false` a la primera, `atender` cierra `sale` (así acaba `escribir`) y se va sin haber entrado en la sala. `defer conn.Close()` cierra la conexión en todos los casos (capítulo 5).

::::{div}
:class: afondo
### 5 · La partida sorda

:::{tip} Predice
En la sala hay un cliente que no lee nunca su canal. Ana escribe dos veces. ¿Llega `main` a escribir `enviado`?
:::

```go
package main

import (
	"fmt"
	"runtime"
)

func sala(entran <-chan chan string, mensajes <-chan string) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case linea := <-mensajes:
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	entran := make(chan chan string)
	mensajes := make(chan string)
	go sala(entran, mensajes)
	dormido := make(chan string)
	entran <- dormido
	mensajes <- "Ana: hola"
	mensajes <- "Ana: ¿hay alguien?"
	fmt.Println("enviado")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/27-chat-3.json", "config": {"etiqueta": "atasco", "idea": "Un cliente que no lee para a la sala, y a todos.", "titulo": "El cantador, esperando"}}
```

No. La sala se queda esperando a entregar la primera línea al cliente dormido, con un canal sin búfer: hasta que no la recoja, no sigue. Y mientras espera, no atiende `mensajes`, así que `main` se queda también esperando en el segundo mensaje. Como aquí no queda nadie más, Go lo ve: `all goroutines are asleep - deadlock!`. En el chat de verdad no se vería nada: `main` sigue en la puerta, y todos los demás, colgados sin saber por qué.

Con la red pasa por lo mismo: si alguien deja de leer su conexión (se le cuelga el ordenador, o se le va la cobertura en un túnel), al poco su `escribir` se queda esperando en `Fprintln`, su canal deja de vaciarse y **la sala entera se para**. Una persona lenta no puede parar a todas.

El arreglo: que la sala no espere nunca. Cada persona, un canal con búfer, y la sala le entrega con un `select` con `default` (capítulo 17):

```go
case linea := <-mensajes:
	for _, c := range clientes {
		select {
		case c <- linea:
		default: // su búfer está lleno: para ella, esta línea se pierde
		}
	}
```

y en `atender`, `sale := make(chan string, 16)`. Quien va atrasado pierde líneas, pero el resto sigue. Es una decisión, no un detalle: un chat puede perder líneas; un banco, no (allí habría que desconectar al lento, o guardar sus mensajes en otro sitio). Con el cliente dormido de arriba y un búfer de 1, `main` escribe `enviado`: el dormido se queda con la primera línea, y la segunda se pierde para él.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Abrir la puerta | `net.Listen` y `Accept` | `asyncio.start_server` | `std::net::TcpListener` |
| Una persona | dos goroutines | una corrutina con `async`/`await` | uno o dos hilos, o tareas de `tokio` |
| La sala | una goroutine y un `select` | una corrutina, o la lista compartida en un solo hilo | un hilo con un canal `mpsc`; `select` no hay en la estándar |
| Muchas conexiones | miles de goroutines, sin más | muchas corrutinas en un solo hilo | con hilos, uno por conexión; con miles, `tokio` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** Uno de los primeros chats de varias personas a la vez fue el *Talkomatic* del sistema PLATO, en la Universidad de Illinois, que escribieron Doug Brown y David R. Woolley en el otoño de 1973: hasta cinco personas por canal, cada una con su trozo de pantalla, y cada letra aparecía en las pantallas de las demás mientras se tecleaba. El chat de este capítulo sigue el de Donovan y Kernighan, *The Go Programming Language* (Addison-Wesley, 2015), que lo trae como ejemplo de goroutines y canales.
- **Matemáticas.** Con $n$ personas, si cada una hablara directamente con cada otra harían falta $n(n-1)/2$ conexiones: 45 con diez personas, 4950 con cien. Con la sala en medio, $n$: es una **estrella**, un grafo con un nodo en el centro y todos los demás unidos solo a él. A cambio, todo pasa por el centro.
- **Cuentas.** Si diez personas escriben una línea por segundo, la sala entrega $10 \times 10 = 100$ líneas por segundo; con mil personas, un millón. Lo que hace la sala crece con el cuadrado de la gente: por eso los chats grandes se parten en salas pequeñas.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"En Rust, hilos y canales mpsc: varios entregan, uno recibe, como la sala."},
{"libro":"python","ruta":"/capitulos/diccionarios","texto":"En Python, los diccionarios: la lista de quién está, con nombre."}
]}
```

## La grieta

Con este capítulo acaba el libro. Empezó con un `Hola, mundo` que se traduce a un táper, y acaba con un programa que atiende a cualquiera que se conecte, a la vez, sin candados. Lo que queda por delante es lo que se construye con esto: servidores web (`net/http` atiende cada conexión en su propia goroutine, como `atender`), herramientas de la terminal y programas que reparten el trabajo entre varias máquinas.

La grieta de este último capítulo es la que queda en el propio chat: ¿y si el chat lo usaran un millón de personas? Una sola sala, en un solo programa, en un solo ordenador, ya no basta: habría que repartirla entre varios ordenadores que se hablaran entre sí. Con eso empiezan los **sistemas distribuidos**, y otro libro.

## Ejercicios

1. **Predice.** En el programa del apartado 1, Luis entra **después** de que Ana pregunte. ¿Qué escribe cada pantalla?

2. **Predice.** En el del apartado 2, Luis sale **después** de que Ana pregunte. ¿Qué escribe la pantalla de Luis?

3. **Escribe.** En `atender`, que la línea `/salir` haga salir de la sala igual que cerrar la conexión.

4. **Escribe.** En el apartado 3, que `atender` conteste en mayúsculas (`strings.ToUpper`, capítulo 7). ¿Qué escribe `main` con `"hola"`?

5. **Cuenta.** Con 4 personas conectadas, ¿cuántas goroutines tiene el chat? ¿Y cuántas líneas entrega la sala si cada una escribe 3 veces?

6. **Rompe.** ¿Qué pasa si en el apartado 2 la sala **no** cierra el canal de Luis al quitarlo de la lista?

::::{div}
:class: afondo
7. **Predice.** Con el arreglo del apartado 5, un búfer de 2 y el cliente dormido, Ana escribe tres líneas. ¿Cuántas tiene el dormido en su canal? ¿Cuáles?

8. **Mide.** ¿Cuánto ocupa una persona dormida en el chat? Lanza cien mil goroutines que esperen en un canal y mira `runtime.NumGoroutine()` y la memoria con `runtime.ReadMemStats` (capítulo 21).
::::

## Solucionario

1. `[Ana] Ana: ¿quedan croquetas?`, `[Luis] Luis: dos` y `[Ana] Luis: dos`. Luis no lee la pregunta de Ana: cuando se cantó, aún no estaba.

2. `[Luis] Ana: ¿quedan croquetas?` y después `[Luis] (fuera)`: estaba en la lista cuando Ana preguntó, y sale después.

3. Dentro del `for` de `atender`:

   ```text
   for lector.Scan() {
       if lector.Text() == "/salir" {
           break
       }
       mensajes <- quien + ": " + lector.Text()
   }
   ```

   Lo que viene después del `for` (`salen <- sale`, el aviso y el `defer`) es lo mismo que si la persona cerrara.

4. Con `sale <- strings.ToUpper("eco: " + texto)` escribe `ECO: HOLA`.

5. Diez: `main`, `sala` y dos por persona. Cada línea se entrega a las 4, también a quien la escribe: $4 \times 3 = 12$ líneas, $12 \times 4 = 48$ entregas.

6. La pantalla de Luis no escribe `(fuera)`: se queda esperando en su `for … range` para siempre, una goroutine perdida que nadie va a despertar (la fuga del capítulo 19). Con `runtime.NumGoroutine()` al final, salen 4 vivas en vez de 3. No hay atasco, porque `main` sigue y acaba; en el chat de verdad, una goroutine más por cada persona que se va, hasta que el programa se queda sin memoria.

7. Dos: las dos primeras. La tercera llega con el búfer lleno, y el `default` la tira.

8. `runtime.NumGoroutine()` da 100 001, y cada una ocupa entre 2 y 3 KB (su pila y poco más). Un millón de personas conectadas, entre 2 y 3 GB solo de goroutines lectoras, y otro tanto de escritoras. Con hilos del sistema, de 8 MB de pila cada uno, no cabrían.
