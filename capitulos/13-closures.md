---
title: Closures e iteradores
subtitle: funciones que recuerdan
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En el mostrador de la charcutería hay un **dispensador de números**. Tiras del papel y sale el 1; el siguiente cliente tira, y sale el 2. El dispensador no sabe nada de jamones ni de clientes. Solo sabe hacer una cosa, dar el número siguiente, y para eso **recuerda** por dónde va.

Si la pescadería pone otro dispensador igual, ese empieza en el 1. Cada uno lleva su propia cuenta.

## La pregunta

¿Puede una función recordar algo entre una llamada y la siguiente, sin usar una variable de todo el programa? ¿Y qué se lleva consigo una función que se guarda para usarla más tarde?

## La idea

En Go, una función es **un valor más**, como un número o un texto: se guarda en una variable, se pasa a otra función y se devuelve. Y una función escrita dentro de otra puede usar las variables de fuera. Cuando lo hace, se las **lleva consigo**: no una copia, sino las variables mismas. A esa función, con lo que se lleva, se le llama **closure**.

| Se escribe | Qué quiere decir |
|---|---|
| `func doble(x int) int` | una función con nombre, de las de siempre |
| `f := doble` | `f` guarda la función, no su resultado |
| `func(x int) int { return x / 2 }` | una función sin nombre, escrita donde se usa |
| `func(yield func(int) bool)` | un **iterador**: una función que va entregando valores, uno a uno |

## Construcción

### 1 · Una función es un valor

```go
package main

import "fmt"

func aplicar(precios []int, f func(int) int) []int {
	nuevos := make([]int, len(precios))
	for i, p := range precios {
		nuevos[i] = f(p)
	}
	return nuevos
}

func doble(x int) int {
	return x * 2
}

func main() {
	carta := []int{8, 6, 12}
	fmt.Println(aplicar(carta, doble))
	mitad := func(x int) int {
		return x / 2
	}
	fmt.Println(aplicar(carta, mitad))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-1.json","config":{"etiqueta":"func","idea":"Mira qué guarda f en cada llamada a aplicar: no es un número, es una función.","titulo":"La carta, doblada y a medias"}}
```

`aplicar` no sabe qué hará con cada precio: se lo dice `f`, que es una función. La primera vez, `f` es `doble`, y sale `[16 12 24]`. La segunda, es la función sin nombre que `main` guardó en `mitad`, y sale `[4 3 6]`.

Fíjate en el tipo: `func(int) int` quiere decir «una función que recibe un `int` y devuelve un `int`». Cualquier función con esa forma vale, tenga nombre o no. A la que no lo tiene, Go le pone uno, `main.main.func1`: el paquete, la función donde está escrita y un número. El visualizador lo acorta a `main.func1`, la primera función sin nombre escrita dentro de `main`.

### 2 · El dispensador

:::{tip} Predice
`carne` y `pescado` salen de la misma función. ¿Qué escribe la última línea?
:::

```go
package main

import "fmt"

func dispensador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	carne := dispensador()
	pescado := dispensador()
	fmt.Println(carne(), carne(), carne())
	fmt.Println(pescado())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-2.json","config":{"etiqueta":"closure","idea":"dispensador acaba enseguida, y su marco se borra. ¿Dónde sigue viviendo n?","titulo":"El número siguiente"}}
```

`dispensador` crea `n`, devuelve una función que la usa y se acaba. Su marco se borra, pero `n` no se pierde: como la función de dentro se la lleva, Go la ha puesto **en el montón** (capítulo 9), no en la pila. Cada vez que se llama a `carne`, se ve la misma `n`, y va por 1, 2, 3. La tarjeta de `carne` lo enseña: la función, y la `n` que se lleva, en el montón.

`pescado` sale de otra llamada a `dispensador`, que creó otra `n`. Por eso empieza en 1: escribe `1 2 3` y después `1`. Cada dispensador, su cuenta.

### 3 · La misma variable, no una copia

Una closure no se guarda el valor que tenía la variable al crearla: se guarda **la variable**. Si después cambia, la closure lo ve.

```go
package main

import "fmt"

func main() {
	presupuesto := 10
	cabe := func(p int) bool {
		return p <= presupuesto
	}
	fmt.Println(cabe(8), cabe(12))
	presupuesto = 15
	fmt.Println(cabe(12))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-3.json","config":{"etiqueta":"captura","idea":"Dentro de cabe, presupuesto no es una copia: está en la misma dirección que en main.","titulo":"Lo que cabe en el bolsillo"}}
```

Con 10 euros, un plato de 8 cabe y uno de 12 no: `true false`. Después `main` sube el presupuesto a 15, y `cabe(12)` ya da `true`, aunque nadie ha tocado `cabe`. Es lo que pasaba en el capítulo 12 con la función del `defer`, que cambiaba `err` de `cobrar`: ve la variable de fuera, y puede leerla y cambiarla.

### 4 · Cada vuelta, su variable

En el capítulo 10, en cada vuelta de `for _, p := range carta`, `p` era una copia de la ficha. Pero ¿es una sola `p`, que cambia de valor en cada vuelta, o una `p` nueva cada vez? Sin closures da lo mismo. Con closures, no.

:::{tip} Predice
Se guardan tres avisos, uno en cada vuelta, y se llaman al final, cuando el bucle ya ha acabado. ¿Qué mesa dice cada uno?
:::

```go
package main

import "fmt"

func main() {
	var avisos []func()
	for _, mesa := range []int{3, 5, 7} {
		avisos = append(avisos, func() {
			fmt.Println("mesa", mesa, "lista")
		})
	}
	for _, avisa := range avisos {
		avisa()
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-4.json","config":{"etiqueta":"Go 1.22","idea":"Mira lo que guarda avisos después de cada vuelta: cada aviso lleva su mesa.","notas":{"4":"Aparece `mesa = 5`: es una variable nueva, la de esta vuelta. La `mesa` de antes no ha cambiado de valor: el primer aviso conserva su 3. Da una vuelta.","6":"Aparece `mesa = 7`, la de la tercera vuelta. Da una vuelta."},"titulo":"Tres avisos para cocina"}}
```

Escribe `mesa 3 lista`, `mesa 5 lista` y `mesa 7 lista`. Cada vuelta del primer `for` estrena una `mesa`, y cada aviso se lleva la suya.

En el visualizador, la tarjeta de `avisa` lo enseña: cada aviso lleva **una copia** de su `mesa`, guardada dentro. Como nadie cambia `mesa` después de crear el aviso, a Go le basta con guardarse su valor: da lo mismo que llevarse la variable. Por eso, también, la `mesa` de cada vuelta puede ocupar la misma casilla de la pila que la de la vuelta anterior: la vieja ya no la necesita nadie.

No siempre fue así. Hasta Go 1.22, de febrero de 2024, había **una sola** `mesa` para todo el bucle, y en cada vuelta cambiaba de valor. Los tres avisos se llevaban la misma variable, y cuando por fin se llamaban, valía 7: los tres decían `mesa 7 lista`. Era uno de los errores más repetidos de Go. Un programa cuyo `go.mod` diga que es de antes de la 1.22 sigue con la regla antigua: así, actualizar Go no le cambia el significado.

### 5 · Recorrer con una función

Un `for … range` sabe recorrer un slice, un texto o un mapa. Desde Go 1.23 sabe recorrer también una **función**: una que, en lugar de devolver una lista, va entregando los valores uno a uno.

```go
package main

import (
	"fmt"
	"iter"
)

func cuentaAtras(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for i := range cuentaAtras(3) {
		fmt.Println(i)
	}
	fmt.Println("¡servido!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-5.json","config":{"etiqueta":"iter.Seq","idea":"Mira la pila mientras se escribe cada número: el cuerpo del for está encima del iterador.","titulo":"Tres, dos, uno"}}
```

`cuentaAtras(3)` no cuenta nada: devuelve una función, el **iterador**. El `for` la llama, y le pasa otra función, `yield`, que es **el cuerpo del bucle**: Go lo ha convertido en una función, `main-range1`. Cada vez que el iterador llama a `yield(i)`, se ejecuta una vuelta con ese `i`, y después se vuelve al iterador, que sigue por donde iba.

Escribe `3`, `2`, `1` y `¡servido!`. `iter.Seq[int]` es solo un nombre corto para el tipo `func(yield func(int) bool)`.

::::{div}
:class: afondo
### 6 · Parar a mitad

:::{tip} Predice
Este dispensador no se acaba nunca: el `for` de dentro no tiene condición. ¿Se queda el programa dando números para siempre?
:::

```go
package main

import (
	"fmt"
	"iter"
)

func turnos() iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 1; ; n++ {
			fmt.Println("sale el", n)
			if !yield(n) {
				fmt.Println("el dispensador para")
				return
			}
		}
	}
}

func main() {
	for n := range turnos() {
		if n == 3 {
			break
		}
		fmt.Println("atiendo al", n)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-6.json","config":{"etiqueta":"break","idea":"El break está en main, pero lo nota el iterador: yield le devuelve false.","titulo":"Hasta el tercero"}}
```

`yield` devuelve un `bool`: `true` si el bucle quiere más, `false` si no. Con el 1 y el 2, el cuerpo atiende y devuelve `true`. Con el 3 hace `break`, y `yield` devuelve `false`: el iterador escribe `el dispensador para` y acaba con `return`.

Por eso todo iterador tiene que mirar lo que devuelve `yield`. Si siguiera llamándolo después de un `false`, el programa entraría en pánico.

### 7 · Las claves de un mapa, en orden

En el capítulo 8, para recorrer un mapa en orden, usaste `slices.Sorted(maps.Keys(pedidos))` sin saber del todo qué hacía. Ahora ya se puede ver:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	carta := map[string]int{"tortilla": 8, "bravas": 6, "pulpo": 14}
	for _, plato := range slices.Sorted(maps.Keys(carta)) {
		fmt.Println(plato, carta[plato])
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-7.json","config":{"etiqueta":"maps.Keys","idea":"maps.Keys no hace ninguna lista: entrega las claves de una en una a slices.Sorted.","notas":{"2":"Antes de la primera vuelta, `maps.Keys(carta)` va entregando las claves a `slices.Sorted`, que las recoge en un slice y lo ordena: `[bravas pulpo tortilla]`. El `for` recorre ese slice. Aparece `plato = \"bravas\"`. Da una vuelta."},"titulo":"La carta, por orden"}}
```

`maps.Keys(carta)` es un iterador, un `iter.Seq[string]`, que va entregando las claves. `slices.Sorted` las recoge todas en un slice, lo ordena y lo devuelve. Escribe `bravas 6`, `pulpo 14` y `tortilla 8`, siempre en ese orden.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Una función sin nombre | `func(x int) int { return x / 2 }` | `lambda x: x // 2`, de una sola expresión | `\|x\| x / 2` |
| Lo que se lleva de fuera | las variables mismas | las variables mismas | las variables, prestadas; con `move`, suyas |
| Cambiar lo de fuera | sin más | solo con `nonlocal` | la closure tiene que ser `mut` |
| Guardar la variable de un `for` | una por vuelta (desde 1.22) | una para todo el bucle: todos ven la última | una por vuelta |
| Un iterador propio | una función que llama a `yield` | un generador, con `yield` | un tipo con un método `next` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, `[f() for f in [lambda: i for i in range(3)]]` da `[2, 2, 2]`. En Rust, guardar `Box::new(|| i)` sin `move` en un `Vec` que vive más que el bucle no compila: error `E0597`, `` `i` does not live long enough ``.
:::

## Conexiones

- **Historia.** La palabra *closure* es de Peter Landin, que la usó en 1964 en «The mechanical evaluation of expressions»: describía una máquina para evaluar expresiones, y llamaba así a una función junto con las variables que necesita de fuera. Lo que cierra la closure es eso: la función queda completa, sin nada suelto.
- **Historia, otra vez.** El 29 de febrero de 2020, Let's Encrypt, que da certificados para que las webs usen `https`, encontró un error en su programa, escrito en Go: al revisar una petición con varios dominios, revisaba uno solo, varias veces. Afectaba a unos tres millones de certificados, el 2,6 % de los que había en uso, y anunció que los anularía. En el [artículo](https://go.dev/blog/loopvar-preview) en el que anunciaban el cambio de Go 1.22, David Chase y Russ Cox lo ponen de ejemplo: el programa guardaba `&v`, la dirección de la variable de un `for`, que era la misma en todas las vueltas.
- **Matemáticas.** Una familia de funciones como $f_a(x) = a \cdot x$ da una función distinta para cada $a$: $f_2$ dobla y $f_3$ triplica. Una función que devuelve una closure es eso: le das $a$, y te devuelve $f_a$, con el $a$ guardado dentro.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/closures","texto":"Closures que piden permiso: prestado, prestado para cambiarlo o suyo, con move."},
{"libro":"python","ruta":"/capitulos/funciones-valores","texto":"Funciones que se pasan, se guardan y se devuelven, y lambda para las de una línea."}
]}
```

## La grieta

`aplicar` del apartado 1 solo sirve para slices de `int`. Para doblar precios con decimales haría falta otra igual, con `float64`; para pasar a mayúsculas una lista de platos, otra con `string`. Es el mismo código tres veces, cambiando solo el tipo. ¿Se puede escribir una sola vez, para cualquier tipo?

## Ejercicios

1. **Triple.** Con el `aplicar` del apartado 1, escribe la función sin nombre que triplica, y aplícala a `[]int{1, 2, 3}`.

2. **Predice.** ¿Qué escribe?

   ```text
   carne := dispensador()
   carne()
   otra := carne
   fmt.Println(otra(), carne())
   ```

3. **Predice.** ¿Qué escribe?

   ```text
   total := 0
   suma := func(x int) { total += x }
   suma(5)
   suma(7)
   fmt.Println(total)
   ```

4. **Un dispensador que empieza donde digas.** Cambia `dispensador` para que reciba el primer número: `desde(100)` da `100`, `101`, `102`…

5. **Predice.** El `for` de tres partes también estrena su variable en cada vuelta. ¿Qué escribe?

   ```text
   var fs []func() int
   for i := 0; i < 3; i++ {
       fs = append(fs, func() int { return i * i })
   }
   fmt.Println(fs[0](), fs[1](), fs[2]())
   ```

6. **Tu iterador.** Escribe `func pares(n int) iter.Seq[int]` que entregue los pares de 2 a `n`. Con `for p := range pares(7)` debe escribir `2`, `4` y `6`.

::::{div}
:class: afondo
7. **El que no mira.** Este iterador no mira lo que devuelve `yield`. ¿Qué pasa con este `for`?

   ```text
   func tres() iter.Seq[int] {
       return func(yield func(int) bool) {
           yield(1)
           yield(2)
           yield(3)
       }
   }

   for n := range tres() {
       if n == 2 {
           break
       }
   }
   ```

8. **Con los dos.** `maps.All(carta)` es un `iter.Seq2[string, int]`: entrega la clave y el valor a la vez. Escribe un `for` que lo recorra y sume los precios de la carta del apartado 7.
::::

## Solucionario

1. `fmt.Println(aplicar([]int{1, 2, 3}, func(x int) int { return x * 3 }))` escribe `[3 6 9]`.
2. `2 3`. `otra := carne` no hace otro dispensador: copia la función, y las dos llevan la misma `n`.
3. `12`. La función cambia `total`, la variable de fuera, no una copia.
4. Por ejemplo:

   ```text
   func desde(primero int) func() int {
       n := primero - 1
       return func() int {
           n++
           return n
       }
   }
   ```

   También vale guardar `n := primero` y devolver el valor antes de sumar uno.

5. `0 1 4`. Cada vuelta tiene su `i`. Antes de Go 1.22 escribía `9 9 9`: las tres funciones veían la misma `i`, que al acabar valía 3.
6. Por ejemplo:

   ```text
   func pares(n int) iter.Seq[int] {
       return func(yield func(int) bool) {
           for p := 2; p <= n; p += 2 {
               if !yield(p) {
                   return
               }
           }
       }
   }
   ```

::::{div}
:class: afondo
7. Pánico. Después del `break`, `yield(2)` devuelve `false`, pero el iterador llama otra vez a `yield(3)`. Go no lo permite, y para el programa con `panic: runtime error: range function continued iteration after function for loop body returned false`.
8. Por ejemplo:

   ```text
   total := 0
   for _, precio := range maps.All(carta) {
       total += precio
   }
   fmt.Println(total)
   ```

   Escribe `28`. Aquí el orden no importa: una suma da lo mismo en cualquier orden.
::::
