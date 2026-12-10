---
title: Funciones
subtitle: Una receta con nombre
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En la cocina de un restaurante, el jefe grita: «¡Marchando unas bravas para la cuatro!». Nadie le pregunta cómo se hacen. La receta está escrita en una ficha, con su nombre, y quien la prepara solo necesita saber **para quién** y **cuántas raciones**. Las hace en su rincón de la encimera y devuelve un plato.

Al día siguiente, otra comanda: «¡Unas bravas para la nueve!». La misma ficha, con otros datos. Nadie vuelve a escribir la receta.

## La pregunta

¿Cómo se le pone nombre a un trozo de programa, para usarlo tantas veces como haga falta y con datos distintos cada vez?

## La idea

Con una **función**: un trozo de programa con nombre.

- Recibe unos datos, sus **parámetros**.
- Trabaja en su propio rincón de la memoria, su **marco**, con sus propias variables.
- Al acabar, **devuelve** un resultado con `return`, y su marco se borra.

| Pieza | En `func mcd(a, b int) int` |
|---|---|
| El nombre | `mcd` |
| Los datos que recibe | `a` y `b`, los dos `int` |
| Lo que devuelve | un `int` |

Llevas usando una desde el capítulo 1: `main`. Go empieza siempre por ella.

## Construcción

### 1 · Ponerle nombre a Euclides

Este es el bucle de Euclides del capítulo 4, ahora con nombre. Se usa dos veces, con números distintos.

:::{tip} Predice
Cuando `mcd` esté trabajando, ¿cuántos marcos habrá en la memoria?
:::

```go
package main

import "fmt"

func mcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	x := mcd(48, 36)
	fmt.Println(x)
	fmt.Println(mcd(100, 75))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-1.json","config":{"etiqueta":"func","idea":"Mira la pila: al llamar, el marco de mcd se pone encima del de main. Al acabar, desaparece.","titulo":"Euclides, con nombre"}}
```

Dos: el de `main`, abajo, esperando, y el de `mcd`, encima, trabajando. Como una **pila de platos**: el que se usa es el de arriba.

La segunda llamada empieza de cero. Su `a` y su `b` son nuevas, y no se acuerda de nada de la primera.

Fíjate también en el orden. Go empieza a escribir la línea 15, ve que le falta un dato, va a buscarlo a `mcd`, y vuelve **a media línea** para terminarla.

### 2 · Se lleva una copia

:::{tip} Predice
¿Qué número escribe este programa?
:::

```go
package main

import "fmt"

func doblar(raciones int) {
	raciones = raciones * 2
}

func main() {
	raciones := 5
	doblar(raciones)
	fmt.Println(raciones)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-2.json","config":{"etiqueta":"copia","idea":"Hay dos variables que se llaman raciones. Compara sus direcciones.","titulo":"Doblar no dobla"}}
```

Escribe 5. Al llamar, Go **copia** el valor en el marco de `doblar`. Hay dos `raciones`, en dos sitios distintos de la memoria, y `doblar` cambia la suya, que se borra al acabar.

Si quieres el resultado, que la función lo devuelva:

```text
func doblar(raciones int) int {
    return raciones * 2
}
```

y entonces `raciones = doblar(raciones)`. Hay otra manera de cambiar la variable de fuera, con su dirección: es el capítulo 9.

### 3 · Dos resultados

Repartir 10 raciones de 3 en 3 da dos respuestas: cuántas mesas y cuántas sobran. En Go, una función puede devolver las dos a la vez.

```go
package main

import "fmt"

func repartir(raciones, porMesa int) (int, int) {
	return raciones / porMesa, raciones % porMesa
}

func main() {
	mesas, sobran := repartir(10, 3)
	fmt.Println(mesas, sobran)
	_, resto := repartir(17, 5)
	fmt.Println(resto)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-3.json","config":{"etiqueta":"dos","idea":"Lo que devuelve va, en orden, a las variables de la izquierda.","titulo":"Cociente y resto"}}
```

Los resultados van entre paréntesis, `(int, int)`, y se recogen con tantas variables como resultados. El guion bajo, `_`, es un cubo: ahí va lo que no se quiere guardar.

Si solo pones una variable, `x := repartir(10, 3)`, no compila: Go te avisa de que la función devuelve dos valores. Lo verás mucho a partir del capítulo 12, donde casi todas devuelven un resultado y un error.

### 4 · Todos los caminos acaban en `return`

```go
package main

import "fmt"

func sitio(personas int) string {
	if personas <= 2 {
		return "barra"
	} else if personas <= 6 {
		return "mesa"
	}
}

func main() {
	fmt.Println(sitio(9))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-4.json","config":{"etiqueta":"no compila","idea":"Con 9 personas, ¿qué devolvería sitio?","titulo":"Un camino sin salida"}}
```

Con 9 personas no se cumple ninguna de las dos condiciones, y `sitio` llegaría al final sin nada que devolver. Go lo ve antes de ejecutar nada: si una función promete un resultado, **todos** sus caminos tienen que acabar en un `return`. Se arregla con un `else` que devuelva `"salón"`.

### 5 · Dejarlo para el final

Al cerrar el restaurante hay cosas que no se pueden olvidar: apagar los fogones, cerrar la puerta. Con `defer` se apuntan **al principio**, y Go las hace **al final**, al acabar la función.

:::{tip} Predice
¿En qué orden se escriben las cuatro frases?
:::

```go
package main

import "fmt"

func servicio() {
	fmt.Println("Abrir")
	defer fmt.Println("Cerrar la puerta")
	defer fmt.Println("Apagar los fogones")
	fmt.Println("Servir")
}

func main() {
	servicio()
	fmt.Println("Fin")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-5.json","config":{"etiqueta":"defer","idea":"Lo pendiente se ve en el marco de servicio. Fíjate en qué orden se apunta y en qué orden se hace.","titulo":"Cerrar el restaurante"}}
```

Lo pendiente se hace **del último al primero**: otra vez la pila de platos. Tiene sentido: lo último que se abrió es lo primero que se cierra.

### 6 · Pase lo que pase

La gracia de `defer` es que se hace siempre, también si la función entra en pánico. Aquí vuelve la división entre cero del capítulo 3.

```go
package main

import "fmt"

func porMesa(caja, mesas int) int {
	defer fmt.Println("Caja cerrada")
	return caja / mesas
}

func main() {
	fmt.Println(porMesa(100, 0))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-6.json","config":{"etiqueta":"pánico","idea":"El programa se rompe en la línea 7. ¿Se cierra la caja?","titulo":"Cerrar aunque se rompa"}}
```

Antes de pararse, Go hace lo pendiente. Por eso, en cuanto algo se abre (un archivo, una conexión, un candado), se escribe justo debajo el `defer` que lo cierra. Así no se olvida, salga la función por donde salga.

### 7 · Una función que se llama a sí misma

Euclides se puede contar de otra manera. El máximo común divisor de `a` y `b` es el de `b` y el resto; y si `b` es 0, es `a`. Eso, escrito tal cual, es una función que se usa a sí misma: una función **recursiva**.

:::{tip} Predice
¿Cuántos marcos de `mcd` llegará a haber a la vez?
:::

```go
package main

import "fmt"

func mcd(a, b int) int {
	if b == 0 {
		return a
	}
	return mcd(b, a%b)
}

func main() {
	fmt.Println(mcd(48, 36))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-7.json","config":{"etiqueta":"recursión","idea":"Cada llamada pone un plato más en la pila. Luego se quitan, de arriba abajo.","titulo":"Euclides, otra vez"}}
```

Tres marcos de `mcd`, cada uno con su `a` y su `b`. El de arriba encuentra la respuesta, 12, y se la pasa al de debajo, que la devuelve tal cual, y así hasta `main`.

No hay bucle, y sin embargo se repite. Lo importante es que cada llamada sea **más pequeña** que la anterior, y que haya un caso que no se llame más: aquí, `b == 0`.

::::{div}
:class: afondo
### 8 · Detalles de profesional

**`defer` apunta los valores al momento.** Lo que se hace al final se hace con los datos de cuando se escribió el `defer`, no con los del final.

```go
package main

import "fmt"

func main() {
	mesas := 3
	defer fmt.Println("Mesas al abrir:", mesas)
	mesas = 8
	fmt.Println("Mesas ahora:", mesas)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-8.json","config":{"etiqueta":"al momento","idea":"Cuando se apunta el defer, mesas vale 3.","titulo":"Una foto de cuando se abrió"}}
```

**La pila crece sola.** Cada goroutine empieza con una pila pequeña, de 2 KB, y Go la agranda cuando hace falta, hasta 1 GB en un ordenador de 64 bits. Por eso en Go la recursión puede ir muy hondo. Pero si nunca llega al caso que para, se acaba la pila y el programa se rompe: el ejercicio 8.

**Resultados con nombre.** Los resultados pueden llevar nombre, `func repartir(r, p int) (mesas, sobran int)`, y empiezan valiendo cero, como cualquier variable. Sirve para documentar qué es cada uno. Un `return` a secas devuelve lo que valgan en ese momento, pero en funciones largas eso despista: mejor decir siempre qué se devuelve.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Definir | `func f(a, b int) int {` | `def f(a, b):` | `fn f(a: i64, b: i64) -> i64 {` |
| Devolver dos | `return q, r` | `return q, r` | `(q, r)` |
| Recoger dos | `q, r := f()` | `q, r = f()` | `let (q, r) = f();` |
| Tirar uno | `_, r := f()` | `_, r = f()` | `let (_, r) = f();` |
| Hacerlo al salir | `defer` | `try`… `finally` | al acabar el bloque, `Drop` |
| Recursión hasta | 1 GB de pila | 1000 llamadas | lo que dé el sistema |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, 1000 es el tope que trae de serie; en Linux, la pila de Rust es de 8 MB.
:::

## Conexiones

- **Matemáticas.** Una función recursiva es una definición por recurrencia, como las que se demuestran por inducción: el caso que para es el caso base, y la llamada más pequeña, el paso de inducción. La línea `return mcd(b, a%b)` es justo el teorema que se vio en el capítulo 4.
- **Historia.** La pila de llamadas tiene inventores. A mediados de los años cincuenta, Friedrich L. Bauer y Klaus Samelson idearon en Múnich una memoria en la que lo último que entra es lo primero que sale, y la patentaron. La llamaron *Keller*, sótano. En 1988, Bauer recibió por ella el [premio de pionero de la informática](https://history.computer.org/pioneers/bauer.html) del IEEE.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/funciones","texto":"Una función devuelve una sola cosa: para dos, hay que pasarle direcciones."},
{"libro":"rust","ruta":"/capitulos/funciones","texto":"La misma pila de marcos, y dos resultados en una tupla."},
{"libro":"haskell","ruta":"/capitulos/recursion","texto":"Sin bucles: aquí la recursión es la manera de repetir."},
{"libro":"python","ruta":"/capitulos/funciones","texto":"Parámetros con valor por defecto y con nombre, que Go no tiene."}
]}
```

## La grieta

El restaurante tiene doce mesas, y al cerrar quieres la caja de cada una. ¿Doce variables, `caja1`, `caja2`… `caja12`? ¿Y una función para sumarlas, con doce parámetros? ¿Y si mañana abres una terraza con ocho mesas más? Hace falta guardar **una fila de valores** bajo un solo nombre.

## Ejercicios

1. **¿Es par?** Escribe `func esPar(n int) bool` y úsala para escribir si 7 y 10 son pares.

2. **Predice.** ¿Qué escribe este programa?

   ```text
   func cambiar(mesas int) int {
       mesas = mesas + 1
       return mesas
   }

   func main() {
       mesas := 4
       cambiar(mesas)
       fmt.Println(mesas)
       mesas = cambiar(mesas)
       fmt.Println(mesas)
   }
   ```

3. **La cuenta.** Escribe `func cuenta(personas, precio int) int`, que devuelva lo que paga una mesa. Úsala para una mesa de 4 con menú de 15 €.

4. **Horas y minutos.** En el capítulo 3, 200 minutos eran 3 h y 20 min. Escribe `func horas(minutos int) (int, int)`, que devuelva las dos cosas.

5. **El orden de lo pendiente.** ¿Qué escribe esta función?

   ```text
   func cierre() {
       defer fmt.Println("1")
       defer fmt.Println("2")
       defer fmt.Println("3")
       fmt.Println("Cerrando")
   }
   ```

6. **Factorial.** El factorial de 5 es $5 \cdot 4 \cdot 3 \cdot 2 \cdot 1$. Escríbelo como función recursiva, sabiendo que el factorial de $n$ es $n$ por el de $n - 1$, y que el de 0 es 1.

::::{div}
:class: afondo
7. **Un `defer` en cada vuelta.** ¿Qué escribe?

   ```text
   func main() {
       for i := range 3 {
           defer fmt.Println(i)
       }
       fmt.Println("Fuera del bucle")
   }
   ```

8. **Sin caso que pare.** ¿Qué pasa al ejecutar esto?

   ```text
   func contar(n int) int {
       return contar(n + 1)
   }

   func main() {
       fmt.Println(contar(1))
   }
   ```
::::

## Solucionario

1. Con el resto:

   ```text
   func esPar(n int) bool {
       return n%2 == 0
   }
   ```

   `fmt.Println(esPar(7), esPar(10))` escribe `false true`.

2. Escribe 4 y luego 5. La primera llamada trabaja con una copia y su resultado no se guarda en ningún sitio. La segunda sí se guarda.
3. Una línea basta:

   ```text
   func cuenta(personas, precio int) int {
       return personas * precio
   }
   ```

   `cuenta(4, 15)` da 60.

4. Con `/` y `%`:

   ```text
   func horas(minutos int) (int, int) {
       return minutos / 60, minutos % 60
   }
   ```

   `h, m := horas(200)` deja `h = 3` y `m = 20`.

5. `Cerrando`, y después `3`, `2` y `1`: lo pendiente, del último al primero.
6. Igual que el `mcd` recursivo, con su caso que para:

   ```text
   func factorial(n int) int {
       if n == 0 {
           return 1
       }
       return n * factorial(n-1)
   }
   ```

   `factorial(5)` da 120.

::::{div}
:class: afondo
7. `Fuera del bucle`, y después `2`, `1` y `0`. Cada `defer` apunta el valor de `i` de su vuelta, y al acabar `main` se hacen del último al primero.
8. Cada llamada pone un marco más, y ninguna acaba. Cuando la pila llega a 1 GB, Go para el programa con `goroutine stack exceeds 1000000000-byte limit` y `fatal error: stack overflow`.
::::
