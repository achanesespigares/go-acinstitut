---
title: Goroutines
subtitle: lanzar y esperar
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Llega una comanda: caldo, verduras salteadas y pan tostado. Un cocinero solo podría hacerlo todo seguido: el caldo, que tarda tres minutos; después las verduras, uno; después el pan, dos. Seis minutos.

Pero la jefa de cocina no hace eso. Grita «¡marchando un caldo!», «¡marchando verduras!», «¡marchando pan!», y cada cosa la empieza alguien. Ella no se queda mirando: sigue con lo suyo. Y antes de sacar la comanda, **espera** a que esté todo. Tres minutos, el tiempo de lo que más tarda.

## La pregunta

¿Cómo se le dice a un programa «haz esto, y no me esperes»? Y después, ¿cómo sabe el programa que todo lo que encargó ya está hecho?

## La idea

Una **goroutine** es una función que se pone en marcha y sigue sola, mientras quien la lanzó sigue con lo suyo. Se lanza con la palabra `go` delante de la llamada. `main` también es una goroutine: la primera.

| Se escribe | Qué quiere decir |
|---|---|
| `go cocinar("caldo")` | ¡marchando! `cocinar` empieza, y `main` no la espera |
| `var wg sync.WaitGroup` | un contador de lo que falta por acabar |
| `wg.Add(3)` y `defer wg.Done()` | «faltan 3» y, en cada una, «uno menos» |
| `wg.Wait()` | espera hasta que no falte ninguna |
| `wg.Go(func() { … })` | desde Go 1.25: suma uno, lanza la función y resta uno al acabar |

## Construcción

### 1 · Lanzar y no esperar

:::{tip} Predice
El caldo tarda 2 segundos. `main` lanza `cocinar` y escribe. ¿Qué sale en la terminal?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(plato string) {
	time.Sleep(2 * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	go cocinar("caldo")
	fmt.Println("¡servicio cerrado!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-1.json","config":{"etiqueta":"go","idea":"cocinar llega a existir, pero ¿llega a escribir algo?","titulo":"¡Marchando un caldo!"}}
```

Solo sale `¡servicio cerrado!`. La línea `go cocinar("caldo")` crea la goroutine y la deja **lista** para empezar, pero `main` no la espera: sigue, escribe y acaba. Y cuando `main` acaba, se acaba el programa entero, con todas sus goroutines, hayan hecho su trabajo o no.

Aunque el caldo no tardara nada, sería igual: `main` no espera a nadie. Sin el `time.Sleep`, en tu ordenador, con varios procesadores, alguna vez saldría `listo: caldo`, si a otro procesador le diera tiempo de empezarla, y otras veces no. Nadie lo promete.

### 2 · Esperar a ojo

Una manera de darle tiempo es que `main` duerma un rato:

```go
package main

import (
	"fmt"
	"time"
)

func cocinar(plato string) {
	time.Sleep(2 * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	go cocinar("caldo")
	time.Sleep(3 * time.Second)
	fmt.Println("¡servicio cerrado!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-2.json","config":{"etiqueta":"time.Sleep","idea":"Mira el reloj: mientras las dos duermen, nadie hace nada.","titulo":"A ojo"}}
```

Funciona: `cocinar` acaba a los 2 segundos, y `main` despierta a los 3. Pero es a ojo. Si el caldo tardara 4, `main` no lo esperaría; si tardara 1, `main` perdería 2 segundos sin hacer nada. Hace falta que `main` sepa **cuándo** han acabado, no adivinarlo.

El visualizador lleva un reloj simulado, como el del Go Playground: los segundos no pasan de verdad, saltan al momento en que alguien tiene que despertar.

### 3 · Contar lo que falta

`sync.WaitGroup` es un contador. Se le dice cuántas cosas faltan, cada goroutine resta una al acabar, y `Wait` espera a que llegue a cero.

:::{tip} Predice
Caldo, 3 segundos; verduras, 1; pan, 2. ¿En qué orden salen? ¿Cuánto tarda todo?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cocinar(plato string, segundos int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(segundos) * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar("caldo", 3, &wg)
	go cocinar("verduras", 1, &wg)
	go cocinar("pan", 2, &wg)
	wg.Wait()
	fmt.Println("¡a la mesa!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-3.json","config":{"etiqueta":"WaitGroup","idea":"main espera en wg.Wait() hasta que las tres han restado su uno.","titulo":"La comanda entera"}}
```

Salen por orden de lo que tardan: `verduras` al segundo 1, `pan` al 2 y `caldo` al 3. Y `¡a la mesa!`, enseguida después. Todo tarda **3 segundos**, no 6: mientras el caldo hierve, las verduras y el pan se hacen.

Fíjate en dos cosas. `wg` se pasa con `&` (capítulo 9): las tres goroutines tienen que restar en el mismo contador, no en copias. Y `defer wg.Done()` (capítulo 5) resta el uno al acabar, pase lo que pase dentro.

### 4 · Lanzar y contar a la vez

Contar a mano tiene sus riesgos: si `wg.Add(3)` dice tres y se lanzan cuatro, o si a alguna se le olvida el `Done`. Desde Go 1.25, `wg.Go` hace las tres cosas de una vez: suma uno, lanza la función en una goroutine nueva y resta uno cuando acaba.

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Comanda struct {
	Plato    string
	Segundos int
}

func main() {
	comandas := []Comanda{{"caldo", 3}, {"verduras", 1}, {"pan", 2}}
	var wg sync.WaitGroup
	for _, c := range comandas {
		wg.Go(func() {
			time.Sleep(time.Duration(c.Segundos) * time.Second)
			fmt.Println("listo:", c.Plato)
		})
	}
	wg.Wait()
	fmt.Println("¡a la mesa!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-4.json","config":{"etiqueta":"wg.Go","idea":"Cada goroutine se lleva la c de su vuelta: la del capítulo 13.","titulo":"Tres comandas, un bucle"}}
```

La misma comanda, sin contar a mano. Las funciones sin nombre del capítulo 13 vuelven aquí: cada una se lleva la `c` de su vuelta, y por eso cada goroutine hace su plato. Antes de Go 1.22, con una sola `c` para todo el bucle, las tres habrían hecho el pan.

Las goroutines se llaman `goroutine 1`, `goroutine 2`… porque no las lanza ninguna línea con `go` del programa: las lanza `wg.Go` por dentro.

### 5 · Cuando no llega nunca

:::{tip} Predice
`wg.Add(3)`, pero solo se lanzan dos. ¿Qué pasa en `wg.Wait()`?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cocinar(plato string, segundos int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(segundos) * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar("caldo", 2, &wg)
	go cocinar("pan", 1, &wg)
	wg.Wait()
	fmt.Println("¡a la mesa!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-5.json","config":{"etiqueta":"deadlock","idea":"Después de los dos platos, el contador se queda en 1, y no queda nadie que pueda restarlo.","titulo":"El plato que falta"}}
```

Los dos platos salen, el pan al segundo 1 y el caldo al 2, y el contador baja de 3 a 1. `main` sigue esperando el tercero, que nadie va a hacer. Go se da cuenta de que **todas** las goroutines están esperando y ninguna puede despertar a otra, y para el programa con `fatal error: all goroutines are asleep - deadlock!`.

Es un atasco: un `deadlock`. Aquí Go lo ve porque no queda nadie; con un programa más grande, donde otras goroutines siguen vivas, se quedaría esperando para siempre sin avisar. Lo verás en el capítulo 19.

::::{div}
:class: afondo
### 6 · Lo que se apunta al lanzar

:::{tip} Predice
`main` cambia `plato` justo después de lanzar la goroutine, antes de que empiece. ¿Qué cocina?
:::

```go
package main

import (
	"fmt"
	"sync"
)

func cocinar(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("listo:", plato)
}

func main() {
	var wg sync.WaitGroup
	plato := "caldo"
	wg.Add(1)
	go cocinar(plato, &wg)
	plato = "pan"
	wg.Wait()
	fmt.Println("en main, plato es", plato)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-6.json","config":{"etiqueta":"argumentos","idea":"Cuando cocinar por fin empieza, plato ya vale pan en main. ¿Y en cocinar?","titulo":"La comanda escrita"}}
```

Escribe `listo: caldo`. Como con `defer` en el capítulo 5, los argumentos de una llamada con `go` se calculan **en la línea del `go`**, y la goroutine se los lleva copiados: es la comanda escrita en el papel. Que `main` cambie `plato` después no le llega.

Con una función sin nombre que usara `plato` de fuera, en cambio, sería la variable misma (capítulo 13), la de `main`, que `main` cambia mientras la otra goroutine la lee. Eso tiene nombre, **carrera de datos**, y es el capítulo 18 (lo verás en el ejercicio 7).

### 7 · Un pánico lo para todo

```go
package main

import (
	"fmt"
	"sync"
)

func cocinar(platos []string, i int, wg *sync.WaitGroup) {
	fmt.Println("listo:", platos[i])
	wg.Done()
}

func main() {
	defer func() {
		fmt.Println("main recoge:", recover())
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go cocinar([]string{"caldo", "pan"}, 5, &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-7.json","config":{"etiqueta":"panic","idea":"main tiene su recover, pero el pánico no es suyo.","titulo":"El cocinero que se cae"}}
```

`platos[5]` entra en pánico dentro de `cocinar`. `main` tiene un `recover` en su `defer` (capítulo 12), pero no sirve: un `recover` solo para los pánicos **de su propia goroutine**. El pánico de `cocinar` nadie lo recoge, y para el programa entero, con `main` dentro, que seguía esperando en `wg.Wait()`. `main recoge:` no llega a escribirse.

Por eso, si una goroutine puede entrar en pánico, el `recover` tiene que estar en ella.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Lanzar algo que siga solo | `go f(x)` | `threading.Thread(target=f).start()` | `thread::spawn(\|\| f(x))` |
| Qué se lanza | una goroutine, de Go | un hilo del sistema operativo | un hilo del sistema operativo |
| Esperar | `wg.Wait()` | `t.join()` | `h.join()` |
| Varios a la vez en varios procesadores | sí | con el Python de siempre, no: su GIL deja correr un solo hilo cada vez (hay una versión aparte, sin GIL, que sí) | sí |
| Un pánico en uno | para el programa entero | solo acaba ese hilo | solo acaba ese hilo: `join` devuelve el error |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, una excepción en un hilo escribe su error y el resto del programa sigue; en Rust, `h.join()` devuelve `Err` y quien espera decide qué hacer.
:::

## Conexiones

- **Historia.** Hasta Go 1.5, en 2015, los programas de Go usaban [un solo procesador por defecto](https://go.dev/doc/go1.5): todas las goroutines se turnaban en uno, como en el visualizador. Desde entonces, usan todos los que haya. Y desde Go 1.25, si el programa corre en un contenedor con menos procesadores asignados, usa solo esos.
- **Historia, otra vez.** En enero de 2012, Rob Pike dio una charla titulada [«Concurrency is not parallelism»](https://go.dev/talks/2012/waza.slide). Concurrencia es organizar el trabajo en partes que pueden avanzar cada una por su lado; paralelismo es hacer varias de verdad al mismo tiempo. El visualizador usa un solo procesador: no hay paralelismo, y aun así la comanda tarda 3 segundos y no 6. Es concurrencia.
- **Matemáticas.** Un cocinero solo tarda la **suma** de los tiempos: $3 + 1 + 2 = 6$. Tres que no tienen que esperarse tardan el **máximo**: $\max(3, 1, 2) = 3$. Si una tarea necesita el resultado de otra, ya no se puede: hay que sumar las de esa cadena. Lo que más tarda es lo que manda.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"Hilos del sistema operativo, y un compilador que no deja compartir lo que no se puede compartir."},
{"libro":"julia","ruta":"/capitulos/paralelismo","texto":"Tareas e hilos para usar todos los procesadores en una cuenta grande."}
]}
```

## La grieta

Las goroutines de este capítulo hacen su trabajo y lo escriben en la terminal. Pero ¿y si la jefa necesita **recibir** lo que cocina cada una, el caldo de verdad, para emplatarlo? Una goroutine no devuelve nada: `go f(x)` no tiene resultado. ¿Cómo le pasa una goroutine algo a otra?

## Ejercicios

1. **Una más.** Añade al apartado 3 una ensalada de 1 segundo. ¿Qué hay que cambiar, además de la línea con `go`? ¿Cuánto tarda todo?

2. **Predice.** ¿Qué escribe? ¿Cuánto tarda?

   ```text
   var wg sync.WaitGroup
   wg.Add(2)
   go cocinar("caldo", 2, &wg)
   go cocinar("pan", 2, &wg)
   wg.Wait()
   ```

3. **Sin el `&`.** Si `cocinar` recibe `wg sync.WaitGroup`, sin puntero, y se llama con `cocinar("caldo", 3, wg)`, ¿qué pasa? (Pista: el capítulo 9.)

4. **Con `wg.Go`.** Reescribe el apartado 3 con `wg.Go` y sin `Add` ni `Done`, sin cambiar `cocinar` más que lo necesario.

5. **Predice.** ¿Cuánto tarda, con el reloj del visualizador?

   ```text
   for i := 1; i <= 5; i++ {
       wg.Go(func() { time.Sleep(time.Duration(i) * time.Second) })
   }
   wg.Wait()
   ```

6. **Uno de más.** ¿Qué pasa si `wg.Add(2)` y se lanzan tres goroutines que hacen `wg.Done()`?

::::{div}
:class: afondo
7. **Una función sin nombre.** En el apartado 6, cambia `go cocinar(plato, &wg)` por esto. ¿Qué escribe?

   ```text
   go func() {
       defer wg.Done()
       fmt.Println("listo:", plato)
   }()
   ```

8. **El `recover` en su sitio.** Arregla el apartado 7 para que el programa no se pare: que `cocinar` recoja su propio pánico y escriba `cocinar recoge: …`. Ojo con `wg.Done()`: ¿se llega a hacer?
::::

## Solucionario

1. Hay que cambiar `wg.Add(3)` por `wg.Add(4)`: si no, `Wait` dejaría de esperar antes de tiempo (o el contador bajaría de cero, que es un pánico). Todo sigue tardando 3 segundos, lo que tarda el caldo.
2. `listo: caldo` y `listo: pan`, los dos a los 2 segundos, en un orden que nadie promete: puede salir antes cualquiera de los dos. Tarda 2 segundos.
3. Cada goroutine recibiría **una copia** del contador, y restaría en la suya. El de `main` se quedaría en 3, y `Wait` esperaría para siempre: `deadlock`. `go vet` lo avisa: `passes lock by value`.
4. Por ejemplo:

   ```text
   func cocinar(plato string, segundos int) {
       time.Sleep(time.Duration(segundos) * time.Second)
       fmt.Println("listo:", plato)
   }

   var wg sync.WaitGroup
   wg.Go(func() { cocinar("caldo", 3) })
   wg.Go(func() { cocinar("verduras", 1) })
   wg.Go(func() { cocinar("pan", 2) })
   wg.Wait()
   ```

5. 5 segundos, lo que tarda la más lenta. Cada función se lleva su `i` (de 1 a 5).
6. Pánico: `sync: negative WaitGroup counter`. El tercer `Done` deja el contador en −1.

::::{div}
:class: afondo
7. Con un solo procesador, como en el visualizador, `listo: pan`: la función sin nombre se lleva la variable de `main`, y cuando por fin empieza, ya vale `"pan"`. Pero en tu ordenador no está prometido: la goroutine puede empezar en otro procesador antes de que `main` cambie `plato`, y escribir `caldo`. Es una carrera de datos, y `go run -race programa.go` la encuentra: `WARNING: DATA RACE`.
8. Por ejemplo:

   ```text
   func cocinar(platos []string, i int, wg *sync.WaitGroup) {
       defer wg.Done()
       defer func() {
           if r := recover(); r != nil {
               fmt.Println("cocinar recoge:", r)
           }
       }()
       fmt.Println("listo:", platos[i])
   }
   ```

   `wg.Done()` tiene que pasar a un `defer`: si se queda detrás de la línea que entra en pánico, no se hace nunca, y `main` esperaría para siempre (un atasco). Escribe `cocinar recoge: runtime error: index out of range [5] with length 2` y, al acabar `main`, `main recoge: <nil>`.
::::
