---
title: Cómo leer este libro
---

Cada capítulo sigue el mismo recorrido, el del método genético-constructivo:

1. Un **punto de partida** cotidiano.
2. La **pregunta** que lo generaliza.
3. La **idea** mínima que lo sostiene.
4. La **construcción** con código.
5. Las **conexiones** con otros temas.
6. Una **grieta**: algo que el capítulo deja abierto y que lleva al siguiente.

## Las dos rutas

Lo que no es imprescindible va en apartados marcados **A fondo**, con su cápsula negra y un filete a la izquierda. Si sigues la ruta base, puedes ocultarlos con el interruptor que hay al principio de cada capítulo. Así lo que lees nunca da un salto.

```{anywidget} ../widgets/rutas.mjs
{}
```

:::{div}
:class: afondo
Esto es un apartado «A fondo». Si eliges la ruta base, desaparece de la página.
:::

## Los visualizadores

Debajo de los programas clave hay un visualizador. Así se usa:

- **Paso ▶** avanza una línea; **◀** vuelve atrás; **Reproducir** avanza solo.
- En el **programa**, la flecha marca la línea que se va a ejecutar. Todavía no se ha ejecutado: lo que ves en la memoria es lo que hay justo antes.
- La **memoria** enseña la **pila**: un **marco** por cada función que está en marcha, con sus variables. Cada variable lleva su **tipo**, su **valor**, su **dirección** y sus **bytes**.
- La **terminal** enseña lo que verás en tu ordenador: la orden que pone en marcha el programa, lo que dice Go y lo que escribe el programa.
- Debajo de la memoria, una frase cuenta lo que ha cambiado en cada paso.

### Varias cosas a la vez

Cuando un programa tiene varias tareas en marcha, cada una ocupa su carril: verde si está trabajando, ocre si espera y gris si está lista y aguarda su turno. Y en la barra de arriba hay un reloj.

Aquí tienes un adelanto de la parte IV. `cocina` prepara tres platos, y cada uno le lleva un segundo. `main`, que es la sala, los va sacando. No hace falta que entiendas el programa: mira cómo se esperan la una a la otra.

```go
package main

import (
	"fmt"
	"time"
)

func cocina(platos chan string) {
	for _, p := range []string{"sopa", "pasta", "fruta"} {
		time.Sleep(time.Second)
		platos <- p
	}
	close(platos)
}

func main() {
	platos := make(chan string)
	go cocina(platos)
	for p := range platos {
		fmt.Println("sale", p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/00-como-leer-1.json","config":{"etiqueta":"adelanto","idea":"Dos goroutines y un canal, que es el pasaplatos. Avanza con el botón Paso.","titulo":"La cocina y la sala"}}
```

### Cuando el programa no compila

Si el programa tiene un error, Go no lo pone en marcha. El visualizador enseña entonces qué ha visto el compilador, y en qué línea.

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
{"archivo":"datos/trazas/00-como-leer-2.json","config":{"etiqueta":"no compila","idea":"El programa pide una herramienta, os, y después no la usa. Go no lo deja pasar.","titulo":"Lo que ve el compilador"}}
```

## Probar tu propio código

Tienes tres formas, y las tres usan el Go de verdad:

- **En el [laboratorio](laboratorio.md) de este libro**: escribes tu programa y lo ves por dentro, con sus goroutines, en el mismo visualizador de los capítulos. Go se descarga a tu navegador y todo pasa ahí.
- **En el navegador, sin instalar nada**: el [Go Playground](https://go.dev/play/), la página oficial para probar Go. Necesitas conexión: el programa se ejecuta en su servidor.
- **En tu ordenador**: instala Go desde [go.dev](https://go.dev/doc/install).

## Comprobado con Go de verdad

Todo el código del libro se ha ejecutado con **Go 1.27** en Linux, en un procesador x86-64. Cada vez que el libro cambia, GitHub vuelve a hacerlo todo. Delve, el depurador de Go, para cada programa en cada línea y copia lo que hace cada goroutine, sus variables y lo que ha escrito. Los visualizadores no calculan nada: solo cuentan lo que ha visto Delve. Las direcciones son las de esa ejecución. En tu ordenador serán otras, pero la historia es la misma.

:::{div}
:class: afondo
Un detalle técnico. Cuando varias goroutines trabajan a la vez, el orden exacto puede cambiar de una ejecución a otra. Para que el visualizador cuente siempre la misma historia, aquí los programas se ejecutan con un solo procesador, con un reloj simulado (el mismo que usa el Go Playground: esperar un segundo no cuesta un segundo) y con el azar de Go fijado. Lo que ves es una ejecución real, una de las posibles. En la parte IV verás qué pasa con las demás.
:::

## La misma idea en tres lenguajes

En algunos capítulos hay un recuadro con el mismo problema resuelto en Go, en Python y en Rust. Python es el más cómodo de escribir; Rust, el que más comprueba antes de empezar. Go se queda en medio a propósito: poco que aprender, y rápido.

## El mismo hilo en otros libros

Este libro es parte de una colección, y muchas ideas pasan de un lenguaje a otro. Al final de cada capítulo, unas fichas te llevan al mismo hilo en otro libro. Las que salen con borde discontinuo son de libros en preparación.
