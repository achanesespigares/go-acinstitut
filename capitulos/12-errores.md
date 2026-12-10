---
title: Errores
subtitle: if err != nil
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

La mesa siete pide pulpo, y no queda. La cocina no tira el plato al suelo ni cierra el restaurante. Devuelve la comanda con una **nota**: «no queda pulpo». El camarero la lee y decide: ofrece otra cosa, o se lo dice a la mesa.

Esa nota no es un desastre. Es una respuesta más, que alguien tiene que leer.

## La pregunta

¿Cómo dice una función que no ha podido hacer su trabajo, sin entrar en pánico y sin parar el programa entero?

## La idea

En Go, una función que puede fallar devuelve **dos cosas**: lo que se le pide y un **`error`**. Si todo va bien, el error vale `nil`. Si no, lleva la nota.

| Se escribe | Qué quiere decir |
|---|---|
| `n, err := strconv.Atoi(s)` | recoge el número y la nota |
| `if err != nil { … }` | si hay nota, se atiende antes de seguir |
| `return 0, fmt.Errorf("no hay %s", plato)` | devuelve una nota nueva |
| `return p, nil` | todo bien: ninguna nota |

Y `error` no es nada mágico. Es una interfaz, como las del capítulo 11, con un solo método:

```text
type error interface {
    Error() string
}
```

Todo lo que sepa decir qué ha pasado, con un texto, es un `error`.

## Construcción

### 1 · La nota de la cocina

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("4z")
	if err != nil {
		fmt.Println("no es un número:", err)
		return
	}
	fmt.Println(n * 2)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-1.json","config":{"etiqueta":"error","idea":"Mira qué hay dentro de err: no es un texto, es una ficha con tres campos.","titulo":"La comanda que vuelve"}}
```

`strconv.Atoi` devuelve `0` y una nota. La nota es un `*strconv.NumError`: una ficha con la función que falló (`Atoi`), lo que se le dio (`"4z"`) y el motivo. Al escribirla, `fmt.Println` llama a su método `Error`, y sale `strconv.Atoi: parsing "4z": invalid syntax`.

Lo importante es el orden: primero se mira `err`, y solo si es `nil` se usa `n`. Con un error, `n` vale `0`, y no significa nada.

### 2 · Devolver un error

:::{tip} Predice
Se piden bravas y pulpo. ¿Qué escribe cada vuelta?
:::

```go
package main

import "fmt"

func precio(carta map[string]int, plato string) (int, error) {
	p, ok := carta[plato]
	if !ok {
		return 0, fmt.Errorf("no hay %s en la carta", plato)
	}
	return p, nil
}

func main() {
	carta := map[string]int{"tortilla": 8, "bravas": 6}
	for _, plato := range []string{"bravas", "pulpo"} {
		p, err := precio(carta, plato)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println(plato, p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-2.json","config":{"etiqueta":"fmt.Errorf","idea":"En cada vuelta, err es nil o no lo es. Mira cuándo.","titulo":"No queda pulpo"}}
```

`fmt.Errorf` hace una nota con un texto, como `fmt.Sprintf` hace un texto. Las bravas están: `precio` devuelve `6` y `nil`. El pulpo no: devuelve `0` y la nota, y `main` escribe `error: no hay pulpo en la carta` y pasa a la vuelta siguiente.

Así se escriben casi todas las funciones de Go que pueden fallar: el error, **el último** de lo que devuelven; y quien llama, mirándolo **enseguida**.

### 3 · Un error a medida

Como `error` es una interfaz, cualquier tipo con un método `Error() string` sirve. Así una nota puede llevar más que un texto.

```go
package main

import (
	"fmt"
	"strconv"
)

type Agotado struct {
	Plato  string
	Quedan int
	Pide   int
}

func (e *Agotado) Error() string {
	return "solo quedan " + strconv.Itoa(e.Quedan) + " de " + e.Plato
}

func servir(plato string, quedan, pide int) error {
	if pide > quedan {
		return &Agotado{plato, quedan, pide}
	}
	return nil
}

func main() {
	err := servir("croquetas", 3, 5)
	fmt.Println(err)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-3.json","config":{"etiqueta":"Error()","idea":"Nadie escribe err.Error(), pero se llama.","titulo":"Solo quedan tres"}}
```

`servir` devuelve un `*Agotado` metido en un `error`. Escribe `solo quedan 3 de croquetas`. Pero la nota guarda también cuántas se pidieron, y quien la reciba puede usarlo: lo verás en el apartado 6.

Fíjate en el final de `servir`: `return nil`, a secas. Es justo lo que recomendaba el capítulo 11: si no hay error, `nil`, no un puntero `nil` metido en la interfaz.

### 4 · Pasar la nota hacia arriba

Muchas veces, quien recibe un error no sabe qué hacer con él. Lo que hace entonces es devolverlo a quien le llamó, con algo más de contexto.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNoHay = errors.New("no está en la carta")

func precio(carta map[string]int, plato string) (int, error) {
	p, ok := carta[plato]
	if !ok {
		return 0, ErrNoHay
	}
	return p, nil
}

func cuenta(carta map[string]int, pedido []string) (int, error) {
	total := 0
	for _, plato := range pedido {
		p, err := precio(carta, plato)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", plato, err)
		}
		total += p
	}
	return total, nil
}

func main() {
	carta := map[string]int{"tortilla": 8, "bravas": 6}
	_, err := cuenta(carta, []string{"bravas", "pulpo"})
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNoHay))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-4.json","config":{"etiqueta":"%w","idea":"El error sube de precio a cuenta, y de cuenta a main. Mira qué le añade cada una.","titulo":"De la cocina a la sala"}}
```

`ErrNoHay` es un error hecho de antemano, con nombre, para poder reconocerlo. `precio` lo devuelve; `cuenta` lo envuelve con `%w`, que añade delante el plato, y lo devuelve. `main` escribe `pulpo: no está en la carta`.

`%w` hace algo más que juntar textos: deja el error de dentro guardado. Por eso `errors.Is(err, ErrNoHay)` puede abrir el envoltorio, encontrarlo y decir `true`. Con `%v` en lugar de `%w`, el texto sería el mismo, pero `errors.Is` daría `false`.

### 5 · Mirar el error en la misma línea

En el capítulo 4 viste que un `if` puede empezar con una asignación. Con los errores se usa mucho:

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	pedido := []string{"2", "dos", "3"}
	total := 0
	for _, s := range pedido {
		if n, err := strconv.Atoi(s); err != nil {
			fmt.Println("salto", s)
		} else {
			total += n
		}
	}
	fmt.Println(total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-5.json","config":{"etiqueta":"if …; err","idea":"n y err solo existen dentro del if y de su else.","titulo":"Comandas a mano"}}
```

`n` y `err` nacen en el `if` y desaparecen al cerrarse. Así no se quedan por ahí, y nadie usa por error un `n` que no valía. Escribe `salto dos` y, al final, `5`.

::::{div}
:class: afondo
### 6 · Sacar la ficha de dentro

:::{tip} Predice
`err` es un error envuelto con `%w`. ¿Se puede llegar a los campos del `*Agotado` de dentro?
:::

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

type Agotado struct {
	Plato  string
	Quedan int
	Pide   int
}

func (e *Agotado) Error() string {
	return "solo quedan " + strconv.Itoa(e.Quedan) + " de " + e.Plato
}

func main() {
	err := fmt.Errorf("mesa 4: %w", &Agotado{"croquetas", 3, 5})
	var ag *Agotado
	if errors.As(err, &ag) {
		fmt.Println("faltan", ag.Pide-ag.Quedan, ag.Plato)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-6.json","config":{"etiqueta":"errors.As","idea":"ag empieza en nil. ¿A qué apunta después?","titulo":"Lo que pone la nota"}}
```

`errors.Is` pregunta si dentro está **un error concreto**. `errors.As` pregunta si dentro hay **un error de un tipo**, y si lo hay, lo deja en la variable que se le pasa (por eso recibe `&ag`, su dirección: capítulo 9). Aquí `ag` pasa a apuntar a la ficha de dentro, y escribe `faltan 2 croquetas`.

Es el `switch` de tipos del capítulo 11, pero buscando también dentro de los envoltorios.

### 7 · Cuando no se puede seguir

Un error es para lo que **puede pasar**: un plato que no está, un número mal escrito. Un **pánico** es para lo que no debería pasar nunca, como leer la casilla 5 de un slice de dos. Aun así, se puede parar un pánico antes de que pare el programa:

```go
package main

import "fmt"

func cobrar(mesas []int, i int) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("no se pudo cobrar: %v", r)
		}
	}()
	return mesas[i] * 2, nil
}

func main() {
	fmt.Println(cobrar([]int{10, 20}, 5))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-7.json","config":{"etiqueta":"recover","idea":"El pánico no llega a main: lo para la función del defer.","titulo":"La caja que no se cae"}}
```

`mesas[5]` entra en pánico. Antes de pararse, `cobrar` hace lo que tenía pendiente (capítulo 5): la función del `defer`. Dentro, `recover()` detiene el pánico y devuelve lo que lo causó. La función lo convierte en un error y lo guarda en `err`, el resultado con nombre de `cobrar`. Escribe `0 no se pudo cobrar: runtime error: index out of range [5] with length 2`.

Hay que usarlo poco. En Go, lo normal es devolver errores; `recover` queda para casos como un servidor, que no debe caerse entero porque falle una sola petición.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Algo sale mal | se devuelve un `error` | se lanza una excepción | se devuelve un `Result` |
| Si nadie lo mira | se pierde sin avisar | sube sola y, si nadie la recoge, para el programa | el compilador avisa |
| Pasarlo hacia arriba | a mano: `return 0, err` | sola | con `?` |
| Añadir contexto | `fmt.Errorf("…: %w", err)` | `raise … from e` | `map_err`, o con bibliotecas |
| Lo que no debería pasar | `panic` | una excepción más | `panic!` |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. En Go, `strconv.Atoi("4z")` escrito solo, sin recoger nada, compila; en Rust, un `Result` sin usar da el aviso `unused Result that must be used`.
:::

## Conexiones

- **Historia.** El 4 de junio de 1996, el primer Ariane 5 se rompió en el aire en su primer vuelo, unos 40 segundos después de encender el motor. Según [el informe de la comisión](https://csapp.cs.cmu.edu/2e/docs/ariane5rep.html), presidida por el matemático Jacques-Louis Lions, el ordenador de navegación convirtió un número de 64 bits a un entero de 16, y no cabía: el capítulo 3. Esa conversión no estaba protegida; el error no lo atendió nadie, y el ordenador se apagó, como mandaba su especificación. El de reserva se había apagado una fracción de segundo antes, por lo mismo. Después, el ordenador principal leyó como datos de vuelo lo que eran mensajes de diagnóstico.
- **Historia, otra vez.** En 2015, Rob Pike escribió [«Errors are values»](https://go.dev/blog/errors-are-values): como los errores son valores, se puede programar con ellos, y no solo comprobar si son `nil`.
- **Matemáticas.** La raíz cuadrada no está definida para los negativos: es una **función parcial**. Devolver un valor y un error la convierte en total: para cada entrada hay una respuesta, aunque a veces la respuesta sea «no se puede».

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/option","texto":"Option y Result: el paquete que puede venir vacío o con la nota del motivo, y el ?."},
{"libro":"python","ruta":"/capitulos/excepciones","texto":"Excepciones que suben solas hasta que alguien las recoge con try."}
]}
```

## La grieta

En el apartado 7, la función del `defer` no tiene nombre, está escrita dentro de `cobrar` y cambia `err`, que es una variable de `cobrar`. ¿Cómo puede una función ver y cambiar las variables de la función que la contiene, incluso después de que esta haya acabado su trabajo? Y si se guarda una función así para usarla más tarde, ¿qué se lleva consigo?

## Ejercicios

1. **La mitad.** Escribe `func mitad(n int) (int, error)` que devuelva un error si `n` es impar. Pruébala con 8 y con 7.

2. **Predice.** ¿Qué escribe?

   ```text
   n, err := strconv.Atoi("12")
   fmt.Println(n, err)
   ```

3. **Predice.** ¿Qué escribe? ¿Por qué hace falta `var ErrNoHay = errors.New(…)` fuera de las funciones?

   ```text
   fmt.Println(errors.New("pulpo") == errors.New("pulpo"))
   ```

4. **Arréglalo.** Esta función se traga el error: con `"tres"` suma 0 sin decir nada. Cámbiala para que devuelva también un `error`.

   ```text
   func suma(a, b string) int {
       x, _ := strconv.Atoi(a)
       y, _ := strconv.Atoi(b)
       return x + y
   }
   ```

5. **`%w` o `%v`.** Con el `ErrNoHay` del apartado 4, ¿qué escribe cada línea?

   ```text
   e1 := fmt.Errorf("mesa 2: %w", ErrNoHay)
   e2 := fmt.Errorf("mesa 2: %v", ErrNoHay)
   fmt.Println(errors.Is(e1, ErrNoHay), errors.Is(e2, ErrNoHay))
   ```

6. **Tu error.** Escribe `type Cerrado struct { Hora int }` con un método `Error` que diga `cerrado desde las 23`, y una función `abrir(hora int) error` que lo devuelva si la hora es 23 o más.

::::{div}
:class: afondo
7. **Dos envoltorios.** ¿Encuentra `errors.As` el `*Agotado`? ¿Qué escribe?

   ```text
   e1 := fmt.Errorf("mesa 4: %w", &Agotado{"croquetas", 3, 5})
   e2 := fmt.Errorf("sábado: %w", e1)
   var ag *Agotado
   fmt.Println(errors.As(e2, &ag), e2)
   ```

8. **Sin pánico.** Con el `cobrar` del apartado 7, ¿qué escribe `fmt.Println(cobrar([]int{10, 20}, 1))`? ¿Hace algo la función del `defer`?
::::

## Solucionario

1. Con 8 da `4 <nil>`; con 7, `0 7 es impar`.

   ```text
   func mitad(n int) (int, error) {
       if n%2 != 0 {
           return 0, fmt.Errorf("%d es impar", n)
       }
       return n / 2, nil
   }
   ```

2. `12 <nil>`. No hay error: `err` vale `nil`, y `Println` lo escribe así.
3. `false`. Cada `errors.New` hace una nota nueva, en otro sitio, aunque diga lo mismo. Para poder reconocer un error hay que hacerlo una sola vez, con nombre, y comparar con ese.
4. Por ejemplo:

   ```text
   func suma(a, b string) (int, error) {
       x, err := strconv.Atoi(a)
       if err != nil {
           return 0, err
       }
       y, err := strconv.Atoi(b)
       if err != nil {
           return 0, err
       }
       return x + y, nil
   }
   ```

   Con `"2"` y `"tres"` devuelve `0` y `strconv.Atoi: parsing "tres": invalid syntax`.

5. `true false`. Con `%v` solo se copia el texto, y el error de dentro se pierde.
6. Por ejemplo:

   ```text
   type Cerrado struct {
       Hora int
   }

   func (c Cerrado) Error() string {
       return "cerrado desde las " + strconv.Itoa(c.Hora)
   }

   func abrir(hora int) error {
       if hora >= 23 {
           return Cerrado{23}
       }
       return nil
   }
   ```

   `fmt.Println(abrir(20), abrir(23))` escribe `<nil> cerrado desde las 23`.

::::{div}
:class: afondo
7. Sí: `errors.As` abre todos los envoltorios. Escribe `true sábado: mesa 4: solo quedan 3 de croquetas`.
8. `40 <nil>`. No hay pánico: la función del `defer` se ejecuta igual al acabar `cobrar`, pero `recover()` devuelve `nil` y no entra en el `if`.
::::
