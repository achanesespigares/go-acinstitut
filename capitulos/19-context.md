---
title: Cuando se atasca
subtitle: bloqueos y context
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

La mesa 4 ha pedido un caldo. A los dos minutos, se levanta y se va. Si nadie avisa a la cocina, el cocinero sigue con el caldo, lo saca a la ventanilla… y se queda ahí, con el plato en la mano, esperando a un camarero que no va a venir. Mientras tanto, no cocina nada más.

En un restaurante bien llevado, el camarero grita «**¡anula la 4!**» y la cocina lo deja. Y hay comandas que llevan su propio plazo: «si el arroz no está en veinte minutos, se anula».

## La pregunta

En el capítulo 17, un `select` con `time.After` dejaba de esperar a una goroutine, pero la goroutine seguía allí, atascada para siempre: una **fuga**. Y en el 18, dos goroutines se esperaban la una a la otra. ¿Cómo se le dice a una goroutine que lo deje? ¿Y a diez a la vez? ¿Y cómo se pone un plazo a todo un trabajo?

## La idea

Go tiene un paquete para eso, `context`. Un **contexto** es un aviso que se pasa a todas las goroutines de un trabajo. Mientras está vivo, trabajan; cuando se **anula**, su canal `Done()` se cierra, y todas las que lo miran se enteran a la vez (un cierre lo ven todas, capítulo 17).

| Se escribe | Qué quiere decir |
|---|---|
| `ctx, cancel := context.WithCancel(padre)` | un contexto nuevo, y la función que lo anula |
| `ctx, cancel := context.WithTimeout(padre, 3*time.Second)` | lo mismo, y además se anula solo a los 3 segundos |
| `defer cancel()` | anularlo al acabar, pase lo que pase |
| `case <-ctx.Done():` | en un `select`: si se anula, ve por aquí |
| `ctx.Err()` | `nil` mientras está vivo; si no, por qué se anuló |
| `context.Background()` | el contexto de fondo, que nunca se anula: la raíz de todos |

## Construcción

### 1 · La fuga

:::{tip} Predice
Es el programa del capítulo 17, pero `main` no acaba enseguida: espera 4 segundos más y cuenta las goroutines vivas con `runtime.NumGoroutine()`. ¿Cuántas hay?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

func cocinar(plato string, segundos int, ventanilla chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	ventanilla <- plato
}

func main() {
	caliente := make(chan string)
	go cocinar("caldo", 5, caliente)
	select {
	case p := <-caliente:
		fmt.Println("sale", p)
	case <-time.After(3 * time.Second):
		fmt.Println("el caldo tarda demasiado: sirvo pan")
	}
	time.Sleep(4 * time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-1.json", "config": {"etiqueta": "fuga", "idea": "main deja de esperar el caldo. ¿Y cocinar?", "titulo": "El caldo que nadie recoge"}}
```

Escribe `goroutines vivas: 2`: `main` y `cocinar`. En el segundo 5, `cocinar` tiene el caldo y quiere entregarlo, pero ya nadie recoge de `caliente`. Se queda esperando para siempre.

Go no dice nada. Solo detecta un atasco cuando **todas** las goroutines esperan (capítulos 15 y 18). Aquí `main` sigue trabajando, así que `cocinar` se queda atascada en silencio. En un servidor que deja una goroutine así en cada petición, las fugas se acumulan: cada goroutine empieza con 2 KB de pila (capítulo 5), y un millón de peticiones son 2 GB de memoria que no se recupera nunca.

### 2 · Anular: `context.WithCancel`

:::{tip} Predice
`cocinar` recibe `ctx` y espera a dos cosas: a que pasen 5 segundos o a que se anule `ctx`. A los 2 segundos, `main` llama a `cancel()`. ¿Qué escribe `cocinar`?
:::

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func cocinar(ctx context.Context, plato string, hecho chan string) {
	select {
	case <-time.After(5 * time.Second):
		hecho <- plato
	case <-ctx.Done():
		fmt.Println("cocina: deja el", plato, "-", ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	hecho := make(chan string)
	go cocinar(ctx, "caldo", hecho)
	time.Sleep(2 * time.Second)
	fmt.Println("la mesa 4 se va")
	cancel()
	time.Sleep(time.Second)
	fmt.Println("fin del servicio")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-2.json", "config": {"etiqueta": "WithCancel", "idea": "main anula el contexto. ¿Cómo se entera cocinar?", "titulo": "¡Anula la 4!"}}
```

Escribe `la mesa 4 se va`, `cocina: deja el caldo - context canceled` y `fin del servicio`. `cancel()` anula `ctx`, se cierra `ctx.Done()`, y el `select` de `cocinar` entra en ese caso.

Fíjate en que `main` no toca a `cocinar`: no puede pararla desde fuera. Solo le **avisa**, y es `cocinar` quien mira el aviso y decide irse. En Go, una goroutine no se mata: se le pide que acabe.

`context.WithCancel` recibe un contexto padre (aquí, `context.Background()`, el de fondo) y devuelve dos cosas: el contexto nuevo y la función que lo anula. Por costumbre, el contexto se llama `ctx` y va **el primero** en los parámetros de la función.

### 3 · Con plazo: `context.WithTimeout`

:::{tip} Predice
El caldo tarda 5 segundos y el contexto tiene un plazo de 3. Esta vez `cocinar` también mira `ctx`. ¿Cuántas goroutines quedan vivas al final?
:::

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func cocinar(ctx context.Context, plato string, segundos int, hecho chan string) {
	select {
	case <-time.After(time.Duration(segundos) * time.Second):
		hecho <- plato
	case <-ctx.Done():
		return
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	hecho := make(chan string)
	go cocinar(ctx, "caldo", 5, hecho)
	select {
	case p := <-hecho:
		fmt.Println("sale", p)
	case <-ctx.Done():
		fmt.Println("anulado:", ctx.Err())
	}
	time.Sleep(time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-3.json", "config": {"etiqueta": "WithTimeout", "idea": "El plazo vence. ¿Quién se entera?", "titulo": "Si en tres minutos no está"}}
```

Escribe `anulado: context deadline exceeded` y `goroutines vivas: 1`. A los 3 segundos, `ctx` se anula solo. Se enteran **las dos** goroutines: `main`, que deja de esperar el caldo, y `cocinar`, que deja el caldo y se va. Se acabó la fuga del apartado 1.

`ctx.Err()` dice por qué se anuló: `context canceled` si alguien llamó a `cancel`, y `context deadline exceeded` si venció el plazo.

Aunque el plazo lo anule solo, `cancel` hay que llamarlo igual: por eso el `defer cancel()` justo después. Si el trabajo acaba antes del plazo, `cancel` libera el reloj que el contexto lleva dentro. Si se te olvida, `go vet` avisa (ejercicio 4).

### 4 · Un aviso para todos

:::{tip} Predice
Tres cocineros con el mismo `ctx`, que vence a los 3 segundos: caldo de 1, guiso de 4 y pan de 2. ¿Qué escribe cada uno?
:::

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func cocinar(ctx context.Context, plato string, segundos int, wg *sync.WaitGroup) {
	defer wg.Done()
	select {
	case <-time.After(time.Duration(segundos) * time.Second):
		fmt.Println("listo:", plato)
	case <-ctx.Done():
		fmt.Println("anulado:", plato)
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar(ctx, "caldo", 1, &wg)
	go cocinar(ctx, "guiso", 4, &wg)
	go cocinar(ctx, "pan", 2, &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-4.json", "config": {"etiqueta": "todos a la vez", "idea": "Un solo contexto para tres goroutines.", "titulo": "La comanda entera"}}
```

Escribe `listo: caldo`, `listo: pan` y `anulado: guiso`. Los tres miran el mismo `ctx`; los dos rápidos acaban antes del plazo, y el guiso se entera de que se anula a los 3 segundos.

Da igual que sean tres goroutines o mil: un solo `cancel` (o un solo plazo) las avisa a todas, porque cerrar un canal lo ven todas las que esperan en él. Eso es lo que no se podía hacer entregando valores por un canal, uno por cada goroutine.

### 5 · Un trabajo sin fin, con fin de turno

:::{tip} Predice
`camarero` atiende pedidos en un `for` sin condición. `main` le pasa dos y llama a `cancel()`. ¿Acaba?
:::

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func camarero(ctx context.Context, pedidos chan string) {
	for {
		select {
		case p := <-pedidos:
			fmt.Println("lleva", p)
		case <-ctx.Done():
			fmt.Println("camarero: se acabó el turno")
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	pedidos := make(chan string)
	go camarero(ctx, pedidos)
	pedidos <- "bravas"
	pedidos <- "croquetas"
	cancel()
	time.Sleep(time.Second)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-5.json", "config": {"nombres": {"camarero": "camarero"}, "etiqueta": "for + ctx.Done()", "idea": "Un bucle que sirve pedidos hasta que se acaba el turno.", "titulo": "El turno del camarero"}}
```

Escribe `lleva bravas`, `lleva croquetas` y `camarero: se acabó el turno`. Es el bucle del apartado 4 del capítulo 17, con `ctx.Done()` en lugar de un canal `cierre` hecho a mano. Esta es la forma de casi todas las goroutines que trabajan sin fin, como un servidor: un `for` con un `select`, y en el `select`, siempre, un caso para `ctx.Done()`.

::::{div}
:class: afondo
### 6 · El árbol de contextos

:::{tip} Predice
`servicio` es el contexto del servicio de la noche; `mesa4` y `mesa7` son hijos suyos. Primero se va la mesa 4 (`irse()`), y después se cierra el servicio (`cerrar()`). ¿Qué escribe cada `Println`?
:::

```go
package main

import (
	"context"
	"fmt"
)

func main() {
	servicio, cerrar := context.WithCancel(context.Background())
	mesa4, irse := context.WithCancel(servicio)
	mesa7, irse7 := context.WithCancel(servicio)
	defer irse7()
	irse()
	fmt.Println(servicio.Err(), mesa4.Err(), mesa7.Err())
	cerrar()
	fmt.Println(servicio.Err(), mesa4.Err(), mesa7.Err())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-6.json", "config": {"etiqueta": "padres e hijos", "idea": "Anular a un hijo, y después al padre.", "titulo": "El servicio y sus mesas"}}
```

Escribe `<nil> context canceled <nil>` y después `context canceled context canceled context canceled`. Anular un hijo no toca al padre ni a sus hermanos. Anular el padre anula a todos sus hijos, y a los hijos de sus hijos.

Los contextos forman un **árbol**: cada uno tiene un padre, y la raíz es `context.Background()`. Un trabajo grande (una petición a un servidor) tiene su contexto, y cada parte (una consulta a la base de datos, una llamada a otro servicio) usa un hijo, quizá con un plazo más corto. Si se anula la petición, se anula todo lo que cuelga de ella.

Un hijo no puede vivir más que su padre: si el padre vence a los 2 segundos, un hijo con plazo de 5 se anula también a los 2 (ejercicio 7). Lo dice la documentación de `context`: si el plazo del padre ya es anterior, el del hijo no cuenta.

### 7 · Con motivo: `WithCancelCause`

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrSeVa = errors.New("el cliente se ha ido")

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(ErrSeVa)
	fmt.Println(ctx.Err())
	fmt.Println(context.Cause(ctx))
	fmt.Println(errors.Is(context.Cause(ctx), ErrSeVa))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/19-context-7.json", "config": {"etiqueta": "Cause", "idea": "Anular, y decir por qué.", "titulo": "El cliente se ha ido"}}
```

`ctx.Err()` solo puede decir `context canceled` o `context deadline exceeded`. Con `context.WithCancelCause`, la función que anula recibe un error con el motivo, y `context.Cause(ctx)` lo devuelve: `el cliente se ha ido`. Como es un error de verdad, `errors.Is` lo reconoce (capítulo 12).
::::

**Tres costumbres de `context`**, que vienen de la documentación del paquete:

- `ctx` va el primero en los parámetros, y no se guarda dentro de un `struct`: se pasa a cada función que lo necesita.
- Cada `WithCancel` o `WithTimeout` lleva su `cancel`, y se llama siempre, normalmente con `defer cancel()`. `go vet` lo comprueba.
- Un contexto también puede llevar valores (`context.WithValue`), pero solo datos de la petición que viajan con ella, como quién la hizo; no para pasar parámetros a escondidas.

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Pedir que lo deje | `context.WithCancel`, y la goroutine mira `ctx.Done()` | con hilos, un `threading.Event` que el hilo mira; con `asyncio`, `tarea.cancel()`, que lanza `CancelledError` dentro de la tarea | no hay nada en la biblioteca estándar: se avisa a mano, con un `AtomicBool` o cerrando un canal |
| Un plazo para todo un trabajo | `context.WithTimeout` | `async with asyncio.timeout(3):`, que lanza `TimeoutError` | se usa una biblioteca aparte, como `tokio` |
| Parar desde fuera, a la fuerza | no se puede | no se puede, con hilos | no se puede |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En los tres, un hilo o una goroutine no se mata desde fuera: se le avisa, y acaba él.
:::

## Conexiones

- **Historia.** En los servidores de Google, cada petición se atiende en su goroutine, y esta lanza otras para la base de datos y otros servicios. Para avisarlas a todas a la vez, en Google hicieron el paquete `context`; Sameer Ajmani lo presentó en el blog de Go el 29 de julio de 2014 ([«Go Concurrency Patterns: Context»](https://go.dev/blog/context)). Desde [Go 1.7](https://go.dev/doc/go1.7#context), en 2016, está en la biblioteca estándar.
- **Matemáticas.** Cada contexto tiene un solo padre, y todos cuelgan de `context.Background()`: es un **árbol** con raíz. Anular un contexto anula su **subárbol**, él y todos los que cuelgan de él, y nada más. Un árbol de $n$ nodos tiene $n - 1$ aristas, una por cada hijo: cada `WithCancel` añade un nodo y una arista.
- **Cuentas.** Una goroutine atascada empieza con 2 KB de pila. Una fuga por petición, a 1000 peticiones por segundo, son $1000 \cdot 3600 = 3{,}6$ millones de goroutines en una hora: más de 7 GB.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"En Rust, join espera a un hilo y un canal se acaba cuando no queda nadie al otro lado. Avisar a un hilo de que lo deje se hace a mano."}
]}
```

## La grieta

Ya hay todas las piezas: goroutines, canales, `select`, candados y contextos. Pero hasta ahora cada programa las monta a su manera. ¿Hay formas de montarlas que se repiten, como las recetas de base de una cocina? Una cadena de puestos, en la que cada uno hace una cosa y pasa el plato al siguiente; o diez cocineros que se reparten una montaña de patatas. Son los **patrones** de la concurrencia, y el *pipeline* prometido en el capítulo 16.

## Ejercicios

1. **Predice.** En el apartado 4, el plazo pasa a ser de 5 segundos. ¿Qué escribe?

2. **Arregla la fuga.** Reescribe el apartado 1 con un contexto con plazo de 3 segundos, de modo que `cocinar` no se quede atascada ni esperando el caldo ni entregándolo. Al final debe escribir `goroutines vivas: 1`.

3. **Predice.** ¿Qué escribe?

   ```text
   ctx, cancel := context.WithCancel(context.Background())
   fmt.Println(ctx.Err())
   cancel()
   cancel()
   fmt.Println(ctx.Err())
   ```

4. **Sin `cancel`.** ¿Qué dice `go vet` de este programa?

   ```text
   ctx, _ := context.WithTimeout(context.Background(), time.Second)
   fmt.Println(ctx.Err())
   ```

5. **Contar hasta el plazo.** Una goroutine entrega un plato cada segundo, sin fin. Escribe un `main` que cuente los platos que llegan hasta que vence un contexto con plazo de 3,5 segundos.

6. **Predice.** `servicio` se anula a mano a los 3 segundos; `mesa4` es hijo suyo, con un plazo de 1 segundo. ¿Qué escribe a los 2 segundos `fmt.Println(servicio.Err(), mesa4.Err())`?

::::{div}
:class: afondo
7. **El plazo del hijo.** El padre tiene un plazo de 2 segundos, y su hijo, uno de 5. ¿Cuándo se anula el hijo, y qué dice su `Err()`?

8. **Recoger la mesa.** `context.AfterFunc(ctx, f)` ejecuta `f`, en su propia goroutine, cuando se anula `ctx`. Escribe un programa que escriba `la mesa 4 pide la cuenta`, anule el contexto, y que entonces, sola, aparezca la línea `recoger la mesa 4`.
::::

## Solucionario

1. `listo: caldo`, `listo: pan` y `listo: guiso`: el guiso acaba en el segundo 4, antes del plazo.

2. `cocinar` mira `ctx` mientras cocina y también mientras entrega:

   ```text
   func cocinar(ctx context.Context, plato string, segundos int, ventanilla chan string) {
       select {
       case <-time.After(time.Duration(segundos) * time.Second):
       case <-ctx.Done():
           return
       }
       select {
       case ventanilla <- plato:
       case <-ctx.Done():
       }
   }

   func main() {
       ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
       defer cancel()
       caliente := make(chan string)
       go cocinar(ctx, "caldo", 5, caliente)
       select {
       case p := <-caliente:
           fmt.Println("sale", p)
       case <-ctx.Done():
           fmt.Println("el caldo tarda demasiado: sirvo pan")
       }
       time.Sleep(4 * time.Second)
       fmt.Println("goroutines vivas:", runtime.NumGoroutine())
   }
   ```

   Basta con el primer `select` para este caso, pero el segundo protege la entrega: si el caldo saliera justo cuando `main` se rinde, `cocinar` no se quedaría con él en la mano.

3. `<nil>` y `context canceled`. Llamar a `cancel` dos veces no pasa nada: después de la primera, las demás no hacen nada (cerrar dos veces un canal, en cambio, es un pánico: capítulo 16).

4. `the cancel function returned by context.WithTimeout should be called, not discarded, to avoid a context leak`.

5. Por ejemplo:

   ```text
   ctx, cancel := context.WithTimeout(context.Background(), 3500*time.Millisecond)
   defer cancel()
   n := 0
   for {
       select {
       case <-platos:
           n++
       case <-ctx.Done():
           fmt.Println(n)
           return
       }
   }
   ```

   Escribe `3`.

6. `<nil> context deadline exceeded`. El hijo vence a su plazo, a 1 segundo, y eso no toca al padre.

7. A los 2 segundos, con `context deadline exceeded`: se anula con su padre, aunque su propio plazo sea más largo.

8. Por ejemplo:

   ```text
   ctx, cancel := context.WithCancel(context.Background())
   context.AfterFunc(ctx, func() {
       fmt.Println("recoger la mesa 4")
   })
   fmt.Println("la mesa 4 pide la cuenta")
   cancel()
   time.Sleep(time.Second)
   ```

   El `time.Sleep` da tiempo a la goroutine de `AfterFunc` para escribir antes de que acabe `main`.
