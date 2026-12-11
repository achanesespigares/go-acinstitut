---
title: Canales
subtitle: entregar en mano
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Entre la cocina y la sala hay una ventanita: el **pasaplatos**. El cocinero deja el caldo, toca la campanilla, y un camarero lo recoge.

En algunos restaurantes, el pasaplatos no tiene repisa: el cocinero no suelta el plato hasta que un camarero lo tiene en la mano. Si no hay nadie, el cocinero espera con el plato. Si el camarero llega antes, es él quien espera a que salga algo. En otros hay una repisa con sitio para dos platos: el cocinero deja el suyo y vuelve a los fogones, y solo espera si la repisa está llena.

## La pregunta

En el capítulo 15, cada goroutine hacía su trabajo y lo escribía en la terminal. Pero `go f(x)` no devuelve nada. ¿Cómo le pasa una goroutine un resultado a otra? ¿Y cómo sabe la otra que ya está?

## La idea

Un **canal** es el pasaplatos de Go: un sitio por el que una goroutine **entrega** un valor y otra lo **recoge**. Recoger espera a que haya algo. Y entregar, en un canal sin repisa, espera a que alguien recoja: así el valor y el aviso de «ya está» llegan a la vez.

| Se escribe | Qué quiere decir |
|---|---|
| `hecho := make(chan string)` | un pasaplatos para textos, sin repisa: de mano en mano |
| `hecho <- "caldo"` | entrega `"caldo"`; espera a que alguien lo recoja |
| `p := <-hecho` | recoge lo que llegue; espera a que alguien entregue |
| `close(hecho)` | ya no va a llegar nada más |
| `for p := range hecho` | recoge una y otra vez, hasta que esté cerrado y vacío |
| `repisa := make(chan string, 2)` | con repisa para 2: entregar solo espera si está llena |

La flecha `<-` apunta hacia donde va el valor: `hecho <- "caldo"`, el caldo entra en el canal; `<-hecho`, sale de él.

## Construcción

### 1 · De mano en mano

:::{tip} Predice
`cocinar` tarda 2 segundos y entrega el caldo por el canal. ¿Qué hace `main` mientras tanto?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, hecho chan string) {
	time.Sleep(2 * time.Second)
	hecho <- plato
}

func main() {
	hecho := make(chan string)
	go cocinar("caldo", hecho)
	fmt.Println("esperando el caldo…")
	p := <-hecho
	fmt.Println("listo:", p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-1.json","config":{"etiqueta":"chan","idea":"main llega a p := <-hecho antes de que haya nada. ¿Qué hace?","titulo":"El primer pasaplatos"}}
```

`main` llega a `p := <-hecho` enseguida, y allí **se queda esperando**: no hay nada que recoger. A los 2 segundos, `cocinar` entrega el caldo, y `main` lo recibe y sigue.

Con una sola línea pasan dos cosas: el caldo llega a `main`, y `main` sabe que `cocinar` ha acabado su trabajo. No hace falta ningún `WaitGroup`.

`hecho` es de tipo `chan string`: solo pasan textos. Lo que hay en la variable es la dirección de la ficha del canal (en el visualizador, 8 bytes), así que `cocinar` recibe una copia de la dirección y las dos goroutines usan **el mismo** canal. Como con los mapas, un canal se crea con `make`.

### 2 · El que entrega también espera

:::{tip} Predice
Ahora el caldo está listo al segundo, pero `main` no pasa a recogerlo hasta el segundo 3. ¿Qué hace `cocinar` entre tanto?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(hecho chan string) {
	time.Sleep(1 * time.Second)
	fmt.Println("cocina: el caldo está listo")
	hecho <- "caldo"
}

func main() {
	hecho := make(chan string)
	go cocinar(hecho)
	time.Sleep(3 * time.Second)
	p := <-hecho
	fmt.Println("main: recojo el", p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-2.json","config":{"etiqueta":"en mano","idea":"Mira el carril de cocinar entre el segundo 1 y el 3.","titulo":"El cocinero con el plato en la mano"}}
```

`cocinar` llega a `hecho <- "caldo"` en el segundo 1, y no puede soltarlo: en un canal sin repisa, entregar **espera a que alguien recoja**. Se queda así, con el plato en la mano, hasta que `main` llega a `<-hecho` en el segundo 3. Entonces el caldo pasa de una a otra, y las dos siguen.

Da igual quién llegue antes: el primero espera al segundo. En ese momento las dos goroutines están a la vez en el mismo punto, y por eso se dice que un canal sin búfer las **sincroniza**: además de pasar el valor, deja a las dos en un estado conocido.

### 3 · Tres cocineros, tres platos

:::{tip} Predice
Los tres entregan por el mismo canal. El caldo tarda 3 segundos, las verduras 1 y el pan 2. ¿En qué orden salen?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, segundos int, hecho chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	hecho <- plato
}

func main() {
	hecho := make(chan string)
	go cocinar("caldo", 3, hecho)
	go cocinar("verduras", 1, hecho)
	go cocinar("pan", 2, hecho)
	for range 3 {
		p := <-hecho
		fmt.Println("sale", p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-3.json","config":{"etiqueta":"varios","idea":"Se lanzan en un orden. ¿Salen en el mismo?","titulo":"La comanda completa"}}
```

Salen verduras, pan y caldo: **en el orden en que acaban**, no en el que se lanzaron. Por un canal pueden entregar muchas goroutines, y `main` recoge lo que llegue primero.

Esta es la respuesta a la grieta del capítulo 15: la jefa de cocina recibe cada plato, de verdad, para emplatarlo. Y como sabe que son tres, recoger tres veces es también esperar a que acaben todos: tarda 3 segundos, como con el `WaitGroup`.

### 4 · Nadie al otro lado

:::{tip} Predice
Una sola goroutine entrega y después recoge. ¿Qué pasa?
:::

```go
package main

import "fmt"

func main() {
	hecho := make(chan string)
	hecho <- "caldo"
	fmt.Println(<-hecho)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-4.json","config":{"etiqueta":"atasco","idea":"main entrega en la línea 7. ¿Quién va a recoger?","titulo":"Un pasaplatos sin camarero"}}
```

`main` entrega en la línea 7 y espera a que alguien recoja. Pero quien iba a recoger es `main`, en la línea siguiente, a la que no llega nunca. No queda ninguna goroutine que pueda hacer nada, y Go lo detecta:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send]:
main.main()
	/tmp/mirar-y-ver-go/programa.go:7 +0x36
exit status 2
```

`[chan send]` dice dónde se quedó `main`: entregando por un canal. Tiene dos arreglos: que recoja **otra goroutine**, o que el canal tenga **repisa**, como en el apartado 6.

### 5 · No habrá más: `close`

:::{tip} Predice
`cocina` entrega dos platos y cierra el canal. `main` recorre el canal con `for … range` y después recoge una vez más. ¿Qué escribe la última línea?
:::

```go
package main

import "fmt"

func cocina(platos chan string) {
	for _, p := range []string{"caldo", "pan"} {
		platos <- p
	}
	close(platos)
}

func main() {
	platos := make(chan string)
	go cocina(platos)
	for p := range platos {
		fmt.Println("sale", p)
	}
	p, ok := <-platos
	fmt.Printf("%q %v\n", p, ok)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-5.json","config":{"etiqueta":"close","idea":"¿Cómo sabe el for de main que ya no van a llegar más platos?","titulo":"La cocina cierra"}}
```

`for p := range platos` recoge plato a plato. Pero `main` no sabe cuántos van a llegar: sin más, se quedaría esperando un tercero que no llega. Por eso `cocina` **cierra** el canal al acabar: `close(platos)` es el aviso de «no habrá más». El `for` se acaba cuando el canal está cerrado y no le queda nada.

Recoger de un canal cerrado y vacío no espera: da el valor cero del tipo, `""`, y la segunda variable, `ok`, dice `false`, «esto no lo ha entregado nadie». Escribe `"" false`. Es la misma pregunta de dos respuestas de los mapas, `v, ok := m[k]` (capítulo 8).

Cierra quien entrega, y solo si a quien recoge le hace falta saber que se acabó. Un canal que no se cierra no es un error: el recolector lo limpia cuando nadie lo usa (capítulo 22).

### 6 · La repisa: un canal con búfer

:::{tip} Predice
Ahora el canal tiene sitio para 2. Una sola goroutine, `main`, entrega dos platos seguidos. ¿Se atasca, como en el apartado 4?
:::

```go
package main

import "fmt"

func main() {
	repisa := make(chan string, 2)
	repisa <- "caldo"
	repisa <- "pan"
	fmt.Println("en la repisa:", len(repisa), "de", cap(repisa))
	fmt.Println("sale", <-repisa)
	repisa <- "vino"
	fmt.Println("sale", <-repisa)
	fmt.Println("sale", <-repisa)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-6.json","config":{"etiqueta":"búfer","idea":"Mira la repisa de repisa: qué entra, por dónde sale.","titulo":"Sitio para dos"}}
```

`make(chan string, 2)` hace un canal con **búfer**, una repisa con 2 huecos. Entregar deja el plato en la repisa y sigue, sin esperar a nadie, mientras quede sitio. Por eso aquí no hay atasco, aunque solo haya una goroutine.

Lo que entra primero es lo primero que sale: caldo, pan y vino, en ese orden. Es una **cola**. `len(repisa)` dice cuántos platos hay ahora, y `cap(repisa)`, cuántos caben, como en los slices (capítulo 6).

Con la repisa llena, entregar vuelve a esperar: lo ves en el apartado 7. Y una repisa no cambia lo que pasa al final: si nadie recoge nunca, el plato se queda ahí.

::::{div}
:class: afondo
### 7 · La repisa llena

:::{tip} Predice
`cocina` quiere dejar tres platos en una repisa de 2. `main` no empieza a recoger hasta el segundo 1, y después tarda un segundo en llevar cada plato. ¿Dónde se queda esperando `cocina`?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocina(repisa chan string) {
	for _, p := range []string{"caldo", "pan", "vino"} {
		repisa <- p
	}
	close(repisa)
}

func main() {
	repisa := make(chan string, 2)
	go cocina(repisa)
	time.Sleep(time.Second)
	for p := range repisa {
		fmt.Println("sale", p)
		time.Sleep(time.Second)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-7.json","config":{"etiqueta":"llena","idea":"El caldo y el pan caben. ¿Y el vino?","titulo":"No cabe el vino"}}
```

El caldo y el pan caben en la repisa. El vino no: `cocina` se queda esperando **a que quede un hueco**, desde el principio hasta el segundo 1, cuando `main` saca el caldo. En el hueco entra el vino, y `cocina` puede seguir: cierra el canal y acaba.

Fíjate en lo que pasa después: el canal ya está cerrado, pero aún tiene el pan y el vino. `for … range` los recoge igual, en los segundos 2 y 3, y solo se acaba cuando el canal está cerrado **y vacío**. Cerrar dice «no habrá más», no «tira lo que hay».

Una repisa no hace el programa más correcto: solo deja que quien entrega se adelante un poco. Si la de este programa fuera de 3, `cocina` no esperaría nada; si fuera de 0, esperaría a cada plato.

### 8 · Solo entregar: la dirección de un canal

```go
package main

import "fmt"

func cocina(platos chan<- string) {
	platos <- "caldo"
	fmt.Println(<-platos)
}

func main() {
	platos := make(chan string, 1)
	cocina(platos)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-8.json","config":{"etiqueta":"chan<-","idea":"cocina solo debería entregar. ¿Quién lo impide?","titulo":"Una ventanilla de un solo sentido","traduce":{"invalid operation: cannot receive from send-only channel chan<- string platos (variable of type chan<- string)":"`platos` es un canal solo para entregar (`chan<- string`): no se puede recoger de él"}}}
```

`chan<- string` es un canal por el que **solo se entrega**, y `<-chan string`, uno del que solo se recoge. `main` le pasa a `cocina` su `chan string` de siempre, y Go lo convierte solo: dentro de `cocina`, ese canal solo sirve para entregar. Recoger de él no compila.

Sirve para que la cabecera de una función diga qué hace con el canal, y para que el compilador lo vigile. Es lo normal en un programa grande: `func cocina(platos chan<- string)` entrega, `func sala(platos <-chan string)` recoge.

Dos cosas que no se pueden hacer, y que se descubren al ejecutar, con un pánico: **entregar por un canal cerrado** (`panic: send on closed channel`) y **cerrarlo dos veces** (`panic: close of closed channel`). Y un canal sin `make`, que vale `nil`, hace esperar para siempre a quien entrega y a quien recoge.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Crear | `make(chan string)` | `queue.Queue()` | `mpsc::channel()` |
| Entregar | `c <- v` | `q.put(v)` | `tx.send(v)` |
| Recoger | `<-c` | `q.get()` | `rx.recv()` |
| ¿Entregar espera? | sin búfer, a que recojan; con búfer, si está lleno | solo si tiene tamaño máximo y está llena; por defecto, nunca | `channel()`, nunca; `sync_channel(n)`, si está lleno; `sync_channel(0)`, a que recojan |
| «No habrá más» | `close(c)` | `q.shutdown()` (desde 3.13) | cuando desaparece el último `tx` |
| Recoger hasta el final | `for v := range c` | un bucle hasta la excepción `queue.ShutDown` | `for v in rx` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Los tres pasan valores de un hilo a otro sin que ninguno toque las variables del otro. La diferencia está en la espera: en Go, el canal sin búfer es lo normal; en Python y en Rust, lo normal es que entregar no espere nunca, y la cola crece lo que haga falta.
:::

## Conexiones

- **Historia.** En agosto de 1978, Tony Hoare publicó en *Communications of the ACM* [«Communicating Sequential Processes»](https://www.cis.upenn.edu/~lee/07cis505/Lec/78Hoa.pdf): programas hechos de procesos que no comparten nada y se comunican entregándose valores, y en los que entregar y recoger se esperan el uno al otro. Las [preguntas frecuentes de Go](https://go.dev/doc/faq#csp) dicen que su concurrencia viene de esa familia de ideas, con una aportación propia: los canales como valores que se pueden guardar y pasar a una función.
- **Un lema.** La guía [*Effective Go*](https://go.dev/doc/effective_go#sharing) lo resume así: *«Do not communicate by sharing memory; instead, share memory by communicating»*. No te comuniques compartiendo memoria; comparte memoria comunicándote. Quien recibe el caldo por el canal es el único que lo toca a partir de entonces. Compartir variables entre goroutines también se puede, con cuidado: es el capítulo 18.
- **Matemáticas.** Una repisa es una **cola**, y para las colas hay una ley sencilla, la **ley de Little** (John Little, [1961](https://doi.org/10.1287/opre.9.3.383)): de media, lo que hay en la cola es lo que llega por unidad de tiempo por lo que tarda cada cosa en salir, $L = \lambda W$. Si salen 2 platos por minuto y cada uno pasa minuto y medio en la repisa, de media hay $2 \cdot 1{,}5 = 3$ platos: una repisa de 2 se llenaría a menudo, y la cocina tendría que esperar.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"Canales mpsc entre hilos: el valor enviado pasa a ser del que lo recibe, y el compilador lo comprueba."}
]}
```

## La grieta

`main` recoge de un canal y espera. Pero una jefa de cocina mira a la vez la ventanilla de la cocina, la puerta por la que entran los clientes y el reloj: atiende a **lo primero que pase**. Con `<-hecho`, `main` solo puede esperar a una cosa. ¿Cómo se espera a varios canales a la vez, o a uno con un límite de tiempo?

## Ejercicios

1. **El resultado de una cuenta.** Escribe `func doble(n int, r chan int)`, que entrega `2*n` por `r`, y un `main` que la lance con `go`, con 21, y escriba lo que recibe.

2. **Predice.** ¿Qué escribe?

   ```text
   c := make(chan int, 3)
   c <- 1
   c <- 2
   fmt.Println(len(c), cap(c))
   fmt.Println(<-c, <-c)
   ```

3. **Sin cerrar.** En el apartado 5, quita `close(platos)`. ¿Qué pasa? ¿Por qué?

4. **Arreglar el atasco.** Arregla el programa del apartado 4 de las dos maneras: con un búfer, y con otra goroutine que entregue.

5. **Sumar lo que llega.** Tres goroutines entregan por un canal `chan int` los precios 8, 6 y 12. `main` recoge tres veces y escribe el total.

6. **Predice.** ¿Qué pasa?

   ```text
   c := make(chan string, 1)
   close(c)
   c <- "caldo"
   ```

::::{div}
:class: afondo
7. **Un canal `nil`.** ¿Qué hace este programa? ¿En qué se parece al apartado 4?

   ```text
   var c chan string
   go func() { c <- "caldo" }()
   fmt.Println(<-c)
   ```

8. **Una cadena de goroutines.** Escribe `func pelar(entrada <-chan string, salida chan<- string)`, que recoge cada verdura, entrega `"pelada: " + v` y, al acabar, cierra `salida`. En `main`, una goroutine entrega `"patata"` y `"zanahoria"` por un canal y lo cierra, otra hace `pelar`, y `main` escribe lo que sale.
::::

## Solucionario

1. Por ejemplo:

   ```text
   func doble(n int, r chan int) {
       r <- 2 * n
   }

   func main() {
       r := make(chan int)
       go doble(21, r)
       fmt.Println(<-r)
   }
   ```

   Escribe `42`.

2. `2 3` y después `1 2`: dos dentro, sitio para tres, y salen en el orden en que entraron.

3. Salen el caldo y el pan, y después el programa se para con `fatal error: all goroutines are asleep - deadlock!`. `cocina` acaba sin cerrar, y el `for` de `main` se queda esperando un tercer plato: nadie más va a entregar, y Go lo detecta. La pila dice `goroutine 1 [chan receive]`.

4. Con búfer: `hecho := make(chan string, 1)`; el caldo se queda en la repisa y `main` lo recoge en la línea siguiente. Con otra goroutine: `go func() { hecho <- "caldo" }()` en lugar de `hecho <- "caldo"`. Los dos escriben `caldo`.

5. Por ejemplo:

   ```text
   c := make(chan int)
   for _, p := range []int{8, 6, 12} {
       go func() { c <- p }()
   }
   total := 0
   for range 3 {
       total += <-c
   }
   fmt.Println(total)
   ```

   Escribe `26`. El orden en que llegan no está prometido, pero la suma es la misma.

6. `panic: send on closed channel`. Aunque quede sitio en la repisa, un canal cerrado ya no admite más.

7. `c` vale `nil`: nunca se hizo `make`. Entregar y recoger por un canal `nil` esperan para siempre, así que las dos goroutines se quedan esperando y Go detecta el atasco: `fatal error: all goroutines are asleep - deadlock!`. La pila lo dice: `goroutine 1 [chan receive (nil chan)]`. Es el apartado 4 otra vez, pero sin ningún canal de verdad.

8. Por ejemplo:

   ```text
   func pelar(entrada <-chan string, salida chan<- string) {
       for v := range entrada {
           salida <- "pelada: " + v
       }
       close(salida)
   }

   func main() {
       verduras := make(chan string)
       peladas := make(chan string)
       go func() {
           verduras <- "patata"
           verduras <- "zanahoria"
           close(verduras)
       }()
       go pelar(verduras, peladas)
       for v := range peladas {
           fmt.Println(v)
       }
   }
   ```

   Escribe `pelada: patata` y `pelada: zanahoria`. Cada canal lo cierra quien entrega por él: el primero, la goroutine sin nombre; el segundo, `pelar`. Cuando `verduras` se cierra, se acaba el `for` de `pelar`, que cierra `peladas`, y eso acaba el `for` de `main`. Es una cadena de montaje: el capítulo 20 la llama **pipeline**.
