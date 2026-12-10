---
title: Textos
subtitle: Bytes, letras y runas
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Pides un bocadillo de jamón y el ticket de la cocina sale así: `jamÃ³n`. Tú escribiste cinco letras y la impresora ha puesto seis. No es una errata: es la pista de este capítulo.

Para el ordenador, un texto no es una fila de letras, sino de **bytes**, números del 0 al 255. Las letras corrientes ocupan uno. La ó, dos. Si quien lee no sabe que esos dos van juntos, los toma por dos letras sueltas, y salen `Ã` y `³`.

## La pregunta

¿Qué hay dentro de un texto, y cómo se recorre letra a letra?

## La idea

Un `string` de Go es una **fila de bytes que no se puede cambiar**. Por dentro se parece a un slice: la dirección de sus bytes y cuántos son, `len`. Sin `cap`, porque no crece.

Esos bytes siguen una regla, **UTF-8**, que dice cómo se escribe cada letra:

| Letras | Bytes | Ejemplo |
|---|---|---|
| Las del inglés, cifras y signos corrientes | 1 | `a` → `61` |
| Con tilde, la ñ, el griego… | 2 | `ó` → `c3 b3` |
| Muchas más, como el chino | 3 | `中` → `e4 b8 ad` |
| Emojis y otras raras | 4 | `🍤` → `f0 9f 8d a4` |

A una letra, con su número de Unicode, Go la llama **runa**: el tipo `rune`, que es otro nombre de `int32`. Y `byte` es otro nombre de `uint8`. En el visualizador verás los nombres de verdad, `int32` y `uint8`.

## Construcción

### 1 · Un texto son bytes

```go
package main

import "fmt"

func main() {
	plato := "croqueta"
	n := len(plato)
	primera := plato[0]
	fmt.Println(n, primera, string(primera))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-1.json","config":{"etiqueta":"string","idea":"Debajo de plato, cada letra con su byte en hexadecimal y su posición.","titulo":"Ocho letras, ocho bytes"}}
```

`len` cuenta **bytes**: 8. Y `plato[0]` no es la letra c, sino su byte, 99 (`63` en hexadecimal). Para volver a verlo como letra hay que convertirlo: `string(primera)`.

Mira también los bytes de `plato`: son 16, dos números de 8. La dirección donde están las letras y cuántas son. Como un slice, pero sin `cap`.

### 2 · La ó ocupa dos

:::{tip} Predice
¿Cuánto vale `len("jamón")`? ¿Y `plato[3]`?
:::

```go
package main

import "fmt"

func main() {
	plato := "jamón"
	n := len(plato)
	b := plato[3]
	fmt.Println(n, b)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-2.json","config":{"etiqueta":"UTF-8","idea":"La ó es una sola letra hecha con dos bytes, c3 y b3.","titulo":"El misterio del jamón"}}
```

Seis bytes para cinco letras. Y `plato[3]` es 195, el primer byte de la ó, que solo no significa nada. Es el `Ã` del ticket.

La posición en un `string` cuenta bytes, no letras. Con texto en español, esto importa.

### 3 · Letra a letra

`for … range` sobre un texto no va byte a byte: va **letra a letra**, y en cada vuelta da la posición donde empieza la letra y la runa.

:::{tip} Predice
¿Qué posiciones saldrán?
:::

```go
package main

import "fmt"

func main() {
	plato := "jamón"
	for i, r := range plato {
		fmt.Println(i, string(r))
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-3.json","config":{"etiqueta":"range","idea":"Mira i: ¿de cuánto en cuánto avanza?","titulo":"Cinco vueltas para seis bytes"}}
```

0, 1, 2, 3 y **5**. La ó empieza en la 3 y ocupa la 3 y la 4, así que la n está en la 5. Cinco vueltas, una por letra. Y `r` es la runa: 243 es el número de la ó en Unicode.

### 4 · Un texto no se cambia

```go
package main

import "fmt"

func main() {
	plato := "jamón"
	plato[0] = 'J'
	fmt.Println(plato)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-4.json","config":{"etiqueta":"no compila","idea":"Las comillas simples, 'J', son una runa. Las dobles, \"J\", un texto.","titulo":"La mayúscula que no entra","traduce":{"cannot assign to plato[0] (neither addressable nor a map index expression)":"no se puede cambiar `plato[0]`: los bytes de un texto no se tocan"}}}
```

Los bytes de un `string` son de solo lectura. Así, dos textos pueden compartir los mismos bytes sin miedo a que uno se los cambie al otro. Lo verás en el apartado 6.

### 5 · Para cambiarlo, una fila de runas

Se convierte en `[]rune`, que sí es un slice y se puede cambiar, y después se vuelve a convertir en texto.

```go
package main

import "fmt"

func main() {
	plato := "jamón"
	letras := []rune(plato)
	letras[0] = 'J'
	plato = string(letras)
	fmt.Println(plato, len(letras), len(plato))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-5.json","config":{"etiqueta":"[]rune","idea":"En letras, cada letra ocupa una casilla de 4 bytes, sea cual sea.","titulo":"Jamón, con mayúscula"}}
```

En `letras` hay 5 casillas: una por letra, y la ó cabe en una como cualquier otra. Por eso con runas se puede contar y cambiar letra a letra. Al volver a `string`, Go escribe un texto nuevo, en otro sitio.

Si solo quieres los bytes, `[]byte(plato)` da los 6, en un slice que también se puede cambiar.

### 6 · Trozos y sumas

:::{tip} Predice
¿Cambiará `plato` cuando se le añada algo a `pedido`?
:::

```go
package main

import "fmt"

func main() {
	pedido := "jamón con tomate"
	plato := pedido[:6]
	pedido += " y croquetas"
	fmt.Println(plato)
	fmt.Println(pedido)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-6.json","config":{"etiqueta":"+","idea":"Compara la dirección de los bytes de plato y de pedido antes y después del +=.","titulo":"El pedido que crece"}}
```

`pedido[:6]` es un trozo, como en los slices, pero **en bytes**: los 6 de `jamón`. No copia nada: `plato` mira los mismos bytes que `pedido`.

Después, `+=` no puede alargar esos bytes, porque no se cambian. Hace un texto nuevo, en otro sitio, y `pedido` pasa a mirar ahí. `plato` sigue mirando los bytes de siempre, que nadie ha tocado.

### 7 · La caja de herramientas

Para trabajar con textos hay dos paquetes que se usan a todas horas: `strings`, para buscar, partir o cambiar, y `strconv`, para pasar de texto a número y al revés.

```go
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	comanda := "3 croquetas"
	partes := strings.Fields(comanda)
	n, _ := strconv.Atoi(partes[0])
	plato := strings.ToUpper(partes[1])
	fmt.Println(n*2, plato)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-7.json","config":{"etiqueta":"strings","idea":"\"3\" no es el número 3: es un texto de un byte, 33. strconv.Atoi lo convierte.","titulo":"Doble ración"}}
```

`strings.Fields` parte el texto por los espacios y da un `[]string`. `strconv.Atoi` convierte `"3"` en el número 3. Si el texto no fuera un número, devolvería 0 y, en su segundo resultado, un error que aquí se tira con `_`. En el capítulo 12 se aprende a mirarlo.

::::{div}
:class: afondo
### 8 · Detalles de profesional

**Cuatro bytes, una letra.** Un emoji ocupa cuatro.

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	tapa := "gambas 🍤"
	fmt.Println(len(tapa), utf8.RuneCountInString(tapa))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-8.json","config":{"etiqueta":"emoji","idea":"Mira cómo empieza cada letra: 6x para las corrientes, f0 para la de cuatro bytes.","titulo":"Una tapa de cuatro bytes"}}
```

`utf8.RuneCountInString` cuenta letras, no bytes: 8, frente a los 11 bytes de `len`.

**Cada byte dice qué es.** En UTF-8, el primer byte de una letra dice cuántos lleva: si empieza por `0`, uno; por `110`, dos; por `1110`, tres; por `11110`, cuatro. Los bytes de continuación empiezan siempre por `10`. Por eso, caigas donde caigas en medio de un texto, sabes si estás al principio de una letra o a media letra.

**No sumes textos en un bucle.** Cada `+=` escribe un texto nuevo y copia todo lo anterior. Para hacer uno de 1000 bytes añadiendo de uno en uno, se copian 1 + 2 + … + 1000 = 500 500 bytes. `strings.Builder` va añadiendo en un `[]byte` que crece como los slices del capítulo 6, y solo al final da el texto.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Un texto es | bytes en UTF-8 | letras | bytes en UTF-8 |
| `len` de `"jamón"` | 6 | 5 | 6, con `.len()` |
| Lo que está en la posición 3 | el byte 195 | la letra `ó` | no compila |
| Letra a letra | `for _, r := range s` | `for c in s` | `for c in s.chars()` |
| Cambiar una letra | no compila | `TypeError` | no se puede |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Python cuenta letras; Rust y Go, bytes. Rust no deja ni preguntar por la posición 3, porque podría caer a media letra.
:::

## Conexiones

- **Historia.** UTF-8 se diseñó en un restaurante. Una noche de septiembre de 1992, Ken Thompson lo dibujó en el mantel de papel de una cafetería de Nueva Jersey, con Rob Pike delante. Lo cuenta Pike en [la historia de UTF-8](https://www.cl.cam.ac.uk/~mgk25/ucs/utf-8-history.txt). Los dos, años después, inventaron Go con Robert Griesemer: por eso Go es UTF-8 de arriba abajo.
- **Matemáticas.** UTF-8 es un **código prefijo**: ningún comienzo de letra se confunde con un trozo de otra. Es la misma propiedad que tienen los códigos de Huffman, con los que se comprimen archivos, y la que permite leer sin separadores. Con 4 bytes caben más de un millón de letras distintas.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/cadenas","texto":"Un texto acaba donde aparece un byte 0, y nadie lleva la cuenta de su longitud."},
{"libro":"rust","ruta":"/capitulos/trozos","texto":"String, que es tuyo, y &str, un trozo prestado: también en UTF-8."},
{"libro":"python","ruta":"/capitulos/cadenas","texto":"Textos que cuentan letras: len(\"jamón\") da 5."}
]}
```

## La grieta

Al cerrar quieres saber cuántas veces se ha pedido cada plato. Con lo que sabes, guardarías dos slices, uno con los nombres y otro con las cuentas, y para cada comanda tendrías que recorrer los nombres hasta encontrar el plato. Con trescientos platos, trescientas comparaciones por comanda. ¿No se podría ir **directo por el nombre**, como quien busca una palabra en un diccionario?

## Ejercicios

1. **Letras y bytes.** ¿Cuántos bytes y cuántas letras tiene `"albóndigas"`? Compruébalo con `len` y con un `for … range` que cuente las vueltas.

2. **Predice.** ¿Qué escribe `fmt.Println(len("ñ"), len("n"), len("🍤"))`?

3. **En mayúsculas.** ¿Qué da `strings.ToUpper("jamón")`? ¿Se rompe la ó?

4. **Palíndromo.** Escribe `func palindromo(s string) bool`, que diga si un texto se lee igual al revés. Pruébala con `"reconocer"`. Pista: conviértelo antes en `[]rune`.

5. **Iniciales.** Con `strings.Fields`, saca la primera letra de cada palabra de `"patatas bravas con alioli"`.

6. **Sumar la comanda.** El texto `"2 3 5"` son las raciones de tres mesas. Súmalas con `strings.Fields` y `strconv.Atoi`.

::::{div}
:class: afondo
7. **A media letra.** Con `s := "jamón"`, ¿qué escriben `s[3:]` y `s[:4]`?

8. **Mil equis.** Escribe un texto de 1000 equis con `strings.Builder` y comprueba su longitud. ¿Cuántos bytes se habrían copiado haciéndolo con `+=`?
::::

## Solucionario

1. 11 bytes y 10 letras: la ó ocupa dos.

   ```text
   letras := 0
   for range "albóndigas" {
       letras++
   }
   fmt.Println(len("albóndigas"), letras)
   ```

2. `2 1 4`.
3. `JAMÓN`. `strings` trabaja letra a letra, no byte a byte, y la ó se convierte en Ó.
4. Con dos posiciones que se acercan, como en el capítulo 6:

   ```text
   func palindromo(s string) bool {
       r := []rune(s)
       for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
           if r[i] != r[j] {
               return false
           }
       }
       return true
   }
   ```

   Con `"reconocer"` da `true`.

5. `pbca`:

   ```text
   iniciales := ""
   for _, p := range strings.Fields("patatas bravas con alioli") {
       iniciales += string([]rune(p)[0])
   }
   ```

6. Da 10:

   ```text
   suma := 0
   for _, p := range strings.Fields("2 3 5") {
       n, _ := strconv.Atoi(p)
       suma += n
   }
   ```

::::{div}
:class: afondo
7. `s[3:]` escribe `ón`: empieza justo al principio de la ó. `s[:4]` se queda con el primer byte de la ó, que solo no es nada, y la terminal pone `jam�`. Go te deja cortar donde quieras: mirar que sea un principio de letra es cosa tuya.
8. `b.Len()` da 1000:

   ```text
   var b strings.Builder
   for range 1000 {
       b.WriteString("x")
   }
   fmt.Println(b.Len())
   ```

   Con `+=` se habrían copiado 1 + 2 + … + 1000 = 500 500 bytes.
::::
