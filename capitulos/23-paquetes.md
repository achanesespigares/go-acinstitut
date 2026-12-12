---
title: Paquetes y módulos
subtitle: cada partida, su mostrador
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Mientras el restaurante era pequeño, un solo cocinero lo hacía todo. Ahora hay **partidas**: el cuarto frío, la pastelería, la plancha. Cada una tiene su espacio, sus recipientes y sus manías, y a las demás solo les enseña lo que deja en el **pase**: «tarta de queso, lista». Cómo la hace, en qué orden y con qué trucos es cosa suya. Así la pastelería puede cambiar su receta sin que se entere la plancha.

Antes de la primera comanda, cada partida hace su **mise en place**: corta, mide y deja preparado lo que va a necesitar. Y lo hace en orden: si la pastelería necesita la nata que monta el cuarto frío, el cuarto frío va primero.

Lo que no se hace en casa llega de fuera. El restaurante tiene una **lista de proveedores**: el aceite, de tal almazara, y como mínimo de la cosecha de este año. Y guarda los **albaranes**, con un sello que dice exactamente qué llegó, para notar enseguida si un día traen otra cosa.

## La pregunta

Hasta aquí, cada programa del libro ha sido un solo archivo. ¿Cómo se parte un programa en trozos que no se pisen? ¿Qué ve cada trozo de los demás, qué se hace antes de `main`, y cómo sabe Go qué versión usar de cada trozo que viene de fuera?

## La idea

| | En la cocina | En Go |
|---|---|---|
| **paquete** | una partida, con su espacio | una carpeta con archivos `.go` que empiezan por el mismo `package` |
| **exportado** | lo que la partida deja en el pase | lo que empieza con **mayúscula**: `Preparar`, `Plato` |
| **sin exportar** | lo que se queda en la partida | lo que empieza con minúscula: `servidos`, `punto` |
| **inicialización** | la mise en place, antes de la primera comanda | las variables del paquete y sus `init`, antes de `main` |
| **módulo** | el restaurante, con su lista de proveedores | una carpeta con un archivo `go.mod` |
| **`go.sum`** | los albaranes, con su sello | la huella de lo que se descargó de cada módulo |

Una **variable del paquete** es la que se declara fuera de toda función. No vive en ningún marco de la pila: dura todo el programa, y la ve cualquier función del paquete. Desde este capítulo, el visualizador la enseña en un recuadro propio, **el paquete `main`**, y enseña también lo que Go hace con ella antes de llamar a `main`.

Lo de varios archivos y varios paquetes, en cambio, el visualizador no lo puede dibujar: sigue un solo archivo. Esa parte se enseña con módulos de verdad, montados y compilados con `go` (todo lo que sale aquí está en `comprobaciones/23-paquetes-a`).

## Construcción

### 1 · Antes de `main`

:::{tip} Predice
`platos` se calcula con lo que hay en la carta, y `init` añade un flan a la carta. ¿Qué escribe `main`: 2 o 3?
:::

```go
package main

import "fmt"

var carta = []string{"sopa", "guiso"}
var platos = contar(carta)

func contar(c []string) int {
	return len(c)
}

func init() {
	carta = append(carta, "flan")
	fmt.Println("init: la carta tiene", len(carta), "platos")
}

func main() {
	fmt.Println("main: platos vale", platos)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/23-paquetes-1.json", "config": {"etiqueta": "init", "idea": "Lo que Go hace antes de llamar a main.", "titulo": "La mise en place"}}
```

Escribe `main: platos vale 2`. Antes de llamar a `main`, Go **inicializa el paquete**, y lo hace en dos tiempos:

1. Primero, las **variables del paquete**. Las que tienen un valor que se sabe al compilar, como `carta`, ya lo llevan puesto cuando el programa arranca. Las que no, como `platos`, que llama a `contar`, se calculan ahora, en una función que Go escribe por ti, `main.init` (paso 1). Cuando se calcula `platos`, la carta tiene dos platos.
2. Después, las funciones **`init`** que hayas escrito (paso 3). Esta añade el flan, pero `platos` ya estaba calculado: no se vuelve a calcular.

`init` no recibe nada ni devuelve nada, y no se puede llamar: `init()` desde `main` no compila (`undefined: init`, en `comprobaciones/23-paquetes-c`). La llama Go, una vez, y solo Go. Sirve para preparar lo que no cabe en una sola expresión. Si cabe, mejor una variable con su valor: se lee de un vistazo, sin buscar dónde se cambia.

### 2 · Quién necesita a quién

:::{tip} Predice
Las cuatro variables están en un bloque `var`, en el orden `a`, `b`, `c`, `d`. `f` suma uno a `d` y lo devuelve. ¿En qué orden se calculan, y qué escribe `main`?
:::

```go
package main

import "fmt"

var (
	a = c + b
	b = f()
	c = f()
	d = 3
)

func f() int {
	d++
	return d
}

func main() {
	fmt.Println(a, b, c, d)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/23-paquetes-2.json", "config": {"etiqueta": "orden", "idea": "El orden lo decide quién depende de quién.", "titulo": "Primero lo que hace falta"}}
```

Escribe `9 4 5 5`. El orden no es el de las líneas: es `d`, `b`, `c` y `a`.

`d = 3` se sabe al compilar: ya vale 3 cuando el programa arranca. `a` es la primera del bloque, pero necesita `c` y `b`, que aún no tienen valor, así que espera. `b` llama a `f`, que usa `d`, que ya está: va `b`, y `d` pasa a 4 (pasos 2 a 4). Luego `c`, y `d` pasa a 5. Y por fin `a`, que ya tiene lo que necesita: 5 + 4 = 9 (pasos 7 y 8).

La regla de Go: en cada paso se calcula la primera variable, en el orden en que están escritas, que **no dependa de ninguna sin calcular**. Para saber de qué depende, Go mira también dentro de las funciones que llama (`b` depende de `d` a través de `f`). Este ejemplo, con sus cuatro letras, es el de la especificación de Go.

Y si una variable acaba dependiendo de sí misma, no hay orden posible: `var total = contar()` con `contar` devolviendo `total + 1` no compila (`initialization cycle for total`, en `comprobaciones/23-paquetes-c`).

### 3 · El paquete recuerda; las funciones pasan

:::{tip} Predice
`servir` suma uno a `servidos` cada vez que sirve un plato. Se sirven dos. ¿Qué escribe `main` al final?
:::

```go
package main

import "fmt"

var servidos int

func servir(plato string) {
	fmt.Println("sale", plato)
	servidos++
}

func main() {
	servir("sopa")
	servidos := 10
	servir("guiso")
	fmt.Println("servidos:", servidos)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/23-paquetes-3.json", "config": {"etiqueta": "variables del paquete", "idea": "Una variable fuera de toda función, y otra que la tapa.", "titulo": "Dos servidos"}}
```

Escribe `servidos: 10`, no 2. Fíjate en el recuadro del paquete: `servidos` sube a 1 y a 2, mientras los marcos de `servir` aparecen y se borran. Una variable del paquete no está en ningún marco: dura todo el programa, y la cambia quien la nombre.

Pero en el paso 6 aparece **otra** `servidos`, en el marco de `main`: `servidos := 10` declara una variable nueva, que tapa a la del paquete (el «tapada» del capítulo 2). Desde ahí, dentro de `main`, `servidos` es la de `main`. `servir`, que está fuera, sigue viendo la del paquete y la sube a 2, pero `main` escribe la suya: 10.

Con `servidos = 10`, sin los dos puntos, no habría variable nueva: se cambiaría la del paquete (ejercicio 4).

Una variable del paquete es cómoda, pero tiene un precio: cualquier función del paquete puede cambiarla, así que, cuando vale algo raro, hay que buscar en todas. Y si la tocan varias goroutines, necesita un candado (capítulo 18). Por eso se usan poco, y casi siempre para cosas que no cambian.

### 4 · Partir el programa en paquetes

:::{tip} Predice
La cocina pasa a su propio paquete, `cocina`, con un `Plato` que tiene `Nombre` y `punto`. Desde `main`, ¿se puede leer `p.Nombre`? ¿Y `p.punto`?
:::

Un **paquete** es una carpeta. Todos sus archivos empiezan por la misma línea `package`, y se compilan juntos: lo que está en un archivo lo ve otro de la misma carpeta, sin hacer nada. El restaurante queda así:

```text
restaurante/
├── go.mod
├── main.go
└── cocina/
    └── cocina.go
```

`go.mod` sale de `go mod init`, que le pone nombre al módulo:

```text
$ go mod init ejemplo.com/restaurante
go: creating new go.mod: module ejemplo.com/restaurante
```

```text
module ejemplo.com/restaurante

go 1.27.5
```

El paquete `cocina`, en `cocina/cocina.go`:

```go
package cocina

type Plato struct {
	Nombre string
	punto  string
}

var servidos int

func Preparar(nombre string) Plato {
	servidos++
	return Plato{Nombre: nombre, punto: "al dente"}
}

func Servidos() int {
	return servidos
}
```

Y `main.go`, que lo usa:

```go
package main

import (
	"fmt"

	"ejemplo.com/restaurante/cocina"
)

func main() {
	p := cocina.Preparar("risotto")
	cocina.Preparar("flan")
	fmt.Println(p.Nombre, cocina.Servidos())
}
```

```text
$ go run .
risotto 2
```

**La ruta de un paquete** es la del módulo más su carpeta: `ejemplo.com/restaurante/cocina`. Eso es lo que va en el `import`. Y desde fuera, lo del paquete se nombra con el nombre del paquete delante: `cocina.Preparar`, como `strings.ToUpper`. `go list ./...` lista los paquetes del módulo:

```text
$ go list ./...
ejemplo.com/restaurante
ejemplo.com/restaurante/cocina
```

**Lo que empieza con mayúscula se ve desde fuera** (la promesa del capítulo 10). `Plato`, `Nombre`, `Preparar` y `Servidos` se exportan; `punto` y `servidos`, no. Si `main` intenta tocarlos, no compila:

```text
$ go build .
# ejemplo.com/restaurante
./main.go:11:16: p.punto undefined (cannot refer to unexported field punto)
./main.go:12:21: name servidos not exported by package cocina
```

La regla de la especificación es esa y nada más: un nombre se exporta si empieza por una letra mayúscula (de cualquier alfabeto) y está declarado fuera de toda función, o es el nombre de un campo o de un método. No hay `public` ni `private`: lo dice la primera letra, y se ve en cada sitio donde se usa el nombre.

Por eso `cocina` ofrece `Servidos()` y no la variable: desde fuera se puede **leer** cuántos se han servido, pero solo `cocina` puede cambiarlo. El día que la cocina cambie cómo los cuenta, `main` no se entera. Es la partida que solo enseña el pase.

**Varios archivos, un paquete.** Si `cocina.go` crece, se parte en `cocina.go` y `sal.go`, en la misma carpeta y con el mismo `package cocina`. Para Go siguen siendo un solo paquete: lo que empieza con minúscula en uno se ve en el otro.

### 5 · El módulo: `go.mod`, `go get` y `go.sum`

:::{tip} Predice
Tu módulo pide la versión v1.2.0 de un módulo A. Otro módulo que usas pide la v1.4.0 de A, y la última que existe es la v1.9.0. ¿Cuál usa Go?
:::

Un **módulo** es un conjunto de paquetes que se publican y se versionan juntos: una carpeta con un `go.mod`. El `errgroup` del capítulo 20 está en el módulo `golang.org/x/sync`. Para usarlo, se pide con `go get`:

```text
$ go mod init cocina
go: creating new go.mod: module cocina
$ go get golang.org/x/sync
go: added golang.org/x/sync v0.25.0
```

`go.mod` apunta la **versión mínima** que hace falta:

```text
module cocina

go 1.27.5

require golang.org/x/sync v0.25.0
```

Y `go.sum`, la **huella** de lo descargado:

```text
golang.org/x/sync v0.25.0 h1:dJnifr0nMV8/SBnBvdo4eSGGnrc3O4FFx6IqvtLcmRs=
golang.org/x/sync v0.25.0/go.mod h1:sUUOizhqBxiL6pEWpqNLUiaJn1ShEbZ6BBqskPbjZm0=
```

(Hecho al escribir este capítulo, con red. Hoy quizá salga una versión más nueva.)

**Las versiones** tienen tres números, `v1.4.2`: el último sube con los arreglos, el del medio con lo nuevo que no rompe nada, y el primero cuando algo deja de funcionar como antes. Go se lo toma en serio: dentro de una misma versión mayor, lo nuevo tiene que servir para lo de antes. Si un módulo rompe algo y pasa a la v2, cambia de nombre: `ejemplo.com/cocina/v2`. Para Go es otro módulo, y un programa puede usar los dos a la vez.

**Qué versión se usa.** Cada `go.mod` dice el **mínimo** que necesita de cada módulo. Go reúne los mínimos de todos y, de cada módulo, elige el mayor de esos mínimos: el más bajo que cumple con todos. En el «Predice», la v1.4.0. No la v1.9.0: la última no la ha pedido nadie, y nadie la ha probado con tu programa. Se llama **selección de versión mínima**, y su gracia es que el resultado no cambia porque alguien publique algo nuevo mañana: la misma lista da la misma compilación. Para pasar a la última, se pide: `go get golang.org/x/sync@latest`.

**`go.sum`.** Cada línea lleva un módulo, su versión y una huella (`h1:` es SHA-256): una de los archivos del módulo y otra de su `go.mod`. Si un día lo que se descarga no da la misma huella, `go` se niega a usarlo. La primera vez, además, la contrasta con una base de datos pública de huellas, `sum.golang.org`. Los dos archivos, `go.mod` y `go.sum`, se guardan con el código.

**`go mod tidy`.** Recién hecho el `go get`, `go.mod` pone `// indirect` detrás de `golang.org/x/sync`, porque `go get` no mira el código. `go mod tidy` sí: añade lo que se importa y falta, quita lo que sobra, y deja la línea limpia. Es la orden que se usa casi siempre.

**La línea `go`.** `go 1.27.5` dice la versión de Go con la que está escrito el módulo, y desde Go 1.21 es un mínimo de verdad: un Go más viejo se niega a compilarlo.

```text
$ GOTOOLCHAIN=local go build .
go: go.mod requires go >= 1.99 (running go 1.27.5; GOTOOLCHAIN=local)
```

(Sin `GOTOOLCHAIN=local`, `go` intentaría bajarse ese Go.) Y además decide qué reglas del lenguaje se aplican. Es lo que se vio en el capítulo 13: un módulo con `go 1.21` sigue con la regla vieja del `for`, la de la variable compartida por todas las vueltas, y desde `go 1.22`, cada vuelta tiene la suya. Así, un Go nuevo no cambia lo que hace el código viejo.

Desde Go 1.16, todo se compila como módulo, haya `go.mod` o no.

::::{div}
:class: afondo
### 6 · Varios `init`, y en qué orden

:::{tip} Predice
Dos funciones `init` en el mismo archivo. ¿Se llaman las dos? ¿En qué orden? ¿Con cuántas mesas abre `main`?
:::

```go
package main

import "fmt"

var mesas = 4

func init() {
	fmt.Println("init 1: monto", mesas, "mesas")
}

func init() {
	mesas = mesas * 2
	fmt.Println("init 2: ahora hay", mesas)
}

func main() {
	fmt.Println("main: abro con", mesas, "mesas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/23-paquetes-4.json", "config": {"etiqueta": "varios init", "idea": "Dos init, uno detrás de otro.", "titulo": "Dos mise en place"}}
```

Se llaman las dos, en el orden en que están escritas (paso 3), y `main` abre con 8 mesas. Un paquete puede tener tantos `init` como quiera, incluso varios en un mismo archivo: es el único nombre de función que se puede repetir. (Por dentro, Go los llama `init.0`, `init.1`…)

**Con varios archivos**, el orden es el de los archivos tal y como se los da `go` al compilador, que es el alfabético. `zeta.go` y `alfa.go`, cada uno con su `init`:

```text
$ go run .
init de alfa.go
init de zeta.go
main
```

**Con varios paquetes**, cada uno se inicializa una sola vez, y antes que el paquete que lo importa: cuando empieza `main.init`, `fmt` ya está listo. Si dos paquetes no dependen el uno del otro, va antes el de ruta menor en orden alfabético (la especificación lo fija así desde Go 1.21). Todo pasa en una sola goroutine, un paquete detrás de otro.

Mejor no depender de nada de esto. Un `init` que necesita que otro haya hecho algo antes es una trampa: basta con renombrar un archivo para que cambie el orden.

**`sync.OnceValue`.** Si preparar algo cuesta (leer un fichero, conectarse a algo), no hace falta hacerlo en un `init`, antes de saber si se va a usar. `sync.OnceValue` (Go 1.21) lo prepara la primera vez que se pide, y las siguientes devuelve lo mismo, aunque lo pidan varias goroutines a la vez:

```go
var carta = sync.OnceValue(func() []string {
	fmt.Println("cargo la carta")
	return []string{"sopa", "guiso"}
})

func main() {
	fmt.Println("abre la cocina")
	fmt.Println(len(carta()), len(carta()))
}
```

```text
abre la cocina
cargo la carta
2 2
```

Se carga una vez, y cuando hace falta, no antes (ejercicio 8).
::::

::::{div}
:class: afondo
### 7 · Lo que solo ve la casa: `internal`, y los ciclos

:::{tip} Predice
`restaurante` tiene una carpeta `internal/receta`. `cocina`, del mismo módulo, la importa. ¿Puede importarla también un módulo de otro?
:::

No. Una carpeta llamada `internal` solo la puede importar el código que está **dentro de la carpeta que la contiene**: aquí, todo `restaurante`. `cocina` la usa sin problema, y desde otro módulo, `go` se niega:

```text
$ go build -mod=mod .
package ejemplo.com/otro
	main.go:6:2: use of internal package ejemplo.com/restaurante/internal/receta not allowed
```

Es la mayúscula, pero un piso más arriba: lo que empieza con mayúscula en `receta` se ve en todo `restaurante`, pero en ningún sitio más. Así un módulo se puede partir en muchos paquetes sin que todos pasen a ser parte de lo que promete al mundo. La biblioteca estándar lo usa mucho: de los 384 paquetes que lista `go list std` en Go 1.27.5, 186 llevan `internal` en la ruta. (La regla existe desde Go 1.4, solo para la biblioteca estándar, y para todo desde Go 1.5.)

**Los ciclos.** Si `cocina` importa `sala` y `sala` importa `cocina`, no compila:

```text
$ go build .
package ciclo
	imports ciclo/sala from main.go
	imports ciclo/cocina from sala.go
	imports ciclo/sala from cocina.go: import cycle not allowed
```

Sin ciclos, siempre hay un orden para inicializar: primero lo que no importa nada, y hacia arriba. Cuando aparece un ciclo, suele ser que los dos paquetes son uno, o que lo que comparten tiene que ir a un tercero que importen los dos.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| La unidad | el paquete: una carpeta | el módulo: un archivo; el paquete, una carpeta | el *crate*, y dentro sus módulos (`mod`) |
| Qué se ve desde fuera | lo que empieza con mayúscula | todo: `_servidos` es privado solo por costumbre, y `cocina._servidos` funciona | lo marcado con `pub`; `p.punto` sin `pub` da `E0616` |
| Antes de `main` | variables del paquete y `init`, en orden | el código del módulo, la primera vez que se importa (un segundo `import` no lo repite) | nada: un `static` solo puede llamar a funciones `const` (`E0015`) |
| Preparar al primer uso | `sync.OnceValue` | `functools.cache` | `LazyLock` |
| Las versiones | `go.mod` y `go.sum` | `pyproject.toml`, y un archivo de versiones fijas aparte | `Cargo.toml` y `Cargo.lock` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** Hasta 2018, el comando `go` no sabía de versiones: el código de fuera vivía bajo `GOPATH`, y `go get` traía lo último que hubiera. En febrero de 2018 Russ Cox presentó `vgo`, un prototipo, en una serie de artículos en su blog, con la **selección de versión mínima**. Los módulos entraron, como experimento, en Go 1.11 (24 de agosto de 2018), y pasaron a ser lo normal en Go 1.16, en febrero de 2021 ([«New module changes in Go 1.16»](https://go.dev/blog/go116-module-changes)).
- **Matemáticas.** Los `import` forman un **grafo dirigido sin ciclos**: los paquetes son los vértices, y cada `import`, una flecha. Un grafo así siempre tiene un **orden topológico**, una fila en la que cada vértice va después de todos aquellos a los que apunta, y eso es el orden de inicialización. Con un ciclo no existe ninguno: por eso Go no los deja. Y la selección de versión mínima es un **máximo de mínimos**: de cada módulo, el mayor de los mínimos que piden los demás.
- **Cuentas.** Pides `v1.2.0` de un módulo; otros dos que usas piden `v1.4.0` y `v1.3.1`. Go elige el máximo de {1.2.0, 1.4.0, 1.3.1}: `v1.4.0`. Mañana sale la `v1.9.0`: Go sigue eligiendo `v1.4.0`, porque los mínimos no han cambiado. Para subir, alguien tiene que pedirlo.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/modulos","texto":"En Rust lo que se ve desde fuera se marca con pub, y Cargo hace los pedidos."},
{"libro":"python","ruta":"/capitulos/modulos","texto":"En Python un módulo es un archivo, y su código se ejecuta la primera vez que se importa."},
{"libro":"haskell","ruta":"/capitulos/modulos","texto":"En Haskell la cabecera del módulo lista lo que exporta, y Cabal trae lo de fuera."}
]}
```

## La grieta

Partir el programa en paquetes da algo más: un paquete que solo enseña unas pocas funciones se puede **probar** por fuera, como lo usaría otro. Pero hasta ahora, para saber si algo funcionaba, había que ejecutarlo y mirar lo que escribía. ¿Cómo se escribe una prueba que lo compruebe sola, cada vez que se cambia algo? Con un archivo `_test.go` en el mismo paquete, y `go test` (capítulo 24).

## Ejercicios

1. **Predice.** ¿En qué orden se calculan `total`, `precio` y `raciones`? ¿Qué escribe?

   ```text
   var total = precio * raciones
   var precio = 3
   var raciones = contar()

   func contar() int {
       fmt.Println("contar: precio ya vale", precio)
       return 4
   }

   func main() {
       fmt.Println(total, precio, raciones)
   }
   ```

2. **Predice.** ¿Qué escribe, si el segundo `init` está escrito **después** de `main`?

   ```text
   var platos = []string{"sopa"}

   func init() { platos = append(platos, "guiso") }

   func main() { fmt.Println(platos) }

   func init() { platos = append(platos, "flan") }
   ```

3. **Un tipo en minúscula.** En el paquete `cocina`, `type comanda struct{ Mesa int; notas string }` y `func Nueva(mesa int) comanda`. Desde `main`, ¿funciona `c := cocina.Nueva(4)` y `fmt.Println(c.Mesa)`? ¿Y `var c cocina.comanda`?

4. **Predice.** En el apartado 3, se cambia `servidos := 10` por `servidos = 10`. ¿Qué escribe?

5. **Rutas.** Un módulo `ejemplo.com/cafe` tiene las carpetas `molinillo`, `barra` e `internal/precios`. ¿Cuál es la ruta de cada paquete? ¿Puede `barra` importar `precios`? ¿Y un módulo `ejemplo.com/otro`?

6. **Qué versión.** Tu módulo pide la v1.2.0 de A y la v1.0.0 de B. B pide la v1.5.0 de A. Existen hasta la v1.8.0 de A. ¿Cuál usa Go? Después haces `go get A@v1.3.0`: ¿cambia algo?

::::{div}
:class: afondo
7. **Un ciclo.** ¿Compila esto? ¿Por qué?

   ```text
   var total = contar()

   func contar() int {
       return total + 1
   }
   ```

8. **Al primer uso.** Reescribe el apartado 1 para que la carta se prepare con `sync.OnceValue` la primera vez que se pide, y no en un `init`. Con `fmt.Println("abre la cocina")` al principio de `main`, ¿qué sale antes, «abre la cocina» o «cargo la carta»?
::::

## Solucionario

1. Primero `precio` (ya vale 3 al arrancar, se sabe al compilar), después `raciones` (llama a `contar`, que ve `precio = 3`) y al final `total`, que necesita las otras dos. Escribe:

   ```text
   contar: precio ya vale 3
   12 3 4
   ```

2. `[sopa guiso flan]`. Los `init` se llaman en el orden en que están escritos, y todos antes de `main`, estén donde estén.

3. Lo primero, sí: escribe `4`. `Nueva` se exporta, y el campo `Mesa` también, aunque el tipo no. Lo segundo, no: `name comanda not exported by package cocina`. Desde fuera se puede usar un `comanda` que te dan, pero no nombrar el tipo. Compila, pero es raro: si `Nueva` se ofrece, lo normal es que el tipo también (`Comanda`).

4. `servidos: 11`. Ya no hay una variable nueva: `servidos = 10` cambia la del paquete, que valía 1; el segundo plato la sube a 11, y `main` escribe la del paquete.

5. `ejemplo.com/cafe/molinillo`, `ejemplo.com/cafe/barra` y `ejemplo.com/cafe/internal/precios`. `barra` sí puede importar `precios`: está dentro de `cafe`, la carpeta que contiene `internal`. `ejemplo.com/otro`, no: `use of internal package … not allowed`.

6. La v1.5.0: el mayor de los mínimos (1.2.0 y 1.5.0). La v1.8.0 no la pide nadie. Con `go get A@v1.3.0` no cambia nada: B sigue pidiendo la v1.5.0, y Go no puede bajar de ahí (para eso tendría que bajar también B).

7. No compila: `initialization cycle for total`. Para calcular `total` hay que llamar a `contar`, y `contar` usa `total`: depende de sí misma. Go no busca dentro de qué rama se usa; le basta con que la nombre.

8. Por ejemplo:

   ```text
   var carta = sync.OnceValue(func() []string {
       fmt.Println("cargo la carta")
       return []string{"sopa", "guiso"}
   })

   func main() {
       fmt.Println("abre la cocina")
       fmt.Println(len(carta()), len(carta()))
   }
   ```

   Sale antes «abre la cocina»: la carta se prepara en el primer `carta()`, y el segundo ya no la vuelve a cargar. Escribe `2 2`.
