---
title: Slices
subtitle: Una ventana a un array
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Encima de los fogones de una cocina hay un **riel de comandas**: una barra con ganchos donde se cuelgan los pedidos, en fila. El riel tiene los ganchos que tiene, ni uno más.

Quien cocina mira solo la parte del riel donde hay comandas. Llega una nueva y se cuelga en el siguiente gancho libre. ¿Y si no queda ninguno? Se trae un riel más largo, se pasan todas las comandas, en orden, y se sigue colgando ahí.

## La pregunta

¿Cómo se guarda una fila de valores bajo un solo nombre, y cómo se hace crecer?

## La idea

Go tiene dos piezas, y conviene no confundirlas.

- Un **array** es el riel: una fila de valores del mismo tipo, uno detrás de otro en la memoria, con un tamaño fijo que forma parte de su tipo. `[4]int` son cuatro enteros, y siempre serán cuatro.
- Un **slice** es la parte del riel que se mira: una **ventana** sobre un array. Son tres datos: dónde empieza, cuántos valores se ven (su longitud, `len`) y cuántos huecos quedan hasta el final del array (su capacidad, `cap`).

Casi siempre se trabaja con slices. El array queda debajo, y Go lo cambia por otro más grande cuando hace falta.

Las posiciones se cuentan **desde 0**: en una fila de 4, van de la 0 a la 3.

## Construcción

### 1 · Un array: tamaño fijo

```go
package main

import "fmt"

func main() {
	var cajas [4]int
	cajas[0] = 120
	cajas[3] = 80
	copia := cajas
	copia[0] = 1
	fmt.Println(cajas, copia, len(cajas))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-1.json","config":{"etiqueta":"array","idea":"Mira las direcciones: cada caja está 8 bytes después de la anterior. Y la copia, en otro sitio.","titulo":"Cuatro cajas en fila"}}
```

Las cuatro cajas empiezan valiendo 0, como cualquier variable de Go. Están **pegadas** en la memoria: cada `int` ocupa 8 bytes, así que la caja 1 está 8 bytes después de la 0. Por eso es tan rápido llegar a la caja que quieras: basta con sumar.

Y `copia := cajas` **copia el array entero**, sus cuatro valores. Cambiar la copia no toca el original.

### 2 · Un paso de más

:::{tip} Predice
¿Qué pasa al ejecutar esto?
:::

```go
package main

import "fmt"

func main() {
	cajas := [4]int{120, 95, 80, 60}
	total := 0
	for i := 0; i <= 4; i++ {
		total += cajas[i]
	}
	fmt.Println(total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-2.json","config":{"etiqueta":"pánico","idea":"La condición del for dice <=. ¿Cuántas vueltas da?","titulo":"La caja que no existe"}}
```

Da cinco vueltas, y en la quinta pide la caja 4, que no existe. Go comprueba cada posición antes de leerla y, si se sale, entra en **pánico**: `index out of range [4] with length 4`. En C, el mismo programa leería lo que hubiera en la memoria de al lado, sin avisar.

Si la posición fuera un número fijo, `cajas[4]`, ni siquiera compilaría.

### 3 · Un slice: la ventana

Un slice se escribe como un array, pero sin el tamaño entre los corchetes.

```go
package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80}
	total := 0
	for i, c := range cajas {
		fmt.Println("Mesa", i, ":", c)
		total += c
	}
	fmt.Println("Total:", total, "en", len(cajas), "mesas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-3.json","config":{"etiqueta":"slice","idea":"cajas no son los números: son 24 bytes que dicen dónde está el array, cuántos se ven y cuántos caben.","titulo":"La caja de cada mesa"}}
```

Fíjate en los bytes de `cajas`: son 24, tres números de 8. El primero es la dirección del array de debajo; el segundo, `len`; el tercero, `cap`. Los valores están en el array, en otro sitio.

`for i, c := range cajas` recorre el slice dando en cada vuelta la posición, `i`, y el valor, `c`. Si solo quieres los valores, `for _, c := range cajas`.

### 4 · Hacer sitio

Con `append` se añade al final. Devuelve el slice nuevo, y hay que guardarlo: `cajas = append(cajas, 60)`.

:::{tip} Predice
Al añadir el 60, ¿cabrá en el array que ya hay?
:::

```go
package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80}
	cajas = append(cajas, 60)
	cajas = append(cajas, 40)
	fmt.Println(cajas, len(cajas), cap(cajas))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-4.json","config":{"etiqueta":"append","idea":"Mira la dirección del array de debajo. ¿Cambia las dos veces?","titulo":"Un riel más largo"}}
```

La primera vez no cabía: el array era de 3. Go reserva uno de 6, en otro sitio, copia las tres cajas y añade la cuarta. Es el riel nuevo. La segunda vez sí había hueco, y el 40 va al siguiente gancho, sin mudanza.

Por eso `append` devuelve el slice: puede que la ventana mire ahora a otro array.

### 5 · Dos ventanas, un array

Con `cajas[1:3]` se abre una ventana sobre un trozo: desde la posición 1 hasta la 3, **sin incluirla**.

:::{tip} Predice
Si cambias `tarde`, ¿cambia `cajas`?
:::

```go
package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80, 60, 40}
	tarde := cajas[1:3]
	tarde[0] = 99
	fmt.Println(cajas)
	fmt.Println(tarde, len(tarde), cap(tarde))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-5.json","config":{"etiqueta":"[1:3]","idea":"tarde no tiene array propio: su ventana se abre sobre el de cajas.","titulo":"El turno de tarde"}}
```

Sí. `tarde` no copia nada: es otra ventana sobre **el mismo array**. Su posición 0 es la 1 de `cajas`. Al cambiarla, cambia lo que ven las dos.

Su longitud es 2, que es `3 - 1`. Su capacidad, 4: los huecos que quedan desde donde empieza hasta el final del array.

### 6 · A una función se le pasa la ventana

:::{tip} Predice
¿Qué escribe? Recuerda el capítulo 5: los argumentos son copias.
:::

```go
package main

import "fmt"

func propina(cajas []int) {
	for i := range cajas {
		cajas[i] += 5
	}
}

func main() {
	cajas := []int{120, 95, 80}
	propina(cajas)
	fmt.Println(cajas)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-6.json","config":{"etiqueta":"función","idea":"Hay dos cajas, una en cada marco. Compara la dirección de su array de debajo.","titulo":"La propina"}}
```

`[125 100 85]`. Es verdad que `propina` recibe una copia, pero una copia **de la ventana**: los 24 bytes con la dirección, `len` y `cap`. El array de debajo es el mismo, y lo que cambia la función se ve desde `main`.

Con un array, `[3]int`, no pasaría: se copiaría entero, como en el apartado 1.

::::{div}
:class: afondo
### 7 · Cuánto crece

```go
package main

import "fmt"

func main() {
	var comandas []int
	for i := range 5 {
		comandas = append(comandas, i)
	}
	fmt.Println(len(comandas), cap(comandas))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-7.json","config":{"etiqueta":"crecer","idea":"Cuenta cuántas veces se muda, y de qué tamaño es cada array nuevo.","titulo":"Comandas de una en una"}}
```

Un slice sin nada, `var comandas []int`, vale `nil`: no tiene array. El primer `append` reserva uno de 1; después, de 2, de 4 y de 8. Mientras el slice es pequeño, Go **dobla** la capacidad en cada mudanza. A partir de 256 crece más despacio, hacia una cuarta parte más cada vez: está en la función `nextslicecap` del código de Go.

El visualizador enseña el programa sin optimizar. Compilado como siempre, desde Go 1.26 el compilador puede dejar preparado en la pila un hueco de 32 bytes para el primer `append`, si el slice no sale de la función: sitio para cuatro `int`, y las primeras mudanzas desaparecen. Lo verás en el ejercicio 8.

Si sabes de antemano cuántos vas a meter, se evitan las mudanzas reservando el sitio de una vez: `make([]int, 0, 12)` crea un slice de longitud 0 y capacidad 12.

**Una función que acepta los que le des.** Con tres puntos, `func total(cajas ...int) int`, se puede llamar como `total(120, 95, 80)`, y dentro `cajas` es un `[]int`. Así es `fmt.Println`. Si ya tienes el slice, se pasa con los puntos detrás: `total(cajas...)`.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Fila de tamaño fijo | `[4]int` | (no hay) | `[i64; 4]` |
| Fila que crece | `[]int` | `list` | `Vec<i64>` |
| Añadir | `s = append(s, x)` | `s.append(x)` | `v.push(x)` |
| Un trozo | `s[1:3]`, comparte | `s[1:3]`, copia | `&v[1..3]`, comparte |
| Fuera de rango | pánico | `IndexError` | pánico |
| Longitud | `len(s)` | `len(s)` | `v.len()` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Ojo con la cuarta fila: en Python, cambiar el trozo no cambia la lista. En Go, sí.
:::

## Conexiones

- **Matemáticas.** Doblar la capacidad sale barato. Para meter 8 valores uno a uno, las mudanzas copian 1 + 2 + 4 = 7. En general, 1 + 2 + 4 + … + $2^{k-1}$ = $2^k - 1$: nunca llega al número de valores. Es la serie geométrica, y por eso `append` es, de media, igual de rápido que escribir en un hueco libre.
- **Historia.** ¿Por qué se cuenta desde 0, y por qué `[1:3]` incluye el 1 pero no el 3? En 1982, Edsger W. Dijkstra lo razonó en una nota de una página, [Why numbering should start at zero](https://www.cs.utexas.edu/~EWD/transcriptions/EWD08xx/EWD831.html). Con el inicio dentro y el final fuera, la longitud es la resta de los dos números, y dos trozos seguidos encajan sin solaparse: `[0:3]` y `[3:5]`.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/arrays","texto":"Arrays sin longitud ni comprobación: caja + 4 es solo una dirección."},
{"libro":"rust","ruta":"/capitulos/trozos","texto":"Un trozo &[T] es también una ventana, y Rust vigila quién puede cambiarla."},
{"libro":"python","ruta":"/capitulos/recorrer-listas","texto":"Las listas, donde un trozo es una copia."},
{"libro":"haskell","ruta":"/capitulos/listas","texto":"Listas que no se cambian: añadir es hacer otra."}
]}
```

## La grieta

Los nombres de los platos también son filas, de letras. Pero haz la prueba: `len("croqueta")` da 8, como sus letras, y `len("jamón")` da 6. ¿De dónde sale la sexta? Un texto no es una fila de letras, sino de algo más pequeño.

## Ejercicios

1. **La media.** Escribe `func media(cajas []int) int`, que devuelva la media entera de las cajas. Pruébala con `[]int{120, 95, 80, 60, 40}`.

2. **Predice.** ¿Qué valen `s`, `len(s)` y `cap(s)` al final?

   ```text
   s := make([]int, 2, 5)
   s = append(s, 7)
   ```

3. **La mejor mesa.** Escribe `func mejor(cajas []int) (int, int)`, que devuelva la posición y el valor de la caja más alta.

4. **Array o slice.** ¿Qué escribe?

   ```text
   a := [3]int{1, 2, 3}
   b := a
   b[0] = 9
   x := []int{1, 2, 3}
   y := x
   y[0] = 9
   fmt.Println(a, x)
   ```

5. **Darle la vuelta.** Escribe `func invertir(s []int)`, que ponga el slice al revés sin crear otro. Pista: el intercambio del capítulo 2, desde los dos extremos.

6. **Las mesas buenas.** A partir de `cajas`, construye con `append` un slice nuevo solo con las que pasan de 90.

::::{div}
:class: afondo
7. **Un `append` que no llega.** ¿Qué escribe?

   ```text
   func otra(cajas []int) {
       cajas = append(cajas, 50)
   }

   func main() {
       cajas := []int{120, 95, 80}
       otra(cajas)
       fmt.Println(cajas)
   }
   ```

8. **Mudanzas.** Si se meten 1000 valores uno a uno en un slice que empieza en `nil`, ¿cuántas veces se muda a un array nuevo? Escribe un programa que lo cuente, mirando cuándo cambia `cap`.
::::

## Solucionario

1. Se suma y se divide entre `len`:

   ```text
   func media(cajas []int) int {
       total := 0
       for _, c := range cajas {
           total += c
       }
       return total / len(cajas)
   }
   ```

   Con esas cinco cajas da 79 (395 entre 5). Ojo: con un slice vacío, dividiría entre cero.

2. `[0 0 7]`, longitud 3 y capacidad 5. `make` deja dos ceros, y el 7 va al siguiente hueco, sin mudanza.
3. Se recorre guardando la mejor hasta ahora:

   ```text
   func mejor(cajas []int) (int, int) {
       pos := 0
       for i, c := range cajas {
           if c > cajas[pos] {
               pos = i
           }
       }
       return pos, cajas[pos]
   }
   ```

   Con las cajas del ejercicio 1 devuelve `0, 120`.

4. `[1 2 3] [9 2 3]`. `b` es una copia del array entero; `y` es otra ventana sobre el array de `x`.
5. Dos posiciones que se acercan:

   ```text
   func invertir(s []int) {
       for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
           s[i], s[j] = s[j], s[i]
       }
   }
   ```

   Como recibe la ventana, cambia el slice de quien la llama.

6. Se empieza con un slice vacío:

   ```text
   buenas := []int{}
   for _, c := range cajas {
       if c > 90 {
           buenas = append(buenas, c)
       }
   }
   ```

   Con las cajas del ejercicio 1 queda `[120 95]`.

::::{div}
:class: afondo
7. `[120 95 80]`. El array estaba lleno, así que `append` se muda a uno nuevo, pero solo cambia la ventana de `otra`, que es una copia. La de `main` sigue mirando el array viejo, de 3. Por eso las funciones que añaden devuelven el slice, como el propio `append`.
8. Con Go 1.27, 10 veces, con capacidades 4, 8, 16, 32, 64, 128, 256, 512, 848 y 1280. El primer array ya es de 4: es el hueco preparado en la pila del apartado 7. Y a partir de 256 ya no dobla.

   ```text
   var s []int
   mudanzas, antes := 0, cap(s)
   for i := range 1000 {
       s = append(s, i)
       if cap(s) != antes {
           mudanzas++
           antes = cap(s)
       }
   }
   fmt.Println(mudanzas, cap(s))
   ```
::::
