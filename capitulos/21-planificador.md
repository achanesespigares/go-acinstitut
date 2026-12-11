---
title: El planificador
subtitle: quién cocina en cada momento
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En la cocina hay muchas comandas abiertas y pocos fogones. Una comanda solo avanza cuando alguien la tiene en un fogón; mientras tanto, espera colgada en el gancho que hay al lado, por orden. Si una comanda tiene que esperar a que suba el horno, se aparta, y el fogón queda para otra. Y quien reparte el trabajo es la jefa de cocina, que mira los ganchos y decide qué toca ahora.

En Go, las comandas son las goroutines, y la jefa de cocina es el **planificador** (*scheduler*): una parte del runtime, el código que Go mete en todo ejecutable (capítulo 1).

## La pregunta

Un servidor en Go puede tener cien mil goroutines vivas en un ordenador con 8 núcleos. ¿Quién decide qué goroutine trabaja en cada momento, y en qué núcleo? ¿Por qué cuesta tan poco una goroutine?

## La idea

El planificador de Go trabaja con tres piezas, que se llaman por una letra:

| Letra | Qué es | En la cocina |
|---|---|---|
| **G** | una goroutine: su pila y por dónde va | una comanda |
| **M** | un hilo del sistema operativo (*machine*) | un cocinero de carne y hueso |
| **P** | un procesador lógico: el permiso para ejecutar código Go, con su cola de goroutines listas | un fogón con su gancho |

Una goroutine solo avanza cuando un M la tiene en un P: un cocinero, con la comanda en un fogón. Hay tantos P como dice `GOMAXPROCS`, que por defecto es el número de núcleos. Las goroutines son muchas; los P, pocos; y los M, los que hagan falta.

Las reglas del capítulo caben en tres líneas:

- **Esperar no ocupa el fogón.** Una goroutine que espera (un canal, un candado, el reloj) deja su P libre para otra.
- **Trabajar sí lo ocupa.** Una goroutine que trabaja sin esperar se queda con el fogón hasta que acaba, cede o Go se lo quita.
- **Cada fogón tiene su cola**, y además hay una **general**, la de toda la cocina.

En este capítulo, todos los programas empiezan con `runtime.GOMAXPROCS(1)`: un solo fogón, para ver la cola entera. Y el visualizador enseña, encima de las goroutines, quién está en el fogón, la cola del fogón y la general.

## Construcción

### 1 · Un fogón, tres comandas

:::{tip} Predice
`main` pone en marcha tres goroutines, una detrás de otra: caldo, guiso y pan. Solo hay un fogón. ¿En qué orden escriben?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cocinar(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("listo:", plato)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar("caldo", &wg)
	go cocinar("guiso", &wg)
	go cocinar("pan", &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/21-planificador-1.json", "config": {"nombres": {"cocinar": "caldo", "cocinar 2": "guiso", "cocinar 3": "pan"}, "etiqueta": "la cola", "idea": "Tres goroutines y un solo fogón.", "titulo": "¿A quién le toca?"}}
```

Escribe pan, caldo y guiso: la última que llegó, la primera. Un `go` no pone la goroutine nueva en marcha: la pone en la cola del fogón. Pero en un sitio especial, el primero, que en el runtime se llama `runnext`: la nueva **se cuela**, y la que estaba ahí pasa al final de la cola (pasos 6 y 7). Mientras tanto, `main` sigue con el fogón, hasta que se queda esperando en `wg.Wait()` (paso 8). Solo entonces le toca a otra: a `pan`, la que se había colado.

¿Por qué se cuela la nueva? Porque muchas veces la goroutine que se acaba de lanzar (o de despertar) es la que hace falta enseguida: la otra mitad de una pareja que se pasa cosas por un canal. Así trabajan seguidas, como una sola (lo verás en el apartado 5).

Eso sí: Go **no promete** este orden. Es como trabaja hoy el planificador, con un solo fogón. Con varios, otro fogón podría llevarse el caldo y empezar a la vez.

### 2 · Ceder el fogón: `runtime.Gosched`

:::{tip} Predice
Dos goroutines remueven su olla dos veces, y después de cada vuelta llaman a `runtime.Gosched()`. ¿En qué orden escriben?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func remover(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	for vuelta := 1; vuelta <= 2; vuelta++ {
		fmt.Println(plato, vuelta)
		runtime.Gosched()
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)
	go remover("caldo", &wg)
	go remover("guiso", &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/21-planificador-2.json", "config": {"nombres": {"remover": "caldo", "remover 2": "guiso"}, "etiqueta": "Gosched", "idea": "Dos goroutines que se ceden el fogón.", "titulo": "Ahora tú"}}
```

Se turnan: guiso 1, caldo 1, guiso 2 y caldo 2. `runtime.Gosched()` cede el fogón sin esperar nada: la goroutine sigue lista, pero se pone a la cola. Y no en la del fogón, sino en la **general**, la de toda la cocina (paso 11). En el paso 15 la cola del fogón se ha quedado vacía, y el fogón va a buscar trabajo a la general: se lleva a `guiso` y, de paso, también se trae a `caldo` a su cola.

Un fogón mira la cola general cuando la suya se vacía, y también cada 61 turnos aunque tenga trabajo, para que ninguna goroutine se quede allí para siempre. En un programa de verdad casi nunca hace falta `Gosched`: el planificador ya reparte el fogón solo.

### 3 · Esperar no ocupa el fogón

:::{tip} Predice
Dos cocineros ponen algo al fuego y esperan 1 segundo cada uno, y otra goroutine friega. Con un solo fogón, ¿cuánto tarda todo? Mira el reloj.
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func fregar(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("platos fregados")
}

func cocinar(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Second)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(3)
	go fregar(&wg)
	go cocinar(&wg)
	go cocinar(&wg)
	wg.Wait()
	fmt.Println("todo listo")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/21-planificador-3.json", "config": {"nombres": {"cocinar": "cocinero 1", "cocinar 2": "cocinero 2"}, "etiqueta": "esperar", "idea": "Dormir no ocupa el fogón.", "titulo": "Mientras se hace el caldo"}}
```

Tarda **1 segundo**, no 2. En el paso 10, `cocinero 2` se echa a dormir y deja el fogón: le toca a `fregar`. Una goroutine que espera no está en ninguna cola. Está aparte, y cuando llega lo que esperaba (aquí, el reloj), vuelve a la cola. Lo mismo pasa al esperar un canal, un candado o un mensaje de la red. Por eso un servidor en Go puede tener cien mil goroutines esperando a sus clientes con unos pocos fogones: casi todas están esperando, y esperar no ocupa nada.

Y cuestan poco. La pila de una goroutine empieza con **2 KB** y crece si hace falta (capítulo 5). La de un hilo del sistema se reserva entera al crearlo: en Linux, lo que diga `ulimit -s`, que suele ser 8 MB. Con 100 000 goroutines esperando en un canal, cada pila ocupa entre 2 y 3 KB (comprobado).

### 4 · Trabajar sí lo ocupa

:::{tip} Predice
`batir` da tres vueltas a un bucle, sin esperar nada. `cortar` está lista desde el principio. ¿Cuándo puede cortar?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cortar(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("cortado")
}

func batir(wg *sync.WaitGroup) {
	defer wg.Done()
	vueltas := 0
	for i := 0; i < 3; i++ {
		vueltas++
	}
	fmt.Println("batido:", vueltas)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)
	go cortar(&wg)
	go batir(&wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/21-planificador-4.json", "config": {"etiqueta": "trabajar", "idea": "Un bucle que no espera a nada.", "titulo": "Batir sin soltar"}}
```

Solo cuando `batir` acaba. Del paso 7 al 17, `cortar` está lista, la primera de la cola, y no puede hacer nada: solo hay un fogón, y `batir` no lo suelta, porque no espera a nada.

Con tres vueltas no importa. Con mil millones, sí. Por eso, desde Go 1.14, Go **le quita el fogón** a la goroutine que lleva más de 10 milisegundos seguidos en él, aunque esté en un bucle sin llamadas (la *expropiación*, en inglés *preemption*): la interrumpe con una señal del sistema y la manda a la cola general, como un `Gosched`. Antes de Go 1.14, un bucle así podía dejar sin fogón a todas las demás para siempre.

El visualizador no ve la expropiación. El que mira el reloj en un Go de verdad es un vigilante del runtime, `sysmon`, y aquí está apagado para que las trazas salgan siempre iguales. Pero puedes verla en tu ordenador: con `GODEBUG=asyncpreemptoff=1`, que la apaga, un `for {}` deja colgado el programa (ejercicio 8).

::::{div}
:class: afondo
### 5 · Quien despierta, se cuela

:::{tip} Predice
`main` entrega un pedido por un canal sin búfer a `cocina`, que todavía no ha empezado. ¿Qué escribe primero, `barra limpia` o `cocino caldo`? ¿Y cuándo escribe `main`?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cocina(pedidos chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	p := <-pedidos
	fmt.Println("cocino", p)
}

func limpiar(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("barra limpia")
}

func main() {
	runtime.GOMAXPROCS(1)
	pedidos := make(chan string)
	var wg sync.WaitGroup
	wg.Add(2)
	go cocina(pedidos, &wg)
	go limpiar(&wg)
	pedidos <- "caldo"
	fmt.Println("pedido entregado")
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/21-planificador-5.json", "config": {"etiqueta": "despertar", "idea": "Una pareja que se pasa un pedido.", "titulo": "Pasar el turno en mano"}}
```

`main` quiere entregar el pedido, pero nadie lo recoge todavía: se queda esperando (paso 8). Le toca a `limpiar`, la que se había colado, y después a `cocina`. `cocina` recoge el caldo, y `main` despierta. Y como acaba de despertar, **se cuela** (paso 13): le tocará en cuanto `cocina` deje el fogón, antes que cualquier otra de la cola. Es el `runnext` del apartado 1, otra vez: quien despierta a otra goroutine la pone la primera, para que la pareja siga trabajando junta.

**Con varios fogones.** Cada P tiene su cola, de hasta 256 goroutines, además del sitio para la que se cuela. Cuando un fogón se queda sin trabajo, lo busca por este orden: en su cola, en la general, en la red (las goroutines a las que ya les ha llegado su mensaje) y, por último, **roba** la mitad de la cola de otro fogón (*work stealing*). Y cuando una goroutine hace una llamada al sistema que tarda (leer un disco, por ejemplo), su M se queda bloqueado con ella; si pasan más de 20 microsegundos, `sysmon` le quita el P y se lo da a otro M. Por eso puede haber más hilos que fogones.

Puedes ver al planificador trabajar con `GODEBUG=schedtrace=1000`, que escribe una línea por segundo. Con cuatro goroutines en un `for {}`, en un ordenador de 2 núcleos:

```text
SCHED 1007ms: gomaxprocs=2 idleprocs=0 threads=5 spinningthreads=0 needspinning=1 idlethreads=2 runqueue=1 [ 0 1 ] schedticks=[ 53 53 ]
```

Dos fogones (`gomaxprocs=2`), ninguno libre, una goroutine en la cola general (`runqueue=1`), 0 y 1 en las de cada fogón, y 53 turnos repartidos en cada uno durante el primer segundo: la expropiación, en marcha.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Lo que se lanza | una goroutine: muchas, repartidas entre pocos hilos del sistema | `threading.Thread`: un hilo del sistema | `thread::spawn`: un hilo del sistema (modelo 1:1) |
| Cuántos ejecutan a la vez | `GOMAXPROCS`, los núcleos | uno, por el GIL (salvo la versión sin GIL) | tantos como núcleos |
| Tareas ligeras | las mismas goroutines | `asyncio`: corrutinas en un solo hilo, que solo ceden en un `await` | `async`, con un runtime aparte, como tokio |
| Ceder el turno | `runtime.Gosched()` | `await asyncio.sleep(0)` | `thread::yield_now()` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** El P lo propuso Dmitry Vyukov en el «Scalable Go Scheduler Design Doc», del 2 de mayo de 2012: un procesador lógico con su cola, y encima, un planificador que roba trabajo. La expropiación de los bucles sin llamadas llegó en Go 1.14 ([notas de la versión](https://go.dev/doc/go1.14#runtime)). Y desde Go 1.25, en Linux, `GOMAXPROCS` tiene en cuenta el límite de CPU del contenedor, si lo hay, y se actualiza solo si cambia ([notas de la versión](https://go.dev/doc/go1.25#runtime)).
- **Robar trabajo.** La idea de que el que se queda sin trabajo lo robe, en vez de esperar a que se lo den, la analizaron Robert Blumofe y Charles Leiserson en «Scheduling multithreaded computations by work stealing» (*Journal of the ACM* 46(5), septiembre de 1999, [DOI](https://doi.org/10.1145/324133.324234)): demostraron que reparte bien el trabajo y se comunica poco.
- **Matemáticas.** Más fogones no siempre es más rápido. Si una parte $p$ del trabajo se puede repartir y el resto no, con $n$ fogones se gana como mucho $S(n) = \dfrac{1}{(1-p) + p/n}$: la **ley de Amdahl** (Gene Amdahl, 1967). Con $p = 0{,}9$ y 8 fogones, $S = 1/(0{,}1 + 0{,}1125) \approx 4{,}7$, no 8. Y con infinitos fogones, nunca más de $1/(1-p) = 10$.
- **Cuentas.** 100 000 goroutines, a 2 KB de pila cada una, son unos 200 MB. 100 000 hilos del sistema, con 8 MB de pila reservada cada uno, son unos 800 GB de memoria reservada.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"En Rust, cada hilo de la biblioteca estándar es un hilo del sistema (modelo 1:1): quien decide quién trabaja es el sistema operativo, no un planificador propio."}
]}
```

## La grieta

En el apartado 3, las goroutines acaban y desaparecen, con su pila. Pero todo lo que guardaron en el montón (capítulo 9) se queda ahí, y nadie escribe en Go un `free`. ¿Quién recoge lo que ya nadie usa, y cómo sabe que nadie lo usa? Es el **recolector de basura**, que recorre el grafo de punteros que se prometió en el capítulo 9.

## Ejercicios

1. **Predice.** En el apartado 1 hay cuatro comandas, lanzadas en este orden: caldo, guiso, pan y postre. ¿En qué orden escriben?

2. **Predice.** En el apartado 2, alguien quita `runtime.Gosched()`. ¿En qué orden escriben?

3. **Predice.** En el apartado 3 hay 1000 cocineros, y cada uno duerme 1 segundo. Con un solo fogón, ¿cuánto tarda?

4. **Predice.** En el apartado 4, `runtime.GOMAXPROCS(1)` pasa a ser `runtime.GOMAXPROCS(2)`. ¿Qué cambia?

5. **Cuenta goroutines.** Pon en marcha 1000 goroutines que duermen 1 segundo y escribe `runtime.NumGoroutine()` justo después. ¿Qué escribe?

6. **Cuentas.** Hay 1000 tareas que trabajan 10 milisegundos cada una, sin esperar nada, y `GOMAXPROCS` es 4. ¿Cuánto tarda todo, como poco? ¿Y con 8?

::::{div}
:class: afondo
7. **Con un hueco.** En el apartado 5, `pedidos` pasa a ser `make(chan string, 1)`. ¿En qué orden escriben?

8. **Sin expropiación.** Con un solo fogón, `main` pone en marcha una goroutine con un `for {}` vacío, duerme 100 milisegundos y escribe `main sigue`. ¿Qué pasa? ¿Y con `GODEBUG=asyncpreemptoff=1`?
::::

## Solucionario

1. `postre`, `caldo`, `guiso` y `pan`. La última se cuela; las demás, en el orden en que llegaron a la cola.

2. `guiso 1`, `guiso 2`, `caldo 1` y `caldo 2`. Sin ceder el fogón, `guiso` (la que se coló) da sus dos vueltas seguidas, y después le toca a `caldo`.

3. 1 segundo. Dormir no ocupa el fogón: los 1000 duermen a la vez.

4. Con dos fogones, `cortar` y `batir` pueden trabajar a la vez, cada una en el suyo, y el orden de lo que escriben deja de estar garantizado.

5. `1001`: las 1000 dormidas y `main`.

6. 2,5 segundos como poco: cada fogón hace $\lceil 1000/4 \rceil = 250$ tareas de 10 ms (capítulo 20). Con 8, 1,25 segundos. Es el mínimo: el de un reparto perfecto, sin nada más en marcha.

7. `pedido entregado`, `barra limpia` y `cocino caldo`. Con un hueco, `main` deja el pedido en el canal sin esperar a nadie, sigue con el fogón y escribe; solo cuando se queda esperando en `wg.Wait()` les toca a las demás.

8. Escribe `main sigue`: a los 10 ms, Go le quita el fogón al bucle, y `main` despierta a tiempo. Con `GODEBUG=asyncpreemptoff=1` el programa se queda colgado: el bucle no suelta el fogón nunca, y `main` no vuelve a tener turno. Con `timeout 5`, acaba a los 5 segundos con el código 124.
