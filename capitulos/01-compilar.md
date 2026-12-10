---
title: Compilar y ejecutar
subtitle: La receta y el táper
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Quieres que una amiga pruebe tus lentejas. Puedes hacerlo de dos maneras.

Puedes darle la **receta**. Pesa poco y la puede cambiar a su gusto, pero para comer necesita una cocina, los ingredientes y alguien que sepa seguirla.

O puedes darle un **táper**. Lo abre y come, esté donde esté. No le hace falta ni tener cocina.

## La pregunta

¿Qué tiene que llevar dentro un programa para que funcione en un ordenador en el que no hay nada preparado?

## La idea

Lo que tú escribes es la receta: un archivo de texto, `programa.go`. El procesador de un ordenador no entiende recetas. Entiende **código máquina**: instrucciones muy sencillas, escritas como números. El **compilador** de Go lee la receta entera, cocina y prepara el táper: un archivo con el código máquina, que se llama **ejecutable**.

Con Go tienes las dos órdenes:

```text
go run programa.go
go build programa.go
```

- `go run` **cocina y sirve**: compila el programa, lo pone en marcha y no guarda el táper. Es la que usarás mientras aprendes.
- `go build` **cocina y guarda**: crea el ejecutable, `programa`, y lo deja en la carpeta. Para ponerlo en marcha se escribe `./programa`; el `./` quiere decir «el que está en esta carpeta».

:::{important} El táper de Go lleva de todo
El ejecutable de Go lleva dentro todo lo que necesita. Quien lo recibe no tiene que instalar nada, ni siquiera Go.
:::

## Construcción

### 1 · Hola, mundo

El programa más pequeño que hace algo visible tiene tres piezas.

- `package main` dice qué clase de archivo es: un programa que se puede poner en marcha. Todo archivo de Go pertenece a un **paquete**, y el del programa principal se llama `main`.
- `import "fmt"` pide una herramienta que ya está hecha. `fmt` es el paquete que escribe textos con **f**or**m**a**t**o.
- `func main()` es la **función principal**. Todo programa de Go empieza por ella. Lo que hace va entre llaves.

Dentro, `fmt.Println` escribe una línea. Se lee «la función `Println` del paquete `fmt`».

:::{tip} Predice
¿Cuántas de estas siete líneas se van a ejecutar?
:::

```go
package main

import "fmt"

func main() {
	fmt.Println("Hola, mundo")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-1.json","config":{"etiqueta":"Println","idea":"El compilador lee el archivo entero antes de empezar. Después, el programa arranca por main.","titulo":"Hola, mundo"}}
```

Solo se ejecuta la línea 6; la flecha pasa después por la llave que cierra `main`, y ahí acaba todo. Las demás son instrucciones para el compilador, que ya las ha leído: qué es esto y qué hace falta.

En la memoria hay un único marco, el de `main`, y está vacío: este programa no tiene variables. Las tendrá en el capítulo 2.

### 2 · Escribir números

A `fmt.Println` se le pueden dar varias cosas, separadas por comas. Las escribe una detrás de otra, con un espacio entre medias.

:::{tip} Predice
¿Cuánto vale `7 / 2` en Go?
:::

```go
package main

import "fmt"

func main() {
	fmt.Println(2, "+", 3, "=", 2+3)
	fmt.Println("7 / 2 =", 7/2)
	fmt.Println("7.0 / 2.0 =", 7.0/2.0)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-2.json","config":{"etiqueta":"números","idea":"Lo que va entre comillas se escribe tal cual. Lo que no, se calcula antes.","titulo":"Textos y cuentas"}}
```

`7 / 2` da **3**. `7` y `2` son enteros, y la división entre dos enteros da un entero: se quitan los decimales, sin redondear. `7.0` y `2.0` llevan decimales, y la cuenta da 3.5.

### 3 · La encimera limpia

Este programa hace lo mismo que el primero. Pero alguien ha dejado una herramienta en la encimera, el paquete `os`, y no la ha usado.

:::{tip} Predice
¿Qué hará Go: funcionar, avisar o negarse?
:::

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hola, mundo")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-3.json","config":{"etiqueta":"no compila","idea":"Cuando se piden varios paquetes, van entre paréntesis, uno por línea. Aquí sobra uno.","titulo":"Algo que sobra"}}
```

Se niega. El mensaje se lee así:

- `./programa.go:5:2:` es el sitio: el archivo, la línea 5 y la columna 2.
- `"os" imported and not used` es lo que pasa: «`os` está importado y no se usa».

En otros lenguajes, dejar algo sin usar no tiene importancia o merece, como mucho, un aviso. En Go es un error, y pasa igual con las variables, como verás en el capítulo 2. La razón es la de cualquier cocina profesional: lo que está en la encimera y nadie usa, estorba. A veces, además, es la pista de un despiste.

:::{important} Go no avisa: o sirve, o no sirve
El compilador de Go no tiene avisos. O el programa está bien y se calla, o hay un error y no hay programa.
:::

### 4 · La llave, en su sitio

Otro error, y este sorprende a todo el mundo. Las piezas son las mismas del Hola, mundo. Solo ha cambiado de sitio la llave que abre `main`.

```go
package main

import "fmt"

func main()
{
	fmt.Println("Hola, mundo")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-4.json","config":{"etiqueta":"no compila","idea":"En muchos lenguajes, la llave puede ir en la línea siguiente. En Go, no.","titulo":"La llave que baja de línea"}}
```

El mensaje habla de un punto y coma, *semicolon*, y en el programa no hay ninguno. Lo ha puesto Go.

Las instrucciones de Go acaban en punto y coma, pero no hace falta escribirlo: cuando una línea parece terminada, **el compilador lo añade al final**. Y `func main()` parece terminada. Así que Go ha leído `func main();`, una función sin nada dentro, y después se ha encontrado una llave que no venía a cuento.

Por eso la llave que abre va siempre al final de su línea. No hay que discutir cómo colocar el código, porque en Go solo hay una manera. Y hay una orden que lo coloca por ti:

```text
gofmt -w programa.go
```

Pone los espacios, las sangrías y los saltos de línea en su sitio. La mayoría de los editores preparados para Go la ejecutan al guardar. Arregla la presentación, no los errores: con la llave mal puesta, también protesta.

### 5 · Un fallo en pleno servicio

No todo se puede comprobar antes de abrir. Hay programas que compilan sin una queja y fallan después: les falta un archivo, o alguien escribe letras donde iba un número. Cuando un programa de Go no puede seguir, entra en **pánico**. La función `panic` lo provoca a propósito.

```go
package main

import "fmt"

func main() {
	fmt.Println("Abrimos")
	panic("no queda gas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-5.json","config":{"etiqueta":"panic","idea":"El programa está bien escrito, y el compilador no dice nada. El fallo solo se ve al ejecutarlo.","titulo":"El pánico"}}
```

La línea 6 escribe, y en la 7 el programa se para. El mensaje dice por qué, `no queda gas`, y dónde, `programa.go:7`.

Todo programa, al terminar, le deja un número a quien lo puso en marcha: el **código de salida**. 0 quiere decir que todo ha ido bien. Un pánico deja un 2, y por eso la última línea dice `exit status 2`.

Fíjate en otra cosa. En medio del mensaje pone `goroutine 1 [running]`: «la goroutine 1, que estaba en marcha». No has pedido ninguna goroutine, pero hay una. Es la que ejecuta `main`. Todo programa de Go tiene al menos esa, y en la parte IV lanzarás muchas más.

### 6 · Abrir el táper

Vuelve al Hola, mundo y guárdalo con `go build`:

```text
$ go build programa.go
$ ./programa
Hola, mundo
```

El archivo `programa` pesa 2,3 MB. Parece mucho para un saludo, y es por lo que lleva dentro: además de tus siete líneas, todo lo que necesita `fmt` y una parte de Go, el **runtime**, que acompaña al programa mientras está en marcha.

A cambio, se lo puedes dar a cualquiera. Incluso a quien tiene otro sistema: desde Linux o desde Mac, esta orden cocina un táper para Windows, `programa.exe`.

```text
GOOS=windows go build programa.go
```

`GOOS` es el sistema para el que se cocina (*Go Operating System*). Go 1.27 sabe hacerlo para 47 combinaciones de sistema y procesador.

::::{div}
:class: afondo
### 7 · Qué hay dentro del táper

Se puede mirar. `go list -deps` dice qué paquetes hacen falta para compilar un programa:

```text
$ go list -deps programa.go | wc -l
60
```

Sesenta, contando el tuyo, para escribir `Hola, mundo`. `fmt` necesita otros paquetes, y esos, otros.

Y `go tool nm` hace la lista de las funciones del ejecutable:

```text
$ go tool nm programa | grep -c ' T main\.'
1
$ go tool nm programa | grep -ci ' t runtime\.'
1299
```

Tuya hay una, `main.main`. Del runtime hay 1299. Ahí dentro están las dos piezas que hacen especial a Go, y cada una tiene su capítulo en la parte V: el **planificador**, que reparte el trabajo entre las goroutines, y el **recolector de basura**, que libera la memoria que ya no se usa.

En Linux, lo habitual es que un programa busque en el ordenador la biblioteca de C. Este no:

```text
$ ldd programa
	not a dynamic executable
```

«No es un ejecutable dinámico»: no busca nada fuera. A esto se le llama **enlazado estático**, y es el táper.

Un proyecto de verdad tiene muchos archivos, y vive en una carpeta con una ficha, `go.mod`, que dice cómo se llama y con qué versión de Go se hace. La crea `go mod init hola`, y entonces basta con `go run .`, «pon en marcha lo que hay en esta carpeta». Lo verás en el capítulo 23.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Ponerlo en marcha | `go run programa.go` | `python3 programa.py` | `rustc programa.rs` y después `./programa` |
| Qué le das a tu amiga | El táper | La receta, y tiene que instalar Python | El táper |
| Si dejas algo sin usar | No compila | No dice nada | Avisa, y compila |
| `7 / 2` | 3 | 3.5 | 3 |
| `7 / 2.0` | 3.5 | 3.5 | No compila |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Go, `7 / 2.0` da 3.5 porque los dos números están escritos en el programa. Con variables, la cosa cambia, y está en el capítulo 3.
:::

## Conexiones

- **Historia.** Según [cuenta Rob Pike](https://go.dev/talks/2012/splash.article), uno de sus autores, la leyenda dice que Go se ideó mientras esperaban a que se compilara un programa de Google. Tardaba 45 minutos. Por eso compilar deprisa es una obsesión en Go, y de ahí sale también la manía con los paquetes que sobran: cada uno que se pide hay que compilarlo.
- **Receta o táper** es la diferencia entre un **intérprete** y un **compilador**. El [libro de Python](https://python.antonychanes.com) cuenta la otra mitad.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/compilar","texto":"El mismo camino, con GCC, y las cuatro etapas que hay entre el texto y el ejecutable."},
{"libro":"rust","ruta":"/capitulos/compilar","texto":"Un compilador que tarda más y comprueba mucho más: una lista de despegue, punto por punto."},
{"libro":"cpp","texto":"Los programas gigantes que tardaban 45 minutos en compilar eran de C++. Aquí se ve por qué."},
{"libro":"haskell","ruta":"/capitulos/ghci","texto":"El otro extremo: un lenguaje en el que escribir en la terminal es un asunto muy serio."}
]}
```

## La grieta

Los programas de este capítulo no guardan nada: el marco de `main` está vacío. Para guardar un número hace falta una **variable**. Y surge una duda de cocinero: si preparas un cuenco y todavía no has echado nada, ¿qué hay dentro? En C hay lo que dejó el anterior. En Go, no.

## Ejercicios

1. **Tu saludo.** Cambia el Hola, mundo para que escriba dos líneas: `Hola, soy`, y tu nombre en la segunda. Hazlo con dos `fmt.Println`. ¿Se puede con uno solo? Pista: dentro de un texto, `\n` es un salto de línea.

2. **Divisiones.** ¿Qué escribe `fmt.Println(10/4, 10%4, 10.0/4.0)`? El operador `%` da el resto de la división entera. Predícelo antes de comprobarlo.

3. **La encimera, al revés.** En el apartado 3 sobraba un paquete. ¿Qué pasa si falta? Borra la línea `import "fmt"` del Hola, mundo y lee el mensaje.

4. **Con minúscula.** Escribe `fmt.println("Hola")`, con la `p` minúscula. ¿Qué te propone el compilador entre paréntesis?

5. **Sin el `ln`.** Existe también `fmt.Print`. ¿Qué crees que escriben estas dos líneas, una detrás de otra?

   ```text
   fmt.Print("Hola")
   fmt.Print("Adiós")
   ```

6. **¿Antes de abrir o en pleno servicio?** Sin ejecutar nada, di cuáles de estos fallos descubre el compilador y cuáles solo se ven al ejecutar: (a) falta una llave; (b) el archivo que el programa quiere leer no existe; (c) sobra un `import`; (d) `panic("fin")`.

::::{div}
:class: afondo
7. **Elegir el código de salida.** `os.Exit(3)` termina el programa en el acto con el código 3. Escribe un programa que diga `Algo ha ido mal` y termine así. ¿En qué se diferencia de un pánico lo que ves en la terminal? No olvides importar `os`.

8. **¿Quién ha sido?** Ejecuta el programa del ejercicio 7 de dos maneras: con `go run programa.go` y con `go build programa.go` seguido de `./programa`. Después de cada una, escribe `echo $?`, que enseña el último código de salida. ¿Por qué no sale lo mismo?
::::

## Solucionario

1. Con dos: `fmt.Println("Hola, soy")` y `fmt.Println("Tony")`. Con uno solo: `fmt.Println("Hola, soy\nTony")`. Escriben lo mismo.
2. `2 2 2.5`. `10/4` es una división entre enteros y da 2; el resto, `10%4`, también es 2; `10.0/4.0` lleva decimales y da 2.5.
3. No compila: `undefined: fmt`, «nadie ha definido `fmt`». La herramienta hay que pedirla antes de usarla.
4. Dice `undefined: fmt.println (but have Println)`: «no está definido `fmt.println`, pero hay `Println`». En Go, las mayúsculas importan: las funciones de un paquete que se pueden usar desde fuera empiezan por mayúscula.
5. `HolaAdiós`, todo seguido y sin acabar la línea. `Print` no añade el salto de línea; `Println` sí (*ln* viene de *line*).
6. El compilador descubre (a) y (c). Los otros dos solo se ven al ejecutar: (b) porque depende de qué archivos haya ese día en ese ordenador, y (d) porque el programa está bien escrito; lo para lo que hace.

::::{div}
:class: afondo
7. El programa es:

   ```text
   package main

   import (
       "fmt"
       "os"
   )

   func main() {
       fmt.Println("Algo ha ido mal")
       os.Exit(3)
   }
   ```

   Con `os.Exit` solo salen lo que has escrito tú y, si usas `go run`, `exit status 3`. Con un pánico sale además el mensaje que dice en qué línea ha sido. `os.Exit` es una salida prevista; el pánico, un fallo.
8. Con `go run` sale 1, y con `./programa`, 3. En el primer caso, quien acaba es `go`: ha visto que tu programa terminaba con un 3, te lo dice (`exit status 3`) y él termina con un 1, que es su manera de decir «algo ha fallado». En el segundo, quien acaba es tu programa.
::::
