---
title: Punteros
subtitle: Y adónde va cada dato
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Sale un plato de la cocina y el jefe no le da al camarero una copia de la mesa: le dice «**para la siete**». Con ese número, el camarero va a la mesa de verdad, y lo que deja allí lo encuentra quien está sentado.

En la cocina, además, cada cocinero trabaja en su trozo de **encimera**, que se limpia al terminar la receta. Lo que tiene que durar más, una salsa para toda la noche, no se deja en la encimera: se guarda en la **cámara**, donde sigue aunque el cocinero se vaya.

## La pregunta

¿Cómo cambia una función una variable de quien la llama, si solo recibe copias? ¿Y dónde se guarda lo que tiene que sobrevivir a la función que lo creó?

## La idea

Cada variable vive en una **dirección** de la memoria. Un **puntero** es una variable que guarda una dirección: no el plato, sino el número de la mesa.

| Se escribe | Se lee | Qué es |
|---|---|---|
| `&raciones` | «la dirección de `raciones`» | un `*int` |
| `p := &raciones` | «`p` apunta a `raciones`» | `p` guarda esa dirección |
| `*p` | «lo que hay donde apunta `p`» | el `int` de `raciones` |
| `var p *int` | un puntero sin dirección | vale `nil` |

Si una función recibe un puntero, recibe una copia de la dirección. Pero con esa copia llega al sitio de verdad.

La memoria de un programa tiene dos partes. La **pila**, que ya conoces del capítulo 5, es la encimera: el marco de cada función se borra al acabar. El **montón** es la cámara: lo que se guarda ahí dura mientras alguien lo necesite. Y en Go no decides tú dónde va cada cosa: lo decide el compilador.

## Construcción

### 1 · La dirección de una variable

```go
package main

import "fmt"

func main() {
	raciones := 5
	p := &raciones
	*p = 8
	fmt.Println(raciones, *p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-1.json","config":{"etiqueta":"&","idea":"Los bytes de p son la dirección de raciones, escrita al revés: compáralos.","titulo":"Para la siete"}}
```

Mira los bytes de `p`: son la dirección de `raciones`, con los bytes de atrás adelante, como guarda los números el procesador. Y `*p = 8` no cambia `p`: cambia lo que hay donde apunta, que es `raciones`.

### 2 · `doblar`, por fin

En el capítulo 5, `doblar(raciones)` no doblaba nada, porque trabajaba con una copia. Ahora se le pasa la dirección.

:::{tip} Predice
¿Cuántos marcos verás, y en cuál cambia el número?
:::

```go
package main

import "fmt"

func doblar(p *int) {
	*p = *p * 2
}

func main() {
	raciones := 5
	doblar(&raciones)
	fmt.Println(raciones)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-2.json","config":{"etiqueta":"*int","idea":"El 10 aparece en el marco de main, aunque la línea que trabaja es de doblar.","titulo":"Doblar, ahora sí"}}
```

`doblar` tiene su propio `p`, una copia. Pero lo que hay dentro es la dirección de `raciones`, que está en el marco de `main`. Por eso el cambio se ve abajo, en `main`.

Así funcionaban ya, sin decirlo, los slices y los mapas de los capítulos 6 y 8: llevan dentro una dirección.

### 3 · Intercambiar de verdad

```go
package main

import "fmt"

func intercambiar(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	cocina, sala := 3, 5
	intercambiar(&cocina, &sala)
	fmt.Println(cocina, sala)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-3.json","config":{"etiqueta":"dos","idea":"El intercambio del capítulo 2, hecho desde otra función.","titulo":"Cambio de turno"}}
```

Es el intercambio de dos a la vez del capítulo 2, pero a través de dos direcciones. Sin punteros, `intercambiar` solo podría cambiar sus copias.

### 4 · Un puntero que no apunta

:::{tip} Predice
¿Qué línea rompe el programa?
:::

```go
package main

import "fmt"

func main() {
	var p *int
	fmt.Println(p == nil)
	*p = 1
	fmt.Println(*p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-4.json","config":{"etiqueta":"nil","idea":"Los 8 bytes de p, todos a cero: ninguna dirección.","titulo":"La mesa que no existe"}}
```

Un puntero sin dirección vale `nil`, el valor cero de los punteros. Preguntar si es `nil` está bien; pero ir a donde apunta, no: no hay ningún sitio. Go entra en pánico con `invalid memory address or nil pointer dereference`.

Si una función recibe un puntero que podría ser `nil`, lo primero es preguntarlo: `if p == nil { return }`.

### 5 · Lo que sobrevive a su función

:::{tip} Predice
`caja` es una variable de `nuevaCaja`. Cuando la función acabe y su marco se borre, ¿a dónde apuntará `p`?
:::

```go
package main

import "fmt"

func nuevaCaja() *int {
	caja := 100
	return &caja
}

func main() {
	p := nuevaCaja()
	*p += 20
	fmt.Println(*p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-5.json","config":{"etiqueta":"montón","idea":"Fíjate en la etiqueta de caja mientras nuevaCaja trabaja.","titulo":"La salsa de toda la noche"}}
```

En C esto sería un error grave: devolver la dirección de algo que está en un marco que se va a borrar. En Go no. El compilador ve que `caja` tiene que sobrevivir a su función, y la pone desde el principio **en el montón**, no en la pila. Por eso el visualizador la marca así, y por eso `p` sigue apuntando a un `int` que existe, aunque ya no tenga nombre.

A esa decisión se le llama **análisis de escape**, y se puede ver. Con `go build -gcflags=-m`, el compilador cuenta lo que ha decidido:

```text
$ go build -gcflags=-m programa.go
# command-line-arguments
./programa.go:6:2: moved to heap: caja
./programa.go:13:13: ... argument does not escape
./programa.go:13:14: *p escapes to heap
```

La primera línea es la que importa: «movida al montón: `caja`». Las otras dos hablan de lo que recibe `fmt.Println`, y se entenderán en el capítulo 11. Si una variable no sale de su función, se queda en la pila, que es más rápida: no hace falta que nadie la recoja después.

`new(int)` es otra manera de crear un `int` sin nombre y quedarse con su dirección: `p := new(int)` vale lo mismo que `x := 0; p := &x`.

::::{div}
:class: afondo
### 6 · Un puntero a una casilla que se muda

:::{tip} Predice
Después del `append`, ¿a qué casilla apunta `p`?
:::

```go
package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80}
	p := &cajas[0]
	cajas = append(cajas, 60)
	*p = 1
	fmt.Println(cajas[0], *p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-6.json","config":{"etiqueta":"append","idea":"Antes del append, p apunta a cajas[0]. ¿Y después?","titulo":"La comanda del riel viejo"}}
```

`p` apuntaba a la casilla 0 del array. Pero `append` no cabía y se mudó a un array nuevo (capítulo 6). `p` sigue apuntando al viejo, que ya no es el de `cajas`. Escribe `120 1`. Guardar la dirección de una casilla de un slice que puede crecer es buscarse problemas.

### 7 · Sin cuentas con direcciones

En C, a un puntero se le puede sumar 1 para ir a la casilla siguiente. En Go no:

```go
package main

import "fmt"

func main() {
	x := 5
	p := &x
	fmt.Println(p + 1)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-7.json","config":{"etiqueta":"no compila","idea":"Una dirección no es un número con el que se puedan hacer cuentas.","titulo":"La mesa de al lado","traduce":{"invalid operation: p + 1 (mismatched types *int and untyped int)":"no se puede sumar 1 a un puntero: `p` es un `*int`, no un número"}}}
```

Por eso un puntero de Go siempre apunta a algo de su tipo, o a nada. Para recorrer casillas están los slices, que comprueban cada posición. Quien necesite de verdad hacer cuentas con direcciones tiene el paquete `unsafe`, y su nombre ya lo dice todo.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| La dirección de `x` | `&x` | no hay | `&x` o `&mut x` |
| Cambiar a través de ella | `*p = 8` | no con un número | `*p = 8`, con `&mut` |
| Puntero vacío | `nil`, y pánico al usarlo | no hay | no existe: se usa `Option` |
| Cuentas con direcciones | no | no | solo dentro de `unsafe` |
| Quién decide pila o montón | el compilador | todo va al montón | quien programa, con `Box` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Python, cada variable es ya un nombre que señala a un objeto, pero no hay manera de apuntar a la variable misma.
:::

## Conexiones

- **Historia.** El `nil` tiene padre, y se arrepintió. En 1965, diseñando el lenguaje ALGOL W, Tony Hoare añadió la referencia nula porque era muy fácil de programar. En una conferencia de 2009 la llamó [su error de los mil millones de dólares](https://www.infoq.com/presentations/Null-References-The-Billion-Dollar-Mistake-Tony-Hoare/), por todos los fallos que ha causado. Go mantiene `nil`; Rust, como viste en la tabla, no lo tiene en el código seguro.
- **Matemáticas.** Con punteros, unos datos señalan a otros, y lo que se forma es un **grafo**: puntos unidos por flechas. Listas, árboles y redes son grafos de punteros. El recolector de basura del capítulo 22 recorre ese grafo desde las variables vivas, y lo que no se alcanza siguiendo flechas, se tira.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/punteros","texto":"Punteros con cuentas, y la dirección de algo que ya se ha borrado."},
{"libro":"rust","ruta":"/capitulos/prestar","texto":"Prestar en lugar de apuntar: el compilador vigila que la dirección siga siendo buena."},
{"libro":"python","ruta":"/capitulos/variables-asignacion","texto":"Nombres que señalan objetos, sin & ni *."}
]}
```

## La grieta

De cada plato quieres guardar su nombre, su precio y si lleva gluten. Con lo que sabes, serían tres mapas, o tres slices que hay que mantener en el mismo orden. Y una función que cambie el precio de un plato necesitaría recibir… ¿qué, exactamente? Hace falta una **ficha** con varias cosas dentro, que viaje junta, y a la que se le pueda pasar la dirección entera.

## Ejercicios

1. **Intercambiar.** Sin mirar el apartado 3, escribe `func intercambiar(a, b *int)` y pruébala con 1 y 2.

2. **Predice.** ¿Qué escribe?

   ```text
   z := 1
   p := &z
   q := p
   *q = 5
   fmt.Println(z)
   ```

3. **Cambiar la flecha.** ¿Qué escribe? ¿Por qué no cambia `w`?

   ```text
   func cambiar(p *int) {
       otro := 99
       p = &otro
   }

   func main() {
       w := 3
       cambiar(&w)
       fmt.Println(w)
   }
   ```

4. **Contador.** Escribe `func sumarUno(n *int)` y llámala tres veces sobre una variable que empieza en 0.

5. **¿Compila?** ¿Qué pasa con `p := &5`?

6. **Con cuidado.** Escribe `func incrementar(p *int)` que no se rompa si recibe `nil`.

::::{div}
:class: afondo
7. **¿Al montón?** De estas dos funciones, ¿cuál hace que su variable vaya al montón? Compruébalo con `go build -gcflags=-m`.

   ```text
   func nueva() *int {
       mesas := 12
       return &mesas
   }

   func suma() int {
       caja := 2
       p := &caja
       return *p + 1
   }
   ```

8. **Con `new`.** ¿Qué escribe?

   ```text
   r := new(int)
   *r += 3
   fmt.Println(*r)
   ```
::::

## Solucionario

1. Como en el apartado 3:

   ```text
   func intercambiar(a, b *int) {
       *a, *b = *b, *a
   }
   ```

   Con `x, y := 1, 2` e `intercambiar(&x, &y)`, quedan en `2 1`.

2. `5`. `p` y `q` guardan la misma dirección, la de `z`.
3. `3`. `cambiar` recibe una copia de la dirección y cambia esa copia para que apunte a `otro`. A `w` no la toca nunca. Para cambiar `w` habría que escribir `*p = 99`.
4. Termina en 3:

   ```text
   func sumarUno(n *int) {
       *n++
   }
   ```

5. No compila: `cannot take address of 5`. Un 5 escrito así no vive en ningún sitio. Hay que guardarlo antes en una variable.
6. Se pregunta primero:

   ```text
   func incrementar(p *int) {
       if p == nil {
           return
       }
       *p++
   }
   ```

::::{div}
:class: afondo
7. Solo `mesas`, que sobrevive a `nueva`: el compilador dice `moved to heap: mesas`. `caja` no sale de `suma`, y se queda en la pila aunque se tome su dirección.
8. `3`. `new(int)` crea un `int` que vale 0 y da su dirección.
::::
