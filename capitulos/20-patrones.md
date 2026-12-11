---
title: Patrones
subtitle: repartir el trabajo
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Un sábado por la noche entra en la cocina un saco de patatas, y la cocina ya sabe cómo repartirlo. Puede montar una **cadena de puestos**: uno trae, otro pela y otro corta, y cada uno pasa la patata al siguiente. O puede poner a **varios cocineros** a pelar del mismo saco a la vez.

Al pase llegan platos de la cocina caliente y de la fría, y un solo camarero los recoge todos. Solo hay dos hornos, y las pizzas hacen cola para entrar. Y si alguien encuentra una patata podrida, avisa, y todos paran.

Son recetas de organización, no de comida: sirven para cualquier plato.

## La pregunta

Ya están todas las piezas: goroutines, canales, `select`, `sync.WaitGroup`, candados y contextos. ¿Cómo se montan para repartir un trabajo grande entre muchas goroutines, sin perder nada, sin desordenar los resultados y sin dejar ninguna atascada?

## La idea

Hay unas pocas formas de montarlas que se repiten una y otra vez: los **patrones** de la concurrencia. Cada uno es una manera de conectar goroutines con canales.

| Patrón | En la cocina | En Go |
|---|---|---|
| *pipeline* (cadena) | traer → pelar → cortar | cada etapa es una goroutine que recoge de un canal y entrega por otro |
| *fan-out* (repartir) | varios cocineros pelan del mismo saco | varias goroutines recogen del mismo canal |
| *fan-in* (juntar) | un camarero recoge de dos cocinas | varias entradas se vuelcan en un solo canal |
| semáforo | solo hay 2 hornos | un canal con 2 huecos: para entrar, se deja una ficha |
| generador | el dispensador de turnos | una función que devuelve un canal y lo va llenando |
| resultados en orden | cada comanda en su casilla | cada goroutine escribe en su índice de un *slice* |
| el primer error para a todos | la patata podrida | `context.WithCancelCause`, del capítulo 19 |

Y una regla que vale para todos: **cada canal lo cierra quien entrega por él**, y solo cuando ha acabado (capítulo 16). Así, quien recoge sabe que ya no le va a llegar nada más.

## Construcción

### 1 · La cadena: un *pipeline*

:::{tip} Predice
Cada etapa es una función que pone en marcha una goroutine y devuelve su canal de salida. ¿En qué orden escribe `main` las dos verduras? ¿Puede empezar a pelarse la zanahoria antes de que `main` haya escrito la patata?
:::

```go
package main

import "fmt"

func traer(verduras ...string) <-chan string {
	sale := make(chan string)
	go func() {
		for _, v := range verduras {
			sale <- v
		}
		close(sale)
	}()
	return sale
}

func pelar(entra <-chan string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			pelada := v + " pelada"
			sale <- pelada
		}
		close(sale)
	}()
	return sale
}

func cortar(entra <-chan string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			cortada := v + " y cortada"
			sale <- cortada
		}
		close(sale)
	}()
	return sale
}

func main() {
	for v := range cortar(pelar(traer("patata", "zanahoria"))) {
		fmt.Println(v)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-1.json", "config": {"nombres": {"goroutine 1": "traer", "goroutine 2": "pelar", "goroutine 3": "cortar"}, "etiqueta": "pipeline", "idea": "Tres etapas encadenadas. ¿Trabajan a la vez?", "titulo": "Traer, pelar, cortar"}}
```

Cada etapa recoge de un canal, hace su parte y entrega por otro: `traer` entrega a `pelar`, `pelar` a `cortar`, y `cortar` a `main`. Las tres funciones no hacen el trabajo: lo **montan**. Ponen en marcha su goroutine y devuelven enseguida el canal de salida, de tipo `<-chan string`, un canal del que solo se recoge (capítulo 16). Por eso la línea de `main` se lee como la cadena misma: `cortar(pelar(traer(...)))`.

Las etapas trabajan a la vez, cada una con una verdura distinta. En el paso 28, `pelar` ya entrega la zanahoria pelada, y `main` todavía no ha escrito la patata: lo hace en el paso 30.

Al final, el cierre baja por la cadena como una fila de fichas de dominó. `traer` cierra su canal, y se acaba el `for` de `pelar`, que cierra el suyo; se acaba el de `cortar`, que cierra el suyo; y se acaba el de `main`.


### 2 · Repartir: *fan-out*

:::{tip} Predice
Hay 6 patatas y 3 cocineros, y pelar una patata cuesta un segundo. ¿Cuánto tarda todo? Mira el reloj del visualizador.
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cocinero(patatas <-chan int, peladas chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range patatas {
		time.Sleep(time.Second)
		peladas <- p
	}
}

func main() {
	patatas := make(chan int, 6)
	for p := range 6 {
		patatas <- p
	}
	close(patatas)
	peladas := make(chan int, 6)
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go cocinero(patatas, peladas, &wg)
	}
	wg.Wait()
	fmt.Println(len(peladas), "patatas peladas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-2.json", "config": {"nombres": {"cocinero": "cocinero 1"}, "etiqueta": "fan-out", "idea": "Seis patatas, tres cocineros, un solo saco.", "titulo": "Todos al mismo saco"}}
```

Los tres cocineros recogen del mismo canal, `patatas`, y cada patata se la lleva uno solo: un canal reparte, no copia. Cada cocinero pela dos patatas, a la vez que los otros, y todo acaba a los **2 segundos**, no a los 6. Cuando el canal está cerrado y vacío, se acaba el `for` de cada cocinero, y su `defer wg.Done()` lo descuenta.

En la cabecera de `cocinero`, las flechas dicen qué hace con cada canal: de `patatas` (`<-chan int`) solo recoge, y por `peladas` (`chan<- int`) solo entrega. Si se equivocara de sentido, el programa no compilaría.


### 3 · Juntar: *fan-in*

:::{tip} Predice
La cocina caliente saca un plato cada 2 segundos (caldo y guiso), y la fría, uno cada 3 (ensalada y gazpacho). `juntar` vuelca las dos en un solo canal. ¿En qué orden llegan al pase?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cocina(platos []string, segundos int) <-chan string {
	sale := make(chan string)
	go func() {
		for _, p := range platos {
			time.Sleep(time.Duration(segundos) * time.Second)
			sale <- p
		}
		close(sale)
	}()
	return sale
}

func juntar(entradas ...<-chan string) <-chan string {
	sale := make(chan string)
	var wg sync.WaitGroup
	for _, e := range entradas {
		wg.Go(func() {
			for p := range e {
				sale <- p
			}
		})
	}
	go func() {
		wg.Wait()
		close(sale)
	}()
	return sale
}

func main() {
	caliente := cocina([]string{"caldo", "guiso"}, 2)
	fria := cocina([]string{"ensalada", "gazpacho"}, 3)
	for p := range juntar(caliente, fria) {
		fmt.Println("al pase:", p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-3.json", "config": {"nombres": {"goroutine 1": "cocina caliente", "goroutine 2": "cocina fría", "goroutine 3": "de la caliente", "goroutine 4": "de la fría", "goroutine 5": "cierra"}, "etiqueta": "fan-in", "idea": "Dos cocinas, un solo pase.", "titulo": "Un camarero para dos cocinas"}}
```

`juntar` pone en marcha una goroutine por cada entrada, con `wg.Go` (capítulo 15), y todas vuelcan en el mismo canal, `sale`. Los platos llegan en el orden en que salen de su cocina: caldo (a los 2 s), ensalada (3 s), guiso (4 s) y gazpacho (6 s).

Lo delicado es cerrar `sale`. No lo puede cerrar ninguna de las dos goroutines que vuelcan: si la caliente acaba antes y cierra, la fría entregaría por un canal cerrado, y eso es un pánico (capítulo 16). Por eso hay una tercera goroutine, `cierra`, que espera a las dos con `wg.Wait()` y solo entonces cierra. Y no puede esperar `juntar` misma: tiene que devolver `sale` enseguida, para que `main` empiece a recoger.


### 4 · Limitar: un semáforo

:::{tip} Predice
Hay cuatro pizzas, cada una pasa 1 segundo en el horno, y solo hay 2 hornos. ¿Cuánto tarda todo? ¿Qué hacen la pizza 3 y la 4 mientras tanto?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	hornos := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			hornos <- struct{}{}
			time.Sleep(time.Second)
			<-hornos
		})
	}
	wg.Wait()
	fmt.Println("4 pizzas horneadas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-4.json", "config": {"nombres": {"goroutine 1": "pizza 1", "goroutine 2": "pizza 2", "goroutine 3": "pizza 3", "goroutine 4": "pizza 4"}, "etiqueta": "semáforo", "idea": "Cuatro pizzas y dos hornos.", "titulo": "Cola para el horno", "notas": {"13": "`pizza 1` deja `{}` en el canal `hornos`, sin esperar a nadie: hay 1 de 2. `{}` es `struct{}{}`, una ficha vacía: lo que cuenta es el hueco que ocupa."}}}
```

`hornos` es un canal con 2 huecos que hace de **semáforo**. Para entrar en el horno, una pizza deja una ficha en el canal; al salir, recoge una. Las dos primeras dejan su ficha y entran. La tercera encuentra el canal lleno y se queda esperando, como ante la repisa llena del capítulo 16, hasta que una pizza sale y deja un hueco. Nunca hay más de 2 pizzas dentro, y todo acaba a los **2 segundos**.

La ficha es `struct{}{}`, que el visualizador escribe `{}`: un valor del tipo `struct{}`, un *struct* sin campos, que no ocupa memoria. No lleva nada dentro, porque lo único que importa es el hueco que ocupa.


### 5 · Un generador que se puede parar

:::{tip} Predice
`turnos` reparte números, 1, 2, 3…, sin fin, como el dispensador de turnos de una carnicería. `main` coge tres y se va. ¿Cuántas goroutines quedan vivas al final?
:::

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func turnos(ctx context.Context) <-chan int {
	sale := make(chan int)
	go func() {
		defer close(sale)
		for n := 1; ; n++ {
			select {
			case sale <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return sale
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	numeros := turnos(ctx)
	for range 3 {
		n := <-numeros
		fmt.Println("turno", n)
	}
	cancel()
	time.Sleep(time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-5.json", "config": {"nombres": {"goroutine 1": "turnos"}, "etiqueta": "generador", "idea": "Un canal sin fin, y un contexto para pararlo.", "titulo": "El dispensador de turnos"}}
```

`turnos` es un **generador**: una función que devuelve un canal y, detrás, una goroutine que lo va llenando mientras alguien recoja. Como no tiene fin, esa goroutine nunca acabaría sola: si `main` se fuera sin avisar, se quedaría atascada en `sale <- n` para siempre, la fuga del capítulo 19. Por eso cada entrega va dentro de un `select` con `ctx.Done()`: o entrega el número siguiente, o se entera de que la han anulado y vuelve. Al volver, el `defer close(sale)` cierra el canal. Escribe `goroutines vivas: 1`: solo queda `main`.

Fíjate en el paso 18. `main` todavía no ha escrito el turno 1, y `turnos` ya tiene preparado el 2 y espera a que alguien lo recoja. Un generador va siempre un paso por delante.


### 6 · Los resultados, en orden

:::{tip} Predice
Tres cocineros preparan tres comandas a la vez, y no se sabe cuál acabará antes. ¿En qué orden quedan en `listas`?
:::

```go
package main

import (
	"fmt"
	"strings"
	"sync"
)

func main() {
	comandas := []string{"bravas", "caldo", "flan"}
	listas := make([]string, len(comandas))
	var wg sync.WaitGroup
	for i, c := range comandas {
		wg.Go(func() {
			listas[i] = strings.ToUpper(c)
		})
	}
	wg.Wait()
	fmt.Println(listas)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-6.json", "config": {"nombres": {"goroutine 1": "cocinero 1", "goroutine 2": "cocinero 2", "goroutine 3": "cocinero 3"}, "etiqueta": "por índice", "idea": "Tres goroutines, tres casillas.", "titulo": "Cada comanda en su casilla"}}
```

Cada cocinero escribe en **su** casilla, `listas[i]`, y ninguna otra goroutine la toca. No hay carrera (capítulo 18), aunque las tres escriban en el mismo *slice* a la vez: cada una escribe en un sitio distinto de la memoria. El orden no depende de quién acaba antes, sino del índice, y el resultado es siempre `[BRAVAS CALDO FLAN]`.

Cada goroutine se lleva la `i` y la `c` de su vuelta (capítulo 15). Es la forma más sencilla de repartir un trabajo y recoger los resultados en orden, sin ningún canal: `wg.Wait()` garantiza que, cuando `main` lee `listas`, las tres ya han escrito.


### 7 · El primer error para a todos

:::{tip} Predice
Dos peladores sacan patatas del mismo saco, y pelar una cuesta un segundo. La tercera patata está podrida. ¿Qué escribe `main`? ¿Se queda algún pelador pelando las patatas que quedan?
:::

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func pelar(ctx context.Context, patatas <-chan string, parar context.CancelCauseFunc, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range patatas {
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return
		}
		if p == "podrida" {
			parar(errors.New("había una patata podrida"))
			return
		}
	}
}

func main() {
	ctx, parar := context.WithCancelCause(context.Background())
	patatas := make(chan string, 6)
	for _, p := range []string{"buena", "buena", "podrida", "buena", "buena", "buena"} {
		patatas <- p
	}
	close(patatas)
	var wg sync.WaitGroup
	wg.Add(2)
	go pelar(ctx, patatas, parar, &wg)
	go pelar(ctx, patatas, parar, &wg)
	wg.Wait()
	fmt.Println("parado:", context.Cause(ctx))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/20-patrones-7.json", "config": {"etiqueta": "primer error", "idea": "Una patata podrida para a los dos peladores.", "titulo": "¡Alto, que hay una podrida!", "nombres": {"pelar": "pelador 1", "pelar 2": "pelador 2"}, "notas": {"48": "`ctx.Done()` ya está cerrado: `pelador 2` entra en ese caso y vuelve, sin pelar esa patata. Antes de irse, hace lo que tenía pendiente, `wg.Done()`, que resta uno en `wg` de `main`: ya no falta ninguna. Le toca a `main`."}}}
```

Los dos peladores comparten el mismo contexto, `ctx`, y los dos tienen `parar`, la función que lo anula con un motivo (capítulo 19). Mientras pelan, cada uno mira `ctx.Done()` en un `select`. El que encuentra la patata podrida llama a `parar` con el error y se va. El otro se entera en su `select` siguiente, deja la patata que tenía en la mano y se va también. Las que quedan en el saco no las toca nadie. `main` espera a los dos y escribe el motivo, que da `context.Cause(ctx)`: `parado: había una patata podrida`.

::::{div}
:class: afondo
**`errgroup`.** Este patrón es tan corriente que tiene un paquete propio, `errgroup`, en `golang.org/x/sync`: un módulo del equipo de Go, pero fuera de la biblioteca estándar (los módulos llegan en el capítulo 23). `errgroup.WithContext` da un grupo y un contexto; cada tarea se lanza con `g.Go` y devuelve un `error`. Si una devuelve un error, el contexto se anula, y `g.Wait()` espera a todas y devuelve el primer error. Además, `g.SetLimit(k)` hace de semáforo: nunca hay más de `k` tareas en marcha. Es el ejercicio 8.
::::


:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Repartir entre $k$ | $k$ goroutines que recogen del mismo canal | un `ThreadPoolExecutor(k)`; su `map` devuelve los resultados en orden | $k$ hilos y un canal; la biblioteca estándar no trae un reparto hecho |
| Juntar varias entradas | una goroutine por entrada, que vuelca en un canal | una `queue.Queue` en la que escriben varios hilos | el canal de la biblioteca estándar es `mpsc`, *multiple producer, single consumer*: se clona el emisor, `tx.clone()`, uno por hilo |
| Limitar a $k$ a la vez | un canal con $k$ huecos | `asyncio.Semaphore(k)` | no hay semáforo en la biblioteca estándar: se cuenta a mano |
| El primer error para a todos | un contexto con `WithCancelCause`, o `errgroup` | `asyncio.TaskGroup` (desde Python 3.11) anula las demás tareas | no hay nada hecho: se avisa a mano |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** El *pipeline* más famoso son las tuberías de Unix: `ls | sort | head` encadena tres programas, y cada uno pasa su salida al siguiente. Las propuso Doug McIlroy en los Bell Labs, las programó Ken Thompson, y aparecen por primera vez en el manual de la versión 3 de Unix, de febrero de 1973. En Go, Rob Pike enseñó el generador y el *fan-in* en su charla «Go Concurrency Patterns», en el Google I/O de junio de 2012. Sameer Ajmani escribió la guía del *pipeline*, con el *fan-out*, el *fan-in* y la cancelación, en el blog de Go el 13 de marzo de 2014 ([«Go Concurrency Patterns: Pipelines and cancellation»](https://go.dev/blog/pipelines)).
- **Matemáticas.** Con $n$ tareas iguales de $t$ segundos y $k$ trabajadores, hacen falta $\lceil n/k \rceil$ rondas, y el trabajo dura $\lceil n/k \rceil \cdot t$. Seis patatas entre 3 cocineros: $\lceil 6/3 \rceil = 2$ segundos; cuatro pizzas en 2 hornos: $\lceil 4/2 \rceil = 2$. Con 7 patatas serían 3 segundos: la séptima hace una ronda ella sola.
- **Cuentas.** En una cadena, una pieza tarda la suma de todas las etapas, pero, una vez en marcha, sale una pieza cada tanto como tarda la **etapa más lenta**. Si traer cuesta 1 s, pelar 3 s y cortar 2 s, la primera patata sale a los 6 s, y después, una cada 3 s: 10 patatas tardan $6 + 9 \cdot 3 = 33$ segundos, frente a los $10 \cdot 6 = 60$ de hacerlas una a una. Para ir más deprisa hay que reforzar la etapa lenta: poner varios peladores, un *fan-out* dentro de la cadena (ejercicio 7).

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"En Rust, el canal de la biblioteca estándar es mpsc: muchos emisores, un solo receptor. Para juntar varias entradas, cada hilo se lleva un clon del emisor."}
]}
```

## La grieta

En esta parte ha habido hasta seis goroutines a la vez, y un servidor de verdad tiene miles. Pero el ordenador solo tiene unos pocos núcleos. ¿Quién decide qué goroutine trabaja en cada momento, y en qué núcleo? ¿Por qué una goroutine cuesta tan poco y un hilo del sistema tanto? Es el **planificador** de Go, y con él empieza la última parte del libro: Go por dentro y como profesional.

## Ejercicios

1. **Predice.** En el apartado 2 hay 7 patatas y 3 cocineros. ¿Cuánto tarda? ¿Y con 6 patatas y 4 cocineros?

2. **Una etapa más.** Añade a la cadena del apartado 1 una etapa, `lavar`, entre `traer` y `pelar`. Debe escribir `patata lavada pelada y cortada` y `zanahoria lavada pelada y cortada`.

3. **Predice.** En el apartado 4, `hornos` pasa a tener 1 hueco. ¿Cuánto tarda? ¿Y con 4 huecos?

4. **¿Quién cierra?** En el apartado 3, alguien quita la goroutine `cierra` y escribe `wg.Wait()` y `close(sale)` directamente en `juntar`, justo antes de `return sale`. ¿Qué pasa?

5. **Sin avisar.** En el apartado 5, `main` no llama a `cancel()`: la línea se cambia por `_ = cancel`. ¿Qué escribe al final?

6. **Contar en orden.** Escribe `func contar(textos []string) []int`, que cuente las letras de cada texto con una goroutine por texto y devuelva los resultados en el mismo orden. `contar([]string{"caña", "pan", "té"})` debe dar `[4 3 2]`.

::::{div}
:class: afondo
7. **Dos peladores en la cadena.** En el apartado 1, pela con dos goroutines que recogen del mismo canal y junta sus salidas con `juntar`, la del apartado 3, antes de `cortar`. ¿Siguen saliendo las verduras en el mismo orden?

8. **Con `errgroup`.** Reescribe el apartado 7 con `golang.org/x/sync/errgroup`. Necesitas un módulo: `go mod init cocina` y `go get golang.org/x/sync`.
::::

## Solucionario

1. 3 segundos: $\lceil 7/3 \rceil = 3$ rondas, y en la tercera solo pela uno. Con 4 cocineros, 2 segundos: $\lceil 6/4 \rceil = 2$, y en la segunda ronda dos cocineros no tienen nada que hacer.

2. `lavar` es como `pelar`, con otro añadido:

   ```text
   func lavar(entra <-chan string) <-chan string {
       sale := make(chan string)
       go func() {
           for v := range entra {
               lavada := v + " lavada"
               sale <- lavada
           }
           close(sale)
       }()
       return sale
   }
   ```

   Y en `main`: `for v := range cortar(pelar(lavar(traer("patata", "zanahoria"))))`.

3. Con 1 hueco, 4 segundos: las pizzas entran de una en una. Con 4 huecos, 1 segundo: entran todas a la vez, y el semáforo no limita nada.

4. Se atasca: `fatal error: all goroutines are asleep - deadlock!`. `juntar` espera a las goroutines que vuelcan, y estas esperan a que alguien recoja de `sale`; pero `main` no puede recoger, porque sigue dentro de `juntar`, esperando. Por eso la espera y el cierre van en su propia goroutine.

5. `turno 1`, `turno 2`, `turno 3` y `goroutines vivas: 2`. `turnos` se queda para siempre en el `select`, con el 4 en la mano, esperando a alguien que lo recoja: una fuga.

6. Por ejemplo, con `unicode/utf8` (capítulo 7):

   ```text
   func contar(textos []string) []int {
       n := make([]int, len(textos))
       var wg sync.WaitGroup
       for i, t := range textos {
           wg.Go(func() {
               n[i] = utf8.RuneCountInString(t)
           })
       }
       wg.Wait()
       return n
   }
   ```

   Con `len(t)` saldría `[5 3 3]`: `ñ` y `é` ocupan dos bytes cada una.

7. Por ejemplo:

   ```text
   verduras := traer("patata", "zanahoria")
   for v := range cortar(juntar(pelar(verduras), pelar(verduras))) {
       fmt.Println(v)
   }
   ```

   Cada `pelar` pone en marcha su goroutine, y las dos recogen del mismo canal. Salen las dos verduras, pero el orden ya no está garantizado: depende de cuál de los dos peladores acaba antes. Con varios trabajadores en una etapa, la cadena gana velocidad y pierde el orden.

8. Por ejemplo:

   ```text
   g, ctx := errgroup.WithContext(context.Background())
   for range 2 {
       g.Go(func() error {
           for p := range patatas {
               select {
               case <-time.After(time.Second):
               case <-ctx.Done():
                   return nil
               }
               if p == "podrida" {
                   return errors.New("había una patata podrida")
               }
           }
           return nil
       })
   }
   fmt.Println("parado:", g.Wait())
   ```

   Escribe `parado: había una patata podrida`. Ya no hace falta `wg`, ni pasar `parar` a cada goroutine: el grupo espera, anula y guarda el primer error.
