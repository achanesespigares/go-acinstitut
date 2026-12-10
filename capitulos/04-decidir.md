---
title: Decidir y repetir
subtitle: Mirar antes, y volver a mirar
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Mira a quien atiende la puerta de un restaurante. Llega gente, y pregunta: «¿Tenéis reserva?». Si la tienen, a su mesa. Si no, pero queda sitio, también. Y si no queda, a esperar.

Mira ahora a quien sirve. Va a la mesa 1, toma nota; va a la 2, toma nota; va a la 3… Siempre lo mismo, con una mesa distinta cada vez, hasta que no quedan más.

Con esas dos cosas, **elegir** y **repetir**, se lleva un restaurante. Y se escribe cualquier programa.

## La pregunta

¿Cómo sabe un programa qué líneas le tocan, y cuántas veces?

## La idea

Haciéndose una pregunta de sí o no. A esa pregunta se le llama **condición**, y su respuesta es un `bool`: `true` o `false`.

- `if` mira la condición **una vez**. Si se cumple, hace su bloque.
- `for` la mira **una y otra vez**. Mientras se cumpla, repite su bloque.

El **bloque** es lo que va entre llaves.

:::{important} Un `if` y un `for`
En otros lenguajes hay varias maneras de repetir: `while`, `do`, `foreach`… Go tiene una sola palabra, `for`, y sirve para todo.
:::

Para preguntar hacen falta comparaciones:

| Se escribe | Pregunta |
|---|---|
| `a == b` | ¿son iguales? |
| `a != b` | ¿son distintos? |
| `a < b`, `a <= b` | ¿es menor?, ¿es menor o igual? |
| `a > b`, `a >= b` | ¿es mayor?, ¿es mayor o igual? |

Y se pueden juntar: `&&` es «y», `||` es «o» y `!` es «no».

## Construcción

### 1 · Mirar antes

Este es el programa que se rompía en el capítulo 3, el del domingo sin mesas. Ahora mira antes de dividir.

:::{tip} Predice
¿Qué líneas no se van a ejecutar?
:::

```go
package main

import "fmt"

func main() {
	caja := 100
	mesas := 0
	if mesas > 0 {
		fmt.Println("Por mesa:", caja/mesas)
	} else {
		fmt.Println("No ha venido nadie")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-1.json","config":{"etiqueta":"if","idea":"else quiere decir «si no». De los dos bloques, siempre se hace uno, y solo uno.","titulo":"El domingo, arreglado"}}
```

La flecha se salta la línea 9. La división entre cero sigue escrita en el programa, pero nadie llega a hacerla.

La condición no lleva paréntesis, y las llaves son obligatorias, aunque dentro solo haya una línea. El `else` va en la misma línea que la llave que cierra, por lo que viste en el capítulo 1: si lo bajas, Go pone un punto y coma donde no debe.

### 2 · Más de dos caminos

Con `else if` se encadenan preguntas. Se hace el bloque de **la primera** que se cumpla.

```go
package main

import "fmt"

func main() {
	personas := 2
	if personas <= 2 {
		fmt.Println("A la barra")
	} else if personas <= 6 {
		fmt.Println("A una mesa")
	} else {
		fmt.Println("Al salón")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-2.json","config":{"etiqueta":"else if","idea":"Dos personas también son menos de seis. ¿Importa?","titulo":"En la puerta"}}
```

Se cumplen las dos condiciones, porque 2 es menor o igual que 2 y también que 6. Pero en cuanto una se cumple, las demás ni se miran. Por eso **el orden importa**.

### 3 · Preguntar no es guardar

Un despiste de todos los días: escribir un igual donde iban dos.

```go
package main

import "fmt"

func main() {
	mesas := 4
	if mesas = 0 {
		fmt.Println("No ha venido nadie")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-3.json","config":{"etiqueta":"no compila","idea":"Con un igual se guarda un valor. Con dos, se pregunta.","titulo":"Un igual de menos","traduce":{"syntax error: cannot use assignment mesas = 0 as value":"`mesas = 0` guarda un 0, y eso no es una pregunta"}}}
```

En C, este mismo despiste compila: guarda el 0 y sigue como si nada. En Go, la condición de un `if` tiene que ser un `bool`, y lo demás no vale. Tampoco `if mesas`, a secas.

### 4 · El menú de cada día

Cuando todas las preguntas son sobre lo mismo, queda más claro un `switch`. Se lee «según el día».

```go
package main

import "fmt"

func main() {
	dia := 3
	switch dia {
	case 1:
		fmt.Println("Lunes: cerrado")
	case 2, 3, 4:
		fmt.Println("Menú del día")
	default:
		fmt.Println("Carta")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-4.json","config":{"etiqueta":"switch","idea":"Cada case es un valor, o varios separados por comas. default es «en otro caso».","titulo":"Según el día"}}
```

Va probando de arriba abajo y, cuando uno coincide, hace ese y termina. En C y en otros lenguajes hay que acordarse de decir «y para aquí» al final de cada caso. En Go no hace falta.

### 5 · De mesa en mesa

Ahora, a repetir. El `for` más conocido tiene tres partes, separadas por punto y coma:

```text
for mesa := 1; mesa <= 3; mesa++ {
```

1. `mesa := 1`, **cómo se empieza**. Se hace una sola vez.
2. `mesa <= 3`, **la condición**. Se mira antes de cada vuelta.
3. `mesa++`, **el paso**. Se hace al acabar cada vuelta.

```go
package main

import "fmt"

func main() {
	for mesa := 1; mesa <= 3; mesa++ {
		fmt.Println("Mesa", mesa)
	}
	fmt.Println("Ya están todas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-5.json","config":{"etiqueta":"for","idea":"Fíjate en cuándo cambia mesa: al volver a la línea 6.","titulo":"Tomar nota"}}
```

La variable `mesa` nace con el bucle y desaparece con él: en la línea 9 ya no existe.

Para contar hay un atajo. `for mesa := range 5` da cinco vueltas, con `mesa` valiendo 0, 1, 2, 3 y 4. Empieza en 0 y **no llega al 5**.

### 6 · Mientras quede

Muchas veces no se sabe cuántas vueltas hacen falta. Quedan 10 raciones de sopa, y cada mesa pide 3. ¿A cuántas mesas se les puede servir?

Si de las tres partes del `for` dejas solo la del medio, queda un «mientras»:

```go
package main

import "fmt"

func main() {
	raciones := 10
	mesas := 0
	for raciones >= 3 {
		raciones -= 3
		mesas++
	}
	fmt.Println(mesas, "mesas, y sobran", raciones)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-6.json","config":{"etiqueta":"mientras","idea":"«Mientras queden 3 raciones o más». La condición se mira antes de cada vuelta.","titulo":"La olla de sopa"}}
```

Tres mesas, y sobra una ración. ¿Te suena? Son `10 / 3` y `10 % 3`. Dividir es restar muchas veces.

:::{warning} El bucle que no acaba
Si olvidas la línea `raciones -= 3`, la condición se cumple siempre y el programa no termina nunca. En la terminal se para con **Ctrl + C**.
:::

### 7 · Salir a mitad

Un `for` sin nada, `for {`, da vueltas sin fin. Para salir de él está `break`. Aquí los pedidos se doblan cada vez, 32, 64…, en un `uint8`, que como sabes solo llega hasta 255.

:::{tip} Predice
¿Se acabará alguna vez?
:::

```go
package main

import "fmt"

func main() {
	var pedidos uint8 = 16
	for {
		pedidos *= 2
		if pedidos == 0 {
			break
		}
		fmt.Println(pedidos)
	}
	fmt.Println("Ha dado la vuelta")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-7.json","config":{"etiqueta":"break","idea":"La pregunta no está al principio del bucle, sino en medio.","titulo":"Doblar hasta reventar"}}
```

Después del 128 iría el 256, que no cabe, y el byte se queda a 0.

`break` sale del bucle. Su hermano `continue` no sale: deja la vuelta por la mitad y pasa a la siguiente. Sirve para saltarse casos, como en «si la mesa está vacía, `continue`».

### 8 · El bucle más antiguo del mundo

Tienes 48 croquetas y 36 empanadillas, y quieres hacer el mayor número posible de bandejas iguales, sin que sobre nada. Hay que encontrar el mayor número que divide a los dos: su **máximo común divisor**.

Euclides lo resolvió hace unos 2300 años, con un bucle. Divide el grande entre el pequeño y quédate con el pequeño y con el resto. Repite hasta que el resto sea 0.

```go
package main

import "fmt"

func main() {
	a, b := 48, 36
	for b != 0 {
		a, b = b, a%b
	}
	fmt.Println("Bandejas:", a)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-8.json","config":{"etiqueta":"Euclides","idea":"Todo lo que has aprendido, en tres líneas: cambiar dos variables a la vez, el resto y un bucle.","titulo":"El máximo común divisor"}}
```

Doce bandejas, cada una con 4 croquetas y 3 empanadillas.

¿Por qué funciona? Lo que divide a 48 y a 36 divide también a lo que sobra al quitarle 36 a 48, que es 12. Así que el problema «48 y 36» tiene la misma respuesta que «36 y 12», que es más pequeño.

Euclides lo hacía restando, una y otra vez. Con el resto se ahorran muchas vueltas: ya has visto que dividir es restar.

::::{div}
:class: afondo
### 9 · Detalles de profesional

**Una variable para el `if`.** Se puede crear una variable que solo vive dentro del `if` y de su `else`. Va delante, con un punto y coma:

```text
if resto := 17 % 5; resto != 0 {
    fmt.Println("Sobran", resto)
}
```

Lo verás a todas horas a partir del capítulo 12, con los errores.

**Un `switch` sin nada.** `switch {`, a secas, es una cadena de `else if` mejor colocada: cada `case` lleva su propia condición.

**Salir de dos bucles a la vez.** `break` solo sale del bucle en el que está. Para salir también del de fuera, se le pone nombre:

```text
fuera:
    for i := range 3 {
        for j := range 3 {
            if i*j == 2 {
                break fuera
            }
        }
    }
```

Y un aviso: dentro de un `switch`, `break` sale del `switch`, no del bucle que lo rodea. Para salir del bucle, también hace falta el nombre.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Elegir | `if a > 0 {` | `if a > 0:` | `if a > 0 {` |
| Repetir mientras | `for a > 0 {` | `while a > 0:` | `while a > 0 {` |
| Contar del 0 al 4 | `for i := range 5 {` | `for i in range(5):` | `for i in 0..5 {` |
| Sin fin | `for {` | `while True:` | `loop {` |
| `if a = 5` | No compila | No compila | No compila |
| Un valor entre dos | `1 < a && a < 10` | `1 < a < 10` | `1 < a && a < 10` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Python también mira el archivo entero antes de empezar, y con `if a = 5` ni arranca. La última fila es un regalo suyo: deja escribirlo como en clase de matemáticas.
:::

## Conexiones

- **Matemáticas.** El bucle de Euclides está en el libro VII de sus *Elementos*. Y hay bucles de tres líneas de los que nadie sabe si acaban siempre: el del ejercicio 6 lleva décadas sin respuesta.
- **Seguridad.** En 2014, los iPhone y los Mac dejaron de comprobar bien con quién hablaban al conectarse a una página segura. La causa era [una línea repetida](https://www.imperialviolet.org/2014/02/22/applebug.html) detrás de un `if` de C sin llaves: la primera estaba dentro del `if`, y la segunda, fuera. En Go las llaves son obligatorias, y ahí el despiste salta a la vista.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/decidir","texto":"Aquí un `if` también vale algo: se puede guardar en una variable."},
{"libro":"c","ruta":"/capitulos/decidir","texto":"El `switch` que no se para solo, y el `=` que compila donde iba un `==`."},
{"libro":"haskell","ruta":"/capitulos/decidir","texto":"Un lenguaje sin bucles: para repetir, una función se llama a sí misma."},
{"libro":"python","ruta":"/capitulos/bucles","texto":"Los mismos bucles, con sangría en lugar de llaves."}
]}
```

## La grieta

El bucle de Euclides funciona con 48 y 36. ¿Y si ahora quieres el máximo común divisor de 100 y 75? ¿Y de otros diez pares? No vas a copiar las tres líneas cada vez. Hace falta ponerles un **nombre**, y poder decir: «haz aquello de Euclides, ahora con estos dos».

## Ejercicios

1. **Par o impar.** Escribe un programa que, a partir de `n := 7`, diga si es par o impar. Pista: el resto.

2. **¿Cuántas vueltas?** Di cuántas vueltas da cada bucle:

   ```text
   (a) for i := 0; i < 5; i++ {
   (b) for i := 0; i <= 5; i++ {
   (c) for i := range 5 {
   (d) for i := 10; i > 0; i -= 3 {
   (e) for i := 5; i < 5; i++ {
   ```

3. **El orden importa.** En el programa de la puerta, alguien cambia el orden y pregunta primero `personas <= 6`. ¿A qué personas se manda mal, y adónde?

4. **La tabla.** Escribe la tabla de multiplicar del 7, del 1 al 10, con líneas como `7 x 3 = 21`.

5. **Gauss.** Suma los números del 1 al 100 con un bucle. (A Gauss, dicen, le bastó con $\tfrac{100 \cdot 101}{2}$.)

6. **El bucle que nadie entiende.** Empieza con un número. Si es par, divídelo entre 2. Si es impar, multiplícalo por 3 y suma 1. Repite hasta llegar a 1. Escribe el programa y pruébalo con el 6.

::::{div}
:class: afondo
7. **Cuenta hasta 255.** Alguien quiere escribir todos los números que caben en un `uint8`, y hace esto. Compila. ¿Qué pasa al ejecutarlo?

   ```text
   for i := uint8(0); i <= 255; i++ {
       fmt.Println(i)
   }
   ```

8. **FizzBuzz.** Para los números del 1 al 15, escribe `Fizz` si es múltiplo de 3, `Buzz` si lo es de 5, `FizzBuzz` si lo es de los dos, y el número en los demás casos. Hazlo con un `switch` sin nada.
::::

## Solucionario

1. Si el resto de dividir entre 2 es 0, es par:

   ```text
   n := 7
   if n%2 == 0 {
       fmt.Println("par")
   } else {
       fmt.Println("impar")
   }
   ```

2. (a) 5. (b) 6, porque incluye el 5. (c) 5. (d) 4: 10, 7, 4 y 1. (e) Ninguna: la condición se mira antes de la primera vuelta.
3. Los que vienen solos o en pareja acaban en una mesa, porque 1 y 2 también son menores o iguales que 6. La pregunta de la barra ya no se llega a hacer.
4. Un bucle de 1 a 10:

   ```text
   for i := 1; i <= 10; i++ {
       fmt.Println("7 x", i, "=", 7*i)
   }
   ```

5. Da 5050:

   ```text
   suma := 0
   for i := 1; i <= 100; i++ {
       suma += i
   }
   fmt.Println(suma)
   ```

6. Con el 6 sale 6, 3, 10, 5, 16, 8, 4, 2 y 1:

   ```text
   n := 6
   for n != 1 {
       fmt.Println(n)
       if n%2 == 0 {
           n /= 2
       } else {
           n = 3*n + 1
       }
   }
   fmt.Println(n)
   ```

   Se llama **conjetura de Collatz**. Prueba con el 27: da 111 pasos antes de llegar al 1.

::::{div}
:class: afondo
7. No acaba nunca. Un `uint8` siempre es menor o igual que 255, así que la condición se cumple siempre: después del 255 viene el 0. Se arregla contando con un `int`.
8. Primero hay que preguntar por el múltiplo de los dos, porque el orden importa:

   ```text
   for n := 1; n <= 15; n++ {
       switch {
       case n%15 == 0:
           fmt.Println("FizzBuzz")
       case n%3 == 0:
           fmt.Println("Fizz")
       case n%5 == 0:
           fmt.Println("Buzz")
       default:
           fmt.Println(n)
       }
   }
   ```
::::
