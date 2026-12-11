---
title: select
subtitle: esperar a varios
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

La jefa de cocina tiene delante dos ventanillas: la de la cocina caliente y la de la fría. Cada una tiene su campanilla. Ella no se queda mirando solo una: atiende a **la primera que suene**. Y lleva un reloj de cocina: si el caldo de la mesa 4 no sale en tres minutos, le sirve pan mientras tanto.

A veces solo se asoma: mira si hay algo en la repisa y, si no hay nada, sigue con otra cosa, sin esperar.

## La pregunta

En el capítulo 16, `p := <-hecho` esperaba a **un** canal. ¿Cómo se espera a varios a la vez y se atiende al primero que esté listo? ¿Y cómo se le pone un límite de tiempo a esa espera?

## La idea

`select` es un `switch` de canales. Cada `case` es entregar o recoger por un canal. El `select` espera hasta que alguno se pueda hacer, y entra en ese.

| Se escribe | Qué quiere decir |
|---|---|
| `select { case p := <-caliente: … case p := <-fria: … }` | espera a la vez a los dos; entra en el primero que esté listo |
| `case <-time.After(3 * time.Second):` | un reloj: es un canal que da la señal pasados 3 segundos |
| `default:` | si no hay nada listo, no espera: va aquí |
| varios listos a la vez | elige uno al azar |
| `select {}` | sin casos: espera para siempre |

## Construcción

### 1 · Dos ventanillas

:::{tip} Predice
El caldo sale a los 2 segundos por la ventanilla caliente, y la ensalada al segundo por la fría. ¿En qué orden escribe `main`?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, segundos int, ventanilla chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	ventanilla <- plato
}

func main() {
	caliente := make(chan string)
	fria := make(chan string)
	go cocinar("caldo", 2, caliente)
	go cocinar("ensalada", 1, fria)
	for range 2 {
		select {
		case p := <-caliente:
			fmt.Println("de la cocina caliente:", p)
		case p := <-fria:
			fmt.Println("de la cocina fría:", p)
		}
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-1.json","config":{"etiqueta":"select","idea":"main espera a dos canales a la vez. ¿Cuál atiende primero?","titulo":"Dos campanillas"}}
```

Escribe primero `de la cocina fría: ensalada` y después `de la cocina caliente: caldo`. Fíjate en lo que hace el `select` cada vuelta: primero **prepara sus casos**, uno a uno (el visualizador para en cada `case`), y después, como ninguno está listo, `main` se queda esperando a los dos a la vez. Al segundo 1 llega la ensalada por `fria`, y `main` entra en ese caso.

En el capítulo 16, tres cocineros entregaban por **el mismo** canal, y `main` no sabía de quién venía cada plato. Aquí cada uno tiene su canal, y el caso en el que entra dice de dónde vino.

### 2 · Con un reloj

:::{tip} Predice
El caldo tarda 5 segundos. El `select` tiene otro caso: `time.After(3 * time.Second)`. ¿Qué escribe?
:::

```go
package main

import (
	"fmt"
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
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-2.json","config":{"etiqueta":"time.After","idea":"El caldo y el reloj compiten. ¿Quién llega antes?","titulo":"Si en tres minutos no sale"}}
```

`time.After(3 * time.Second)` devuelve un canal por el que, pasados 3 segundos, llega la hora. Es un caso más del `select`: a los 3 segundos está listo, antes que el caldo, y `main` escribe `el caldo tarda demasiado: sirvo pan`.

Mira lo que le pasa a `cocinar`: cuando por fin tenga el caldo, a los 5 segundos, intentará entregarlo, y ya no habrá nadie al otro lado. Aquí no importa, porque `main` acaba y con ella el programa. En un programa que sigue en marcha, esa goroutine se quedaría esperando para siempre, ocupando memoria: es una **fuga**. El arreglo es sencillo (ejercicio 3), y el capítulo 19 vuelve sobre ello.

### 3 · Mirar sin esperar: `default`

:::{tip} Predice
`mira` tiene un `select` con un caso y un `default`. Se la llama dos veces: con la repisa vacía y con el caldo dentro. ¿Qué escribe cada vez?
:::

```go
package main

import "fmt"

func mira(repisa chan string) {
	select {
	case p := <-repisa:
		fmt.Println("hay", p)
	default:
		fmt.Println("nada todavía")
	}
}

func main() {
	repisa := make(chan string, 1)
	mira(repisa)
	repisa <- "caldo"
	mira(repisa)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-3.json","config":{"etiqueta":"default","idea":"La primera vez no hay nada. ¿Espera?","titulo":"Asomarse a la repisa"}}
```

La primera vez, `repisa` está vacía: el caso no está listo y, como hay `default`, el `select` **no espera**: va a `default` y escribe `nada todavía`. La segunda, el caldo ya está en la repisa, y entra en el caso: `hay caldo`.

Con `default`, un `select` nunca espera. Sirve para mirar si hay algo y seguir trabajando si no lo hay, y también para intentar entregar sin quedarse parado (ejercicio 4).

### 4 · Un bucle y un aviso de cierre

:::{tip} Predice
`cocina` entrega dos platos y, después, cierra el canal `cierre`. `main` repite un `select` con los dos canales. ¿Cuándo acaba?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocina(platos chan string, cierre chan bool) {
	for _, p := range []string{"caldo", "pan"} {
		time.Sleep(time.Second)
		platos <- p
	}
	time.Sleep(time.Second)
	close(cierre)
}

func main() {
	platos := make(chan string)
	cierre := make(chan bool)
	go cocina(platos, cierre)
	for {
		select {
		case p := <-platos:
			fmt.Println("sale", p)
		case <-cierre:
			fmt.Println("cocina cerrada")
			return
		}
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-4.json","config":{"etiqueta":"for + select","idea":"main repite el select. ¿Qué le hace salir?","titulo":"Hasta que cierre la cocina"}}
```

`for { select { … } }` es la forma de atender a varios canales una y otra vez. `main` recibe el caldo y el pan por `platos`, y acaba cuando `cocina` cierra `cierre`: recoger de un canal cerrado no espera (capítulo 16), así que ese caso se pone listo, `main` escribe `cocina cerrada` y sale con `return`.

Fíjate en que por `cierre` no se entrega nada: **se cierra**. Un valor entregado lo recoge una sola goroutine; un cierre lo ven todas las que esperan en ese canal, a la vez. Por eso cerrar un canal es la manera de avisar a muchas goroutines de que se acabó.

### 5 · Un `select` vacío

```go
package main

import "fmt"

func main() {
	fmt.Println("abro")
	select {}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-5.json","config":{"etiqueta":"select {}","idea":"Un select sin ningún caso. ¿A qué espera?","titulo":"Nada que atender"}}
```

`select {}` no tiene casos, así que nunca hay ninguno listo: espera para siempre. Aquí `main` es la única goroutine, y Go detecta el atasco:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [select (no cases)]:
```

Se usa a propósito en programas que lanzan goroutines que trabajan sin fin (un servidor, por ejemplo) y no quieren que `main` acabe.

::::{div}
:class: afondo
### 6 · Dos listos a la vez

:::{tip} Predice
Las dos repisas tienen un plato antes de llegar al `select`. ¿Por cuál entra?
:::

```go
package main

import "fmt"

func main() {
	caliente := make(chan string, 1)
	fria := make(chan string, 1)
	caliente <- "caldo"
	fria <- "ensalada"
	select {
	case <-caliente:
	case <-fria:
	}
	fmt.Println("en las repisas queda", len(caliente)+len(fria))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-6.json","config":{"etiqueta":"azar","idea":"Los dos casos están listos. ¿Cuál elige?","titulo":"Las dos campanillas a la vez"}}
```

Si hay varios casos listos, el `select` **elige uno al azar**, con la misma probabilidad para cada uno: lo dice [la especificación de Go](https://go.dev/ref/spec#Select_statements). No es el primero que está escrito, ni el que se hizo listo antes.

En el visualizador elige `<-caliente`, y sale siempre así porque su azar es fijo. En tu ordenador puede salir uno u otro: por eso este programa solo escribe lo que no cambia, `en las repisas queda 1`. Si lo repites mil veces, cada caso sale más o menos la mitad.

El azar está puesto a propósito: si el `select` mirase siempre el primer caso, un canal que siempre tuviera algo dejaría a los demás sin atender. Si hace falta dar prioridad a uno, hay que escribirlo (ejercicio 8).

### 7 · Apagar un caso: el canal `nil`

:::{tip} Predice
Las dos cocinas cierran su canal cuando acaban. `main` pone a `nil` el canal que se cierra. ¿Por qué no se queda dando vueltas sin fin?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(platos []string, segundos int, ventanilla chan string) {
	for _, p := range platos {
		time.Sleep(time.Duration(segundos) * time.Second)
		ventanilla <- p
	}
	close(ventanilla)
}

func main() {
	caliente := make(chan string)
	fria := make(chan string)
	go cocinar([]string{"caldo", "guiso"}, 2, caliente)
	go cocinar([]string{"ensalada"}, 3, fria)
	for caliente != nil || fria != nil {
		select {
		case p, ok := <-caliente:
			if !ok {
				caliente = nil
				continue
			}
			fmt.Println("caliente:", p)
		case p, ok := <-fria:
			if !ok {
				fria = nil
				continue
			}
			fmt.Println("fría:", p)
		}
	}
	fmt.Println("las dos cocinas han acabado")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-7.json","config":{"etiqueta":"nil","idea":"Cuando una ventanilla cierra, main la pone a nil.","titulo":"Ventanillas que cierran"}}
```

Un canal cerrado está **siempre** listo: si `main` no hiciera nada, entraría una y otra vez en ese caso, recogiendo `""` y `ok = false`. Por eso, cuando `ok` es `false`, pone ese canal a `nil`.

Un canal `nil` no está nunca listo (capítulo 16, ejercicio 7), así que su caso se queda apagado: el `select` ya solo mira el otro. Cuando los dos son `nil`, la condición del `for` deja de cumplirse y `main` escribe `las dos cocinas han acabado`.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Esperar al primero de varios | `select` | `asyncio.wait(tareas, return_when=FIRST_COMPLETED)`, con tareas de `asyncio` | en la biblioteca estándar, no hay; hace falta una aparte, como `crossbeam` y su `select!` |
| Esperar con un límite | `case <-time.After(t):` | `q.get(timeout=t)`, que lanza `queue.Empty` | `rx.recv_timeout(t)`, que devuelve `Err(Timeout)` |
| Mirar sin esperar | `default:` | `q.get_nowait()` | `rx.try_recv()` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Go, esperar a varias cosas a la vez está en el propio lenguaje, con una palabra; en los otros dos, cada caso tiene su herramienta.
:::

## Conexiones

- **Historia.** En 1975, Edsger Dijkstra publicó en *Communications of the ACM* [«Guarded commands, nondeterminacy and formal derivation of programs»](https://www.cs.utexas.edu/~EWD/transcriptions/EWD04xx/EWD472.html): instrucciones con una **guarda**, una condición, delante, y un `if` que elige entre las que tienen la guarda cierta, sin decir cuál si hay varias. Tres años después, Hoare usó esas guardas en [«Communicating Sequential Processes»](https://www.cis.upenn.edu/~lee/07cis505/Lec/78Hoa.pdf) con una novedad: la guarda podía ser **recoger de otro proceso**. Eso es un `select`: cada `case` es una guarda, y si varias se cumplen, elige cualquiera.
- **Matemáticas.** En el capítulo 15, esperar a que acaben todas las tareas tardaba el **máximo** de sus tiempos; aquí, esperar a la primera tarda el **mínimo**: $\min(2, 1) = 1$ segundo en el apartado 1. Y con dos casos listos, cada uno sale con probabilidad $\tfrac{1}{2}$: que uno no salga nunca en 20 vueltas tiene probabilidad $2 \cdot (\tfrac{1}{2})^{20}$, unas dos entre un millón.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"Hilos y canales mpsc en Rust, que no tiene select en su biblioteca estándar."}
]}
```

## La grieta

Hasta aquí, las goroutines no comparten nada: se pasan los platos por canales, y cada plato tiene un solo dueño cada vez. Pero a veces es más sencillo que todas apunten en **la misma** libreta: un contador de comandas, un mapa con las mesas ocupadas. ¿Qué pasa si dos goroutines escriben en la misma variable a la vez?

## Ejercicios

1. **Tres ventanillas.** Añade al apartado 1 una tercera, `postres`, con un flan de 3 segundos. ¿Qué cambia en el `select` y en el `for`? ¿En qué orden salen?

2. **Predice.** En el apartado 2, el caldo tarda ahora 1 segundo. ¿Qué escribe?

3. **La fuga.** En el apartado 2, `cocinar` se queda esperando para siempre a que alguien recoja el caldo. Arréglalo cambiando una sola línea de `main`.

4. **Entregar sin esperar.** ¿Qué escribe?

   ```text
   repisa := make(chan string, 1)
   for _, p := range []string{"caldo", "pan"} {
       select {
       case repisa <- p:
           fmt.Println("dejo", p)
       default:
           fmt.Println("la repisa está llena:", p, "espera")
       }
   }
   ```

5. **Contar con un límite.** Una goroutine entrega un plato cada segundo, sin fin. Escribe un `main` que cuente los platos que llegan en 3 segundos y medio, con un solo `time.After` antes del `for`, y escriba el total.

6. **Predice.** ¿Qué escribe, y qué pasa después?

   ```text
   go func() {
       time.Sleep(time.Second)
       fmt.Println("cocina: listo")
   }()
   select {}
   ```

::::{div}
:class: afondo
7. **El reloj dentro del bucle.** `cocina` entrega un plato cada segundo, 5 en total, y después no entrega más. ¿Cuánto tarda cada versión en escribir `se acabó`?

   ```text
   // versión A
   for {
       select {
       case p := <-platos:
           fmt.Println("sale", p)
       case <-time.After(2 * time.Second):
           fmt.Println("se acabó")
           return
       }
   }
   ```

   Y la versión B, igual pero con `limite := time.After(2 * time.Second)` antes del `for` y `case <-limite:` dentro.

8. **Prioridad.** `urgente` y `normal` son dos canales. Escribe una función que, si los dos tienen algo, recoja siempre primero de `urgente`. (Pista: dos `select`, uno con `default`.)
::::

## Solucionario

1. Un tercer `case p := <-postres:` en el `select`, y `for range 3`. Salen la ensalada (1 s), el caldo (2 s) y el flan (3 s).

2. `sale caldo`: el caldo llega al segundo 1, antes que el reloj.

3. `caliente := make(chan string, 1)`. Con un hueco en la repisa, `cocinar` deja el caldo y acaba, aunque nadie lo recoja nunca. El canal, con el caldo dentro, lo limpia el recolector cuando nadie lo usa.

4. `dejo caldo` y `la repisa está llena: pan espera`. El primer `case` cabe; el segundo no, y `default` evita que `main` se quede parado.

5. Por ejemplo:

   ```text
   limite := time.After(3500 * time.Millisecond)
   n := 0
   for {
       select {
       case <-platos:
           n++
       case <-limite:
           fmt.Println(n)
           return
       }
   }
   ```

   Escribe `3`: llegan platos a los segundos 1, 2 y 3, y el reloj suena a los 3,5.

6. `cocina: listo` al segundo, y después `fatal error: all goroutines are asleep - deadlock!`. Mientras la otra goroutine duerme, aún puede pasar algo; cuando acaba, ya no queda nadie, y el `select {}` de `main` es un atasco.

7. La A, 7 segundos: cada vuelta hace un `time.After` **nuevo**, y como llega un plato cada segundo, el reloj de 2 segundos no llega a sonar hasta que dejan de llegar platos: 5 + 2. La B, 2 segundos: hay un solo reloj, y suena a los 2 segundos aunque sigan llegando platos.

8. Por ejemplo:

   ```text
   func recoge(urgente, normal chan string) string {
       select {
       case p := <-urgente:
           return p
       default:
       }
       select {
       case p := <-urgente:
           return p
       case p := <-normal:
           return p
       }
   }
   ```

   El primer `select` solo mira `urgente`, y con `default` no espera. Si no había nada urgente, el segundo espera a los dos.
