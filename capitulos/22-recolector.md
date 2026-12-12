---
title: El recolector de basura
subtitle: quién vacía la cámara
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En el capítulo 9 la cocina tenía dos sitios para guardar las cosas: la **encimera** de cada cocinero, que se limpia sola cuando acaba su receta (la pila), y la **cámara**, donde se guarda lo que tiene que durar más (el montón). La encimera no da trabajo. La cámara, sí: se va llenando de táperes, y si nadie la vacía, un día no cabe nada más.

Pero ¿qué táper se puede tirar? Solo el que ya no sirve a nadie. Así que, de vez en cuando, alguien hace inventario: mira lo que hay en las encimeras y en el tablón de la cocina, sigue cada etiqueta que dice «esto está en la cámara, balda 3», y marca todo lo que encuentra. Lo que nadie ha marcado no lo puede pedir nadie: se tira.

## La pregunta

En Go nadie escribe `free`, como en C, ni hace falta decir cuándo se ha acabado con algo. ¿Quién libera la memoria de la cámara, y cómo sabe que ya no se usa?

## La idea

El **recolector de basura** de Go hace exactamente ese inventario.

| | En la cocina | En Go |
|---|---|---|
| las **raíces** | lo que hay en las encimeras y en el tablón | las variables de las pilas de todas las goroutines, y las globales |
| las **flechas** | las etiquetas que dicen dónde está cada táper | los punteros, los slices, los mapas… |
| **vivo** | un táper al que se llega siguiendo etiquetas desde una encimera | un valor del montón al que se llega desde una raíz |
| **basura** | un táper al que ya no lleva ninguna etiqueta | un valor del montón al que no se llega |
| **marcar y barrer** | marcar lo que se alcanza, y tirar lo demás | *mark and sweep* |

Lo que importa no es si alguien apunta a un valor, sino si **se llega** a él desde las raíces. Dos táperes que se señalan el uno al otro, pero a los que no lleva ninguna etiqueta desde fuera, son basura los dos.

Desde este capítulo, el visualizador enseña la **cámara**: lo que hay en el montón, quién lo apunta, y qué es ya basura. Para ver pasar al recolector, los programas lo llaman a mano, con `runtime.GC()`. Normalmente no hace falta: pasa solo.

## Construcción

### 1 · Qué va a la cámara

:::{tip} Predice
`enLaPila` devuelve una comanda; `enLaCamara`, la dirección de una comanda. ¿Cuál de las dos acaba en la cámara?
:::

```go
package main

import "fmt"

type Comanda struct {
	Mesa  int
	Plato string
}

func enLaPila(mesa int) Comanda {
	return Comanda{mesa, "caldo"}
}

func enLaCamara(mesa int) *Comanda {
	return &Comanda{mesa, "guiso"}
}

func main() {
	a := enLaPila(4)
	b := enLaCamara(7)
	fmt.Println(a.Plato, b.Plato)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/22-recolector-1.json", "config": {"camara": true, "etiqueta": "el montón", "idea": "Una comanda en la pila y otra en la cámara.", "titulo": "¿Encimera o cámara?"}}
```

Solo la del guiso. `enLaPila` devuelve una copia de la comanda, que se queda en la pila de `main`, en `a`: cuando acabe `main`, desaparece con su marco, sin que nadie tenga que hacer nada. `enLaCamara` devuelve `&Comanda{…}`, la dirección de una comanda que tiene que seguir existiendo cuando `enLaCamara` ya ha acabado: el compilador la manda a la cámara (el análisis de escape del capítulo 9). En la cámara, `b` la apunta.

El recolector solo trabaja con la cámara. Por eso lo que no escapa no le da trabajo, y en un programa que reserva poco en el montón, el recolector casi ni se nota.

Y el compilador es listo: si mete `enLaCamara` dentro de `main` (lo que se llama *inlining*), ve que la comanda ya no sale de `main`, y la deja en la pila. Con `go build -gcflags=-m` lo dice: `&Comanda{...} does not escape`. El visualizador no lo ve, porque compila sin meter funciones dentro de otras.

### 2 · Cuándo algo es basura

:::{tip} Predice
Hay una comanda en la cámara, y la apuntan `p` y `q`. ¿En qué línea se convierte en basura?
:::

```go
package main

import "fmt"

type Comanda struct {
	Mesa  int
	Plato string
}

func nueva(mesa int, plato string) *Comanda {
	return &Comanda{mesa, plato}
}

func main() {
	p := nueva(4, "caldo")
	q := p
	p = nil
	fmt.Println(q.Plato)
	q = nil
	fmt.Println("nadie apunta a la comanda de la mesa 4")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/22-recolector-2.json", "config": {"camara": true, "etiqueta": "basura", "idea": "Dos flechas, y luego ninguna.", "titulo": "Ya no lleva nadie"}}
```

Con `p = nil` (paso 6), la comanda sigue viva: la apunta `q`. Se convierte en basura con `q = nil` (paso 8), cuando ya **no se llega a ella** desde ninguna variable. Pero no desaparece en ese momento: sigue en la cámara hasta que pase el recolector. Y en este programa no pasa nunca, porque reserva tan poco que no le hace falta. Cuando el programa acaba, toda su memoria vuelve al sistema de golpe.

En Go no se dice «ya no lo quiero». Basta con dejar de apuntarlo.

### 3 · Ver pasar al recolector

:::{tip} Predice
`runtime.AddCleanup(p, avisar, p.Mesa)` apunta una limpieza: cuando el recolector recoja la comanda, el runtime llamará a `avisar(4)`. ¿Quién llama a `avisar`? ¿Cuándo?
:::

```go
package main

import (
	"fmt"
	"runtime"
)

type Comanda struct {
	Mesa  int
	Plato string
}

var recogidas = make(chan int)

func avisar(mesa int) {
	recogidas <- mesa
}

func main() {
	p := &Comanda{4, "caldo"}
	runtime.AddCleanup(p, avisar, p.Mesa)
	p = nil
	runtime.GC()
	mesa := <-recogidas
	fmt.Println("recogida la comanda de la mesa", mesa)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/22-recolector-3.json", "config": {"camara": true, "etiqueta": "runtime.GC", "idea": "El recolector recoge la comanda, y avisa.", "titulo": "Inventario"}}
```

En el paso 5 pasa el recolector: marca lo que se alcanza desde las variables y tira lo demás, la comanda de la mesa 4. Y entonces entra una goroutine que no ha lanzado el programa, `limpiezas`: es del propio runtime, y llama a `avisar(4)`. `avisar` deja el 4 en el canal, y `main` lo escribe. La comanda se ha recogido de verdad.

`runtime.AddCleanup` llegó en Go 1.24. La limpieza no recibe la comanda (ya no existe), sino un valor que se le da al apuntarla, aquí `p.Mesa`. Si recibiera la comanda, o algo que llegara a ella, la comanda seguiría viva por su culpa, y no se recogería nunca (ejercicio 4). Y no está garantizado que se llame: si el programa acaba antes de que pase el recolector, no se llama. Sirve para soltar cosas de fuera de Go (un fichero, memoria de C), no para la lógica del programa.

### 4 · Dos que se apuntan

:::{tip} Predice
La mesa 4 apunta a la 7, y la 7 a la 4. Después, `a` y `b` pasan a `nil`. ¿Se recogen, si todavía se apuntan la una a la otra?
:::

```go
package main

import (
	"fmt"
	"runtime"
)

type Mesa struct {
	Numero int
	Junto  *Mesa
}

var recogidas = make(chan int, 2)

func avisar(numero int) {
	recogidas <- numero
}

func main() {
	a := &Mesa{Numero: 4}
	b := &Mesa{Numero: 7}
	a.Junto = b
	b.Junto = a
	runtime.AddCleanup(a, avisar, a.Numero)
	runtime.AddCleanup(b, avisar, b.Numero)
	a, b = nil, nil
	runtime.GC()
	primera, segunda := <-recogidas, <-recogidas
	fmt.Println("recogidas las mesas", min(primera, segunda), "y", max(primera, segunda))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/22-recolector-4.json", "config": {"camara": true, "nombres": {}, "notas": {"10": "Ya ha avisado de la mesa 4. Ahora `limpiezas` llama otra vez a `avisar`, con `numero = 7`: la otra mesa."}, "etiqueta": "ciclo", "idea": "Dos mesas juntas, y nadie que llegue a ellas.", "titulo": "Mesas juntas"}}
```

Se recogen las dos (paso 9). Cada una tiene una flecha que le llega, la de la otra, pero el recolector no cuenta flechas: empieza por las raíces, y desde las variables ya no llega a ninguna. Un **ciclo** suelto es basura como cualquier otra.

No todos los lenguajes lo hacen así. Si cada valor llevara la cuenta de cuántos lo apuntan y se liberara al llegar a cero (los **contadores de referencias**), estas dos mesas tendrían siempre la cuenta en 1, y no se liberarían nunca. Pasa en Python sin su recolector de ciclos, y en Rust con `Rc` (en la caja de abajo).

::::{div}
:class: afondo
### 5 · Un slice pequeño que retiene un array grande

:::{tip} Predice
`pequeno` mira los 3 primeros de un array de 1000. Después, `grande` pasa a `nil` y pasa el recolector. ¿Se recoge el array?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"slices"
)

var recogido = make(chan int, 1)

func avisar(n int) {
	recogido <- n
}

func main() {
	grande := make([]int, 1000)
	runtime.AddCleanup(&grande[0], avisar, len(grande))
	pequeno := grande[:3]
	grande = nil
	runtime.GC()
	pequeno = slices.Clone(pequeno)
	runtime.GC()
	n := <-recogido
	fmt.Println("recogido un array de", n, "y queda", len(pequeno))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/22-recolector-5.json", "config": {"camara": true, "etiqueta": "slices", "idea": "Tres números que sujetan mil.", "titulo": "Lo poco retiene lo mucho"}}
```

No, en el primer `runtime.GC()` (paso 6): `pequeno` mira el mismo array (capítulo 6), y mientras se llegue a él, entero, no se puede tirar. Tres números retienen mil. Con `slices.Clone`, `pequeno` pasa a mirar un array nuevo, de 3, y el grande se queda sin nadie (paso 7); en el segundo `runtime.GC()` se recoge (paso 8).

Pasa igual con un texto: un trozo de un `string` mira los mismos bytes (capítulo 7). Si guardas tres letras de un fichero de 100 MB, guardas el fichero entero. La solución es la misma: hacer una copia de lo que quieres guardar.

**Cuándo pasa el recolector.** En un programa normal no se llama a `runtime.GC()`: el recolector se pone en marcha solo cuando el montón ha crecido lo bastante desde la última vez. Cuánto, lo decide `GOGC`, que vale 100: si después de una pasada quedan vivos 10 MB, la siguiente empieza hacia los 20 MB, lo vivo más otro tanto (más un poco por las raíces). Con `GOGC=50`, hacia los 15; con `GOGC=off`, no pasa nunca. Y desde Go 1.19, `GOMEMLIMIT` pone además un tope a toda la memoria: si se acerca, el recolector pasa antes.

**Mientras el programa sigue.** El recolector de Go no para el programa para hacer el inventario: marca a la vez que las goroutines trabajan (es *concurrente*), y solo lo detiene un instante, al empezar y al acabar. Para que no se le escape nada que el programa mueva mientras tanto, usa los **tres colores**: blanco (sin mirar), gris (alcanzado, pero con flechas por seguir) y negro (alcanzado y revisado). Lo que acaba blanco es basura. Y cada vez que el programa escribe un puntero durante el marcado, una pequeña **barrera de escritura** avisa al recolector. Tampoco mueve nada de sitio: lo que está en la cámara se queda en su balda.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Quién libera | el recolector, que recorre el grafo desde las raíces | cada objeto cuenta cuántos lo apuntan, y se libera al llegar a cero | nadie al ejecutar: el compilador sabe cuándo acaba el dueño de cada valor |
| Cuándo | cuando pasa el recolector | en cuanto deja de apuntarlo el último | al salir del bloque de su dueño |
| Un ciclo suelto | se recoge | lo recoge el módulo `gc`, aparte | con `Rc`, no se libera nunca: una fuga |
| Avisar al liberar | `runtime.AddCleanup` | `weakref.finalize` | `Drop` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** El primer recolector de basura es de John McCarthy, para Lisp: lo describe en «Recursive functions of symbolic expressions and their computation by machine, Part I» (*CACM*, abril de 1960). La idea de recoger la basura **mientras** el programa trabaja, con los tres colores, es de Edsger Dijkstra, Leslie Lamport y otros tres autores: «On-the-fly garbage collection: an exercise in cooperation» (*CACM* 21(11), 1978, [EWD 630](https://www.cs.utexas.edu/~EWD/transcriptions/EWD06xx/EWD630.html)). El de Go, concurrente, llegó en Go 1.5 (agosto de 2015); Rick Hudson lo contó en su charla del ISMM de 2018, en el blog de Go ([«Getting to Go»](https://go.dev/blog/ismmkeynote)). Y desde Go 1.26, Go usa un recolector nuevo, Green Tea, que según las notas de la versión gasta entre un 10 y un 40 % menos en recoger, en los programas que lo usan mucho ([notas de Go 1.26](https://go.dev/doc/go1.26)).
- **Matemáticas.** El montón es un **grafo dirigido**: los valores son los vértices, y los punteros, las aristas. Lo vivo es el conjunto de vértices alcanzables desde las raíces, y el marcado es un recorrido del grafo, como el de un laberinto. Recorrer un grafo cuesta un tiempo proporcional a lo que se alcanza: por eso marcar cuesta según lo **vivo**, no según la basura.
- **Cuentas.** Con `GOGC = 100`, el montón llega hasta el doble de lo vivo antes de cada pasada: con 100 MB vivos, hacia los 200 MB. Con `GOGC = 50`, hacia los 150 MB, y el recolector pasa el doble de veces. Más memoria, menos trabajo; menos memoria, más trabajo.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/prestar","texto":"En Rust no hay recolector: cada valor tiene un dueño, y se libera cuando el dueño acaba. Lo comprueba el compilador."}
]}
```

## La grieta

Hasta aquí, cada programa del libro ha sido un solo archivo, con un `package main`. Pero `strings`, `sync` o `context` son paquetes de otros, y en el capítulo 20 hizo falta `go get` para traer `errgroup`. ¿Cómo se parte un programa en paquetes, por qué unas cosas se ven desde fuera y otras no (lo que empieza con mayúscula, prometido en el capítulo 10), y qué es un **módulo**?

## Ejercicios

1. **¿Basura?** Después de estas líneas, ¿qué hay en la cámara, y qué es basura?

   ```text
   a := &Comanda{1, "pan"}
   b := a
   a = &Comanda{2, "vino"}
   b = a
   ```

2. **Predice.** En el apartado 2, después de `q = nil` se añade `fmt.Println(p.Plato)`. ¿Qué pasa?

3. **Cuentas.** Después de una pasada del recolector quedan vivos 40 MB. ¿Hacia cuántos empieza la siguiente, con `GOGC=100`? ¿Y con `GOGC=50` y con `GOGC=200`? (Sin contar las raíces.)

4. **Predice.** En el apartado 3, la limpieza recibe la comanda entera: `runtime.AddCleanup(p, avisar, p)`, con `func avisar(c *Comanda)`. ¿Qué pasa?

5. **Otra copia.** En el apartado 5, en vez de `slices.Clone(pequeno)`, se escribe `append([]int(nil), pequeno...)`. ¿Se recoge el array grande? ¿Y con `pequeno = pequeno[:2]`?

6. **Escribe** `func primeros(xs []int, n int) []int`, que devuelva los `n` primeros de `xs` sin retener el array de `xs`. `primeros([]int{4, 7, 9, 1}, 2)` debe dar `[4 7]`.

::::{div}
:class: afondo
7. **Un puntero débil.** El paquete `weak` (Go 1.24) da punteros que **no** retienen: `w := weak.Make(p)`, y `w.Value()` devuelve `p`, o `nil` si ya se ha recogido. Con `p := &Comanda{4, "caldo"}`, ¿qué da `w.Value() != nil` mientras `p` la apunta? ¿Y después de `p = nil` y `runtime.GC()`?

8. **Sin recolector.** Un programa reserva 200 MB, de 1 MB en 1 MB, sin guardar más que el último, y escribe si ha pasado el recolector (`m.NumGC > 0`, con `runtime.ReadMemStats(&m)`). ¿Qué escribe? ¿Y con `GOGC=off`?
::::

## Solucionario

1. En la cámara hay dos comandas. La de `vino` está viva: la apuntan `a` y `b`. La de `pan` es basura: con `a = &Comanda{2, "vino"}` todavía la apuntaba `b`, pero con `b = a` ya no llega nadie.

2. Un pánico: `invalid memory address or nil pointer dereference`. `p` ya era `nil` desde el paso 6 (capítulo 9). El recolector no tiene nada que ver: lo que se mira por un puntero `nil` no existe.

3. Hacia 80 MB con `GOGC=100` (40 + 40); hacia 60 con `GOGC=50` (40 + 20); hacia 120 con `GOGC=200` (40 + 80).

4. Un pánico al apuntar la limpieza: `runtime.AddCleanup: ptr is equal to arg, cleanup will never run`. Si la limpieza recibe la comanda, se llega a ella desde la limpieza, y no se podría recoger nunca: Go lo detecta y no lo deja hacer.

5. Con `append([]int(nil), pequeno...)`, sí: es otra forma de hacer una copia, en un array nuevo. Con `pequeno = pequeno[:2]`, no: sigue mirando el mismo array, aunque vea menos.

6. Por ejemplo:

   ```text
   func primeros(xs []int, n int) []int {
       return slices.Clone(xs[:n])
   }
   ```

7. `true` mientras `p` la apunta, y `nil` después: con `p = nil` ya no se llega a la comanda desde ninguna variable (el puntero débil no cuenta), y el recolector la recoge. Sirve para cachés: guardar algo mientras otro lo use, sin retenerlo.

8. `ha pasado el recolector: true`: el montón crece y el recolector pasa varias veces. Con `GOGC=off`, `false`: no pasa nunca, y el programa se queda con los 200 MB. Para un programa corto puede ir bien; para un servidor, la memoria se acabaría.
