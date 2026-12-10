---
title: Mapas
subtitle: Ir directo por el nombre
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Punto de partida

Al cerrar, alguien repasa las comandas del día para saber cuánto se ha pedido cada plato. No hace una lista y la recorre entera cada vez. Tiene una libreta con **una línea por plato**: llega «bravas», va directo a la línea de las bravas y suma una raya. Si el plato aún no tenía línea, la abre.

Lo mismo hace el guardarropa de un restaurante. No miran todas las perchas buscando tu abrigo: con tu ticket van **directo** a la tuya.

## La pregunta

¿Cómo se guardan valores para encontrarlos por su nombre, sin recorrer nada?

## La idea

Con un **mapa**: una tabla que guarda parejas **clave → valor**. Se pide un valor por su clave, `pedidos["bravas"]`, y Go va directo a él.

- `map[string]int` es un mapa con claves `string` y valores `int`.
- Una clave no se repite. Si vuelves a guardar con la misma, se cambia el valor.
- Si pides una clave que no está, te da el **valor cero** del tipo de los valores, sin quejarse.

Por dentro, Go convierte la clave en un número, su *hash*, y ese número le dice dónde buscar. Es el ticket del guardarropa.

## Construcción

### 1 · Contar platos

```go
package main

import "fmt"

func main() {
	comandas := []string{"bravas", "croquetas", "bravas", "sopa", "bravas"}
	pedidos := map[string]int{}
	for _, c := range comandas {
		pedidos[c]++
	}
	fmt.Println(pedidos)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-1.json","config":{"etiqueta":"map","idea":"Mira la tabla de pedidos: cuándo aparece una clave nueva y cuándo solo cambia su valor.","titulo":"La libreta de los pedidos"}}
```

`map[string]int{}` crea un mapa vacío. Y `pedidos[c]++` hace todo el trabajo: si el plato aún no está, su valor es 0, y le suma 1. Es el valor cero del capítulo 2, otra vez trabajando a favor.

Al escribir un mapa entero, `fmt.Println` ordena las claves. En la tabla del visualizador también salen ordenadas, para leerlas mejor. Pero dentro del mapa no hay orden: lo verás en el apartado 6.

### 2 · ¿Está o no está?

:::{tip} Predice
Si `pedidos["tortilla"]` da 0, ¿es que no se ha pedido ninguna, o que no está en la carta?
:::

```go
package main

import "fmt"

func main() {
	pedidos := map[string]int{"bravas": 3, "sopa": 0}
	n := pedidos["tortilla"]
	t, hayTortilla := pedidos["tortilla"]
	s, haySopa := pedidos["sopa"]
	fmt.Println(n, t, hayTortilla, s, haySopa)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-2.json","config":{"etiqueta":"v, ok","idea":"La sopa vale 0 y la tortilla también. ¿Cómo se distinguen?","titulo":"Cero sopas o ninguna sopa"}}
```

Con una sola variable no se puede saber: la sopa está y vale 0, y la tortilla no está y también da 0. Por eso se pregunta con **dos** variables, `v, ok := m[k]`. La segunda es un `bool` que dice si la clave estaba.

Se llama `ok` casi siempre, y se lee así: «dame el valor y dime si estaba».

### 3 · Cambiar, borrar y contar

```go
package main

import "fmt"

func main() {
	carta := map[string]int{"bravas": 6, "sopa": 5, "flan": 4}
	carta["sopa"] = 6
	delete(carta, "flan")
	fmt.Println(len(carta), carta)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-3.json","config":{"etiqueta":"delete","idea":"Los precios, en euros. Mira la tabla después de cada línea.","titulo":"Cambiar la carta"}}
```

Guardar con una clave que ya está cambia su valor. `delete` quita la clave y su valor, y si la clave no estaba, no pasa nada. `len` cuenta las claves.

### 4 · Un mapa sin tabla

:::{tip} Predice
¿En qué línea se rompe?
:::

```go
package main

import "fmt"

func main() {
	var precios map[string]int
	fmt.Println(precios["bravas"], len(precios))
	precios["bravas"] = 6
	fmt.Println(precios)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-4.json","config":{"etiqueta":"nil","idea":"precios ocupa 8 bytes, y están a cero: todavía no apunta a ninguna tabla.","titulo":"La libreta que no existe"}}
```

Una variable de mapa son 8 bytes: la dirección de su tabla. Con `var`, esa dirección es cero, `nil`: no hay tabla. Leer se puede, y da el valor cero; pero al escribir no hay dónde, y Go entra en pánico: `assignment to entry in nil map`.

Por eso los mapas se crean con `map[string]int{}` o con `make(map[string]int)`.

### 5 · Se pasa la tabla

:::{tip} Predice
Recuerda los slices del capítulo 6. ¿Subirán los precios de `main`?
:::

```go
package main

import "fmt"

func subir(precios map[string]int) {
	for plato := range precios {
		precios[plato]++
	}
}

func main() {
	precios := map[string]int{"bravas": 6, "sopa": 5}
	subir(precios)
	fmt.Println(precios)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-5.json","config":{"etiqueta":"función","idea":"Las dos variables precios apuntan a la misma tabla. Compara sus bytes.","titulo":"Un euro más"}}
```

Sí. `subir` recibe una copia de la variable, pero esa copia es la dirección de la tabla, y la tabla es la misma. Como con los slices, se copia lo que señala, no lo señalado.

### 6 · Sin orden

Recorrer un mapa con `for … range` da todas sus parejas, pero **en un orden cualquiera**, y Go lo cambia a propósito en cada recorrido. Así nadie escribe un programa que dependa de un orden que no está prometido.

Si hace falta un orden, se ordenan las claves y se recorren ellas:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	pedidos := map[string]int{"sopa": 1, "bravas": 3, "croquetas": 2}
	for _, plato := range slices.Sorted(maps.Keys(pedidos)) {
		fmt.Println(plato, pedidos[plato])
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-6.json","config":{"etiqueta":"orden","idea":"maps.Keys da las claves; slices.Sorted las pone en orden alfabético.","titulo":"La carta, por orden"}}
```

`maps.Keys` da las claves, en un orden cualquiera, y `slices.Sorted` las devuelve en un slice ordenado. Ese slice sí se recorre siempre igual.

El visualizador, para enseñarte siempre lo mismo, ejecuta los programas con un azar fijo. En tu ordenador, el orden de un `range` sobre un mapa cambiará de una ejecución a otra: el ejercicio 8 lo comprueba.

::::{div}
:class: afondo
### 7 · Por dentro

**No todo sirve de clave.** La clave tiene que poder compararse con `==`: números, textos, booleanos, arrays… Un slice no:

```go
package main

import "fmt"

func main() {
	precios := map[[]string]int{}
	fmt.Println(precios)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-7.json","config":{"etiqueta":"no compila","idea":"Un slice puede cambiar después de guardarlo. ¿Dónde estaría entonces?","titulo":"Una clave que no vale","traduce":{"invalid map key type []string":"un `[]string` no puede ser clave de un mapa"}}}
```

**La tabla.** Desde Go 1.24 los mapas son **tablas Swiss**. Las parejas se guardan en grupos de 8 huecos, y cada grupo lleva 8 bytes de control con unos pocos bits del *hash* de cada clave. Para buscar, Go mira primero esos bytes, los 8 a la vez, y solo compara la clave entera donde coinciden. Cuando la tabla se llena hasta 7 de cada 8 huecos, crece. Está en el paquete `internal/runtime/maps` del código de Go.

**Con varias tareas a la vez**, un mapa no se puede escribir desde dos goroutines sin cuidado: Go puede parar el programa con `fatal error: concurrent map writes`. Es el capítulo 18.
::::

:::{admonition} La misma idea en tres lenguajes
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Crear | `map[string]int{}` | `{}` | `HashMap::new()` |
| Sumar uno | `m[k]++` | `m[k] = m.get(k, 0) + 1` | `*m.entry(k).or_insert(0) += 1` |
| Leer una clave que no está | el valor cero | `KeyError` | `m.get(k)` da `None` |
| ¿Está? | `v, ok := m[k]` | `k in m` | `m.contains_key(k)` |
| Orden al recorrer | al azar | el de llegada | al azar |

Comprobado con Go 1.27, Python 3.13 y Rust 1.97. Desde Python 3.7, un diccionario recuerda en qué orden llegaron las claves.
:::

## Conexiones

- **Matemáticas.** Un mapa es una **función** de un conjunto finito, el de sus claves, en el de los valores. Y lo de que dos claves caigan en el mismo sitio de la tabla pasa antes de lo que parece: es la **paradoja del cumpleaños**, que dice que con 23 personas ya es más probable que no que dos cumplan el mismo día. Por eso toda tabla *hash* está pensada para que haya choques.
- **Historia.** En enero de 1953, Hans Peter Luhn, de IBM, propuso en un informe interno repartir la información en **cubos** para encontrarla deprisa: es el origen de las tablas *hash*. Lo cuenta [IEEE Spectrum](https://spectrum.ieee.org/hans-peter-luhn-and-the-birth-of-the-hashing-algorithm). Antes de los ordenadores, Luhn había trabajado en la industria textil.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/capitulos/hash","texto":"La tabla hash construida a mano: la función, los cubos y los choques."},
{"libro":"rust","ruta":"/capitulos/colecciones","texto":"HashMap, que también usa una tabla Swiss por dentro."},
{"libro":"python","ruta":"/capitulos/diccionarios","texto":"Diccionarios que recuerdan el orden en que llegaron las claves."}
]}
```

## La grieta

Cada plato tiene nombre, precio, alérgenos y si es del menú del día. Puedes hacer un mapa para cada cosa: `precio["bravas"]`, `alergenos["bravas"]`… Pero el día que cambies el nombre de un plato tendrás que cambiarlo en cuatro sitios. ¿No se podría guardar **todo lo de un plato junto**, en una sola ficha?

Antes, una pregunta que llevas arrastrando desde el capítulo 5: ¿cómo cambia una función una variable de quien la llama, si solo recibe copias? Los slices y los mapas lo hacen porque llevan dentro una **dirección**. Ese es el siguiente capítulo.

## Ejercicios

1. **Letras.** Cuenta cuántas veces aparece cada letra en `"patatas"`, con un `map[rune]int`. ¿Cuántas a y cuántas t? ¿Cuántas claves tiene?

2. **Predice.** ¿Qué escribe?

   ```text
   stock := map[string]int{"pan": 3}
   stock["pan"]--
   stock["vino"]--
   fmt.Println(stock, len(stock))
   ```

3. **Al revés.** A partir de `precio := map[string]int{"bravas": 6, "sopa": 5}`, construye otro mapa que vaya del precio al plato.

4. **El más pedido.** Con `pedidos := map[string]int{"bravas": 3, "sopa": 1, "croquetas": 2}`, encuentra el plato más pedido recorriendo el mapa.

5. **Palabras.** Cuenta las palabras de `"una de bravas y una de croquetas"` con `strings.Fields` y un mapa.

6. **La carta en orden.** Escribe los platos de `precio` con su precio, en orden alfabético.

::::{div}
:class: afondo
7. **Un conjunto.** Go no tiene un tipo «conjunto». ¿Cómo guardarías los platos distintos de `[]string{"sopa", "flan", "sopa"}` con un mapa? ¿Cuántos hay?

8. **El azar, comprobado.** Recorre 1000 veces el mapa `pedidos` del ejercicio 4 y apunta, en otro mapa, qué plato sale el primero cada vez. ¿Cuántos platos distintos llegan a salir los primeros?
::::

## Solucionario

1. 3 a, 2 t y 4 claves (p, a, t, s):

   ```text
   letras := map[rune]int{}
   for _, r := range "patatas" {
       letras[r]++
   }
   fmt.Println(letras['a'], letras['t'], len(letras))
   ```

2. `map[pan:2 vino:-1] 2`. El vino no estaba: su valor cero, 0, menos uno, da −1. Ojo: `--` sobre una clave que no está la crea.
3. Se recorre y se guarda al revés:

   ```text
   plato := map[int]string{}
   for p, e := range precio {
       plato[e] = p
   }
   ```

   Queda `map[5:sopa 6:bravas]`. Si dos platos costaran lo mismo, uno taparía al otro.

4. Se guarda el mejor hasta ahora:

   ```text
   mejor, veces := "", 0
   for p, n := range pedidos {
       if n > veces {
           mejor, veces = p, n
       }
   }
   ```

   Da `bravas 3`.

5. `map[bravas:1 croquetas:1 de:2 una:2 y:1]`:

   ```text
   cuenta := map[string]int{}
   for _, w := range strings.Fields("una de bravas y una de croquetas") {
       cuenta[w]++
   }
   ```

6. Como en el apartado 6:

   ```text
   for _, p := range slices.Sorted(maps.Keys(precio)) {
       fmt.Println(p, precio[p])
   }
   ```

   Escribe `bravas 6` y `sopa 5`.

::::{div}
:class: afondo
7. Con un `map[string]bool`, poniendo `true` a cada plato: las claves repetidas se pisan. Hay 2.

   ```text
   vistos := map[string]bool{}
   for _, w := range []string{"sopa", "flan", "sopa"} {
       vistos[w] = true
   }
   fmt.Println(len(vistos))
   ```

8. Los tres. Cada recorrido empieza por un sitio al azar:

   ```text
   primero := map[string]int{}
   for range 1000 {
       for p := range pedidos {
           primero[p]++
           break
       }
   }
   fmt.Println(len(primero))
   ```
::::
