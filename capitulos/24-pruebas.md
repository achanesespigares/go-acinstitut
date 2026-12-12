---
title: 'Pruebas: go test'
subtitle: la cata, con su ficha
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Cada plato de la carta tiene su **ficha**: la croqueta pesa 30 gramos, sale dorada y a 70 grados por dentro. Mientras nadie toca la receta, basta con fiarse. Pero el día que se cambia el aceite, o la harina, o el cocinero, la jefa de cocina hace **la cata**: prepara cada plato, lo pesa, le mete el termómetro y lo compara con su ficha. Lo que no cuadra lo apunta, y sigue con el siguiente plato. Si un plato sale crudo, no tiene sentido seguir pesándolo: lo aparta y pasa al otro.

La cata no la hace porque desconfíe de nadie, sino porque es la única manera de saber, después de un cambio, que todo sigue como estaba. Y no la hace de memoria: la ficha dice qué tiene que salir.

## La pregunta

Hasta aquí, para saber si un programa funcionaba, había que ejecutarlo y mirar lo que escribía. ¿Cómo se escribe una prueba que lo compruebe sola, que diga exactamente qué ha fallado, y que se pueda repetir con una orden cada vez que algo cambia?

## La idea

| | En la cocina | En Go |
|---|---|---|
| **la ficha** | lo que tiene que salir | una función `TestX(t *testing.T)`, en un archivo que acaba en `_test.go` |
| **la cata** | probar todos los platos, uno detrás de otro | `go test` |
| **apuntar y seguir** | «sale a 65 grados», y al siguiente punto | `t.Errorf`: la prueba falla, pero sigue |
| **apartar el plato** | si sale crudo, no se sigue | `t.Fatalf`: la prueba falla y se corta ahí |
| **la ficha con muchas filas** | la misma comprobación, para cada tamaño | una tabla de casos, y `t.Run` para cada fila |
| **lo que no se cata** | los platos que nadie mira | lo que la **cobertura** dice que ninguna prueba ha ejecutado |

Una prueba es un programa que hace una pregunta **de la que ya sabes la respuesta**: «¿cuánto da `Propina(80)`?». Si la respuesta no es la que esperabas, la prueba lo dice.

Desde este capítulo, el visualizador entiende los archivos de pruebas: los ejecuta con `go test -v`, como lo harías tú, y enseña cómo el paquete `testing` llama a cada prueba.

## Construcción

### 1 · La primera prueba

:::{tip} Predice
Este archivo no tiene `main`. ¿Quién llama a `TestPropina`? ¿Qué escribe `go test -v`?
:::

```go
package main

import "testing"

func Propina(cuenta int) int {
	return cuenta / 10
}

func TestPropina(t *testing.T) {
	got := Propina(80)
	if got != 8 {
		t.Errorf("Propina(80) = %d; quiero 8", got)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/24-pruebas-1.json", "config": {"etiqueta": "go test", "idea": "Una función que pregunta, y testing que la llama.", "titulo": "La primera cata"}}
```

Lo llama el paquete **`testing`**. `go test` busca en los archivos que acaban en `_test.go` las funciones que empiezan por `Test` y reciben un `*testing.T`, las compila junto al paquete en un ejecutable aparte, con un `main` que escribe Go por ti, y lo pone en marcha. Ese `main` llama a cada prueba, **cada una en su propia goroutine** (el carril del visualizador se llama como la prueba).

La prueba hace lo de siempre: llama a `Propina(80)`, guarda lo que da en `got` y lo compara con lo que tiene que dar. Como da 8, no llama a nadie, y acaba. `testing` escribe `--- PASS: TestPropina` y, como todo ha ido bien, `PASS`. La última línea la añade `go test`: el paquete, y lo que ha tardado.

El nombre `got` («lo que tengo») es costumbre en Go, igual que el mensaje `Propina(80) = …; quiero 8`: qué se ha llamado, qué ha dado y qué se esperaba. Cuando una prueba falla dentro de un año, ese mensaje es todo lo que tendrás.

Los archivos `_test.go` no entran en el programa normal: `go build` no los mira. Y como esta prueba está en el mismo paquete que `Propina`, podría usar también lo que empieza con minúscula.

### 2 · Cuando falla

:::{tip} Predice
`Propina` divide entre 10, y la prueba comprueba tres cuentas. ¿Cuál falla? ¿Se comprueba la tercera, después de un fallo?
:::

```go
package main

import "testing"

func Propina(cuenta int) int {
	return cuenta / 10
}

func TestPropina(t *testing.T) {
	got := Propina(80)
	if got != 8 {
		t.Errorf("Propina(80) = %d; quiero 8", got)
	}
	got = Propina(95)
	if got != 10 {
		t.Errorf("Propina(95) = %d; quiero 10", got)
	}
	got = Propina(0)
	if got != 0 {
		t.Errorf("Propina(0) = %d; quiero 0", got)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/24-pruebas-2.json", "config": {"etiqueta": "t.Errorf", "idea": "Un fallo apuntado, y la prueba que sigue.", "titulo": "Apuntar y seguir"}}
```

Falla la de 95: `95 / 10` da 9 (la división entera tira los decimales, capítulo 3), y la propina de 9,50 € tendría que redondear a 10. En el paso 10, `t.Errorf` apunta en `t` que la prueba ha fallado y escribe el mensaje, con el archivo y la línea. Pero **no la para**: la prueba sigue, y comprueba también la cuenta de 0, que va bien.

Al acabar, `testing` escribe `--- FAIL: TestPropina` y `FAIL`, y `go test` acaba con el código 1. Eso es lo que miran los sistemas que ejecutan las pruebas solos, cada vez que alguien sube un cambio: 0, todo bien; otra cosa, algo se ha roto.

`t.Errorf` es `t.Logf` (escribir) más `t.Fail` (apuntar el fallo). Por eso se usa cuando lo que queda de la prueba sigue teniendo sentido: así, de una vez, ves **todos** los fallos, y no solo el primero.

La propina se arregla redondeando: `(cuenta + 5) / 10`. Es lo que usan los apartados siguientes.

### 3 · Una tabla de casos

:::{tip} Predice
Los casos van en una tabla, y cada uno se prueba con `t.Run`. ¿Cuántas goroutines llega a haber a la vez? ¿Cómo se llama cada subprueba?
:::

```go
package main

import "testing"

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func TestPropina(t *testing.T) {
	casos := []struct {
		nombre string
		cuenta int
		quiero int
	}{
		{"redonda", 80, 8},
		{"con picos", 95, 10},
		{"cero", 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := Propina(c.cuenta)
			if got != c.quiero {
				t.Errorf("Propina(%d) = %d; quiero %d", c.cuenta, got, c.quiero)
			}
		})
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/24-pruebas-3.json", "config": {"etiqueta": "t.Run", "idea": "Una fila de la ficha, una subprueba.", "titulo": "La ficha con filas"}}
```

Hasta dos a la vez. `t.Run` pone en marcha cada fila como una **subprueba**, en una goroutine para ella sola y con su propio `t`, y `TestPropina` **espera** a que acabe antes de pasar a la siguiente fila (en su carril: «espera a su subprueba»). Si una fila falla, falla esa subprueba, y su prueba madre con ella; las demás filas siguen.

Cada subprueba se llama como su prueba, una barra y el nombre de la fila: `TestPropina/redonda`, `TestPropina/con_picos` (los espacios pasan a `_`). Con ese nombre se puede ejecutar solo una:

```text
$ go test -count=1 -v -run TestPropina/con_picos
=== RUN   TestPropina
=== RUN   TestPropina/con_picos
--- PASS: TestPropina (0.00s)
    --- PASS: TestPropina/con_picos (0.00s)
PASS
ok  	cocina	…
```

(`-run` recibe una expresión regular, una por cada nivel separado por `/`: `TestPropina/c` elige las dos filas que tienen una `c`, ejercicio 3.)

La **tabla de casos** es la forma más corriente de probar en Go: un slice de `struct` sin nombre, con lo que se da y lo que se espera, y un `for` que los recorre. Añadir un caso es añadir una línea. Y el `c` de cada vuelta es distinto en cada vuelta (desde Go 1.22, capítulo 13), así que cada subprueba ve su fila.

### 4 · Cortar o seguir

:::{tip} Predice
`Mesa("4z")` devuelve un error. La prueba llama a `t.Fatalf` y, debajo, todavía compara `n`. ¿Se llega a comparar? ¿Y el `defer` del principio, se hace?
:::

```go
package main

import (
	"strconv"
	"testing"
)

func Mesa(s string) (int, error) {
	return strconv.Atoi(s)
}

func TestMesa(t *testing.T) {
	defer func() {
		t.Log("recojo la mesa")
	}()
	n, err := Mesa("4z")
	if err != nil {
		t.Fatalf("Mesa(%q): %v", "4z", err)
	}
	if n != 4 {
		t.Errorf("Mesa(%q) = %d; quiero 4", "4z", n)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo": "datos/trazas/24-pruebas-4.json", "config": {"etiqueta": "t.Fatalf", "idea": "Un fallo que corta la prueba, y el defer que se hace igual.", "titulo": "Apartar el plato"}}
```

No se llega a comparar `n`. `t.Fatalf` apunta el fallo, escribe el mensaje y **corta la prueba**: llama a `runtime.Goexit`, que acaba la goroutine de la prueba ahí mismo (paso 7). Pero no es un pánico ni un `return` a medias: antes de irse, la goroutine hace sus `defer`, y por eso se escribe `recojo la mesa` después del fallo. Luego `testing` sigue con la siguiente prueba, si la hay.

Comparar `n` después del error no tendría sentido: con un error, `n` vale 0, y el segundo fallo solo despistaría. La regla práctica: **`Fatalf` cuando lo que viene después depende de esto** (no se ha podido abrir el fichero, no se ha podido leer), y `Errorf` en lo demás.

Una advertencia de la documentación de `testing`: `t.Fatalf` (y `t.FailNow`, que hace lo mismo sin mensaje) se llama desde la goroutine de la prueba, nunca desde otra que la prueba haya lanzado. `runtime.Goexit` acaba la goroutine **desde la que se llama**: desde otra, acabaría esa, y la prueba seguiría como si nada.

Para recoger lo que deja una prueba hay también `t.Cleanup(f)`: apunta `f` para cuando acabe la prueba, después de sus `defer` (ejercicio 8).

### 5 · Lo que sabe hacer `go test`

:::{tip} Predice
Sin `-v`, ¿qué escribe `go test` si todo va bien? ¿Y si lo ejecutas dos veces seguidas?
:::

Con el código en `propina.go` y las pruebas en `propina_test.go`, dentro de un módulo `cocina` (todo esto está en `comprobaciones/24-pruebas-a`):

**Sin `-v`**, si todo va bien, apenas dice nada. En la carpeta del paquete, `go test` a secas:

```text
$ go test
PASS
ok  	cocina	…
```

Con una lista de paquetes (`./...` son todos los del módulo), solo la línea del paquete. Y si nada ha cambiado, la segunda vez no ejecuta nada: `go test` **guarda el resultado** y lo repite, con `(cached)` en lugar del tiempo:

```text
$ go test ./...
ok  	cocina	…
$ go test ./...
ok  	cocina	(cached)
```

(Solo con una lista de paquetes; `go test` a secas no guarda nada. Para obligarlo a ejecutar, `-count=1`.) Si falla, en cambio, escribe siempre lo que falló, con `-v` o sin él.

**La cobertura.** `-cover` cuenta qué parte del código han ejecutado las pruebas:

```text
$ go test -count=1 -cover
PASS
coverage: 40.0% of statements
ok  	cocina	…
```

Solo el 40 %: en `propina.go` hay también una función `Abrevia`, y ninguna prueba la llama (en el ejercicio 4 se llega al 100 %). Con `-coverprofile=c.out` y `go tool cover -html=c.out` se ve en colores, línea a línea, qué se ha ejecutado. Pero que una línea se haya ejecutado no quiere decir que esté bien: el 100 % no es una garantía, y el 40 % sí es un aviso.

**`go vet`, dentro.** Antes de ejecutar las pruebas, `go test` pasa una parte de `go vet` (capítulo 15): solo las comprobaciones que casi nunca se equivocan. Una prueba con `t.Errorf("Propina(80) = %d", "ocho")` ni se ejecuta:

```text
$ go test -count=1
# cocina
# [cocina]
./vet_test.go:6:26: (*testing.common).Errorf format %d has arg "ocho" of wrong type string
FAIL	cocina [build failed]
```

**Desde fuera.** Un archivo de pruebas puede declarar `package cocina_test`: entonces es otro paquete, que importa `cocina` y solo ve lo que empieza con mayúscula, como lo vería quien lo use (capítulo 23). Si intenta usar `redondea`, la función de ayuda sin exportar:

```text
# cocina_test [cocina.test]
./fuera_test.go:13:13: name redondea not exported by package cocina
FAIL	cocina [build failed]
```

**Las ayudas.** Si varias pruebas repiten la misma comprobación, se saca a una función, `comprueba(t, 94, 10)`. Pero entonces el mensaje del fallo señala la línea de dentro de `comprueba`, que es la misma para todos: `ayuda_test.go:7`. Con `t.Helper()` al principio de `comprueba`, señala la línea de la prueba que la llamó, que es la que importa: `ayuda_test.go:14`.

Y una carpeta llamada **`testdata`** es para lo que necesitan las pruebas (ficheros de ejemplo): `go` no la mira al compilar.

::::{div}
:class: afondo
### 6 · Ejemplos que se comprueban

:::{tip} Predice
Una función `ExamplePropina` escribe `Propina(95)`, y debajo lleva el comentario `// Output: 10`. ¿Es solo documentación?
:::

```go
func ExamplePropina() {
	fmt.Println(Propina(95))
	// Output: 10
}

func ExampleAbrevia() {
	fmt.Println(Abrevia("croquetas"))
	// Output: croq
}
```

No: `go test` la ejecuta, recoge lo que escribe y lo compara con el comentario, letra a letra. Si no coincide, falla, y dice qué salió y qué se esperaba:

```text
$ go test -count=1 -run Example -v
=== RUN   ExamplePropina
--- PASS: ExamplePropina (0.00s)
=== RUN   ExampleAbrevia
--- FAIL: ExampleAbrevia (0.00s)
got:
cro
want:
croq
FAIL
```

`Abrevia` deja tres **bytes**, no cuatro letras: el ejemplo estaba mal escrito, y `go test` lo ha cazado. Por eso los ejemplos de la documentación de Go no se quedan viejos: si el código cambia y el ejemplo ya no da lo que dice, la prueba falla. Y la documentación (`go doc`, `pkg.go.dev`) los enseña junto a la función que nombran, `Propina` en `ExamplePropina`.

Sin el comentario `// Output:`, el ejemplo se compila pero no se ejecuta. Con `// Unordered output:`, se compara sin mirar el orden de las líneas, para lo que sale de un mapa.
::::

::::{div}
:class: afondo
### 7 · Que busque la máquina: *fuzzing*

:::{tip} Predice
`Abrevia` corta un plato a sus tres primeros bytes. Las pruebas con `"croquetas"` y `"pan"` pasan. ¿Hay algún plato con el que falle?
:::

En lugar de escribir los casos uno a uno, se puede escribir una **propiedad**, algo que tiene que cumplirse con cualquier entrada, y dejar que Go se invente las entradas. Aquí: si el plato es UTF-8 válido, lo abreviado también tiene que serlo (capítulo 7).

```go
func FuzzAbrevia(f *testing.F) {
	f.Add("croquetas")
	f.Add("pan")
	f.Fuzz(func(t *testing.T, plato string) {
		if !utf8.ValidString(plato) {
			t.Skip()
		}
		if a := Abrevia(plato); !utf8.ValidString(a) {
			t.Errorf("Abrevia(%q) = %q, que no es UTF-8", plato, a)
		}
	})
}
```

Con `go test` normal, solo se prueban las entradas de `f.Add` (la «semilla»), y pasan. Con `go test -fuzz=FuzzAbrevia`, Go se pone a cambiar esas entradas a lo loco, quitando, poniendo y cambiando bytes, y se queda con las que hacen pasar el programa por sitios nuevos. Al escribir este capítulo, en una décima de segundo encontró esto:

```text
--- FAIL: FuzzAbrevia (0.09s)
    --- FAIL: FuzzAbrevia (0.00s)
        ticket_test.go:16: Abrevia("00ŋ") = "00\xc5", que no es UTF-8

    Failing input written to testdata/fuzz/FuzzAbrevia/22ebf1f77441e4ec
    To re-run:
    go test -run=FuzzAbrevia/22ebf1f77441e4ec
```

`ŋ` ocupa dos bytes, y el corte la parte por la mitad: media letra. (Usa el azar: a ti te saldrá otro texto, pero con lo mismo.) Lo bueno es que guarda la entrada en `testdata`, y desde ahí, un `go test` normal la prueba **siempre**, sin azar:

```text
$ go test -count=1 -run FuzzAbrevia
--- FAIL: FuzzAbrevia (0.00s)
    --- FAIL: FuzzAbrevia/22ebf1f77441e4ec (0.00s)
        fuzz_test.go:16: Abrevia("00ŋ") = "00\xc5", que no es UTF-8
FAIL
```

El arreglo es contar letras y no bytes: `[]rune(plato)` (ejercicio 5). El *fuzzing* llegó en Go 1.18, y Go fue el primer lenguaje grande que lo trajo dentro de su propia herramienta.

Pero no lo encuentra todo. Con `Propina` y la propiedad «nunca negativa», el mismo *fuzzing* estuvo 30 segundos, más de dos millones de pruebas, sin encontrar nada. Y hay cuentas con las que falla (ejercicio 7): están tan al borde que el azar no llega.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Una prueba | `func TestX(t *testing.T)` en un `_test.go` | un método `test_x` de una clase de `unittest.TestCase` | una función con `#[test]` |
| Comprobar | `if got != want { t.Errorf(…) }`: sin funciones de comparar | `self.assertEqual(got, want)` | `assert_eq!(got, want)` |
| Al fallar | `Errorf` sigue; `Fatalf` corta | `assertEqual` corta la prueba (dentro de `subTest`, solo ese caso) | `assert_eq!` corta la prueba: es un pánico |
| Varios casos | tabla y `t.Run` | `with self.subTest(…)` | un bucle, o un paquete de fuera |
| Ejemplos comprobados | `ExampleX` con `// Output:` | `doctest`, en la documentación | los ejemplos de `///`, que `cargo test` ejecuta |
| Entradas inventadas | `go test -fuzz`, dentro | Hypothesis, un paquete de fuera | `cargo fuzz`, una herramienta de fuera |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97.
:::

## Conexiones

- **Historia.** Las pruebas automáticas tal como las conocemos vienen de Smalltalk: Kent Beck describió su pequeño marco de pruebas en «Simple Smalltalk Testing» (*The Smalltalk Report*, octubre de 1994). Según cuenta Martin Fowler, la versión para Java, **JUnit**, nació en un vuelo de Zúrich a Atlanta, camino de la conferencia OOPSLA de 1997, programando Beck y Erich Gamma a la vez ([«Xunit»](https://martinfowler.com/bliki/Xunit.html)). Go no copió esa familia: no tiene `assert`, solo `if` y `t.Errorf`, para que una prueba sea código normal. Y el *fuzzing* llegó con Go 1.18, el 15 de marzo de 2022 ([«Go 1.18 is released!»](https://go.dev/blog/go1.18)).
- **Matemáticas.** Una prueba comprueba **un** caso: es un «existe». Lo que quieres saber es un «para todo»: para toda cuenta, la propina está bien. Ninguna cantidad de casos convierte lo uno en lo otro (por eso Dijkstra decía que las pruebas pueden enseñar que hay fallos, pero nunca que no los hay). Una propiedad, como la del *fuzzing*, se parece más al «para todo», pero se comprueba con una muestra.
- **Cuentas.** ¿Por qué el *fuzzing* encuentra media letra enseguida y no la cuenta que se desborda? Textos de tres bytes hay $2^{24}$, unos 16,8 millones: a las 70 000 pruebas por segundo que hizo en este ordenador, se recorrerían todos en 4 minutos. Cuentas `int` hay $2^{64}$: al mismo ritmo, más de 8 millones de años. Y solo las 5 más grandes fallan.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/pruebas","texto":"En Rust, cargo test, y Clippy, el lápiz rojo en el margen."},
{"libro":"python","ruta":"/capitulos/probar-y-depurar","texto":"En Python, probar y depurar: assert, unittest y las trazas de los errores."},
{"libro":"haskell","ruta":"/capitulos/quickcheck","texto":"En Haskell, QuickCheck: propiedades con entradas inventadas, el antepasado del fuzzing."},
{"libro":"c","ruta":"/capitulos/pruebas","texto":"En C no hay nada dentro del lenguaje: las pruebas se montan a mano."}
]}
```

## La grieta

Las pruebas dicen si el código hace **lo que debe**. Pero dos versiones pueden hacer lo mismo y tardar muy distinto: ¿cuál de las dos `Abrevia`, la de bytes o la de letras, es más rápida, y cuánto? Mirar el reloj una vez no sirve: cada ejecución tarda algo distinto. Para medir de verdad, `go test` tiene otra clase de función, las de **rendimiento**, `BenchmarkX` (capítulo 25).

## Ejercicios

1. **Predice.** Dos pruebas con las mismas dos comprobaciones, que fallan las dos: una con `t.Errorf` en las dos, y otra con `t.Fatalf` en la primera. ¿Cuántos mensajes escribe cada una?

2. **Escribe** `TestAbrevia` con una tabla de casos y `t.Run`: `"pan"` da `"pan"`, `"croquetas"` da `"cro"` y `"té"` da `"té"`. ¿Pasa? ¿Cómo se llaman las subpruebas?

3. **Predice.** Con las filas `redonda`, `con picos` y `cero`, ¿qué subpruebas ejecuta `go test -v -run TestPropina/c`?

4. **Cobertura.** Con las pruebas del ejercicio 2, más una de `Propina`, ¿qué cobertura da `go test -cover`?

5. **Escribe** una prueba que compruebe que `Abrevia("piña")` da `"piñ"`. ¿Pasa? Arregla `Abrevia` para que cuente letras.

6. **Escribe** un ejemplo, `ExampleAbrevia`, que enseñe `Abrevia("croquetas")` y `Abrevia("pan")`, con su `// Output:`.

::::{div}
:class: afondo
7. **Al borde.** El *fuzzing* no encontró ninguna cuenta con propina negativa. Piensa (capítulo 3): ¿con qué cuentas `(cuenta + 5) / 10` da negativo? Escribe una prueba que lo demuestre, con `math.MaxInt`.

8. **Predice.** ¿En qué orden se escriben las líneas?

   ```text
   func TestRecoger(t *testing.T) {
       t.Cleanup(func() { t.Log("1: friego") })
       defer func() { t.Log("2: apago el fuego") }()
       t.Cleanup(func() { t.Log("3: recojo la mesa") })
       t.Fatal("se ha quemado")
       t.Log("4: emplato")
   }
   ```
::::

## Solucionario

1. La de `t.Errorf` escribe los dos mensajes; la de `t.Fatalf`, solo el primero, porque la prueba se corta ahí:

   ```text
   --- FAIL: TestErrorf (0.00s)
       cocina_test.go:7: Propina(80) = 8; quiero 9
       cocina_test.go:10: Propina(95) = 10; quiero 11
   --- FAIL: TestFatalf (0.00s)
       cocina_test.go:16: Propina(80) = 8; quiero 9
   ```

2. Por ejemplo:

   ```text
   func TestAbrevia(t *testing.T) {
       casos := []struct{ plato, quiero string }{
           {"pan", "pan"},
           {"croquetas", "cro"},
           {"té", "té"},
       }
       for _, c := range casos {
           t.Run(c.plato, func(t *testing.T) {
               if got := Abrevia(c.plato); got != c.quiero {
                   t.Errorf("Abrevia(%q) = %q; quiero %q", c.plato, got, c.quiero)
               }
           })
       }
   }
   ```

   Pasa: `"té"` son tres bytes, y no se corta. Las subpruebas son `TestAbrevia/pan`, `TestAbrevia/croquetas` y `TestAbrevia/té`.

3. `TestPropina/con_picos` y `TestPropina/cero`: `c` se busca dentro del nombre, no al principio, y `redonda` no tiene ninguna.

4. `coverage: 100.0% of statements`: ahora se ejecutan las dos ramas de `Abrevia` y `Propina`.

5. No pasa: `Abrevia("piña") = "pi\xc3"; quiero "piñ"`. La `ñ` son dos bytes. Arreglada:

   ```text
   func Abrevia(plato string) string {
       letras := []rune(plato)
       if len(letras) <= 3 {
           return plato
       }
       return string(letras[:3])
   }
   ```

6. Por ejemplo:

   ```text
   func ExampleAbrevia() {
       fmt.Println(Abrevia("croquetas"))
       fmt.Println(Abrevia("pan"))
       // Output:
       // cro
       // pan
   }
   ```

7. Con las cinco más grandes, de `math.MaxInt - 4` a `math.MaxInt`: al sumar 5, el `int` se pasa del máximo y da la vuelta a los negativos (capítulo 3). `Propina(math.MaxInt)` da `-922337203685477580`. Una prueba con `math.MaxInt - 5`, `math.MaxInt - 4` y `math.MaxInt` falla con las dos últimas. Una forma de arreglarlo: `cuenta/10 + (cuenta%10+5)/10`, que nunca suma nada grande.

8. `se ha quemado`, `2: apago el fuego`, `3: recojo la mesa`, `1: friego`. `4: emplato` no sale: `t.Fatal` corta la prueba. Primero se hacen los `defer` de la goroutine, y después, cuando la prueba ya ha acabado, los `t.Cleanup`, del último apuntado al primero.
