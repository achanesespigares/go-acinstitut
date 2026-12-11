---
title: Genéricos
subtitle: una receta, muchos tipos
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En la cámara de la cocina hay **táperes con la etiqueta en blanco**: «Contiene: ______». El mismo táper vale para el caldo, para las croquetas o para la salsa. Nadie fabrica un táper distinto para cada cosa.

Pero, en cuanto escribes «caldo» en la etiqueta, ese táper es de caldo. Nadie mete croquetas en él, y quien lo abre sabe lo que va a encontrar.

## La pregunta

El `aplicar` del capítulo 13 solo sirve para `[]int`. ¿Hay que escribirlo otra vez para `[]float64`, y otra para `[]string`, cambiando solo el tipo? ¿O se puede escribir una sola vez, con el tipo en blanco?

## La idea

Una función puede llevar, además de sus argumentos, **parámetros de tipo**: tipos en blanco, entre corchetes, que se rellenan al usarla. Y cada parámetro de tipo dice qué tipos acepta: su **restricción**.

| Se escribe | Qué quiere decir |
|---|---|
| `func aplicar[T any](xs []T, f func(T) T) []T` | `T` es un tipo en blanco; `any`, que vale cualquiera |
| `aplicar(precios, doble)` | Go deduce que `T` es `int`, por lo que recibe |
| `func maximo[T cmp.Ordered](xs []T) T` | `T` tiene que ser un tipo que se pueda ordenar con `<` y `>` |
| `type Pila[T any] struct { … }` | un tipo con un tipo en blanco: `Pila[string]`, `Pila[int]`… |

## Construcción

### 1 · La misma función, para cualquier tipo

```go
package main

import (
	"fmt"
	"strings"
)

func aplicar[T any](xs []T, f func(T) T) []T {
	nuevos := make([]T, len(xs))
	for i, x := range xs {
		nuevos[i] = f(x)
	}
	return nuevos
}

func doble(x int) int {
	return x * 2
}

func main() {
	fmt.Println(aplicar([]int{8, 6, 12}, doble))
	fmt.Println(aplicar([]string{"pan", "vino"}, strings.ToUpper))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-1.json","config":{"etiqueta":"[T any]","idea":"Mira el nombre del marco en cada llamada: no es el mismo aplicar.","titulo":"Una receta para todo"}}
```

Es el `aplicar` del capítulo 13 con `T` en lugar de `int`. La primera llamada le da un `[]int`, y Go deduce que `T` es `int`: sale `[16 12 24]`. La segunda le da un `[]string`, y `T` es `string`: sale `[PAN VINO]`.

Fíjate en el marco. No pone `aplicar`, sino `aplicar[go.shape.int]` y, después, `aplicar[go.shape.string]`. Al compilar, Go ha hecho **una copia de `aplicar` para cada forma de dato** que se le da: una para los enteros y otra para los textos. Dentro, todo tiene su tipo de verdad: `xs` es un `[]int` o un `[]string`.

### 2 · Lo que no se puede hacer con cualquier tipo

:::{tip} Predice
Esta función busca el más caro. ¿Compila?
:::

```go
package main

import "fmt"

func maximo[T any](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	fmt.Println(maximo([]int{8, 6, 12}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-2.json","config":{"etiqueta":"any","idea":"El error no está en main: está dentro de maximo, aunque solo se use con int.","titulo":"¿Cuál es el más caro?","traduce":{"invalid operation: x > m (type parameter T cannot use operator >)":"no se puede hacer `x > m`: `T` es un tipo en blanco, y no todos los tipos se pueden comparar con `>`"}}}
```

No compila. `any` promete que `T` puede ser **cualquier** tipo, y hay tipos que no se pueden comparar con `>`: un `struct`, un slice, una función. Go comprueba `maximo` una sola vez, sin mirar con qué se usa, y no puede saber que aquí `T` será `int`.

Es la etiqueta del táper: si pone «cualquier cosa», no puedes dar por hecho que lo de dentro se pueda ordenar.

### 3 · Pedir lo que hace falta

Para que `maximo` compile, `T` tiene que prometer algo más que `any`: que se puede ordenar. Esa promesa ya está escrita en el paquete `cmp`.

```go
package main

import (
	"cmp"
	"fmt"
)

func maximo[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	fmt.Println(maximo([]int{8, 6, 12}))
	fmt.Println(maximo([]string{"pulpo", "bravas", "tortilla"}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-3.json","config":{"etiqueta":"cmp.Ordered","idea":"Con textos, > compara en orden alfabético: tortilla va después de pulpo.","titulo":"El más caro y el último de la carta"}}
```

`cmp.Ordered` es la **restricción**: deja pasar los enteros, los reales y los textos, que son los tipos que se pueden comparar con `<` y `>`. Con ella, `x > m` compila. Sale `12` y, con los textos, `tortilla`, el último por orden alfabético.

Y si alguien intenta `maximo([]Plato{…})`, el error sale ahora en la llamada, que es donde está el fallo: `Plato does not satisfy cmp.Ordered`.

### 4 · Una restricción a medida

Una restricción es una interfaz, como las del capítulo 11. Pero, además de métodos, puede decir **qué tipos** valen, separados por `|`:

```go
package main

import "fmt"

type Euros int

type Numero interface {
	~int | ~float64
}

func suma[T Numero](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(suma([]float64{2.5, 1.25}))
	fmt.Println(suma([]Euros{8, 6, 12}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-4.json","config":{"etiqueta":"~int","idea":"total empieza siempre en el valor cero de su tipo: 0 para float64 y 0 para Euros.","titulo":"La cuenta, en lo que sea"}}
```

`Numero` acepta `int` y `float64`. La tilde, `~int`, quiere decir «`int` **o cualquier tipo hecho a partir de `int`**», como `Euros`. Sin la tilde, `suma([]Euros{…})` no compilaría: `Euros` no es `int`, aunque por dentro lo sea.

`var total T` es una variable del tipo en blanco, y empieza, como todas, en su valor cero (capítulo 2). Sale `3.75` y `26`.

### 5 · Un tipo con un tipo en blanco

No solo las funciones. Un tipo también puede llevar parámetros de tipo, y sus métodos los usan:

```go
package main

import "fmt"

type Pila[T any] struct {
	cosas []T
}

func (p *Pila[T]) Pon(x T) {
	p.cosas = append(p.cosas, x)
}

func (p *Pila[T]) Quita() (T, bool) {
	var cero T
	if len(p.cosas) == 0 {
		return cero, false
	}
	x := p.cosas[len(p.cosas)-1]
	p.cosas = p.cosas[:len(p.cosas)-1]
	return x, true
}

func main() {
	var platos Pila[string]
	platos.Pon("hondo")
	platos.Pon("llano")
	fmt.Println(platos.Quita())
	fmt.Println(platos.Quita())
	fmt.Println(platos.Quita())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-5.json","config":{"etiqueta":"Pila[T]","idea":"El último plato que se pone es el primero que se quita.","titulo":"La pila de platos"}}
```

Es la pila de platos del capítulo 5: lo último que se pone es lo primero que se quita. `Pila[string]` es una pila de textos; `Pila[int]` sería otra, de números, con el mismo código.

`Quita` devuelve dos cosas, como un mapa con `v, ok`: el plato y si había alguno. Con la pila vacía, devuelve `cero`, el valor cero de `T` (aquí `""`), y `false`. Escribe `llano true`, `hondo true` y, al final, ` false`: un texto vacío y `false`.

::::{div}
:class: afondo
### 6 · Una copia por forma

:::{tip} Predice
Se llama a `primero` con cuatro tipos distintos. ¿Cuántas copias de `primero` ha hecho Go?
:::

```go
package main

import "fmt"

type Euros int

func primero[T any](xs []T) T {
	return xs[0]
}

func main() {
	a, b := "pan", 8
	fmt.Println(primero([]int{8, 6}))
	fmt.Println(primero([]Euros{3, 4}))
	fmt.Println(*primero([]*string{&a}))
	fmt.Println(*primero([]*int{&b}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-6.json","config":{"etiqueta":"go.shape","idea":"Mira el nombre del marco en cada llamada: hay dos que se repiten.","titulo":"Moldes"}}
```

Dos. `int` y `Euros` comparten `primero[go.shape.int]`: por dentro son lo mismo, ocho bytes con un entero. Y todos los punteros, a lo que sea, comparten `primero[go.shape.*uint8]`: un puntero ocupa ocho bytes con una dirección, apunte a un texto o a un número.

Es la forma en que Go compila los genéricos desde la versión 1.18. Para cada **forma** de dato (cuánto ocupa y dónde lleva punteros, que es lo que le importa al recolector de basura) hace una copia de la función. Lo que cambia entre tipos de la misma forma, como el método que se llama, lo busca al ejecutar en un **diccionario** que le pasa a escondidas. Rust hace una copia para cada tipo, y Python, ninguna.

### 7 · Cuando Go no puede adivinar

Go deduce `T` por lo que recibe la función. Pero ¿y si no recibe nada?

```go
package main

import "fmt"

func vacia[T any]() []T {
	return nil
}

func main() {
	pedidos := vacia()
	fmt.Println(len(pedidos))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-7.json","config":{"etiqueta":"cannot infer","idea":"vacia no recibe nada de lo que Go pueda deducir T.","titulo":"El táper sin etiqueta","traduce":{"in call to vacia, cannot infer T (declared at ./programa.go:5:12)":"al llamar a `vacia`, no se puede deducir qué es `T` (el tipo en blanco de la línea 5)"}}}
```

No compila: nada en `vacia()` dice qué tipo es `T`. Hay que escribirlo, entre corchetes: `pedidos := vacia[string]()`. Es rellenar la etiqueta a mano.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Una función genérica | `func primero[T any](xs []T) T` | `def primero[T](xs: list[T]) -> T` | `fn primero<T: Copy>(xs: &[T]) -> T` |
| Pedir lo que hace falta | una interfaz: `cmp.Ordered` | no hace falta: se prueba al ejecutar | un *trait*: `T: PartialOrd` |
| Si el tipo no vale | no compila | falla al ejecutar, si llega a esa línea | no compila |
| Cuántas copias compila | una por forma de dato | ninguna: no compila | una por tipo |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, los tipos entre corchetes son solo para quien lee y para herramientas como `mypy`: `primero(5)` llega a ejecutarse y falla con `TypeError: 'int' object is not subscriptable`. En Rust, `a > b` con un `T` sin restricción da el error `E0369`, como el apartado 2.
:::

## Conexiones

- **Historia.** Los genéricos llegaron con Go 1.18, el [15 de marzo de 2022](https://go.dev/blog/go1.18), más de doce años después de que Go se hiciera público. El equipo de Go los anunció como el cambio más grande de su historia, y habían sido lo que más pedían quienes lo usaban.
- **Historia, otra vez.** Antes, para no equivocarse, Rob Pike escribió a Philip Wadler, uno de los autores de Haskell y de los genéricos de Java, para preguntarle si quería ayudarles a hacer bien el polimorfismo. De ahí salió [Featherweight Go](https://arxiv.org/abs/2005.11710) (2020), un modelo matemático pequeño de Go con genéricos, en el que demostraron que el diseño se sostenía antes de programarlo.
- **Matemáticas.** «Para todo conjunto $A$, la función identidad $\mathrm{id}_A(x) = x$». Esa frase define muchas funciones a la vez, una para cada $A$: es lo que hace `func id[T any](x T) T`. Y como `id` no sabe nada de `T`, no puede hacer otra cosa que devolver $x$: el tipo solo ya dice lo que hace la función.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/traits","texto":"Genéricos con traits, y una copia del código para cada tipo: la monomorfización."},
{"libro":"haskell","ruta":"/capitulos/clases","texto":"Las clases de tipos: las restricciones de Go, treinta años antes."},
{"libro":"c","ruta":"/capitulos/qsort","texto":"Sin genéricos: qsort ordena cualquier cosa con void* y un tamaño, y nadie comprueba el tipo."}
]}
```

## La grieta

Hasta aquí, el programa hace una sola cosa cada vez: cuando `main` llama a `aplicar`, espera a que acabe. Pero en una cocina de verdad, mientras el caldo hierve, alguien corta las verduras y otro friega. ¿Puede un programa hacer varias cosas a la vez?

## Ejercicios

1. **Contar.** Escribe `func cuenta[T comparable](xs []T, x T) int`, que diga cuántas veces está `x` en `xs`. Pruébala con `[]string{"pan", "vino", "pan"}` y `"pan"`.

2. **Predice.** ¿Compila? ¿Qué escribe?

   ```text
   fmt.Println(maximo([]float64{2.5, 9, 1}))
   ```

3. **Arréglalo.** Esto no compila. ¿Por qué? Arréglalo de dos maneras.

   ```text
   fmt.Println(suma([]int64{1, 2}))
   ```

4. **Dos tipos en blanco.** Escribe `func transformar[T, U any](xs []T, f func(T) U) []U` y úsala para pasar `[]int{8, 6}` a `[]string{"8 €", "6 €"}`.

5. **Predice.** ¿Qué escribe?

   ```text
   var mesas Pila[int]
   mesas.Pon(4)
   n, ok := mesas.Quita()
   m, ok2 := mesas.Quita()
   fmt.Println(n, ok, m, ok2)
   ```

6. **Tu tipo genérico.** Escribe `type Par[A, B any] struct { Primero A; Segundo B }` y crea un `Par[string, int]` con `"tortilla"` y `8`.

::::{div}
:class: afondo
7. **¿Cuántas copias?** Con el `primero` del apartado 6, ¿cuántas copias hace Go si se llama con `[]float64`, `[]int`, `[]bool` y `[]*Euros`?

8. **Con método.** Esta restricción pide un método, como las interfaces del capítulo 11. Escribe `total[T Cobrable](xs []T) int` que sume los `Precio()`, y pruébala con dos `Plato`.

   ```text
   type Cobrable interface {
       Precio() int
   }
   ```
::::

## Solucionario

1. Escribe `2`.

   ```text
   func cuenta[T comparable](xs []T, x T) int {
       n := 0
       for _, y := range xs {
           if y == x {
               n++
           }
       }
       return n
   }
   ```

   `comparable` es la restricción de los tipos que se pueden comparar con `==`: sin ella, `y == x` no compila.

2. Compila: `float64` está en `cmp.Ordered`. Escribe `9`.
3. `int64` no está en `Numero`, que solo deja pasar `~int` y `~float64`: `int64 does not satisfy Numero`. Se arregla convirtiendo los datos a `int`, o añadiendo `~int64` a `Numero`: `~int | ~int64 | ~float64`.
4. Por ejemplo:

   ```text
   func transformar[T, U any](xs []T, f func(T) U) []U {
       nuevos := make([]U, len(xs))
       for i, x := range xs {
           nuevos[i] = f(x)
       }
       return nuevos
   }

   fmt.Println(transformar([]int{8, 6}, func(p int) string { return strconv.Itoa(p) + " €" }))
   ```

   Escribe `[8 € 6 €]`. Go deduce `T` por el slice y `U` por lo que devuelve la función.

5. `4 true 0 false`. La segunda vez la pila está vacía: `Quita` devuelve el valor cero de `int` y `false`.
6. `p := Par[string, int]{"tortilla", 8}`, y `fmt.Println(p)` escribe `{tortilla 8}`.

::::{div}
:class: afondo
7. Cuatro: una para `float64`, una para `int`, una para `bool` y la de los punteros.
8. Por ejemplo, con el `Plato` del capítulo 11:

   ```text
   type Plato struct {
       Nombre string
       Euros  int
   }

   func (p Plato) Precio() int { return p.Euros }

   func total[T Cobrable](xs []T) int {
       t := 0
       for _, x := range xs {
           t += x.Precio()
       }
       return t
   }

   fmt.Println(total([]Plato{{"tortilla", 8}, {"bravas", 6}}))
   ```

   Escribe `14`. Con el `total` del capítulo 11, que recibía `[]Cobrable`, cada plato iba dentro de una interfaz. Aquí no: `xs` es un `[]Plato` de verdad.
::::
