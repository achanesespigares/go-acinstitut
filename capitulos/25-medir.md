---
title: 'Rendimiento: medir'
subtitle: el cronómetro de la cocina
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

El cocinero nuevo dice que, con su cuchillo, pica la cebolla más deprisa. La jefa de cocina no lo cronometra con **una** cebolla: una sola sale distinta cada vez (es más grande, se resbala, suena el teléfono). Le da un saco entero, pone el cronómetro en marcha **cuando la primera cebolla ya está en la tabla** (ir a buscar el saco a la despensa no cuenta), lo para con la última y divide entre las cebollas del saco.

Y apunta otra cosa: **cuántas veces ha tenido que ir a la cámara** a por un táper más grande, porque el que tenía se le quedaba pequeño. Cada viaje cuesta, y los táperes que deja vacíos alguien los tendrá que fregar (el recolector del capítulo 22).

Al final, no se fía de una tarde: repite la prueba varios días, con los dos cuchillos, y solo cambia el cuchillo de la cocina si la diferencia se ve **todas** las veces.

## La pregunta

En el capítulo 24 quedaron dos `Abrevia` que hacen lo mismo con los platos de la carta: una corta bytes y otra corta letras. ¿Cuál es más rápida, y cuánto? Si cada ejecución tarda algo distinto, ¿cómo se mide para que el número signifique algo?

## La idea

| | En la cocina | En Go |
|---|---|---|
| **el cronómetro** | la jefa, con el saco | una función `BenchmarkX(b *testing.B)` en un `_test.go`, y `go test -bench` |
| **el saco** | muchas cebollas, y dividir | `for b.Loop() { … }`: muchas vueltas, y el tiempo **por vuelta** (`ns/op`) |
| **la despensa no cuenta** | el cronómetro empieza con la primera cebolla | lo que va antes del bucle no se cronometra |
| **los viajes a la cámara** | cuántos táperes nuevos | `-benchmem`: reservas por vuelta (`allocs/op`) y bytes (`B/op`) |
| **varios días** | repetir y comparar | `-count=10` y `benchstat` |
| **quién se lleva el tiempo** | mirar en qué se le va la tarde | el perfil: `-cpuprofile` y `go tool pprof` |

Medir no es mirar el reloj una vez: es **repetir** hasta que el azar se reparta, y **comparar** dos versiones en las mismas condiciones.

Desde este capítulo, el visualizador entiende también las funciones de rendimiento. Las ejecuta con `go test -bench`, como tú, pero con `-benchtime=3x` para que se vean **tres vueltas** y no mil millones, y con `-cpu=1`. Su reloj, además, no corre: en el visualizador cada vuelta «no tarda nada». Los tiempos de verdad están en el texto, medidos en el ordenador donde se ha escrito el capítulo (un Xeon a 2,3 GHz, con dos procesadores); en el tuyo saldrán otros números.

## Construcción

### 1 · La primera medida

:::{tip} Predice
`testing` va a dar tres vueltas. ¿Cuántas veces se ejecuta `cuenta := 95`? ¿Y `Propina(cuenta)`?
:::

```go
package main

import "testing"

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func BenchmarkPropina(b *testing.B) {
	cuenta := 95
	for b.Loop() {
		Propina(cuenta)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/25-medir-1.json", "config": {"etiqueta": "go test -bench", "idea": "Un cronómetro que da vueltas.", "titulo": "Cronometrar el saco"}}
```

`cuenta := 95` se ejecuta **una vez**, y `Propina(cuenta)`, **tres**. `go test -bench .` busca las funciones que empiezan por `Benchmark` (el `.` es una expresión regular que encaja con todas) y llama a `BenchmarkPropina` una sola vez, con un `*testing.B`, el cronómetro.

Todo pasa en `b.Loop()`. La primera vez que se la llama **pone el cronómetro a cero**: lo de antes del `for`, la preparación, no cuenta. Después devuelve `true` mientras queden vueltas, y cuando llega a la meta para el cronómetro, apunta las vueltas en `b.N` y devuelve `false`. La meta la decide `testing`: normalmente, todas las que quepan en un segundo (`-benchtime=1s`, el valor por omisión); aquí, tres (`-benchtime=3x`).

La línea que importa es la del nombre: `BenchmarkPropina`, las vueltas y lo que tardó **cada una**, de media. En este ordenador, sin `-benchtime`:

```text
BenchmarkPropina-2   	1000000000	         0.5310 ns/op
```

Mil millones de vueltas (el máximo que da `testing`), a medio nanosegundo cada una. El `-2` es el número de procesadores que usa el programa (`GOMAXPROCS`); con `-cpu=1`, como en el visualizador, no sale. Las líneas de arriba (`goos`, `goarch`, `cpu`) dicen **dónde** se ha medido, porque una medida sin su máquina no dice nada.

`b.Loop` llegó con Go 1.24, en febrero de 2025. Antes había que hacerlo a mano.

### 2 · A la antigua: b.N

:::{tip} Predice
Ahora el bucle va de 0 a `b.N`. ¿Cuántas veces llama `testing` a `BenchmarkPropina`? ¿Cuántas se ejecuta `cuenta := 95`?
:::

```go
package main

import "testing"

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func BenchmarkPropina(b *testing.B) {
	cuenta := 95
	for i := 0; i < b.N; i++ {
		Propina(cuenta)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/25-medir-2.json", "config": {"etiqueta": "b.N", "idea": "Una pasada para tantear y otra para medir.", "titulo": "El saco, a la antigua"}}
```

`testing` llama a `BenchmarkPropina` **dos veces**, cada una en su goroutine, y `cuenta := 95` se ejecuta dos veces. La primera, con `b.N = 1`, para tantear: una vuelta, y mira lo que ha tardado. Con eso calcula cuántas vueltas caben en un segundo y vuelve a llamar a la función **desde el principio** con un `b.N` mayor, aquí 3. Con `-benchtime=1s` puede hacer varias pasadas, cada una hasta cien veces mayor que la anterior, hasta que una dure el segundo.

En este estilo el cronómetro va desde que empieza la función: la preparación **sí** cuenta, y en cada pasada. Si es cara (leer un archivo, montar una carta de mil platos), hay que poner el cronómetro a cero a mano después de prepararla, con `b.ResetTimer()`. Con `b.Loop` no hace falta, y la función se llama una sola vez.

Los dos estilos usan `b.N`, pero de forma distinta: con `b.Loop`, `b.N` vale 0 mientras se dan vueltas y se rellena al final (en el visualizador de arriba: 1 antes del bucle, 0 mientras da vueltas y 3 al final). No se mezclan: un bucle `for b.Loop()` no debe mirar `b.N`.

Hoy se escribe con `b.Loop`, pero verás `b.N` en casi todo el código escrito antes de 2025. Y hay una diferencia que no se ve en el visualizador, con el tiempo de verdad (apartado 8).

### 3 · Los viajes a la cámara

:::{tip} Predice
`platos` empieza vacío, sin sitio. Para meter cinco platos con `append`, ¿cuántas veces hay que ir a la cámara a por un sitio nuevo? ¿Qué capacidad tiene al final?
:::

```go
package main

import "fmt"

func main() {
	carta := []string{"sopa", "guiso", "flan", "café", "vino"}
	var platos []string
	for _, p := range carta {
		platos = append(platos, p)
	}
	fmt.Println(len(platos), cap(platos))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/25-medir-3.json", "config": {"camara": true, "etiqueta": "append", "idea": "Cada vez que no cabe, un táper más grande.", "titulo": "Un táper que se queda pequeño"}}
```

Cuatro viajes, y la capacidad acaba en 8. Es el `append` del capítulo 6, visto desde la cámara. Cuando el plato no cabe, `append` pide a la cámara un array más grande, del doble, copia en él lo que había y añade el plato: capacidad 1, 2, 4 y 8. El array de antes ya no lo apunta nadie: es basura, un táper vacío que se queda en la cámara hasta que pase el recolector (capítulo 22).

Cada viaje es una **reserva** en el montón: pedir el sitio, copiar lo que había y, más tarde, que el recolector lo encuentre y lo libere. Con cinco platos da igual. Con cien mil, en una función a la que se llama un millón de veces, es casi todo lo que hace el programa.

El visualizador enseña el programa sin optimizar. Compilado como siempre, el primer `append` usa el hueco de 32 bytes que el compilador deja en la pila (capítulo 6), con sitio para dos `string`, y los viajes son dos: los de 4 y 8.

### 4 · Con el sitio reservado

:::{tip} Predice
Ahora `platos` se crea con `make([]string, 0, len(carta))`. ¿Cuántos viajes a la cámara?
:::

```go
package main

import "fmt"

func main() {
	carta := []string{"sopa", "guiso", "flan", "café", "vino"}
	platos := make([]string, 0, len(carta))
	for _, p := range carta {
		platos = append(platos, p)
	}
	fmt.Println(len(platos), cap(platos))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/25-medir-4.json", "config": {"camara": true, "etiqueta": "make", "idea": "Pedir de una vez el táper que va a hacer falta.", "titulo": "El táper justo"}}
```

**Ninguno.** `make` pide de una vez un array con sitio para 5 platos, aunque ninguno esté puesto todavía (longitud 0, capacidad 5), y cada `append` escribe en el sitio siguiente, sin copiar nada. Al final, la capacidad es la justa, 5. Y ese array ni siquiera va a la cámara: el compilador sabe que `len(carta)` es 5 (la carta está escrita ahí mismo), y como `platos` no sale de `main` (solo se mira su longitud y su capacidad), lo deja en la encimera, en la pila de `main` (el análisis de escape del capítulo 9). Con `go build -gcflags=-m` lo dice: `make([]string, 0, 5) does not escape`.

Si `platos` saliera de la función (si la devolviera, por ejemplo) o su tamaño no se supiera al compilar, sería un viaje a la cámara. Uno solo.

Es el consejo de rendimiento más repetido en Go: **si sabes cuántos van a ser, reserva el sitio**. Pero un consejo no es una medida. ¿Cuánto se gana de verdad?

### 5 · Medir las reservas: -benchmem

:::{tip} Predice
Las dos `Abrevia` del capítulo 24 y las dos maneras de copiar una carta de 100 platos. ¿Cuál de cada pareja es más rápida? ¿Cuántas veces más?
:::

Un paquete `cocina` con las cuatro funciones (las de los apartados 3 y 4, con la carta como argumento, y las dos `Abrevia`) y una función de rendimiento para cada una:

```go
func BenchmarkAbreviaLetras(b *testing.B) {
	for b.Loop() {
		AbreviaLetras("croquetas")
	}
}

func BenchmarkSinSitio(b *testing.B) {
	c := carta(100) // "plato 0" … "plato 99": la despensa, no cuenta
	for b.Loop() {
		SinSitio(c)
	}
}
```

Con `-benchmem`, cada línea dice también cuántas reservas en el montón hace **cada vuelta** (`allocs/op`) y cuántos bytes pide (`B/op`). En este ordenador:

```text
$ go test -bench . -benchmem
goos: linux
goarch: amd64
pkg: cocina
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
BenchmarkAbrevia-2         	1000000000	         0.5294 ns/op	       0 B/op	       0 allocs/op
BenchmarkAbreviaLetras-2   	52845156	        22.79 ns/op	       0 B/op	       0 allocs/op
BenchmarkSinSitio-2        	  741882	      1641 ns/op	    4464 B/op	       8 allocs/op
BenchmarkConSitio-2        	 1951884	       623.2 ns/op	    1792 B/op	       1 allocs/op
PASS
ok  	cocina	4.177s
```

La respuesta del capítulo 24: la `Abrevia` de letras tarda unas **40 veces** más que la de bytes. La de bytes no hace casi nada: `plato[:3]` es un trozo del mismo texto, sin copiar ni recorrer nada. La de letras tiene que leer el texto entero y decodificar el UTF-8 para saber dónde empieza cada letra (capítulo 7). Ninguna de las dos va a la cámara: el compilador ha podido dejar el `[]rune` en la encimera. Aun así, son 23 nanosegundos: hacen falta más de 40 millones de platos para perder un segundo. Si la carta tiene la palabra `piña`, la rápida está **mal**, y entonces da igual lo que tarde.

Con la carta, `ConSitio` hace **una** reserva por vuelta: 100 textos de 16 bytes, 1600, que la cámara redondea a 1792, el tamaño de táper más cercano. `SinSitio` hace 8 (la capacidad va doblándose: 1, 2, 4… hasta 128), pide más del doble de bytes y tarda casi tres veces más.

Fíjate en lo que **no** se ha hecho: comparar dos números sueltos. Una medida de 1641 frente a 623 podría ser casualidad (otro programa usando el procesador en ese momento). ¿Cómo se sabe que la diferencia es de verdad?

### 6 · Comparar de verdad: -count y benchstat

:::{tip} Predice
Un `Ticket` que escribe los 100 platos uno por línea, sumando textos con `+=`. Se cambia por uno con `strings.Builder` (capítulo 7). ¿Se nota?
:::

La receta para comparar dos versiones: medir la vieja **diez veces**, guardar el resultado, cambiar el código, medir la nueva diez veces y dárselo todo a **`benchstat`**:

```text
$ go test -run='^$' -bench . -benchmem -count=10 > viejo.txt
  (se cambia Ticket)
$ go test -run='^$' -bench . -benchmem -count=10 > nuevo.txt
$ benchstat viejo.txt nuevo.txt
       │   viejo.txt   │              nuevo.txt              │
       │    sec/op     │   sec/op     vs base                │
Ticket   10137.0n ± 2%   664.3n ± 6%  -93.45% (p=0.000 n=10)

       │   viejo.txt   │              nuevo.txt               │
       │     B/op      │     B/op      vs base                │
Ticket   45.750Ki ± 0%   1.867Ki ± 0%  -95.92% (p=0.000 n=10)

       │  viejo.txt   │             nuevo.txt              │
       │  allocs/op   │ allocs/op   vs base                │
Ticket   100.000 ± 0%   8.000 ± 0%  -92.00% (p=0.000 n=10)
```

`-run='^$'` no deja ejecutar ninguna prueba normal (ningún nombre encaja con «nada»): solo las de rendimiento. `-count=10` repite cada una diez veces. `benchstat` se instala aparte, con `go install golang.org/x/perf/cmd/benchstat@latest`.

Para cada versión da la **mediana** de las diez medidas y, tras el `±`, cuánto puede moverse (el intervalo de confianza de la mediana). Después, la diferencia (`-93.45%`: unas quince veces más rápido) y la **p**: la probabilidad de ver una diferencia así si las dos versiones fueran igual de rápidas. Si p es menor que 0,05, la diferencia se da por buena. Si no, `benchstat` escribe `~`: no se ha visto diferencia. Comparando la misma `Abrevia` consigo misma, sale `~ (p=0.425 n=10)`, como tiene que ser.

La versión con `+=` reserva un texto nuevo **en cada vuelta** del `for`: 100 reservas. Y cada una copia todo lo que había: casi 46 KiB pedidos para escribir un ticket de 890 bytes (lo verás en el ejercicio 4). `strings.Builder` va creciendo como un `append`: 8 reservas.

::::{div}
:class: afondo
### 7 · Dónde se va el tiempo: pprof

:::{tip} Predice
¿En qué gasta el tiempo el `Ticket` con `+=`: en el `for`, en sumar los textos o en otra cosa?
:::

Medir dice **cuánto**. Para saber **dónde**, se pide un perfil: mientras se ejecuta, el programa se para 100 veces por segundo y apunta qué función estaba haciendo cada vez. Las funciones que salen en más muestras son las que se llevan el tiempo.

```text
$ go test -run='^$' -bench Ticket -cpuprofile cpu.out
$ go tool pprof -top -nodecount=8 cpu.out
Duration: 1.19s, Total samples = 1180ms (99.37%)
Showing nodes accounting for 590ms, 50.00% of 1180ms total
      flat  flat%   sum%        cum   cum%
     140ms 11.86% 11.86%      140ms 11.86%  runtime.memmove
      90ms  7.63% 19.49%     1170ms 99.15%  runtime.concatstrings
      90ms  7.63% 27.12%      100ms  8.47%  runtime.typePointers.next
      70ms  5.93% 33.05%       70ms  5.93%  runtime.gcmarknewobject
      60ms  5.08% 38.14%      190ms 16.10%  runtime.scanObject
      50ms  4.24% 42.37%      170ms 14.41%  runtime.(*sweepLocked).sweep
      50ms  4.24% 46.61%       80ms  6.78%  runtime.scanblock
      40ms  3.39% 50.00%       60ms  5.08%  runtime.(*spanSet).push
```

Dos columnas. **`flat`** es el tiempo que la función pasa haciendo su propio trabajo; **`cum`** (acumulado), el suyo más el de todas las funciones a las que llama. `runtime.concatstrings`, la función que hace cada `+=`, está en el 99 % de las muestras: casi todo el programa es sumar textos. Dentro de ella, `memmove` es la copia de los bytes. Y el resto de la lista es **el recolector**: `scanObject` y `scanblock` marcan lo que sigue vivo, `sweep` barre la basura (capítulo 22). Los cien textos que se tiran en cada vuelta hay que fregarlos.

Un perfil se lee de arriba abajo buscando la función **tuya** con más `cum`, y después mirando qué hace dentro. Con `-memprofile mem.out` sale lo mismo para las reservas, y `go tool pprof -http=:8080 cpu.out` lo enseña en el navegador, también como grafo. Las muestras son eso, muestras: con 118, una función que sale en una o dos puede ser casualidad.
::::

::::{div}
:class: afondo
### 8 · Cuando el compilador borra la cuenta

:::{tip} Predice
Las funciones de los apartados 1 y 2 miden lo mismo, `Propina(95)`. ¿Dan el mismo tiempo?
:::

No. En este ordenador:

```text
BenchmarkPropina-2   	1000000000	         0.5310 ns/op    (con b.Loop)
BenchmarkPropina-2   	1000000000	         0.1336 ns/op    (con b.N)
```

0,13 nanosegundos es menos de lo que dura un ciclo del procesador (a 2,3 GHz, un ciclo son 0,43 ns): ahí no se está calculando nada. El compilador **mete** `Propina` dentro del bucle (`go test -gcflags=-m` lo dice: `inlining call to Propina`), ve que `(95 + 5) / 10` da siempre 10 y que nadie usa el resultado, y borra la cuenta. Lo que se mide con `b.N` es un `for` vacío.

Antes de `b.Loop`, para evitarlo, se guardaba el resultado en una variable del paquete, un «sumidero» que el compilador no puede tirar. `b.Loop` lo hace sola: en un `for b.Loop()`, el compilador **mantiene** los argumentos y los resultados de las llamadas, aunque nadie los use. Por eso con `b.Loop` sale medio nanosegundo: el tiempo de hacer de verdad la cuenta.

La lección vale para cualquier lenguaje con optimizador (en el libro de C, el capítulo 21): una medida demasiado buena para ser verdad suele ser una medida de nada.
::::

::::{div}
:class: afondo
### 9 · Cruzar a C: cgo

:::{tip} Predice
Una propina calculada en C, llamada desde Go. ¿Cuánto cuesta la llamada, comparada con la misma cuenta en Go?
:::

Go puede llamar a funciones de C, y para eso está **cgo**. El código C va en un comentario justo encima de `import "C"`, y lo que se declara ahí aparece en Go como si fuera de un paquete llamado `C`:

```go
package main

/*
#include <stdlib.h>
#include <string.h>

int propina(int cuenta) {
	return (cuenta + 5) / 10;
}

size_t letras(const char *s) {
	return strlen(s);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(C.propina(C.int(95)))
	plato := C.CString("croquetas")
	defer C.free(unsafe.Pointer(plato))
	fmt.Println(C.letras(plato))
}
```

Escribe `10` y `9`. Hacen falta un compilador de C (`gcc`) y `CGO_ENABLED=1`, que es lo que hay por omisión si Go encuentra uno. Con `CGO_ENABLED=0`, el archivo no se compila: `build constraints exclude all Go files`. Los tipos no son los de Go: un `int` de C es `C.int`, y un texto de C es un puntero a bytes acabado en cero (capítulo 7 del libro de C). Por eso `C.CString` **copia** el texto a memoria de C, reservada con `malloc`, que el recolector de Go no ve: hay que liberarla a mano con `C.free`. Si se olvida, se pierde. Y el ejecutable ya no lleva todo dentro, como el táper del capítulo 1: `file` dice que está enlazado de forma dinámica (*dynamically linked*), con la biblioteca de C del sistema.

¿Y el precio de cruzar? Con funciones de rendimiento, en este ordenador:

```text
Go-2           0.5300n ± 4%    (Propina en Go: el compilador la mete en el bucle)
GoSinMeter-2    1.063n ± 1%    (la misma, con //go:noinline: una llamada de verdad)
C-2             26.61n ± 1%    (C.propina)
CTexto-2        91.67n ± 1%    (C.CString, C.letras y C.free)
```

Llamar a C cuesta unas **25 veces** lo que una llamada de Go que no se mete en el bucle, y medio centenar si se mete. La cuenta es la misma; lo que cuesta es **cruzar**. Una goroutine tiene una pila pequeña que crece (capítulo 21), y C no sabe nada de eso: antes de entrar, Go cambia a la pila del hilo del sistema y avisa al planificador de que esa goroutine se va a un sitio del que no sabe cuándo volverá, como en una llamada al sistema. Al volver, lo contrario. Y el compilador de Go no puede meter dentro una función de C. Con un texto, además, la copia, el `malloc` y el `free`. `-benchmem` dice `0 B/op` en las cuatro: la memoria de C no la cuenta, porque no es de Go.

Por eso cgo merece la pena para hacer en C **mucho** trabajo de una vez (una biblioteca que ya existe: SQLite, una de imágenes, una de cálculo), y no para llamar a C un millón de veces con trabajos pequeños. Y por eso en Go se escribe casi todo en Go, aunque haya en C una versión más rápida.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Medir | `BenchmarkX(b *testing.B)` y `go test -bench`, dentro | el módulo `timeit`: `python -m timeit 'código'` | `#[bench]` solo en *nightly*; en estable, un paquete de fuera, como `criterion` |
| Cuántas vueltas | las decide `testing`, hasta llenar un segundo | `timeit` también: hasta llenar unos 0,2 segundos, y repite 5 veces | `criterion` también, con estadística |
| Que no se borre la cuenta | `b.Loop` mantiene llamadas y resultados | no hace falta: Python no borra nada | `std::hint::black_box(x)` |
| Reservas | `-benchmem` | `tracemalloc` | nada dentro: un contador o una herramienta |
| Comparar | `-count=10` y `benchstat` | a mano | `criterion` compara con la medida anterior |
| Dónde se va el tiempo | `-cpuprofile` y `go tool pprof` | `cProfile` | `perf`, `valgrind`… de fuera |
| Llamar a C | cgo: `import "C"`, y cada llamada cuesta cruzar | `ctypes`, o una extensión escrita en C | `extern "C"`, y llamar es `unsafe`; cruzar casi no cuesta |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** La frase más citada sobre rendimiento es de Donald Knuth, en «Structured Programming with go to Statements» (*Computing Surveys*, diciembre de 1974): la optimización prematura es la raíz de todos los males. Pero el párrafo sigue: no hay que dejar pasar el 3 % del código que sí es crítico, y para encontrarlo hay que **medir**, porque a ojo casi siempre se falla. `pprof` viene de las herramientas de rendimiento que Google escribió para C++ (las *gperftools*), donde era un programa en Perl. Go 1 ya traía una copia, y desde 2014, una versión reescrita en Go. `b.Loop` llegó con Go 1.24, en febrero de 2025 ([«More predictable benchmarking with testing.B.Loop»](https://go.dev/blog/testing-b-loop)).
- **Matemáticas.** Una medida es un número aleatorio: el tiempo de verdad más un ruido que cambia cada vez. Por eso se repite y se resume. `benchstat` usa la **mediana**, que no se mueve si una medida sale disparada (un programa que se ha cruzado), y la prueba **U de Mann-Whitney**: ordena las 20 medidas de las dos versiones juntas y mira si las de una tienden a quedar delante. No supone que el ruido tenga ninguna forma, por eso vale para tiempos, que no tienen campana. Y una trampa: si repites hasta que salga una diferencia, acabará saliendo, por azar (el ejercicio 8).
- **Cuentas.** Sumar con `+=` cuesta lo que suman todas las copias: si cada plato ocupa $b$ bytes, la vuelta $k$ copia $k \cdot b$, y en total $b\,(1 + 2 + \dots + n) = b\,n(n+1)/2$. Con 100 platos, unas 50 veces el ticket final; con 1000, unas 500. Crece con $n^2$: es **cuadrático**. Duplicando la capacidad, como `append` o `strings.Builder`, lo copiado no pasa de $2n\,b$: crece con $n$.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/medir","texto":"En Rust, medir: el cronómetro, el optimizador que tira la cuenta y el perfil con callgrind."},
{"libro":"c","ruta":"/capitulos/rendimiento","texto":"En C, el rendimiento con la caché: medir fallos con Cachegrind."},
{"libro":"haskell","ruta":"/capitulos/medir","texto":"En Haskell, medir con la pereza en medio: hay que forzar lo que se cronometra."}
]}
```

## La grieta

Ahora sabes medir una función y encontrar dónde se le va el tiempo. Pero todo lo medido aquí lo hace **un solo cocinero**. El procesador de este ordenador tiene dos, y el tuyo seguramente más. Si el trabajo es grande (contar todas las palabras de un libro), ¿se puede repartir entre varias goroutines y que acabe antes? ¿Cuánto antes? Es el primer proyecto (capítulo 26): contar palabras, con goroutines, y **medirlo**.

## Ejercicios

1. **Predice.** Con `-benchtime=5x`, ¿cuántas veces se ejecutan `cuenta := 95` y `Propina(cuenta)` en la versión con `b.Loop` (apartado 1)? ¿Y en la de `b.N` (apartado 2)?

2. **Predice.** Con la carta del apartado 3, pero de 20 platos, ¿cuántas veces va `append` a la cámara en el visualizador, sin optimizar, si `platos` empieza vacío? ¿Qué capacidad tiene al final? ¿Y compilado como siempre?

3. **Escribe** las funciones de rendimiento de las dos `Abrevia` con un plato con eñe, `"piña colada"`, y mídelas con `-benchmem`. ¿Sigue ganando por mucho la de bytes?

4. **Cuentas.** Los platos son `"plato 0\n"` … `"plato 99\n"` (8 bytes los diez primeros y 9 los demás). ¿Cuántos bytes ocupa el ticket final? ¿Cuántos se copian en total con `+=`, sumando lo que ocupa el ticket después de cada vuelta?

5. **Arregla.** Esta función de rendimiento mide también la preparación. Arréglala de dos maneras: con `b.ResetTimer` y con `b.Loop`.

   ```text
   func BenchmarkTicket(b *testing.B) {
       platos := make([]string, 100)
       for i := range platos {
           platos[i] = "plato " + strconv.Itoa(i)
       }
       for i := 0; i < b.N; i++ {
           Ticket(platos)
       }
   }
   ```

6. **Mide.** `testing.AllocsPerRun(100, f)` dice cuántas reservas hace `f`, de media, en 100 llamadas, y se puede usar fuera de las pruebas. ¿Cuántas hace el `Ticket` con `strings.Builder`? Si antes del `for` se llama a `t.Grow(1000)`, ¿cuántas?

::::{div}
:class: afondo
7. **Lee el perfil.** En el perfil del apartado 7, `runtime.scanObject` tiene 60 ms de `flat` y 190 ms de `cum`. ¿Qué quiere decir cada número? ¿Por qué aparece el recolector, si el programa no lo llama?

8. **Estadística.** Alguien mide dos versiones iguales con `-count=10`, ve `~`, y repite y repite hasta que `benchstat` dice `p=0.031`. ¿Ha encontrado una mejora? Con un umbral de 0,05, ¿cuántas comparaciones de dos versiones iguales darían «diferencia» de cada 100, por puro azar?
::::

## Solucionario

1. Con `b.Loop`: `cuenta := 95`, una vez, y `Propina`, cinco. Con `b.N`: `testing` llama a la función dos veces (con `b.N = 1` y con `b.N = 5`), así que `cuenta := 95` se ejecuta dos veces y `Propina`, seis (1 + 5).

2. Sin optimizar, seis viajes (capacidades 1, 2, 4, 8, 16 y 32) y capacidad final 32: con 16 no caben 20. Compilado como siempre, cuatro: el primer `append` usa el hueco de 32 bytes de la pila (capítulo 6), que ya tiene sitio para dos, y después van a la cámara los de 4, 8, 16 y 32.

3. Por ejemplo:

   ```text
   func BenchmarkAbreviaPiña(b *testing.B) {
       for b.Loop() {
           Abrevia("piña colada")
       }
   }

   func BenchmarkAbreviaLetrasPiña(b *testing.B) {
       for b.Loop() {
           AbreviaLetras("piña colada")
       }
   }
   ```

   Sigue ganando por mucho (en este ordenador, 0,54 ns frente a 30,6: unas 50 veces), pero ahora gana la que está mal: `Abrevia("piña colada")` da `"pi\xc3"`, media eñe. Lo primero es que esté bien; después, que sea rápida.

4. El ticket final: $10 \cdot 8 + 90 \cdot 9 = 890$ bytes. Lo que se copia es la suma de los tamaños del ticket después de cada vuelta: $8 + 16 + \dots + 80 = 440$ con los diez primeros, y $80 \cdot 90 + 9 \cdot (1 + 2 + \dots + 90) = 7200 + 36\,855$ con los demás. En total, **44 495 bytes**: 50 veces el ticket. `-benchmem` dice 46 848 porque cada texto se reserva en el tamaño de táper más cercano, un poco mayor.

5. Con `b.ResetTimer`, el cronómetro se pone a cero después de preparar:

   ```text
       … (la misma preparación)
       b.ResetTimer()
       for i := 0; i < b.N; i++ {
           Ticket(platos)
       }
   ```

   Con `b.Loop`, basta con cambiar el bucle: `for b.Loop() { Ticket(platos) }`. Además, la preparación se hace una sola vez y no en cada pasada.

6. Con `strings.Builder`, **8** reservas (el texto va creciendo, como un `append`). Con `t.Grow(1000)`, **1**: el sitio entero de una vez, como el `make` del apartado 4.

7. `flat`, 60 ms: el tiempo en el propio código de `scanObject`. `cum`, 190 ms: ese tiempo más el de las funciones a las que llama (como `typePointers.next`, que va buscando los punteros de cada objeto). El recolector se pone en marcha solo cuando la cámara ha crecido lo bastante desde la última vez (capítulo 22): el `Ticket` con `+=` tira tanto que lo despierta una y otra vez, y su trabajo sale en el perfil mezclado con el del programa.

8. No. Si repite hasta que sale, es casi seguro que acabará saliendo: con un umbral de 0,05, unas **5 de cada 100** comparaciones de dos versiones iguales dan «diferencia» por azar. Lo honrado es decidir antes cuántas veces se mide (la documentación de `benchstat` aconseja 10 o, mejor, 20) y quedarse con lo que salga.
