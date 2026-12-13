---
title: Interfaces
subtitle: Lo que sabe hacer
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Al final de la noche, la **caja** cobra la cuenta de cada mesa: dos platos, una caña, un menú del día. A la caja no le importa qué es cada cosa. Solo le pregunta a cada una lo mismo: «¿cuánto vales?».

Cualquier cosa que sepa contestar a esa pregunta se puede cobrar. Un postre nuevo, que la caja no ha visto nunca, se cobra igual, si sabe decir su precio.

## La pregunta

¿Cómo se escribe una función que trabaje con fichas de tipos distintos? ¿Qué tipo se le pone a lo que recibe?

## La idea

Una **interfaz** es un tipo que no dice cómo es algo por dentro, sino **qué sabe hacer**: una lista de métodos.

| Se escribe | Qué quiere decir |
|---|---|
| `type Cobrable interface { Precio() int }` | es `Cobrable` todo lo que tenga un método `Precio() int` |
| `var c Cobrable = Plato{…}` | `c` guarda un `Plato`, y solo se le puede pedir `Precio` |
| `c.(Bebida)` | ¿lo que hay dentro de `c` es una `Bebida`? |
| `any` | la interfaz vacía: todo vale |

En Go nadie se apunta a una interfaz. No hay que escribir «`Plato` es `Cobrable`»: si `Plato` tiene el método, ya lo es. Lo comprueba el compilador.

## Construcción

### 1 · La cuenta

```go
package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Plato struct {
	Nombre string
	Euros  int
}

func (p Plato) Precio() int {
	return p.Euros
}

type Bebida struct {
	Nombre string
	Euros  int
	Grande bool
}

func (b Bebida) Precio() int {
	if b.Grande {
		return b.Euros + 1
	}
	return b.Euros
}

func total(cuenta []Cobrable) int {
	suma := 0
	for _, c := range cuenta {
		suma += c.Precio()
	}
	return suma
}

func main() {
	cuenta := []Cobrable{Plato{"tortilla", 8}, Bebida{"caña", 2, true}}
	fmt.Println(total(cuenta))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-1.json","config":{"etiqueta":"interface","idea":"La misma línea, c.Precio(), llama primero a un método y después a otro.","titulo":"La caja"}}
```

`total` no sabe nada de platos ni de bebidas: recibe un `[]Cobrable`. En la primera vuelta, `c` guarda un `Plato`, y `c.Precio()` llama al `Precio` de `Plato`. En la segunda guarda una `Bebida`, y la misma línea llama al de `Bebida`, que cobra un euro más por ser grande. Escribe `11`.

Fíjate en que el campo se llama `Euros` y el método `Precio`. Un `struct` no puede tener un campo y un método con el mismo nombre.

### 2 · Una interfaz por dentro

:::{tip} Predice
`c` empieza sin nada. ¿Cuántos bytes ocupa, y qué hay en ellos?
:::

```go
package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Plato struct {
	Nombre string
	Euros  int
}

func (p Plato) Precio() int {
	return p.Euros
}

type Bebida struct {
	Nombre string
	Euros  int
	Grande bool
}

func (b Bebida) Precio() int {
	if b.Grande {
		return b.Euros + 1
	}
	return b.Euros
}

func main() {
	var c Cobrable
	fmt.Println(c == nil)
	c = Plato{"tortilla", 8}
	fmt.Println(c.Precio())
	c = Bebida{"caña", 2, true}
	fmt.Println(c.Precio())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-2.json","config":{"etiqueta":"16 bytes","idea":"Mira las dos mitades de c: qué cambia en cada una cuando se le asigna otra cosa.","titulo":"Lo que lleva la caja"}}
```

Un valor de interfaz ocupa siempre **16 bytes**, guarde lo que guarde. Los 8 primeros dicen **de qué tipo** es lo que hay dentro, y dónde están sus métodos; los 8 siguientes, **dónde está** el valor. Por eso una interfaz puede guardar una ficha de 24 bytes o de 40: la ficha va aparte, y la interfaz solo apunta a ella.

Al principio, las dos mitades son cero: ni tipo ni valor. Esa interfaz vacía vale `nil`. Cuando se le asigna un `Plato`, Go guarda una copia de la ficha en otro sitio, y `c` guarda el tipo y esa dirección. `c.Precio()` mira el tipo, busca su método y lo llama.

### 3 · Lo que recibe `fmt.Println`

`fmt.Println` escribe números, textos, fichas y mapas. Lo que recibe es de tipo `any`, la interfaz **sin ningún método**: cualquier cosa la cumple.

:::{tip} Predice
`Plato` tiene un método `String`. ¿Qué escribe el programa, `{tortilla 8}` u otra cosa?
:::

```go
package main

import (
	"fmt"
	"strconv"
)

type Plato struct {
	Nombre string
	Euros  int
}

func (p Plato) String() string {
	return p.Nombre + ", " + strconv.Itoa(p.Euros) + " €"
}

func main() {
	tortilla := Plato{"tortilla", 8}
	fmt.Println(tortilla)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-3.json","config":{"etiqueta":"Stringer","idea":"Nadie llama a String en main, pero se llama.","titulo":"El ticket"}}
```

`fmt.Println` mira si lo que le llega tiene un método `String() string`. Si lo tiene, lo llama, y escribe lo que devuelve: `tortilla, 8 €`. Ese método forma la interfaz `fmt.Stringer`, y `Plato` la cumple sin decirlo.

Esto cierra lo que quedó pendiente en el capítulo 9. Con `go build -gcflags=-m`, el compilador cuenta varias cosas de este programa, y entre ellas están estas dos líneas:

```text
./programa.go:19:13: ... argument does not escape
./programa.go:19:14: tortilla escapes to heap
```

`Println` recibe sus argumentos en un slice de `any`, que no sale de la función: «does not escape». Pero, para meter `tortilla` en un `any`, Go copia la ficha y la interfaz apunta a la copia. Esa copia va al montón: «escapes to heap».

### 4 · Un método que pide la dirección

:::{tip} Predice
`Menu` tiene un método `Precio`. ¿Compila?
:::

```go
package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Menu struct {
	Euros int
}

func (m *Menu) Precio() int {
	return m.Euros
}

func main() {
	var c Cobrable = Menu{12}
	fmt.Println(c.Precio())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-4.json","config":{"etiqueta":"no compila","idea":"El método es de *Menu, no de Menu.","titulo":"El menú sin dirección","traduce":{"cannot use Menu{…} (value of struct type Menu) as Cobrable value in variable declaration: Menu does not implement Cobrable (method Precio has pointer receiver)":"un `Menu` no es `Cobrable`: su método `Precio` pide la dirección del menú, y aquí solo hay una copia"}}}
```

`Precio` tiene un receptor `*Menu`: es un método de las **direcciones** de menús. Un `Menu` a secas no lo tiene, así que no es `Cobrable`. En el capítulo 10, `tortilla.Subir(2)` funcionaba porque Go tomaba la dirección por ti. Aquí no puede: la interfaz guardaría una copia del menú, y el método cambiaría la copia, no el menú.

El arreglo es guardar la dirección: `var c Cobrable = &Menu{12}`. Escribe `12`.

### 5 · Preguntar qué hay dentro

A veces hay que saber qué guarda una interfaz. Para eso está el `switch` de tipos.

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Euros  int
}

type Bebida struct {
	Nombre string
	Grande bool
}

func describir(x any) string {
	switch v := x.(type) {
	case Plato:
		return "plato: " + v.Nombre
	case Bebida:
		if v.Grande {
			return "bebida grande: " + v.Nombre
		}
		return "bebida: " + v.Nombre
	default:
		return "otra cosa"
	}
}

func main() {
	cosas := []any{Plato{"tortilla", 8}, Bebida{"caña", true}, 7}
	for _, x := range cosas {
		fmt.Println(describir(x))
	}
	b, ok := cosas[0].(Bebida)
	fmt.Println(b, ok)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-5.json","config":{"etiqueta":"x.(type)","idea":"Dentro de cada case, v tiene un tipo distinto.","titulo":"¿Qué es cada cosa?"}}
```

`switch v := x.(type)` mira el tipo de lo que hay dentro de `x` y entra en su `case`. Dentro, `v` ya no es un `any`: en `case Plato` es un `Plato`, y se le puede pedir `v.Nombre`. El `7` no es ni una cosa ni otra, y va a `default`.

Para preguntar por un solo tipo está `b, ok := cosas[0].(Bebida)`. Lo de dentro es un `Plato`, así que `ok` vale `false` y `b` se queda con el valor cero de `Bebida`: escribe `{ false} false`. Sin `ok`, con `b := cosas[0].(Bebida)` a secas, el programa entraría en pánico: `interface conversion: interface {} is main.Plato, not main.Bebida`.

Pero si un programa pregunta mucho qué hay dentro, quizá le falte un método en la interfaz. Lo bueno de `total` es que no tiene que preguntar nada.

### 6 · Opciones numeradas: `iota`

:::{tip} Predice
Una comanda puede estar pedida, en cocina o servida. A `String` le falta el caso `Servido`. ¿Compila? ¿Qué escribe con las tres?
:::

```go
package main

import "fmt"

type Estado int

const (
	Pedido Estado = iota
	EnCocina
	Servido
)

func (e Estado) String() string {
	switch e {
	case Pedido:
		return "pedido"
	case EnCocina:
		return "en cocina"
	}
	return fmt.Sprintf("Estado(%d)", int(e))
}

func main() {
	for _, e := range []Estado{Pedido, EnCocina, Servido} {
		fmt.Println(int(e), e)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-6.json","config":{"etiqueta":"iota","idea":"Tres opciones con número, y un switch al que le falta una.","titulo":"La comanda, ¿por dónde va?","notas":{"16":"No es `EnCocina`. Y el `switch` no tiene más casos: se acaba sin entrar en ninguno, y `String` sigue en la línea de después. Nadie avisa de que falta `Servido`."}}}
```

Compila sin una queja, y escribe `0 pedido`, `1 en cocina` y `2 Estado(2)`: el estado `Servido` se cuela por el `switch` sin caso y llega a la última línea.

Muchos lenguajes tienen un tipo para «una de estas opciones y ninguna más» (un tipo suma: el `enum` de Rust o de Swift). Go no lo tiene. Lo que hace es **numerar** las opciones. `type Estado int` es un tipo nuevo, con un `int` dentro. En un bloque `const`, `iota` vale 0 en la primera línea, 1 en la segunda, 2 en la tercera…, y las líneas que no dicen nada repiten lo de arriba: `EnCocina` es `Estado = iota` con `iota` = 1. Y con el método `String`, `fmt.Println` escribe el nombre y no el número (el apartado 3).

Pero un `Estado` sigue siendo un número. Nada impide escribir `Estado(7)`, que no es ninguna de las tres. Y nadie avisa si a un `switch` le falta una: ni el compilador ni `go vet`. En Rust, un `match` al que le falta un caso no compila (el error `E0004`). En Go hay que pedírselo a una herramienta de fuera de la biblioteca estándar, como [`exhaustive`](https://github.com/nishanths/exhaustive) (v0.18.0, comprobada al escribir este apartado):

```text
$ exhaustive ./...
main.go:14:2: missing cases in expression switch: Servido
```

Dos costumbres ayudan. Un `default` que haga ruido (que escriba `Estado(7)`, como aquí, o que entre en pánico) hace visible lo que no debería pasar. Y el método `String` de un tipo con muchas opciones no se escribe a mano: lo genera [`stringer`](https://pkg.go.dev/golang.org/x/tools/cmd/stringer), con `//go:generate stringer -type=Estado`.

::::{div}
:class: afondo
### 7 · Una interfaz que no es `nil`

:::{tip} Predice
`p` es `nil`, y `c` guarda `p`. ¿`c == nil`?
:::

```go
package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Plato struct {
	Nombre string
	Euros  int
}

func (p *Plato) Precio() int {
	return p.Euros
}

func buscar(nombre string) *Plato {
	return nil
}

func main() {
	p := buscar("pulpo")
	var c Cobrable = p
	fmt.Println(p == nil, c == nil)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-7.json","config":{"etiqueta":"nil","idea":"Mira la primera mitad de c: ¿es cero?","titulo":"El pulpo que no hay"}}
```

Escribe `true false`. `c` guarda un puntero que vale `nil`, pero sabe de qué tipo es: `*Plato`. Su primera mitad no es cero, y una interfaz solo es `nil` si sus dos mitades lo son. Es una de las trampas más conocidas de Go, y tiene su propia entrada en [las preguntas frecuentes](https://go.dev/doc/faq#nil_error). Si se llamara a `c.Precio()`, el programa entraría en pánico dentro de `Precio`, al leer `p.Euros`.

La regla práctica: si una función devuelve una interfaz y no tiene nada que devolver, que devuelva `nil` a secas, no un puntero `nil`.

### 8 · Lo que el compilador ya no ve

```go
package main

import "fmt"

func main() {
	pedidos := map[any]int{}
	pedidos["tortilla"]++
	pedidos[[]string{"pan", "aceite"}]++
	fmt.Println(pedidos)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-8.json","config":{"etiqueta":"pánico","idea":"En el capítulo 8, un slice como clave no compilaba. ¿Y ahora?","titulo":"La comanda que no cabe en la libreta"}}
```

En el capítulo 8, `map[[]string]int` no compilaba: un slice no se puede comparar, y no puede ser clave. Con `map[any]int`, la clave es un `any`, y un `any` sí se puede comparar. El compilador no sabe qué habrá dentro, y lo deja pasar. Lo descubre el programa al ejecutarse, y entra en pánico: `hash of unhashable type []string`.

Es el precio de `any`: lo que antes comprobaba el compilador pasa a comprobarse al ejecutar. Por eso conviene usar interfaces con métodos, que dicen algo, y dejar `any` para cuando de verdad vale cualquier cosa, como en `fmt.Println`.

**Comprobar que un tipo cumple.** Como nadie declara que cumple una interfaz, un cambio en un método puede dejar de cumplirla sin que nadie se entere hasta que se usa. Para que el compilador lo vigile desde el principio, se escribe una línea que no hace nada más: `var _ Cobrable = Plato{}`.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Decir qué sabe hacer | `type Cobrable interface {…}` | no hace falta (o `typing.Protocol`) | `trait Cobrable {…}` |
| Que un tipo lo cumpla | basta con tener el método | basta con tener el método | hay que escribir `impl Cobrable for Plato` |
| Si no lo cumple | no compila | falla al ejecutar, al llamarlo | no compila |
| Cosas distintas en una lista | `[]Cobrable` | una lista cualquiera | `Vec<Box<dyn Cobrable>>` |
| Preguntar qué hay dentro | `c.(Bebida)`, `switch x.(type)` | `isinstance(c, Bebida)` | casi nunca se hace |
| Una opción de varias | constantes con `iota`; nadie avisa si falta un caso | `enum.Enum` y `match`; nadie avisa al ejecutar | `enum` y `match`; si falta un caso, no compila (`E0004`) |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, una silla en la cuenta da `'Silla' object has no attribute 'precio'` solo cuando le toca cobrarla; en Go y en Rust ni se llega a ejecutar.
:::

## Conexiones

- **Historia.** En 2015, Rob Pike resumió la manera de programar en Go en unos [proverbios](https://go-proverbs.github.io/). Dos son de este capítulo: «cuanto más grande la interfaz, más débil la abstracción» y «`interface{}` no dice nada». Muchas interfaces de la biblioteca de Go tienen un solo método, como `fmt.Stringer`, con `String`, o `io.Writer`, con `Write`.
- **Por dentro.** Russ Cox, del equipo de Go, explicó en 2009 [cómo funcionan](https://research.swtch.com/interfaces) esos 16 bytes. La primera mitad apunta a una tabla con el tipo y los métodos que pide la interfaz. Go no las calcula todas al compilar: hace cada una la primera vez que la necesita y la guarda.
- **Matemáticas.** Un conjunto es un espacio vectorial si tiene una suma y un producto por números que cumplen unas reglas, sin que nadie lo declare. Una interfaz de Go funciona igual: es lo que sabe hacer. Pero el compilador solo comprueba que estén los métodos, no que cumplan las reglas: un `Precio` que devuelva un número negativo también vale.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/traits","texto":"El carné: en Rust hay que decir que un tipo lo tiene, con impl."},
{"libro":"python","ruta":"/capitulos/clases-a-fondo","texto":"Polimorfismo con herencia: clases distintas que responden al mismo método."},
{"libro":"julia","ruta":"/capitulos/despacho-multiple","texto":"Qué método se llama según el tipo de todos los argumentos, no solo del primero."}
]}
```

## La grieta

En el capítulo 7, `strconv.Atoi("4z")` devolvía dos cosas: un número y algo de tipo `error`. ¿Qué es un `error`? ¿Y cómo se escribe una función que a veces no puede hacer su trabajo, como buscar un plato que no está en la carta, sin entrar en pánico y sin devolver un puntero `nil` que engañe a quien lo recibe?

## Ejercicios

1. **Un postre.** Escribe `type Postre struct` con `Nombre` y `Euros`, y su método `Precio`. Añade un flan de 4 euros a la cuenta del apartado 1. ¿Cuánto da `total`?

2. **Predice.** Con la cuenta del apartado 1, ¿qué escribe `fmt.Println(len(cuenta), cuenta[1].Precio())`?

3. **¿Compila?** ¿Qué pasa con esto?

   ```text
   var c Cobrable = 5
   ```

4. **Un ticket bonito.** Dale a la `Bebida` del apartado 1 un método `String` para que `fmt.Println(Bebida{"caña", 2, true})` escriba `caña grande`, y `caña` si no es grande.

5. **¿Es una bebida?** Escribe `func esBebida(c Cobrable) bool` con `_, ok := c.(Bebida)`.

6. **Arréglalo.** El programa del apartado 4 no compila. Arréglalo cambiando solo la línea de `main` que da el error.

::::{div}
:class: afondo
7. **Predice.** ¿Qué escribe? Arréglalo para que escriba `true`.

   ```text
   func buscar() Cobrable {
       var p *Plato
       return p
   }

   func main() {
       fmt.Println(buscar() == nil)
   }
   ```

   (Con el `Plato` del apartado 7, que tiene `Precio` en `*Plato`.)

8. **Lo que ocupa.** Con el `Plato` del apartado 1, ¿qué escribe? Compruébalo.

   ```text
   var c Cobrable = Plato{"tortilla", 8}
   fmt.Println(unsafe.Sizeof(c), unsafe.Sizeof(Plato{}))
   ```
::::

## Solucionario

1. `15`: 8 + 3 + 4.

   ```text
   type Postre struct {
       Nombre string
       Euros  int
   }

   func (p Postre) Precio() int {
       return p.Euros
   }
   ```

   Y en `main`: `cuenta := []Cobrable{Plato{"tortilla", 8}, Bebida{"caña", 2, true}, Postre{"flan", 4}}`.

2. `2 3`: la caña es grande, y cuesta 2 + 1.
3. No compila: `int does not implement Cobrable (missing method Precio)`. Un `int` no tiene ningún método `Precio`.
4. Con el método de abajo, `Println` escribe `caña grande`:

   ```text
   func (b Bebida) String() string {
       if b.Grande {
           return b.Nombre + " grande"
       }
       return b.Nombre
   }
   ```

5. Se queda solo con `ok`:

   ```text
   func esBebida(c Cobrable) bool {
       _, ok := c.(Bebida)
       return ok
   }
   ```

6. `var c Cobrable = &Menu{12}`. Escribe `12`.

::::{div}
:class: afondo
7. `false`: `buscar` devuelve una interfaz con tipo `*Plato` y valor `nil`. Con `return nil` escribe `true`.
8. `16 24`. La interfaz ocupa 16 bytes, el tipo y la dirección; la ficha, 24, el texto y el entero. La ficha no cabe en la interfaz: va aparte.
::::
