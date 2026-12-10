---
title: struct y métodos
subtitle: La ficha de cada plato
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En una cocina, cada plato tiene su **ficha técnica**: una cartulina con el nombre, el precio y si lleva gluten. Va todo junto. Cuando el jefe sube un precio, cambia esa cartulina, y no tres listas que hay que mantener en el mismo orden.

Y en la ficha también va escrito lo que se hace con el plato: cómo se le sube el precio, o si se le puede servir a un celíaco.

## La pregunta

¿Cómo se juntan bajo un solo nombre varios datos de tipos distintos? ¿Y cómo se le enseña a ese dato a hacer cosas?

## La idea

Un **`struct`** es una ficha con **campos**, cada uno con su nombre y su tipo. Primero se describe la ficha, una sola vez; después se rellenan tantas como haga falta.

| Se escribe | Qué hace |
|---|---|
| `type Plato struct { Nombre string; Precio int }` | describe la ficha: un tipo nuevo, `Plato` |
| `Plato{Nombre: "tortilla", Precio: 8}` | rellena una ficha |
| `t.Precio` | un campo de la ficha `t` |
| `func (p *Plato) Subir(n int)` | un **método**: una función que va con la ficha |

En la memoria, los campos van uno detrás de otro, en el orden en que se escribieron. Y una ficha es un valor, como un número: al asignarla o pasarla a una función, se copia entera.

## Construcción

### 1 · La ficha

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	var vacio Plato
	fmt.Println(tortilla)
	fmt.Println(vacio)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-1.json","config":{"etiqueta":"struct","idea":"Mira los bytes de la ficha: qué campo ocupa cada trozo, y qué queda al final sin usar.","titulo":"La cartulina"}}
```

`type Plato struct` no crea ninguna ficha: describe cómo son. Las fichas aparecen en `main`.

En `tortilla` no se ha dicho nada de `Gluten`, y vale `false`. En `vacio` no se ha dicho nada de nada: cada campo tiene su **valor cero**, como cualquier variable del capítulo 2. Por eso `vacio` se escribe `{ 0 false}`: un texto vacío, un 0 y un `false`.

Fíjate en los bytes. `Nombre` ocupa 16, la dirección de las letras y cuántas son (capítulo 7); `Precio`, 8; `Gluten`, 1. Son 25, pero la ficha ocupa **32**. Los 7 del final son **relleno**: Go hace que cada ficha mida un múltiplo de 8, para que en una fila de fichas los campos de 8 bytes caigan siempre en una dirección múltiplo de 8, que es como el procesador los lee más rápido. Lo que haya en el relleno no se usa nunca.

El tamaño se puede preguntar con el paquete `unsafe`: `unsafe.Sizeof(tortilla)` da `32`, y `unsafe.Offsetof(tortilla.Gluten)`, dónde empieza el campo, da `24`.

Los campos empiezan con mayúscula por una razón que verás en el capítulo 23: lo que empieza con mayúscula se ve desde otros paquetes.

### 2 · Copiar una ficha

:::{tip} Predice
Se cambia el precio de `copia`. ¿Cuánto vale el de `tortilla`?
:::

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	copia := tortilla
	copia.Precio = 9
	fmt.Println(tortilla.Precio, copia.Precio)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-2.json","config":{"etiqueta":"copia","idea":"Compara las direcciones de tortilla y de copia.","titulo":"Otra cartulina"}}
```

`copia := tortilla` hace otra ficha, en otro sitio, con los 32 bytes copiados. Cambiar una no toca la otra: escribe `8 9`. Es lo mismo que pasaba con los arrays en el capítulo 6, y lo contrario que con los slices y los mapas, que llevan dentro una dirección.

El `Nombre` de las dos mira las mismas letras, porque se copian los 16 bytes del texto, no las letras. Pero da igual: un texto no se puede cambiar (capítulo 7).

### 3 · Una función que cambia la ficha

Para que una función cambie una ficha de fuera, se le pasa su dirección, como en el capítulo 9.

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func subir(p *Plato, n int) {
	p.Precio += n
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	subir(&tortilla, 2)
	fmt.Println(tortilla.Precio)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-3.json","config":{"etiqueta":"*Plato","idea":"p es un puntero, y sin embargo se escribe p.Precio, sin *.","titulo":"Para la ficha de la tortilla"}}
```

`p` es un `*Plato`, una dirección. Lo correcto sería escribir `(*p).Precio`: ir a la ficha y coger su precio. Pero es tan habitual que Go deja escribir `p.Precio` y pone el `*` por ti.

Pasar la dirección tiene otra ventaja: se copian 8 bytes, y no la ficha entera. Con fichas grandes se nota.

### 4 · Métodos

Una función que trabaja con una ficha se puede escribir **junto a la ficha**. Entonces se llama método, y la ficha va delante del nombre, entre paréntesis: es el **receptor**.

:::{tip} Predice
`tortilla.Subir(2)` no lleva `&`. ¿Qué recibe `Subir`, la ficha o su dirección?
:::

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func (p *Plato) Subir(n int) {
	p.Precio += n
}

func (p Plato) ParaCeliacos() bool {
	return !p.Gluten
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	tortilla.Subir(2)
	fmt.Println(tortilla.Precio, tortilla.ParaCeliacos())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-4.json","config":{"etiqueta":"métodos","idea":"Mira qué es p en cada uno de los dos métodos.","titulo":"Lo que se hace con el plato"}}
```

Hay dos clases de receptor:

| Receptor | Qué recibe | Para qué |
|---|---|---|
| `(p *Plato)` | la dirección de la ficha | para cambiarla |
| `(p Plato)` | una copia de la ficha | para mirarla |

`tortilla.Subir(2)` es, en realidad, `(&tortilla).Subir(2)`: como `Subir` pide una dirección, Go la toma por ti. En la pila, el marco se llama `(*Plato).Subir`: el método `Subir` de los `*Plato`. `ParaCeliacos`, en cambio, recibe una copia, y trabaja sobre ella sin tocar `tortilla`. Escribe `10 true`.

Aquí hay un método de cada clase, para ver la diferencia. En un programa de verdad se hace de otra manera: si algún método de un tipo necesita puntero, se les pone puntero a todos. Lo recomiendan [las preguntas frecuentes de Go](https://go.dev/doc/faq#methods_on_values_or_pointers), para que nadie tenga que acordarse de cuál copia y cuál no.

### 5 · La carta: una fila de fichas

:::{tip} Predice
En el primer bucle, `p` sube un euro, y se ve: escribe 9 y 10. ¿Cómo queda la carta?
:::

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	carta := []Plato{
		{"tortilla", 8, false},
		{"croquetas", 9, true},
	}
	for _, p := range carta {
		p.Precio++
		fmt.Println(p.Nombre, p.Precio)
	}
	fmt.Println(carta)
	for i := range carta {
		carta[i].Precio++
	}
	fmt.Println(carta)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-5.json","config":{"etiqueta":"[]Plato","idea":"En el primer bucle, ¿qué cambia: p o carta?","titulo":"La carta entera"}}
```

Dentro de un `[]Plato` no hace falta repetir `Plato` en cada ficha. Y los campos se pueden dar sin nombre, pero entonces van todos y en orden.

El primer bucle no cambia nada de la carta. En cada vuelta, `p` es una **copia** de la ficha: sube la copia, y por eso escribe `tortilla 9` y `croquetas 10`. Pero la carta sigue igual, `[{tortilla 8 false} {croquetas 9 true}]`.

El segundo bucle sí la cambia, porque `carta[i]` es la ficha de verdad, la que está en el array: al final escribe `[{tortilla 9 false} {croquetas 10 true}]`.

### 6 · Una ficha dentro de un mapa

:::{tip} Predice
¿Compila?
:::

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	carta := map[string]Plato{
		"bravas": {"bravas", 6, false},
	}
	carta["bravas"].Precio = 7
	fmt.Println(carta)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-6.json","config":{"etiqueta":"no compila","idea":"Con un slice se podía. ¿Qué tiene de distinto un mapa?","titulo":"La ficha del guardarropa","traduce":{"cannot assign to struct field carta[\"bravas\"].Precio in map":"no se puede cambiar un campo de una ficha que está dentro de un mapa"}}}
```

En el capítulo 8 viste que un mapa, al crecer, cambia sus valores de sitio. Por eso un valor de un mapa no tiene una dirección fija, y Go no deja tocarlo por dentro: `carta["bravas"]` da una copia. Tampoco deja tomar su dirección: `&carta["bravas"]` no compila.

Hay dos arreglos. Sacar la ficha, cambiarla y volver a guardarla:

```text
p := carta["bravas"]
p.Precio = 7
carta["bravas"] = p
```

O guardar en el mapa las direcciones de las fichas, `map[string]*Plato`. Entonces `carta["bravas"].Precio = 7` sí compila, porque lo que se cambia no está en el mapa: está donde apunta la dirección.

::::{div}
:class: afondo
### 7 · Una ficha dentro de otra

:::{tip} Predice
`DelDia` no tiene ningún método. ¿Compila `hoy.Subir(1)`?
:::

```go
package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func (p *Plato) Subir(n int) {
	p.Precio += n
}

type DelDia struct {
	Plato
	Dia string
}

func main() {
	hoy := DelDia{Plato{"lentejas", 9, false}, "jueves"}
	hoy.Subir(1)
	fmt.Println(hoy.Nombre, hoy.Precio, hoy.Dia)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-7.json","config":{"etiqueta":"incrustar","idea":"La dirección de hoy y la de hoy.Plato: compáralas.","titulo":"El plato del día"}}
```

`Plato` está dentro de `DelDia` sin nombre de campo: está **incrustado**. Su campo se llama como su tipo, `hoy.Plato`, pero no hace falta escribirlo: `hoy.Precio` es `hoy.Plato.Precio`, y `hoy.Subir(1)` es `hoy.Plato.Subir(1)`. Los campos y los métodos de `Plato` **suben** a `DelDia`. Escribe `lentejas 10 jueves`.

Y `Subir` recibe la dirección de `hoy.Plato`, que es la misma que la de `hoy`: el plato es lo primero de la ficha.

Parece herencia, pero no lo es. Un `DelDia` no es un `Plato`: `var p Plato = hoy` no compila (`cannot use hoy (variable of struct type DelDia) as Plato value`). Hay que escribir `hoy.Plato`. Go no tiene herencia: para tratar igual a tipos distintos, se fija en lo que saben hacer, y eso es el capítulo 11.

### 8 · Comparar fichas

```go
package main

import "fmt"

type Plato struct {
	Nombre    string
	Precio    int
	Alergenos []string
}

func main() {
	a := Plato{"croquetas", 9, []string{"gluten", "leche"}}
	b := a
	fmt.Println(a == b)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-8.json","config":{"etiqueta":"==","idea":"Si quitas Alergenos, compila y escribe true.","titulo":"¿Son la misma ficha?","traduce":{"invalid operation: a == b (struct containing []string cannot be compared)":"no se pueden comparar con `==` dos fichas que llevan dentro un slice"}}}
```

Dos fichas se comparan con `==` campo a campo, y son iguales si lo son todos sus campos. Pero solo se puede si todos los campos se pueden comparar, y un slice no se puede (capítulo 6). Con `Nombre`, `Precio` y `Gluten`, sí: dos fichas con los mismos datos dan `true`.

Y lo que se puede comparar con `==` puede ser **clave de un mapa**. Un `map[Plato]int` con el `Plato` del apartado 1 compila; con este, no, por lo mismo que `map[[]string]int` en el capítulo 8.

**Etiquetas.** Detrás de un campo se puede escribir un texto entre comillas invertidas. El compilador no hace nada con él, pero otros paquetes lo leen. El más común es `encoding/json`, que escribe una ficha en el formato JSON:

```text
type Plato struct {
	Nombre string `json:"nombre"`
	Precio int    `json:"precio"`
	Gluten bool   `json:"-"`
}
```

Con estas etiquetas, la tortilla sale como `{"nombre":"tortilla","precio":8}`: con los nombres en minúscula, y sin `Gluten`, porque `"-"` dice que se lo salte. `json` solo ve los campos que empiezan con mayúscula; uno que se llamara `precio` no saldría, con etiqueta o sin ella.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Describir la ficha | `type Plato struct {…}` | `class Plato`, o `@dataclass` | `struct Plato {…}` |
| Un campo que no das | su valor cero | error, si no tiene valor por defecto | error: hay que darlos todos |
| `b := a` | otra ficha, copiada | la misma, con dos nombres | se mueve: `a` ya no vale |
| Un método que la cambia | receptor `*Plato` | `self`, siempre la misma | `&mut self` |
| `a == b` | campo a campo, si se puede | la misma ficha, salvo con `@dataclass` | solo si se pide, con `derive(PartialEq)` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, `b = a` no copia nada: cambiar `b.precio` cambia `a.precio`.
:::

## Conexiones

- **Historia.** La ficha y el `nil` del capítulo 9 nacieron en el mismo papel. En julio de 1965, Tony Hoare escribió [«Record Handling»](https://archive.computerhistory.org/resources/text/algol/ACM_Algol_bulletin/1061032/p39-hoare.pdf), que se publicó en el *ALGOL Bulletin*: proponía guardar cada objeto como un **registro** con campos, unir unos registros con otros por referencias y, para cuando no hubiera a quién señalar, un valor especial: `null`. De ahí salieron los registros de ALGOL W, y de ahí vienen los `struct` de C y de Go.
- **Matemáticas.** Una ficha es un **producto cartesiano**. Un `Plato` es un elemento de textos × enteros × {`false`, `true`}: una terna, con un nombre para cada posición. Por eso a los `struct` se les llama también **tipos producto**: una ficha con dos campos `bool` tiene 2 × 2 = 4 valores posibles. Y el relleno es otra cuenta: redondear 25 hacia arriba al múltiplo de 8 siguiente, que es 32.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/struct","texto":"Los mismos campos y el mismo relleno, pero sin métodos."},
{"libro":"rust","ruta":"/capitulos/struct","texto":"&self mira, &mut self cambia y self se queda la ficha: tres receptores."},
{"libro":"python","ruta":"/capitulos/clases","texto":"Clases con self, donde una ficha nunca se copia sola."}
]}
```

## La grieta

`fmt.Println` escribe un número, un texto, una ficha o una carta entera. ¿De qué tipo es lo que recibe? Y si quisieras una función `total` que sume el precio de platos, de bebidas y de menús, que son fichas distintas pero que todas saben decir su precio, ¿qué tipo le pondrías? Hace falta hablar de un tipo por **lo que sabe hacer**, y no por cómo es por dentro.

## Ejercicios

1. **Tu ficha.** Escribe `type Mesa struct` con dos campos enteros, `Numero` y `Comensales`. Crea la mesa 7 con 4 comensales y escríbela con `fmt.Println`.

2. **Predice.** ¿Qué escribe?

   ```text
   var m Mesa
   fmt.Println(m)
   ```

3. **Predice.** ¿Qué escribe?

   ```text
   a := Mesa{1, 4}
   b := a
   b.Comensales = 6
   fmt.Println(a.Comensales, b.Comensales)
   ```

4. **Un método.** Escribe `func (m *Mesa) Sentar(n int)`, que suma `n` comensales. Prueba con la mesa 3, que tiene 2, y siéntale 3 más.

5. **Predice.** ¿Qué escribe? ¿Por qué?

   ```text
   func (m Mesa) Vaciar() {
       m.Comensales = 0
   }

   func main() {
       mesa := Mesa{2, 5}
       mesa.Vaciar()
       fmt.Println(mesa.Comensales)
   }
   ```

6. **Arréglalo.** Esto no compila. Arréglalo de las dos maneras del apartado 6.

   ```text
   mesas := map[int]Mesa{1: {1, 4}}
   mesas[1].Comensales = 2
   ```

::::{div}
:class: afondo
7. **El orden importa.** ¿Cuánto mide cada ficha? Compruébalo con `unsafe.Sizeof`, y explica la diferencia.

   ```text
   type A struct {
       x bool
       y int64
       z bool
   }

   type B struct {
       y int64
       x bool
       z bool
   }
   ```

8. **Incrustar.** Con la `Mesa` del ejercicio 4, ¿qué escribe?

   ```text
   type Terraza struct {
       Mesa
       Estufa bool
   }

   func main() {
       t := Terraza{Mesa{9, 2}, true}
       t.Sentar(2)
       fmt.Println(t.Comensales, t)
   }
   ```
::::

## Solucionario

1. Escribe `{7 4}`:

   ```text
   type Mesa struct {
       Numero     int
       Comensales int
   }

   func main() {
       m := Mesa{Numero: 7, Comensales: 4}
       fmt.Println(m)
   }
   ```

2. `{0 0}`: los dos campos, con su valor cero.
3. `4 6`. `b` es otra ficha, copiada de `a`.
4. Termina con 5 comensales:

   ```text
   func (m *Mesa) Sentar(n int) {
       m.Comensales += n
   }
   ```

   Con `mesa := Mesa{3, 2}` y `mesa.Sentar(3)`, `mesa.Comensales` vale 5.

5. `5`. `Vaciar` tiene un receptor de valor: recibe una copia de `mesa` y vacía la copia. Con `(m *Mesa)` escribiría `0`.
6. El error es `cannot assign to struct field mesas[1].Comensales in map`. Primera manera, sacar, cambiar y guardar:

   ```text
   m := mesas[1]
   m.Comensales = 2
   mesas[1] = m
   ```

   Segunda, guardar direcciones: `mesas := map[int]*Mesa{1: {1, 4}}`. Entonces `mesas[1].Comensales = 2` compila.

::::{div}
:class: afondo
7. `A` mide 24 y `B`, 16. En `A`, `x` ocupa un byte, pero `y` tiene que empezar en un múltiplo de 8: hay 7 de relleno; después de `z`, otros 7 para cerrar en múltiplo de 8. En `B`, `y` va primero y `x` y `z` van juntos, con 6 de relleno al final. Poner los campos grandes delante ahorra memoria.
8. `4 {{9 4} true}`. `t.Sentar(2)` es `t.Mesa.Sentar(2)`, y recibe la dirección de `t.Mesa`. `Println` escribe la mesa incrustada como una ficha dentro de otra.
::::
