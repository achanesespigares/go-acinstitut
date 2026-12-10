---
title: Variables y tipos
subtitle: El cuenco limpio
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Vas a cocinar y sacas un cuenco del armario. Antes de echar nada, miras dentro. En casa, a veces queda un poco de harina de ayer. En la cocina de un buen restaurante, eso no pasa nunca: **todo lo que sale del armario sale limpio**.

Y cada cuenco es para lo suyo. El de las salsas no sirve para amasar pan.

## La pregunta

¿Qué hay dentro de una variable antes de que le des un valor?

## La idea

Una **variable** es un cuenco: un sitio en la memoria para guardar algo. Tiene tres cosas.

- Un **nombre**, para pedirla.
- Un **tipo**, que dice qué cabe en ella y cuánto sitio ocupa.
- Un **valor**, lo que hay dentro.

El nombre y el tipo no cambian nunca. El valor, siempre que quieras.

Y Go friega siempre. Cuando una variable nace, todos sus bytes están a cero. Lo que eso significa en cada tipo se llama **valor cero**.

| Tipo | Guarda | Ocupa | Su valor cero |
|---|---|---|---|
| `int` | números enteros | 8 bytes | `0` |
| `float64` | números con decimales | 8 bytes | `0` |
| `bool` | sí o no: `true` o `false` | 1 byte | `false` |
| `string` | textos | 16 bytes | `""`, un texto sin letras |

Son los tamaños en un ordenador de 64 bits, como casi todos los de ahora. Los 16 bytes de un `string` son siempre 16, sea el texto largo o corto: el capítulo 7 cuenta por qué.

:::{important} En Go no hay cuencos sucios
Una variable sin estrenar no guarda nada raro. Guarda el valor cero de su tipo.
:::

## Construcción

### 1 · El cuenco recién sacado

Con `var`, el nombre y el tipo, en ese orden, nace una variable.

:::{tip} Predice
Este programa no le da valor a ninguna variable. ¿Qué escribirá?
:::

```go
package main

import "fmt"

func main() {
	var comensales int
	var precio float64
	var abierto bool
	var plato string
	fmt.Println(comensales, precio, abierto, plato)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-1.json","config":{"etiqueta":"var","idea":"Mira los bytes de cada variable al nacer: debajo de su valor, en las casillas.","titulo":"Cuatro cuencos limpios"}}
```

Todos los bytes son `00`. En un `int`, eso es el 0; en un `bool`, `false`; en un `string`, un texto vacío. Por eso la línea que escribe acaba en `false`: detrás va el texto vacío, que no se ve.

### 2 · Echar algo: `:=` y `=`

Casi siempre sabes qué quieres guardar, y entonces hay un camino más corto. `:=` **crea** la variable y le da su primer valor, todo a la vez. No hace falta decir el tipo: Go lo saca del valor.

`=`, sin los dos puntos, **cambia** el valor de una variable que ya existe.

```go
package main

import "fmt"

func main() {
	comensales := 4
	fmt.Println(comensales)
	comensales = 6
	fmt.Println(comensales)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-2.json","config":{"etiqueta":":=","idea":"El primero crea el cuenco. El segundo cambia lo que hay dentro. El cuenco es el mismo: mira su dirección.","titulo":"Crear y cambiar"}}
```

La dirección no cambia: es el mismo sitio de la memoria, con otro número dentro.

Los dos puntos se ponen una sola vez, al crearla. Si los repites, Go protesta: `no new variables on left side of :=`, «no hay ninguna variable nueva a la izquierda de `:=`».

### 3 · Para qué sirve empezar en cero

Al cerrar, el restaurante suma lo que ha cobrado. Para sumar hace falta una caja, y la caja empieza vacía.

```go
package main

import "fmt"

func main() {
	var caja float64
	caja = caja + 12.5
	caja = caja + 9
	fmt.Println("En la caja:", caja)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-3.json","config":{"etiqueta":"valor cero","idea":"Nadie ha dicho que la caja empiece en 0. No hace falta.","titulo":"La caja"}}
```

La línea 7 se lee de derecha a izquierda: calcula `caja + 12.5` y guarda el resultado en `caja`. Para la primera suma, Go ya había puesto el 0.

Fíjate en que `=` no es el igual de las matemáticas. Allí, $x = x + 12{,}5$ no tiene solución. Aquí es una orden: «guarda en `caja` lo que había más 12.5».

### 4 · Tres sietes

El tipo no es un detalle. Aquí hay tres sietes: un entero, un número con decimales y un texto.

:::{tip} Predice
¿Se guardarán los tres igual en la memoria?
:::

```go
package main

import "fmt"

func main() {
	mesa := 7
	precio := 7.0
	cartel := "7"
	fmt.Println(mesa, precio, cartel)
	fmt.Printf("%T %T %T\n", mesa, precio, cartel)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-4.json","config":{"etiqueta":"tipos","idea":"La línea 9 escribe los valores. La 10 escribe sus tipos.","titulo":"Tres sietes distintos"}}
```

La línea 9 escribe `7 7 7`. En la terminal parecen lo mismo, y en la memoria no se parecen en nada: mira sus bytes.

El tipo es lo que le dice a Go cómo leerlos. Para preguntárselo está `fmt.Printf` con `%T`: escribe un texto y cambia cada `%T` por un tipo. El `\n` del final es el salto de línea, que `Printf` no pone solo.

### 5 · Cada cosa en su cuenco

Cuatro comensales, a 12.5 euros cada uno.

```go
package main

import "fmt"

func main() {
	comensales := 4
	precio := 12.5
	fmt.Println("Total:", comensales*precio)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-5.json","config":{"etiqueta":"no compila","idea":"Un int por un float64. En una calculadora da 50.","titulo":"Dos cuencos que no se mezclan","traduce":{"invalid operation: comensales * precio (mismatched types int and float64)":"no se puede multiplicar `comensales` por `precio`, porque uno es un `int` y el otro un `float64`"}}}
```

`mismatched types int and float64`: los tipos no casan. Go podría convertir el 4 en 4.0 por su cuenta, como hacen otros lenguajes. Prefiere que lo digas tú:

```text
fmt.Println("Total:", float64(comensales)*precio)
```

`float64(comensales)` hace un número con decimales que vale lo mismo, y la cuenta da 50. La variable `comensales` sigue siendo un `int`. De estas conversiones, y de lo que se puede perder en ellas, trata el capítulo 3.

Tampoco se puede cambiar de tipo a medio camino. Si `comensales` nació con un 4, `comensales = "cuatro"` no compila: en ese cuenco solo caben enteros.

### 6 · Cambiar dos cuencos a la vez

Ana está en la cocina y Luis en la sala, y quieren cambiarse el sitio. Con dos cuencos llenos haría falta un tercero, vacío, para hacer el cambio. En Go, no: se puede dar valor a varias variables de golpe.

```go
package main

import "fmt"

func main() {
	cocina, sala := "Ana", "Luis"
	cocina, sala = sala, cocina
	fmt.Println("Cocina:", cocina)
	fmt.Println("Sala:", sala)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-6.json","config":{"etiqueta":"dos a la vez","idea":"La línea 7 cambia las dos variables en un solo paso.","titulo":"El cambio de turno"}}
```

Go mira primero todo lo que hay a la derecha, y solo después reparte. Por eso ninguno de los dos valores se pierde.

### 7 · Lo que no cambia, y lo que sobra

Hay valores que no deben cambiar: los días de la semana, el número de mesas del local. Para eso están las **constantes**, que se crean con `const`.

```go
package main

import "fmt"

func main() {
	const mesas = 10
	mesas = 12
	fmt.Println(mesas)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-7.json","config":{"etiqueta":"no compila","idea":"Una constante no es un cuenco: es una etiqueta pegada a un número.","titulo":"Una mesa de más","traduce":{"cannot assign to mesas (neither addressable nor a map index expression)":"no se le puede dar otro valor a `mesas`, porque es una constante"}}}
```

El mensaje, `cannot assign to mesas`, es claro hasta el paréntesis. Lo de dentro viene a decir que `mesas` no tiene ningún sitio en la memoria en el que guardar el 12. Al compilar, donde pone `mesas` Go escribe un 10.

Y queda la regla de la encimera, la del capítulo 1. Una variable que nadie usa no deja compilar: `declared and not used`. Ojo con esto: darle un valor **no es usarla**. Usarla es leerla, como al escribirla o hacer una cuenta con ella.

::::{div}
:class: afondo
### 8 · Dos variables con el mismo nombre

Las llaves marcan un **bloque**, y una variable vive hasta que se cierra el bloque en el que ha nacido. Si dentro de un bloque usas `:=` con un nombre que ya existía fuera, no cambias la de fuera. Creas otra que la **tapa**.

:::{tip} Predice
¿Qué dos números escribe?
:::

```go
package main

import "fmt"

func main() {
	total := 10
	{
		total := 5
		total = total + 1
		fmt.Println("dentro:", total)
	}
	fmt.Println("fuera:", total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-8.json","config":{"etiqueta":"bloques","idea":"Dos variables, dos direcciones, un solo nombre.","titulo":"El cuenco que tapa a otro"}}
```

Dentro, 6; fuera, 10, que no se ha enterado de nada. Es uno de los despistes más frecuentes en Go: querías escribir `=` y has escrito `:=`.

### 9 · Constantes sin tipo

En el capítulo 1 quedó una cosa pendiente: ¿por qué `7 / 2.0` compila, si un entero y un decimal no se mezclan?

Porque un número escrito tal cual, como el `7`, todavía no tiene tipo. Es una **constante sin tipo**: un número a secas, que toma el que haga falta en cada sitio. Junto a `2.0` hace de decimal, y la cuenta da 3.5. Al guardarlo en una variable con `:=`, el tipo queda decidido.

Y mientras no tiene tipo, no tiene límite. `const enorme = 1 << 100` es $2^{100}$, un número de 31 cifras que no cabe en ningún `int`. Compila, y se pueden hacer cuentas con él, siempre que lo que acabe en una variable sea razonable.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Crear una variable | `n := 4` | `n = 4` | `let n = 4;` |
| Cambiar su valor | `n = 6` | `n = 6` | Solo si se creó con `let mut` |
| Crearla sin valor | `var n int`, y vale 0 | No se puede | `let n: i32;`, y no te deja leerla |
| Guardar después un texto | No compila | Se puede | No compila |
| Un entero por un decimal | No compila | `4 * 12.5` da 50.0 | No compila |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Tres respuestas a la misma pregunta: Go te da un cuenco limpio, Rust no te deja usarlo hasta que lo llenas, y en Python no hay cuenco hasta que hay algo que echar.
:::

## Conexiones

- **Matemáticas.** El 0 es el **elemento neutro** de la suma: sumarlo no cambia nada. El texto vacío es el neutro de juntar textos, y `false`, el de la «o». Por eso se puede empezar a acumular desde el valor cero sin preparar nada.
- **Seguridad.** En C, un cuenco sin fregar guarda lo que dejó el anterior, y puede ser algo que nadie debía ver. Según [cuenta Microsoft](https://www.microsoft.com/en-us/msrc/blog/2020/05/solving-uninitialized-stack-memory-on-windows), de ahí salieron entre el 5 y el 10 % de los fallos de seguridad que publicó en 2017 y 2018. Su remedio fue que el compilador fregara por su cuenta muchas de esas variables.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/variables","texto":"Cada valor ocupa bytes, y aquí nadie friega: una variable sin valor guarda lo que hubiera antes."},
{"libro":"python","ruta":"/capitulos/variables-asignacion","texto":"Aquí no hay cuencos, sino etiquetas: el mismo nombre puede pegarse hoy a un número y mañana a un texto."},
{"libro":"rust","ruta":"/capitulos/variables","texto":"Una variable que, si no dices lo contrario, no puede variar."},
{"libro":"cpp","texto":"Hereda los cuencos de C, y añade `constexpr`: cuentas hechas antes de ejecutar."},
{"libro":"haskell","ruta":"/capitulos/nombres","texto":"Aquí nada varía: ni siquiera hay un `=` que cambie un valor."}
]}
```

## La grieta

Un `int` ocupa 8 bytes, ni uno más. Y con 8 bytes no se puede escribir cualquier número, igual que en un cuenco no cabe cualquier cantidad de sopa. ¿Qué pasa cuando un número no cabe? ¿Se queja Go, o rebosa?

## Ejercicios

1. **Tres cuencos limpios.** ¿Qué escribe este trozo de programa? Cuenta bien los espacios.

   ```text
   var a int
   var b string
   var c bool
   fmt.Println(a, b, c)
   ```

2. **¿Con puntos o sin puntos?** Escribe `:=` o `=` en cada hueco:

   ```text
   precio ___ 10
   precio ___ 12
   plato ___ "sopa"
   fmt.Println(precio, plato)
   ```

3. **¿De qué tipo?** Di el tipo de cada valor: `7`, `7.0`, `"7"`, `7 > 5`. Compruébalo con `%T`.

4. **La rueda.** Si `a`, `b` y `c` valen 1, 2 y 3, ¿cuánto valen después de `a, b, c = b, c, a`?

5. **El mecánico.** Este programa tiene dos errores. Encuéntralos antes de compilarlo y arréglalos. Debe escribir 50.

   ```text
   mesas := 4
   precio := 12.5
   propina := 2
   total := mesas * precio
   fmt.Println(total)
   ```

6. **Tres cuentas.** Escribe un programa que sume tres cuentas, de 12, 30 y 8 euros, en una variable que empieza con su valor cero, y que escriba el total.

::::{div}
:class: afondo
7. **¿Cuál de las dos?** ¿Qué escribe este trozo? ¿Y si cambias el segundo `:=` por `=`?

   ```text
   mesa := 1
   {
       mesa := 2
       mesa = mesa * 10
   }
   fmt.Println(mesa)
   ```

8. **Un decimal que se esfuma.** Con `const n = 7` y `m := 7`, ¿qué escribe `fmt.Println(n/2.0, m/2.0)`? ¿Y por qué `m/2.5` ni siquiera compila?
::::

## Solucionario

1. `0`, dos espacios y `false`. Entre los dos espacios está el texto vacío: `Println` pone un espacio entre cada dos cosas, aunque una no se vea.
2. `:=`, `=` y `:=`. La primera y la tercera crean; la segunda cambia.
3. `int`, `float64`, `string` y `bool`.
4. 2, 3 y 1. Go mira primero los tres valores de la derecha, y después los reparte.
5. Sobra `propina`, que nadie usa, y no se puede multiplicar un `int` por un `float64`. Arreglado:

   ```text
   mesas := 4
   precio := 12.5
   total := float64(mesas) * precio
   fmt.Println(total)
   ```

6. Escribe `50`:

   ```text
   var total int
   total = total + 12
   total = total + 30
   total = total + 8
   fmt.Println(total)
   ```

::::{div}
:class: afondo
7. Escribe 1: la de dentro es otra variable, que vale 20 y desaparece al cerrar la llave. Con `=`, dentro y fuera hay una sola variable, y escribe 20.
8. `3.5 3`. `n` es una constante sin tipo, y junto a `2.0` hace de decimal. `m` ya es un `int`, y entonces es `2.0` quien se adapta: como vale justo 2, hace de entero, y la división entre enteros da 3. Con `2.5` no puede, porque perdería el medio: `2.5 (untyped float constant) truncated to int`.
::::
