---
title: Números y conversiones
subtitle: Cuando no caben
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

En la barra hay una máquina que da número a cada pedido. Es de las antiguas, de dos ruedas: 00, 01, 02… El pedido 98 recibe el 98, y el 99, el 99.

¿Y el siguiente? La máquina no se rompe ni avisa. Da el **00**. Y si en la cocina queda un plato de la primera ronda, hay dos pedidos con el mismo número.

## La pregunta

¿Qué hace un programa con un número que no cabe en el sitio que tiene?

## La idea

Un byte puede estar de 256 maneras distintas, así que en una variable de un byte caben 256 números. Ni uno más. Go tiene tipos enteros de varios tamaños, y el nombre lo dice: `int8` son 8 bits, que es un byte.

| Tipo | Bytes | El menor | El mayor |
|---|---|---|---|
| `uint8` | 1 | 0 | 255 |
| `int8` | 1 | −128 | 127 |
| `int16` | 2 | −32 768 | 32 767 |
| `int32` | 4 | −2 147 483 648 | 2 147 483 647 |
| `int64` e `int` | 8 | unos −9,2 trillones | unos 9,2 trillones |

La `u` de `uint8` viene de *unsigned*, «sin signo»: no guarda negativos y, a cambio, llega más arriba. También hay `uint16`, `uint32` y `uint64`.

:::{important} Al pasarse, da la vuelta
Cuando una cuenta se sale de su tipo, Go no se queja. El número **da la vuelta**, como la máquina de los pedidos.
:::

Casi siempre usarás `int`, y 9,2 trillones es muchísimo. Pero conviene saber dónde está el borde.

## Construcción

### 1 · Repartir: el cociente y el resto

Antes de los bordes, las cuentas. Son 17 croquetas para 5 platos.

```go
package main

import "fmt"

func main() {
	croquetas := 17
	platos := 5
	fmt.Println("En cada plato:", croquetas/platos)
	fmt.Println("Sobran:", croquetas%platos)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-1.json","config":{"etiqueta":"/ y %","idea":"Con enteros, una división da dos cosas: lo que toca a cada uno y lo que sobra.","titulo":"Las croquetas"}}
```

`/` da el cociente y `%`, el resto. Como en el colegio, multiplicar y dividir va antes que sumar y restar, y los paréntesis mandan. Entre `*`, `/` y `%`, se va de izquierda a derecha.

Además, hay atajos para cambiar una variable a partir de lo que ya vale:

| Se escribe | Quiere decir |
|---|---|
| `cuenta += 2` | `cuenta = cuenta + 2` |
| `cuenta *= 3` | `cuenta = cuenta * 3` |
| `cuenta++` | `cuenta = cuenta + 1` |
| `cuenta--` | `cuenta = cuenta - 1` |

### 2 · Cambiar de cuenco

En el capítulo 2 viste que un `int` y un `float64` no se mezclan, y que hay que convertir. Se escribe el tipo al que quieres llegar y, entre paréntesis, el valor. Diez euros entre cuatro:

:::{tip} Predice
Las líneas 8 y 9 se parecen mucho. ¿Darán lo mismo?
:::

```go
package main

import "fmt"

func main() {
	euros := 10
	personas := 4
	tarde := float64(euros / personas)
	antes := float64(euros) / float64(personas)
	fmt.Println(tarde, antes)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-2.json","config":{"etiqueta":"float64( )","idea":"Una convierte después de dividir. La otra, antes.","titulo":"Llegar tarde"}}
```

La línea 8 llega tarde. Primero hace `euros / personas`, que entre enteros da 2, y lo convierte cuando los decimales ya se han perdido. **Se convierte antes de dividir.**

Al revés, de decimal a entero, `int` **corta**: quita los decimales, sin redondear. Con `precio := 7.99`, `int(precio)` es 7. Para redondear está `math.Round(precio)`, del paquete `math`, que da 8.

### 3 · La máquina de los pedidos

Un `uint8` llega hasta 255.

:::{tip} Predice
¿Qué número dará después del 255?
:::

```go
package main

import "fmt"

func main() {
	var pedido uint8 = 254
	pedido++
	fmt.Println("Pedido", pedido)
	pedido++
	fmt.Println("Pedido", pedido)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-3.json","config":{"etiqueta":"uint8","idea":"Mira el único byte de pedido: fe, ff y después…","titulo":"255 + 1","notas":{"4":"`pedido` pasa a valer `0`. El byte estaba lleno, `ff`, y ha dado la vuelta."}}}
```

Del 255 pasa al 0. Ni un error, ni un aviso: el programa sigue como si nada.

### 4 · El borde de `int`

Con 8 bytes pasa lo mismo, solo que más lejos. Este es el mayor `int` que hay.

```go
package main

import "fmt"

func main() {
	grande := 9223372036854775807
	fmt.Println(grande)
	grande++
	fmt.Println(grande)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-4.json","config":{"etiqueta":"int","idea":"Al mayor de todos se le suma uno.","titulo":"El mayor entero y uno más","notas":{"3":"`grande` pasa a valer `-9223372036854775808`: del mayor número ha saltado al menor."}}}
```

El mayor más uno da el **menor**. Los números con signo están en un círculo: al pasar del último positivo se entra por el primer negativo.

### 5 · Si se ve venir, no compila

Hay un caso en el que Go sí protesta: cuando el número está escrito en el programa y el compilador puede hacer la cuenta.

```go
package main

import "fmt"

func main() {
	var pedido uint8 = 300
	fmt.Println(pedido)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-5.json","config":{"etiqueta":"no compila","idea":"Trescientos no caben en un byte, y eso se sabe antes de empezar.","titulo":"Un 300 que no cabe","traduce":{"cannot use 300 (untyped int constant) as uint8 value in variable declaration (overflows)":"no se puede guardar 300 en un `uint8`, porque se pasa"}}}
```

`overflows` quiere decir «se desborda». Lo que hace el compilador es mirar las constantes. De las variables no sabe nada: su valor solo se conoce cuando el programa está en marcha, y ahí ya no hay nadie mirando.

### 6 · Meterlo a la fuerza

Si el 300 está en una variable, y tú pides la conversión, Go obedece.

:::{tip} Predice
¿Qué quedará? Pista: $300 = 256 + 44$.
:::

```go
package main

import "fmt"

func main() {
	total := 300
	pedido := uint8(total)
	fmt.Println(pedido)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-6.json","config":{"etiqueta":"uint8( )","idea":"Compara los bytes de las dos variables.","titulo":"De ocho bytes a uno"}}
```

De los 8 bytes de `total`, `uint8` se queda con el primero, `2c`, y tira los demás. Ese byte vale 44, que es lo que sobra al quitarle a 300 una vuelta entera de 256.

Por eso Go te obliga a escribir las conversiones. No es por fastidiar: en cada una se puede perder algo, y quiere que conste que lo has pedido tú.

### 7 · Los decimales también tienen un borde

Un `float64` tiene 8 bytes, y con ellos no se puede escribir cualquier decimal. Un café a 10 céntimos y un bollo a 20 (es un bar muy barato):

```go
package main

import "fmt"

func main() {
	cafe := 0.1
	bollo := 0.2
	total := cafe + bollo
	fmt.Println(total)
	fmt.Println(total == 0.3)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-7.json","config":{"etiqueta":"float64","idea":"Los dos signos iguales, ==, preguntan si dos cosas valen lo mismo.","titulo":"Treinta céntimos y pico"}}
```

No es un fallo de Go. El ordenador escribe los números en base 2, y en base 2 el 0.1 no acaba nunca, igual que en base 10 no acaba $\tfrac{1}{3} = 0{,}333…$ Se guarda el más parecido que cabe, y a veces se nota.

:::{important} El dinero, en céntimos
Dos decimales nunca se comparan con `==`. Y el dinero se cuenta en céntimos, con un `int`: 10 + 20 son 30, exactos.
:::

### 8 · Dividir entre cero

Queda una cuenta que no tiene respuesta. Un domingo, el restaurante está vacío y alguien calcula lo que ha gastado cada mesa.

```go
package main

import "fmt"

func main() {
	caja := 100
	mesas := 0
	fmt.Println("Por mesa:", caja/mesas)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-8.json","config":{"etiqueta":"pánico","idea":"Compila, porque el cero está en una variable. El problema llega después.","titulo":"Un domingo sin mesas"}}
```

Aquí no hay vuelta que dar: el programa entra en pánico, `integer divide by zero`, «división entera entre cero».

::::{div}
:class: afondo
### 9 · Más allá del borde

**Los límites, con nombre.** No hay que aprendérselos: `math.MaxInt64`, `math.MinInt64`, `math.MaxUint8` y compañía están en el paquete `math`.

**Sin límite.** Si de verdad hace falta un número enorme, el paquete `math/big` los hace tan largos como quepan en la memoria. Un `int` llega hasta $20!$; a partir de $21!$ da la vuelta. Con `big`:

```text
f := big.NewInt(1)
f.MulRange(1, 30)
fmt.Println(f)      // 265252859812191058636308480000000
```

Es $30!$, con todas sus cifras. A cambio, cada cuenta cuesta más tiempo y más memoria.

### 10 · Entre cero, con decimales

Con `float64`, dividir entre cero no es un pánico. Con `a := 0.0`:

| Cuenta | Da | Se lee |
|---|---|---|
| `1/a` | `+Inf` | infinito |
| `-1/a` | `-Inf` | menos infinito |
| `a/a` | `NaN` | *not a number*, no es un número |

`NaN` tiene una rareza: no es igual a nada, ni siquiera a sí mismo. Con `x := a/a`, la comparación `x == x` da `false`.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| 255 + 1 en un byte | 0, sin avisar | No hay bytes sueltos: el entero crece | Pánico; con `-O`, 0 |
| El mayor entero | `int`: unos 9,2 trillones | No hay | Depende del tipo; el normal, `i32`, llega a unos 2 100 millones |
| 7.99 a entero | 7 | 7 | 7 |
| −7 entre 2, entero | −3 | −4 | −3 |
| 0.1 + 0.2 | 0.30000000000000004 | 0.30000000000000004 | 0.30000000000000004 |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. La fila de los decimales es la única igual en los tres: no depende del lenguaje, sino del procesador.
:::

## Conexiones

- **Matemáticas.** Dar la vuelta es la **aritmética modular**, la del reloj. Un `uint8` calcula módulo 256: $255 + 1 \equiv 0$. Y explica los negativos: $-1 \equiv 255 \pmod{256}$, así que los dos se guardan con el mismo byte, `ff`. `uint8` e `int8` no son dos maneras de calcular, sino dos maneras de leer.
- **Historia.** El contador de visitas de YouTube era un entero de 32 bits: llegaba a 2 147 483 647. En diciembre de 2014, *Gangnam Style* [pasó de ahí](https://guinnessworldrecords.com/world-records/381953-first-youtube-video-to-require-a-64-bit-counter), y YouTube anunció que había pasado a los 64 bits. Con 64, hay para rato.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/expresiones","texto":"La misma vuelta, pero aquí es un pánico, y hay una función distinta para cada cosa que puedas querer."},
{"libro":"c","ruta":"/capitulos/expresiones","texto":"Pasarse con un entero con signo no da la vuelta: es terreno sin ley."},
{"libro":"haskell","ruta":"/capitulos/tipos","texto":"Dos enteros para elegir: `Int`, que da la vuelta, e `Integer`, que no se acaba."},
{"libro":"sage","ruta":"/capitulos/exacto-aproximado","texto":"Números exactos: un tercio es un tercio, y una décima más dos décimas son tres."}
]}
```

## La grieta

El programa del domingo sin mesas sabía dividir, pero no sabía **mirar antes**. Cualquier camarero lo haría: si hay mesas, divide; si no hay, di que no ha venido nadie. Hasta ahora, los programas hacen siempre todas sus líneas, de arriba abajo. ¿Cómo se le dice a uno que **elija**?

## Ejercicios

1. **El euro y los siete.** Un euro son 100 céntimos. Si lo repartes entre 7 personas, ¿cuántos céntimos enteros toca a cada una, y cuántos sobran? Di qué dos cuentas de Go lo calculan.

2. **De izquierda a derecha.** ¿Qué escribe `fmt.Println(2+3*4, (2+3)*4, 100/8*8, 100*8/8)`? ¿Por qué los dos últimos son distintos?

3. **La película.** Una película dura 200 minutos. Escribe un programa que, a partir de `minutos := 200`, diga `3 h 20 min`.

4. **La media.** Las notas son 7, 8 y 8, guardadas como `int`. Escribe la cuenta que da la media con decimales.

5. **La vuelta.** ¿Cuánto valen `a` y `b` al final?

   ```text
   var a uint8 = 250
   a += 10
   var b int8 = 100
   b += 100
   ```

6. **Tres cafés.** A 1.10 euros cada uno, `cafe := 1.1` y `cafe * 3` no da 3.3 exacto. Reescríbelo en céntimos, con enteros, para que diga `3 euros y 30 céntimos`.

::::{div}
:class: afondo
7. **Cinco horas antes.** Son las 2 de la madrugada y quieres saber qué hora era hace 5 horas. En Go, `(2-5)%24` da −3: el resto lleva el signo del primer número. Busca una cuenta que dé siempre un número entre 0 y 23.

8. **El detective.** `a` y `b` son `uint8`, y valen 200 y 100. Guardas `suma := a + b`. ¿Cómo puedes saber, mirando solo `suma` y `a`, que ha dado la vuelta? ¿Funciona siempre?
::::

## Solucionario

1. Tocan 14 y sobran 2: `100/7` y `100%7`.
2. `14 20 96 100`. `100/8*8` hace primero `100/8`, que da 12 porque se pierden los decimales, y 12 por 8 son 96. `100*8/8` multiplica antes de dividir y no pierde nada.
3. Con el cociente y el resto:

   ```text
   minutos := 200
   fmt.Println(minutos/60, "h", minutos%60, "min")
   ```

4. `float64(7+8+8) / 3` da `7.666666666666667`. Con `(7+8+8)/3` saldría 7. El 3 no hace falta convertirlo: es una constante, y junto a un `float64` hace de decimal. (Si las notas están en variables, `float64(a+b+c) / 3`.)
5. `a` vale 4, porque $260 - 256 = 4$. `b` vale −56, porque $200 - 256 = -56$.
6. Un café son 110 céntimos:

   ```text
   cafe := 110
   total := cafe * 3
   fmt.Println(total/100, "euros y", total%100, "céntimos")
   ```

::::{div}
:class: afondo
7. `((2-5)%24 + 24) % 24` da 21: eran las nueve de la noche. Sumar 24 no cambia la hora, porque es una vuelta entera, y asegura que el número no sea negativo. El segundo `%` quita la vuelta de más cuando no hacía falta.
8. `suma` vale 44, que es **menor** que `a`. Al sumar dos números sin signo, el resultado nunca puede ser menor que uno de ellos, salvo que haya dado la vuelta. Funciona siempre con los `uint`: si se pasa, la suma es $a + b - 256$, y como $b$ es menor que 256, queda por debajo de $a$. Con los `int`, que tienen negativos, no sirve tal cual.
::::
