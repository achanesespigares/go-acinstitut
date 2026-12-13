---
title: 'Proyecto: contar palabras, con goroutines'
subtitle: la imprenta de Barcelona
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En la segunda parte del *Quijote* (capítulo LXII), don Quijote pasea por Barcelona y ve sobre una puerta un letrero: «Aquí se imprimen libros». Nunca ha visto una imprenta, así que entra. Dentro, cada oficial está en su cajón con su pliego, y don Quijote ve, en palabras de Cervantes, «tirar en una parte, corregir en otra, componer en ésta, enmendar en aquélla». Un libro no lo hace un solo oficial: se reparte en **pliegos**, cada uno trabaja el suyo a la vez que los demás, y al final todo se junta en un libro.

En este proyecto, el libro es el propio *Quijote*, y el trabajo es contar sus palabras: cuántas hay, cuántas distintas y cuáles se repiten más. Primero lo hará un solo oficial: una goroutine, la de `main`. Después se repartirá en pliegos, cada uno en su goroutine, con una condición que cualquier oficial conoce: **un pliego no se corta a mitad de palabra**.

## La pregunta

¿Cuántas palabras tiene el *Quijote*, y cuáles son las que más se repiten? Y si se reparte el libro entre dos goroutines, ¿se cuenta antes? ¿Cuánto antes?

## La idea

| | En la imprenta | En Go |
|---|---|---|
| **el original** | el libro entero, en la mesa | `os.ReadFile("quijote.txt")`: todos sus bytes, de una vez |
| **las palabras** | lo que va entre blancos y signos | `strings.FieldsFunc`, cortando donde no hay letra (`unicode.IsLetter`), y en minúsculas |
| **la cuenta** | una raya por palabra, en una tabla | un `map[string]int` (capítulo 8) |
| **la lista final** | de la más repetida a la menos | `slices.SortFunc` |
| **los pliegos** | cada oficial con su parte | una goroutine por trozo, y un canal para devolver lo que ha contado (capítulos 16 y 20) |
| **no partir una palabra** | cortar en un blanco | avanzar el corte hasta algo que no sea una letra, sin partir sus bytes (capítulo 7) |

El texto, las reglas y la salida son los mismos que en los libros de C, Rust y Haskell de esta colección, para poder compararlos. El texto es `textos/quijote.txt`: la transcripción de [Project Gutenberg](https://www.gutenberg.org/ebooks/2000) (eBook #2000), de dominio público, sin sus avisos del principio y del final, en UTF-8 y con 2 168 288 bytes. Una **palabra** es un trozo de letras seguidas, en minúsculas y con sus tildes (`á` no es `a`). Todo lo demás corta: blancos, signos, rayas y números. Y la salida tiene que ser exactamente esta:

```text
383633 palabras, 22943 distintas
  20769 que
  18410 de
  18272 y
  10492 la
   9876 a
   8285 en
   8265 el
   6346 no
   4769 los
   4752 se
```

## Construcción

### 1 · Las palabras de una frase

:::{tip} Predice
¿Qué palabras salen de `"¡Él, SEÑOR! Él."`? ¿Cuántas?
:::

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func main() {
	frase := "¡Él, SEÑOR! Él."
	minusculas := strings.ToLower(frase)
	palabras := strings.FieldsFunc(minusculas, noLetra)
	fmt.Println(len(palabras), palabras)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/26-palabras-1.json", "config": {"etiqueta": "FieldsFunc", "idea": "Cortar donde no hay letra.", "titulo": "Una frase en palabras"}}
```

Tres: `él`, `señor` y `él`. Primero, `strings.ToLower` pasa el texto entero a minúsculas, con su `É` y su `Ñ`, que en UTF-8 ocupan dos bytes (capítulo 7). Después, `strings.FieldsFunc` lo recorre **letra a letra**, no byte a byte, y le pregunta a `noLetra` por cada una: donde dice `true`, corta. Lo que queda entre dos cortes es una palabra. Los cortes seguidos (`, ` o `! `) no dejan palabras vacías: `FieldsFunc` se las salta.

Que una letra sea letra lo decide `unicode.IsLetter`, con las reglas de Unicode. La especificación común del proyecto dice algo más corto: de la `a` a la `z`, de la `A` a la `Z`, y lo que va de `À` a `ÿ` salvo `×` y `÷`. Con este libro da lo mismo, porque no tiene ninguna letra de fuera de esa lista (los caracteres que no son ASCII son `í ó á é — ñ ú ¿ ¡ » É ü « Á Í Ú Ó ï ù Ñ à`). Con un libro en griego, no.

### 2 · Contar y ordenar

:::{tip} Predice
¿En qué orden salen `la`, `mancha`, `sierra`, `venta` e `y`?
:::

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Par struct {
	Palabra string
	Veces   int
}

func main() {
	palabras := strings.Fields("la venta y la sierra y la mancha")
	cuenta := map[string]int{}
	for _, p := range palabras {
		cuenta[p]++
	}
	pares := []Par{}
	for p, n := range cuenta {
		pares = append(pares, Par{p, n})
	}
	slices.SortFunc(pares, func(a, b Par) int {
		return cmp.Or(cmp.Compare(b.Veces, a.Veces), strings.Compare(a.Palabra, b.Palabra))
	})
	fmt.Println(pares)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/26-palabras-2.json", "config": {"etiqueta": "map y SortFunc", "idea": "Una raya por palabra, y la lista de mayor a menor.", "titulo": "La tabla de rayas"}}
```

`la` (3), `y` (2) y después `mancha`, `sierra` y `venta`, las tres con 1. Contar es el `cuenta[p]++` del capítulo 8: si la palabra no está, el mapa da 0 y se le suma 1.

Un mapa no tiene orden (capítulo 8), así que para la lista se pasa todo a un slice de pares y se ordena con `slices.SortFunc`. La función de comparar devuelve un número negativo si `a` va antes que `b`, positivo si va después y 0 si da igual. Primero se comparan las veces, **al revés** (`b` con `a`), para que salgan de más a menos. Si empatan, `cmp.Or` pasa a la segunda comparación: la de los textos, en el orden de sus bytes, que es lo que pide la especificación (el `strcmp` del libro de C). Por eso `mancha` va antes que `sierra`, y `sierra` antes que `venta`.

### 3 · El libro entero

:::{tip} Predice
El programa lee 2 168 288 bytes. ¿Cuánto tardará en contarlos? ¿Cuánta memoria pedirá?
:::

Con las piezas de los apartados 1 y 2, y `os.ReadFile` para leer el archivo:

```go
package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func contar(texto string) map[string]int {
	cuenta := map[string]int{}
	for _, p := range strings.FieldsFunc(strings.ToLower(texto), noLetra) {
		cuenta[p]++
	}
	return cuenta
}

type Par struct {
	Palabra string
	Veces   int
}

func ordenar(cuenta map[string]int) []Par {
	pares := make([]Par, 0, len(cuenta))
	for p, n := range cuenta {
		pares = append(pares, Par{p, n})
	}
	slices.SortFunc(pares, func(a, b Par) int {
		return cmp.Or(cmp.Compare(b.Veces, a.Veces), strings.Compare(a.Palabra, b.Palabra))
	})
	return pares
}

func main() {
	libro, err := os.ReadFile("quijote.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	cuenta := contar(string(libro))
	total := 0
	for _, n := range cuenta {
		total += n
	}
	fmt.Printf("%d palabras, %d distintas\n", total, len(cuenta))
	for _, p := range ordenar(cuenta)[:10] {
		fmt.Printf("%7d %s\n", p.Veces, p.Palabra)
	}
}
```

Con `go run palabras.go`, junto a `quijote.txt`, escribe **exactamente** la salida de la especificación, `383633 palabras, 22943 distintas` y las diez primeras. Se ha comprobado con `diff` contra el programa de referencia en Python, y es la misma que dan los libros de C y Rust. Si el archivo no está, `os.ReadFile` devuelve un error, y el programa escribe `open quijote.txt: no such file or directory` y acaba con el código 1 (capítulo 12).

`os.ReadFile` devuelve `[]byte`, y `string(libro)` lo convierte en texto. Esa conversión **no comprueba** que los bytes sean UTF-8 válido: si no lo son, al recorrerlos salen runas `U+FFFD` (capítulo 7), que no son letras, y cortan palabras. Con este archivo no pasa.

¿Cuánto tarda? Con lo del capítulo 25, una función de rendimiento con `b.Loop` que llama a `contar` con el libro ya leído. En este ordenador (el Xeon a 2,3 GHz, con dos núcleos), la mediana de diez medidas:

```text
Lista-2       65.93m ± 13%    43.60Mi ± 0%    177 allocs/op
```

Unos **66 milisegundos**, y **casi 44 MiB** pedidos a la cámara: veinte veces lo que ocupa el libro. El perfil de memoria (`-memprofile`) dice de dónde salen: el 91 % los pide `strings.FieldsFunc`. Para devolver la lista de las 383 633 palabras, la va haciendo crecer con `append` (capítulo 6), y cada vez que se le queda pequeña, la copia entera a un sitio mayor. Solo la lista final ocupa 383 633 × 16 bytes, unos 6 MB. Y para usarla una vez y tirarla.

### 4 · Sin hacer la lista

:::{tip} Predice
Ahora `for p := range` recorre `strings.FieldsFuncSeq`, que no devuelve una lista. ¿Cuándo se llama a `noLetra`: todo al principio, o poco a poco?
:::

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func main() {
	frase := "¡Él, SEÑOR! Él."
	cuenta := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(frase), noLetra) {
		cuenta[p]++
	}
	fmt.Println(cuenta)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/26-palabras-3.json", "config": {"etiqueta": "FieldsFuncSeq", "idea": "Pedir la siguiente palabra solo cuando hace falta.", "titulo": "Una palabra cada vez"}}
```

Poco a poco. `strings.FieldsFuncSeq` (Go 1.24) no hace ninguna lista: devuelve un **iterador** (capítulo 13). El `for` le pide una palabra, el iterador mira letras (llamando a `noLetra`) hasta que la tiene, se la da al cuerpo del `for`, que la cuenta, y solo entonces sigue buscando la siguiente. En cada momento hay **una** palabra, y es un trozo del texto en minúsculas: ni siquiera se copian sus bytes.

En `contar`, el cambio es una línea:

```go
for p := range strings.FieldsFuncSeq(strings.ToLower(texto), noLetra) {
	cuenta[p]++
}
```

Y medido como antes:

```text
Lista-2       65.93m ± 13%    43.60Mi ± 0%    177 allocs/op
Iterador-2    23.68m ±  1%     3.737Mi ± 0%   147 allocs/op
```

Casi **tres veces más rápido**, y con doce veces menos memoria: unos 2 MB del texto en minúsculas y lo que necesita el mapa para crecer. El tiempo que se ahorra es el de copiar la lista una y otra vez, y el del recolector, que ya no tiene que barrerla (capítulo 22). La salida es la misma, palabra por palabra.

Una consecuencia de no copiar: las claves del mapa son trozos del texto en minúsculas, así que mientras exista el mapa, el texto entero sigue en la cámara (como el `pequeno` del capítulo 22). Aquí da igual, porque el programa acaba en seguida.

### 5 · Dos oficiales

:::{tip} Predice
Dos goroutines cuentan cada una su pliego y mandan su mapa por el mismo canal. ¿Cuál llega primero a `main`? ¿Importa?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func contar(texto string) map[string]int {
	cuenta := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(texto), noLetra) {
		cuenta[p]++
	}
	return cuenta
}

func oficial(pliego string, pliegos chan<- map[string]int) {
	cuenta := contar(pliego)
	pliegos <- cuenta
}

func main() {
	runtime.GOMAXPROCS(1)
	texto := "Sí, no; sí."
	mitad := 4
	pliegos := make(chan map[string]int)
	go oficial(texto[:mitad], pliegos)
	go oficial(texto[mitad:], pliegos)
	total := map[string]int{}
	for range 2 {
		parte := <-pliegos
		for p, n := range parte {
			total[p] += n
		}
	}
	fmt.Println(total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/26-palabras-4.json", "config": {"etiqueta": "pliegos", "idea": "Cada uno cuenta su pliego, y main junta las cuentas.", "titulo": "Dos oficiales, dos pliegos", "nombres": {"oficial": "oficial 1"}}}
```

Llega antes el pliego del **segundo** oficial: en el visualizador hay un solo fogón (`runtime.GOMAXPROCS(1)`, para que la traza salga siempre igual), y la última goroutine que se lanza se cuela (capítulo 21). Y no importa: sumar es igual en cualquier orden, así que `total` acaba con `sí: 2` y `no: 1` llegue lo que llegue antes. Esa es la gracia de repartir así: cada oficial trabaja **solo con lo suyo**, en su propio mapa, sin tocar nada que toque otro, y lo único que comparten es el canal (el lema del capítulo 16: no comunicarse compartiendo memoria, sino compartir memoria comunicándose).

Con varios núcleos, de verdad, los dos oficiales cuentan a la vez. Para el libro entero, con `k` pliegos cortados donde toca (el `corte` del apartado 7):

```go
func contarEn(texto string, k int) map[string]int {
	pliegos := make(chan map[string]int)
	ini := 0
	for j := 1; j <= k; j++ {
		fin := len(texto)
		if j < k {
			fin = corte(texto, max(ini, j*len(texto)/k))
		}
		go func(trozo string) { pliegos <- contar(trozo) }(texto[ini:fin])
		ini = fin
	}
	total := map[string]int{}
	for range k {
		for p, n := range <-pliegos {
			total[p] += n
		}
	}
	return total
}
```

Es el reparto y la recogida del capítulo 20 (*fan-out* y *fan-in*), con un canal sin búfer: cada oficial espera con su mapa en la mano hasta que `main` lo recoge. Con 1, 2, 3, 4 y 8 pliegos, la cuenta sale **idéntica** a la de un solo oficial, palabra por palabra.

### 6 · ¿Cuánto antes?

:::{tip} Predice
Este ordenador tiene dos núcleos. Con dos pliegos, ¿tardará la mitad? ¿Y con cuatro?
:::

Diez medidas de cada una, con `benchstat` (capítulo 25):

```text
            │ medidas.txt  │
            │    sec/op    │
Iterador-2    23.68m ±  1%
Pliegos/1-2   26.23m ±  2%
Pliegos/2-2   16.65m ±  1%
Pliegos/4-2   17.30m ±  7%
```

Con dos pliegos, **16,7 ms**: 1,4 veces más rápido que el iterador sin goroutines, no 2. Y con cuatro, nada más: solo hay dos núcleos, así que dos de los cuatro oficiales esperan su turno (capítulo 21), y repartir más solo añade trabajo.

¿Por qué no la mitad? `Pliegos/1` lo dice en parte: con un solo pliego, el mismo trabajo tarda 2,5 ms más que el iterador, lo que cuesta **juntar** las cuentas en `total`, que hace `main` sola, al final. Ese trozo no se reparte. Y los dos oficiales comparten la memoria, la caché y el recolector. Es la ley de Amdahl del capítulo 21: lo que no se reparte pone el límite.

Con todo, contar el *Quijote* entero, de una punta a otra, cuesta en este ordenador menos de 17 milésimas de segundo. El programa de referencia en Python, el de la especificación, tarda unos 0,2 segundos.

::::{div}
:class: afondo
### 7 · Cortar sin partir

:::{tip} Predice
En `"la ñora cabe"`, el byte 4 está a mitad de la `ñ`. ¿Qué escribe `texto[:4]`? ¿Dónde corta `corte`?
:::

```go
package main

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

func corte(texto string, i int) int {
	for i < len(texto) && !utf8.RuneStart(texto[i]) {
		i++
	}
	for i < len(texto) {
		r, n := utf8.DecodeRuneInString(texto[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}

func main() {
	texto := "la ñora cabe"
	fmt.Printf("%q %q\n", texto[:4], texto[4:])
	fin := corte(texto, 4)
	fmt.Printf("%q %q\n", texto[:fin], texto[fin:])
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/26-palabras-5.json", "config": {"etiqueta": "corte", "idea": "Avanzar el corte hasta algo que no sea letra.", "titulo": "Un corte que no parte nada"}}
```

`texto[:4]` es `"la \xc3"`: el primer byte de la `ñ` y nada más (capítulo 7). `corte` lo arregla en dos pasos. Primero avanza hasta el principio de una letra: `utf8.RuneStart` dice si un byte **empieza** una letra (los del medio de UTF-8 son `10xxxxxx`). Después, mientras lo que hay sea una letra, sigue: así no parte una palabra. Para en el blanco del byte 7, y los pliegos son `"la ñora"` y `" cabe"`.

Con el libro entero pasa de verdad. La mitad justa de los 2 168 288 bytes es el 1 084 144, y cae en medio de «puede **c|aber** en». Cortando ahí, salen `c` y `aber`: **383 634 palabras y 22 944 distintas**, una de más en cada cuenta. `corte` avanza hasta el 1 084 148, el salto de línea de después de `caber`, y la cuenta sale bien. Son los mismos números que encontró el libro de Rust con su programa: dos lenguajes, el mismo libro y el mismo fallo, en el mismo byte.

Un fallo así es de los peores: no se rompe nada, el programa no se queja, y la salida parece buena. Solo se ve comparando con la cuenta de un solo oficial, palabra por palabra.
::::

::::{div}
:class: afondo
### 8 · Un mapa para todos

:::{tip} Predice
¿Y si los dos oficiales escriben en el **mismo** mapa, sin canal? ¿Y si se le pone un candado?
:::

Sin candado, se rompe:

```go
cuenta := map[string]int{}
for _, trozo := range []string{texto[:1084148], texto[1084148:]} {
	wg.Go(func() {
		for p := range strings.FieldsFuncSeq(strings.ToLower(trozo), noLetra) {
			cuenta[p]++ // las dos goroutines a la vez
		}
	})
}
```

En este ordenador, tres de tres veces, Go para el programa con `fatal error: concurrent map writes` (capítulo 8): un mapa no se puede escribir desde dos goroutines a la vez. Y `go run -race` lo ve aunque no se rompa, con su `WARNING: DATA RACE` (capítulo 18). `go vet`, en cambio, no dice nada: la carrera solo existe al ejecutarse.

Con un `sync.Mutex` alrededor de `cuenta[p]++`, la cuenta sale bien. Pero mide:

```text
Candado/1-2   26.20m ± 4%
Candado/2-2   28.23m ± 5%
```

Con dos goroutines, **más lento** que con una, y más lento que sin goroutines. Cada palabra pide el candado: 383 633 veces, para un trabajo (sumar 1) mucho más corto que lo que cuesta pedirlo. Los dos oficiales se pasan el rato esperándose el uno al otro. Cada uno con su mapa, y juntar al final, gana: lo que se comparte, cuanto menos y más de tarde en tarde, mejor.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Leer el libro | `os.ReadFile`: bytes; `string(…)` no comprueba el UTF-8 | `open(…, encoding="utf-8").read()`: lo decodifica y lo comprueba | `fs::read_to_string`: lo comprueba |
| Partir | `strings.FieldsFunc`, o `FieldsFuncSeq` sin lista | `c.isalpha()`, y `split()` | `split(\|c\| !c.is_alphabetic())`, y quitar los vacíos |
| Contar | `map[string]int` y `cuenta[p]++` | `collections.Counter` | `HashMap` y `entry` |
| Cada palabra | un trozo del texto, sin copiar | un texto nuevo | un `&str` prestado del texto |
| Repartir | goroutines y un canal | con el GIL, los hilos no cuentan a la vez: procesos, o el Python sin GIL | `thread::scope` |

La salida de los tres es la misma, carácter por carácter. Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** En el mismo capítulo LXII, don Quijote ve que en la imprenta están corrigiendo un libro que se llama *Segunda parte del Ingenioso Hidalgo don Quijote de la Mancha*, «compuesta por un tal vecino de Tordesillas». Es la continuación falsa que publicó Alonso Fernández de Avellaneda en 1614, mientras Cervantes escribía la suya, que salió en 1615: Cervantes mete el libro falso en el suyo para reírse de él. Y repartir un trabajo en trozos, contar cada trozo por separado y juntar las cuentas es exactamente **MapReduce**, el sistema con el que Google procesaba sus datos en miles de máquinas a la vez: el ejemplo con el que empieza el artículo de Dean y Ghemawat ([OSDI 2004](https://research.google/pubs/mapreduce-simplified-data-processing-on-large-clusters/)) es contar las palabras de muchos documentos.
- **Matemáticas.** La **ley de Zipf**: la palabra del puesto $r$ sale unas $C/r$ veces, así que el puesto por las veces da más o menos lo mismo. En el *Quijote*: $2 \cdot 18\,410 = 36\,820$, $10 \cdot 4752 = 47\,520$, $100 \cdot 388 = 38\,800$ y $1000 \cdot 36 = 36\,000$. Solo `que` se escapa, con 20 769. Y 11 151 palabras, casi la mitad de las distintas, salen una sola vez.
- **Cuentas.** Si con dos núcleos sale 1,4 veces más rápido, ¿cuánto del trabajo se reparte? Con Amdahl, $1 / ((1-p) + p/2) = 1{,}42$ da $p \approx 0{,}6$: el 40 % no se ha repartido, o se ha repartido mal. Con cien núcleos, ese 40 % dejaría el programa en, como mucho, 2,5 veces más rápido.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/palabras","texto":"En C, el mismo proyecto: leer el archivo a mano, una tabla hash que crece y liberarlo todo."},
{"libro":"rust","ruta":"/capitulos/palabras","texto":"En Rust, traducir el programa de C, sin copias y con dos hilos."},
{"libro":"haskell","ruta":"/capitulos/palabras","texto":"En Haskell, el mismo libro contado con funciones puras."},
{"libro":"python","ruta":"/capitulos/diccionarios","texto":"En Python, los diccionarios, y Counter para contar."}
]}
```

## La grieta

Aquí todo estaba en su sitio desde el principio: el libro entero, en un archivo, y el programa sabía cuánto trabajo había antes de empezar. ¿Y si lo que llega no se sabe cuándo, ni cuánto, ni de quién? Varias personas conectadas por la red, cada una escribiendo cuando quiere, y todo lo que escribe una tiene que llegar a las demás. Es el último proyecto (capítulo 27): **un chat en directo**, con una goroutine por persona y un canal en medio.

## Ejercicios

1. **Predice.** Con el programa del apartado 1 y la frase `"¿Quién? ¡Yo, Sancho Panza!"`, ¿qué escribe?

2. **Busca.** ¿Cuántas veces salen `quijote`, `sancho`, `dulcinea` y `rocinante` en el libro? ¿Y `go`?

3. **Escribe.** ¿Cuántas palabras salen una sola vez? ¿Cuál es la más larga, contando letras (`utf8.RuneCountInString`)?

4. **Ejecuta.** Con 3 pliegos, ¿en qué bytes caen los cortes? ¿Cuánto se mueven del tercio justo?

5. **Zipf.** Escribe, para los puestos 1, 2, 10, 100 y 1000 de la lista, la palabra, sus veces y el puesto por las veces.

6. **Rompe.** Quita a `corte` su primer bucle, el de `utf8.RuneStart`. ¿Dónde corta ahora `"la ñora cabe"` en el byte 4? ¿Qué palabras salen al contar los dos pliegos?

::::{div}
:class: afondo
7. **Mide.** ¿Por qué con 4 pliegos no se gana nada en este ordenador? ¿Qué número de pliegos tiene sentido en el tuyo? Pista: `runtime.NumCPU()`.

8. **Explica.** Con el candado del apartado 8, dos goroutines tardan más que una. ¿Qué cambiarías para que cada una pidiera el candado una sola vez?
::::

## Solucionario

1. `4 [quién yo sancho panza]`: `¿`, `?`, `¡`, `,` y `!` no son letras, y `Q`, `S` y `P` pasan a minúsculas.

2. `quijote` 2241, `sancho` 2174, `dulcinea` 286 y `rocinante` 207 (en minúsculas, como cuenta el programa). `go` no sale ninguna vez.

3. 11 151 salen una sola vez. La más larga es `bienintencionadamente`, con 21 letras (y 21 bytes: no lleva ninguna tilde).

4. El tercio justo es el byte 722 762 y el corte cae en el 722 766; los dos tercios, el 1 445 525, y el corte en el 1 445 530. Se mueven 4 y 5 bytes: lo que queda de la palabra en la que caían.

5. 1 · `que` 20 769 → 20 769; 2 · `de` 18 410 → 36 820; 10 · `se` 4752 → 47 520; 100 · `mis` 388 → 38 800; 1000 · `obligado` 36 → 36 000.

6. En el 4. `utf8.DecodeRuneInString` con un byte del medio de una letra devuelve `U+FFFD`, que no es una letra, así que `corte` cree que ya está en un sitio bueno. Los pliegos son `"la \xc3"` y `"\xb1ora cabe"`, y se cuentan `la`, `ora` y `cabe`: la `ñora` se ha perdido sin que nada se queje.

7. Porque solo hay dos núcleos: con cuatro goroutines contando, dos esperan siempre su turno, y lo único que se añade es repartir y juntar más. En general, tantos pliegos como núcleos puede usar el programa (`runtime.GOMAXPROCS(0)`, que normalmente es `runtime.NumCPU()`): más no ayuda en un trabajo que solo usa el procesador.

8. Que cada goroutine cuente en su propio mapa, sin candado, y al final pida el candado **una vez** para sumar su mapa al compartido. Es casi lo mismo que hace `contarEn` con el canal: el canal también es una forma de pasarse el turno, pero solo una vez por pliego.
