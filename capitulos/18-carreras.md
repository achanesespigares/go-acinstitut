---
title: Compartir sin chocar
subtitle: carreras y Mutex
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En la pizarra de la barra pone: **croquetas, queda 1**. Ana la mira, ve el 1 y va a la mesa a tomar nota. Mientras tanto llega Luis, mira la pizarra, ve el 1 (Ana aún no lo ha borrado) y también se va a tomar nota. Las dos mesas piden croquetas. Cuando cada uno vuelve, resta uno en la pizarra.

Han vendido dos raciones, y solo había una. La pizarra dice **−1**.

Nadie ha hecho nada mal por separado. El fallo está en el hueco entre *mirar* y *apuntar*: durante ese rato, la pizarra era de los dos.

## La pregunta

Hasta ahora, las goroutines se pasaban las cosas por canales, y cada plato tenía un solo dueño cada vez. ¿Qué pasa cuando varias goroutines leen y escriben **la misma variable**? ¿Y cómo se arregla?

## La idea

Una **carrera de datos** es eso: dos goroutines usan la misma variable, al menos una escribe, y nada dice cuál va primero. El resultado depende de quién llegue antes.

La solución clásica es un **candado**, que en Go se llama `sync.Mutex` (de *mutual exclusion*, exclusión mutua). Quien lo cierra, lo tiene; quien quiere cerrarlo y lo encuentra cerrado, espera.

| Se escribe | Qué quiere decir |
|---|---|
| `var mu sync.Mutex` | un candado, abierto |
| `mu.Lock()` | ciérralo; si ya está cerrado, espera a que lo abran |
| `mu.Unlock()` | ábrelo |
| `defer mu.Unlock()` | ábrelo al salir de la función, pase lo que pase |
| `var n atomic.Int64` | un número que se lee y se cambia de un solo golpe |
| `go run -race` | ejecuta el programa buscando carreras de datos |

## Construcción

### 1 · Una ración, dos camareros

:::{tip} Predice
Ana llega en el segundo 0 y Luis en el 1. Cada uno mira si quedan, tarda 2 segundos en tomar nota y resta uno. ¿Qué escribe el programa?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	quedan := 1
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		if quedan > 0 {
			time.Sleep(2 * time.Second)
			quedan--
			fmt.Println(camarero, "vende croquetas")
		}
	}
	wg.Add(2)
	go vender("Ana", 0)
	go vender("Luis", 1)
	wg.Wait()
	fmt.Println("quedan:", quedan)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-1.json", "config": {"nombres": {"vender": "Ana", "vender 2": "Luis"}, "etiqueta": "carrera", "idea": "Ana y Luis miran la misma variable. ¿Quién la cambia primero?", "titulo": "La pizarra de la barra", "notas": {"14": "Se cumple `quedan > 0`: entra. Pero esa ración ya la está vendiendo `Ana`: la ha visto, y todavía no la ha restado. `Luis` mira `quedan`, ve un 1, y se lo cree."}}}
```

Escribe `quedan: -1`. Fíjate en el paso en que Luis mira `quedan`: vale 1, porque Ana todavía está tomando nota. Los dos entran en el `if`, y los dos restan.

`vender` es una función sin nombre que se lleva `quedan`: la variable misma, no una copia (capítulo 13). Por eso las dos goroutines tocan la misma.

El visualizador ejecuta las goroutines de una en una, y aquí el fallo sale siempre porque Ana tarda 2 segundos entre mirar y restar. En un programa de verdad ese hueco es de nanosegundos, y el fallo sale *a veces*: una vez de cada mil, o solo con mucho trabajo, o solo en el servidor. Por eso las carreras son tan difíciles de encontrar.

Para eso Go trae un detector. Con `go run -race`, el programa se ejecuta vigilando cada lectura y cada escritura:

```text
==================
WARNING: DATA RACE
Write at 0x00c000018178 by goroutine 8:
  main.main.func1()
      programa.go:17 +0x111

Previous read at 0x00c000018178 by goroutine 9:
  main.main.func1()
      programa.go:15 +0xd1
...
Found 1 data race(s)
exit status 66
```

Una goroutine (Ana) escribe en la línea 17 la variable que otra (Luis) había leído en la línea 15, y nada ordena esas dos cosas. El detector no necesita que el fallo ocurra: le basta con ver que *podría* ocurrir.

### 2 · Con candado

:::{tip} Predice
Ahora `vender` cierra `mu` antes de mirar y lo abre al acabar. Luis llega cuando Ana aún tiene el candado. ¿Qué escribe?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	quedan := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		mu.Lock()
		if quedan > 0 {
			time.Sleep(2 * time.Second)
			quedan--
			fmt.Println(camarero, "vende croquetas")
		} else {
			fmt.Println(camarero, "no puede: ya no quedan")
		}
		mu.Unlock()
	}
	wg.Add(2)
	go vender("Ana", 0)
	go vender("Luis", 1)
	wg.Wait()
	fmt.Println("quedan:", quedan)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-2.json", "config": {"nombres": {"vender": "Ana", "vender 2": "Luis"}, "etiqueta": "sync.Mutex", "idea": "Luis llega mientras Ana tiene el candado. ¿Qué hace?", "titulo": "Un candado en la pizarra"}}
```

Escribe `Ana vende croquetas`, `Luis no puede: ya no quedan` y `quedan: 0`. Luis llega en el segundo 1, quiere cerrar `mu`, y lo encuentra cerrado: se queda esperando. En el segundo 2, Ana resta, escribe y abre. Entonces Luis cierra el candado, mira, y ya no queda nada.

Lo que hay entre `Lock` y `Unlock` se llama **sección crítica**: solo una goroutine puede estar dentro a la vez. Mirar y restar se han vuelto una sola cosa, que nadie puede partir por la mitad.

### 3 · Olvidar abrir

:::{tip} Predice
Ahora son tres: Ana, Luis y Marta. Si `quedan` es 0, `vender` escribe un aviso y sale con `return`. ¿Qué pasa con Marta?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	quedan := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		mu.Lock()
		if quedan == 0 {
			fmt.Println(camarero, "no puede: ya no quedan")
			return
		}
		quedan--
		fmt.Println(camarero, "vende croquetas")
		mu.Unlock()
	}
	wg.Add(3)
	go vender("Ana", 0)
	go vender("Luis", 1)
	go vender("Marta", 2)
	wg.Wait()
	fmt.Println("quedan:", quedan)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-3.json", "config": {"nombres": {"vender": "Ana", "vender 2": "Luis", "vender 3": "Marta"}, "etiqueta": "atasco", "idea": "Luis sale por el return. ¿Quién abre el candado?", "titulo": "El candado que nadie abre"}}
```

Ana vende y abre. Luis encuentra 0 y sale por el `return`… sin pasar por `mu.Unlock()`. El candado se queda cerrado, y su dueño ya se ha ido. Marta espera para siempre, `main` espera a Marta, y Go para el programa:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [sync.WaitGroup.Wait]:
...
goroutine 9 [sync.Mutex.Lock]:
```

El arreglo es el mismo de los `defer` del capítulo 5: abrir el candado **justo después** de cerrarlo, con `defer`, para que se abra salga por donde salga la función (ejercicio 2):

```text
mu.Lock()
defer mu.Unlock()
```

### 4 · La libreta: un mapa con su candado

En el capítulo 8 quedó una promesa: un mapa escrito desde varias goroutines a la vez puede romper el programa (`fatal error: concurrent map writes`). La costumbre en Go es guardar el mapa **junto a su candado**, en un `struct`, y tocarlo solo con métodos que cierran primero.

```go
package main

import (
	"fmt"
	"sync"
)

type Libreta struct {
	mu      sync.Mutex
	pedidos map[string]int
}

func (l *Libreta) Apunta(plato string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pedidos[plato]++
}

func main() {
	libreta := &Libreta{pedidos: map[string]int{}}
	var wg sync.WaitGroup
	for _, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() {
			libreta.Apunta(p)
		})
	}
	wg.Wait()
	fmt.Println(libreta.pedidos["bravas"], libreta.pedidos["croquetas"])
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-4.json", "config": {"nombres": {"goroutine 1": "camarero 1", "goroutine 2": "camarero 2", "goroutine 3": "camarero 3"}, "etiqueta": "defer Unlock", "idea": "Tres camareros apuntan en la misma libreta. Cada uno cierra antes de escribir.", "titulo": "La libreta de comandas"}}
```

Escribe `2 1`. Cada llamada a `Apunta` cierra `l.mu`, apunta, y lo abre al salir, por el `defer`. Quien tenga la libreta en la mano puede apuntar; los demás, esperan su turno.

`wg.Go` (capítulo 15) no dice cómo se llama cada goroutine; el visualizador las llama `camarero 1`, `camarero 2` y `camarero 3`.

Dos cosas importantes de esta forma de trabajar:

- **El candado protege los datos, no el código.** Funciona porque *todo* el que toca `pedidos` pasa por `l.mu`. Si un método lee `pedidos` sin cerrar, vuelve a haber carrera, aunque solo lea (ejercicio 3).
- **El candado no se copia.** `Libreta` se usa siempre por puntero (`*Libreta`): una copia llevaría su propio candado, que no protege nada. `go vet` avisa (`passes lock by value`), como con el `WaitGroup` del capítulo 15.

### 5 · Contar sin candado: `atomic`

Para algo tan pequeño como sumar uno, un candado es mucho. El paquete `sync/atomic` tiene números que el procesador cambia **de un solo golpe**: nadie puede leerlos a medias.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var servidas atomic.Int64
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			servidas.Add(1)
		})
	}
	wg.Wait()
	fmt.Println("servidas:", servidas.Load())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-5.json", "config": {"nombres": {"goroutine 1": "camarero 1", "goroutine 2": "camarero 2", "goroutine 3": "camarero 3"}, "etiqueta": "atomic.Int64", "idea": "Tres camareros suman uno al mismo número, sin candado.", "titulo": "Platos servidos"}}
```

Escribe `servidas: 3`, y con 1000 goroutines escribiría `servidas: 1000` siempre (lo comprueba el ejercicio 4). `servidas.Add(1)` lee, suma y escribe en una sola instrucción del procesador; `servidas.Load()` lo lee. A `servidas` no se le escribe nunca con `=` ni con `++`: solo con sus métodos.

`atomic` sirve para un número suelto. Si hay que cambiar dos cosas juntas (restar una ración *y* apuntar quién la vende), hace falta un candado.

::::{div}
:class: afondo
### 6 · Dos candados cruzados

:::{tip} Predice
Para cortar el pan hacen falta el cuchillo y la tabla. Ana coge primero el cuchillo; Luis, primero la tabla. ¿Qué pasa?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func preparar(cocinero string, primero, segundo *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	primero.Lock()
	time.Sleep(time.Second)
	segundo.Lock()
	fmt.Println(cocinero, "corta el pan")
	segundo.Unlock()
	primero.Unlock()
}

func main() {
	var cuchillo, tabla sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)
	go preparar("Ana", &cuchillo, &tabla, &wg)
	go preparar("Luis", &tabla, &cuchillo, &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-6.json", "config": {"nombres": {"preparar": "Ana", "preparar 2": "Luis"}, "etiqueta": "cruzados", "idea": "Cada uno tiene una cosa y espera la que tiene el otro.", "titulo": "El cuchillo y la tabla"}}
```

Ana cierra `cuchillo` y Luis cierra `tabla`. Un segundo después, Ana quiere la tabla, que tiene Luis, y Luis quiere el cuchillo, que tiene Ana. Ninguno suelta el suyo: **atasco**, y Go para el programa.

Aquí `primero` y `segundo` son punteros (`*sync.Mutex`): el candado se pasa por su dirección, nunca copiado. Para Ana, `primero` es `cuchillo`; para Luis, es `tabla`.

El arreglo es una regla sencilla: **todos cierran los candados en el mismo orden** (ejercicio 7). Si todo el mundo coge primero el cuchillo, quien no lo tenga espera sin tener nada en la mano. El capítulo 19 vuelve a los atascos.

### 7 · Mirar y cambiar de un golpe: `CompareAndSwap`

:::{tip} Predice
El programa 1 otra vez, pero `quedan` es un `atomic.Int64` y la venta se hace con `quedan.CompareAndSwap(1, 0)`. ¿Qué escribe?
:::

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var quedan atomic.Int64
	quedan.Store(1)
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		if quedan.CompareAndSwap(1, 0) {
			fmt.Println(camarero, "vende croquetas")
		} else {
			fmt.Println(camarero, "no puede: ya no quedan")
		}
	}
	wg.Add(2)
	go vender("Ana", 0)
	go vender("Luis", 1)
	wg.Wait()
	fmt.Println("quedan:", quedan.Load())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/18-carreras-7.json", "config": {"nombres": {"vender": "Ana", "vender 2": "Luis"}, "etiqueta": "CompareAndSwap", "idea": "Mirar si queda y quitarla, en un solo paso.", "titulo": "La última ración, sin candado", "notas": {"11": "`quedan.CompareAndSwap(1, 0)` mira y cambia de un solo golpe: si `quedan` vale 1, lo pone a 0 y devuelve `true`. Valía 1: `Ana` se queda la ración, y entra.", "16": "`Luis` intenta lo mismo, pero `quedan` ya vale 0: no cambia nada, y `CompareAndSwap` devuelve `false`. Se lo salta."}}}
```

Escribe `Ana vende croquetas`, `Luis no puede: ya no quedan` y `quedan: 0`. `CompareAndSwap(viejo, nuevo)` es *compara y cambia*: solo pone `nuevo` si lo que hay es `viejo`, y dice si lo ha hecho. Mirar y apuntar dejan de ser dos pasos con un hueco en medio.

Con esta pieza se construyen los candados por dentro, y también `Add`. El ejercicio 8 la usa en un bucle para vender raciones mientras queden.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Un candado | `var mu sync.Mutex`, con `mu.Lock()` y `defer mu.Unlock()` | `candado = threading.Lock()`, y `with candado:` | `Mutex::new(dato)`: el candado envuelve el dato, y `lock()` da acceso hasta el final del bloque |
| Una carrera de datos | compila; la encuentra `go run -race` | también pasa: el programa 1, con hilos, escribe `quedan: -1` | no compila: `error[E0499]: cannot borrow \`quedan\` as mutable more than once at a time` |
| Un número de un golpe | `atomic.Int64` | no hay en la biblioteca estándar: se usa un `Lock` | `AtomicI64`, en `std::sync::atomic` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Rust no deja compilar una carrera de datos, pero sí un programa que abre el candado entre mirar y restar: eso ya no es una carrera de datos, sino un error de lógica, y ningún compilador lo ve.
:::

## Conexiones

- **Historia.** En 1965, Edsger Dijkstra publicó en *Communications of the ACM*, en una sola página, el problema de la **exclusión mutua**: varios procesos, cada uno con su sección crítica, y nunca dos dentro a la vez. Leslie Lamport lo cuenta como [el comienzo del estudio de los algoritmos concurrentes](https://lamport.azurewebsites.net/pubs/dijkstra.pdf). `sync.Mutex` es su solución, hecha pieza.
- **Un caso real.** El 14 de agosto de 2003, un apagón dejó a oscuras a unos 50 millones de personas en el noreste de Estados Unidos y en Ontario. Una de las causas: el sistema de alarmas de la sala de control de FirstEnergy, en Ohio, se quedó mudo durante más de una hora, y los operadores no supieron que la red se estaba cayendo. Unas ocho semanas después, el fallo apareció en el código: [una condición de carrera](https://www.theregister.com/2004/04/08/blackout_bug_report/) en el sistema XA/21 de General Electric.
- **El detector.** `-race` llegó con Go 1.1, en 2013, a partir de ThreadSanitizer, la herramienta de Google para C++ ([blog de Go](https://go.dev/blog/race-detector)). Gasta mucha más memoria y procesador, así que se usa en las pruebas, no en el programa de cada día.
- **Matemáticas.** Si cada camarero da dos pasos, mirar y restar, hay $\binom{4}{2} = 6$ maneras de mezclar los cuatro pasos sin desordenar los de cada uno. Solo 2 están bien: las que hacen entero a uno y luego al otro. Las otras 4 venden dos veces. El candado deja solo esas 2. Con más pasos y más goroutines, las mezclas crecen muy deprisa ($\binom{2n}{n}$ con dos goroutines de $n$ pasos), y por eso probar «a ver si falla» no basta.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/hilos","texto":"Un Mutex que envuelve el dato, Arc para compartirlo y los atómicos: en Rust, una carrera de datos no compila."}
]}
```

## La grieta

En el apartado 6, Ana y Luis se quedan esperándose para siempre, y Go para el programa porque *todas* las goroutines esperan. Pero si quedara una sola goroutine trabajando (un servidor que atiende peticiones), Go no diría nada: las dos esperarían en silencio, para siempre. Es la fuga del capítulo 17. ¿Cómo se le dice a una goroutine «déjalo, ya no hace falta»? ¿Y cómo se le pone un límite de tiempo a todo un trabajo, no a una sola espera?

## Ejercicios

1. **Predice.** En el apartado 1, Luis llega en el segundo 3 en vez del 1. ¿Qué escribe el programa? ¿Sigue habiendo una carrera de datos?

2. **El `defer`.** Arregla el apartado 3 sin quitar el `return`: que Ana venda y Luis y Marta escriban `no puede: ya no quedan`.

3. **Leer también.** Añade a `Libreta` un método `Cuantos(plato string) int`. ¿Necesita el candado, si solo lee?

4. **Un contador con candado.** Escribe un `Contador` con un campo `n int`, su candado y un método `Suma()`. Lanza 1000 goroutines que sumen una vez cada una, y escribe `n`.

5. **Predice.** ¿Qué escribe, y qué pasa después?

   ```text
   var mu sync.Mutex
   mu.Lock()
   fmt.Println("cerrado una vez")
   mu.Lock()
   fmt.Println("cerrado dos veces")
   ```

6. **Predice.** ¿Y este?

   ```text
   var mu sync.Mutex
   fmt.Println("abro")
   mu.Unlock()
   ```

::::{div}
:class: afondo
7. **El mismo orden.** Arregla el apartado 6 cambiando una sola línea de `main`.

8. **Vender mientras queden.** Escribe `reservar(quedan *atomic.Int64) bool`, que quita una ración si queda alguna y devuelve si lo ha conseguido, usando `Load` y `CompareAndSwap` en un bucle. Con 3 raciones y 5 goroutines que llaman a `reservar`, ¿cuántas se venden?
::::

## Solucionario

1. `Ana vende croquetas` y `quedan: 0`: cuando Luis mira, Ana ya ha restado. El programa sale bien, pero la carrera de datos sigue ahí: nada ordena lo que hacen Ana y Luis, solo el reloj. `go run -race` la sigue viendo.

2. Cerrar y, en la línea siguiente, `defer mu.Unlock()`, y quitar el `mu.Unlock()` del final:

   ```text
   mu.Lock()
   defer mu.Unlock()
   if quedan == 0 {
       fmt.Println(camarero, "no puede: ya no quedan")
       return
   }
   quedan--
   fmt.Println(camarero, "vende croquetas")
   ```

3. Sí. Mientras una goroutine lee el mapa, otra puede estar escribiendo en él: eso también es una carrera de datos.

   ```text
   func (l *Libreta) Cuantos(plato string) int {
       l.mu.Lock()
       defer l.mu.Unlock()
       return l.pedidos[plato]
   }
   ```

   Con la libreta del apartado 4, `Cuantos("bravas")` da 2, y `Cuantos("pulpo")`, 0.

4. Por ejemplo:

   ```text
   type Contador struct {
       mu sync.Mutex
       n  int
   }

   func (c *Contador) Suma() {
       c.mu.Lock()
       defer c.mu.Unlock()
       c.n++
   }
   ```

   Escribe `1000`, siempre. Sin el candado, `c.n++` es leer, sumar y escribir: el mismo hueco de la pizarra, y saldría menos de 1000 alguna vez.

5. `cerrado una vez`, y después un atasco: `goroutine 1 [sync.Mutex.Lock]`. El candado de Go no sabe quién lo cerró: la misma goroutine que lo tiene se queda esperando a que se abra.

6. `abro`, y `fatal error: sync: unlock of unlocked mutex`. No es un pánico: no se puede recoger con `recover`, y el programa se para.

7. Que Luis también coja primero el cuchillo: `go preparar("Luis", &cuchillo, &tabla, &wg)`. Uno de los dos coge el cuchillo y el otro espera sin tener nada; los dos acaban cortando el pan.

8. Por ejemplo:

   ```text
   func reservar(quedan *atomic.Int64) bool {
       for {
           q := quedan.Load()
           if q == 0 {
               return false
           }
           if quedan.CompareAndSwap(q, q-1) {
               return true
           }
       }
   }
   ```

   Se venden 3, y `quedan` acaba en 0. Si entre el `Load` y el `CompareAndSwap` otra goroutine cambia `quedan`, el `CompareAndSwap` falla y el bucle vuelve a mirar.
