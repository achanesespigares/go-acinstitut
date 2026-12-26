---
title: Mirar y ver · Go
subtitle: cómo piensa tu código
---

Un libro para aprender Go viendo cómo piensa cada programa: línea a línea, con la memoria a la vista y **con todo lo que hace a la vez puesto en fila, carril por carril**. Es parte de una colección, con los libros de Python, R, Julia, SageMath, Lean 4, MATLAB, SQL, C, Rust y Haskell, y está hecho con el mismo método. Cada idea parte de una situación cotidiana, se construye con código y se comprueba visualizando la ejecución.

Piensa en un restaurante un sábado por la noche. La cocina prepara tres platos mientras la sala toma nota en dos mesas, y alguien friega. Nadie espera a que otro acabe para empezar lo suyo. Y, sin embargo, los platos llegan a su mesa, porque hay un sitio en el que todos se encuentran: el pasaplatos.

Go se inventó para programar así. Un programa puede tener muchas tareas en marcha, que en Go se llaman **goroutines**, y se pasan cosas por un pasaplatos que se llama **canal**. Se escribe con muy poco: lanzar una tarea es poner delante la palabra `go`. Lo difícil es imaginarse qué está pasando, porque pasan varias cosas a la vez. En este libro se ve.

Todo el libro usa **Go 1.27**. No hace falta saber programar en otro lenguaje.

## Un libro, dos rutas

Como los programas del IB con su nivel medio y su nivel superior, este libro tiene **dos rutas** que conviven en las mismas páginas.

- La **ruta base** es la que sigue todo el mundo: la idea con un ejemplo hecho, el programa visualizado línea a línea y los ejercicios. Sirve para clase y para aprender solo.
- Los apartados **A fondo** llevan una cápsula negra. Cuentan qué hace Go por dentro y cómo se trabaja con él como profesional. Se pueden saltar sin perder el hilo.

Elige aquí tu ruta. La elección se recuerda en todo el libro, y puedes cambiarla cuando quieras desde cualquier capítulo.

```{anywidget} ./widgets/rutas.mjs
{}
```

## Lo que hay ahora

El libro está completo. Puedes leer [Cómo leer este libro](capitulos/00-como-leer.md) y los cinco capítulos de la primera parte: [Compilar y ejecutar](capitulos/01-compilar.md), [Variables y tipos](capitulos/02-variables.md), [Números y conversiones](capitulos/03-numeros.md), [Decidir y repetir](capitulos/04-decidir.md) y [Funciones](capitulos/05-funciones.md), y los cinco de la segunda: [Slices](capitulos/06-slices.md), [Textos](capitulos/07-textos.md), [Mapas](capitulos/08-mapas.md), [Punteros](capitulos/09-punteros.md) y [`struct` y métodos](capitulos/10-struct.md), y los cuatro de la tercera: [Interfaces](capitulos/11-interfaces.md), [Errores](capitulos/12-errores.md), [Closures e iteradores](capitulos/13-closures.md) y [Genéricos](capitulos/14-genericos.md), y los seis de la cuarta: [Goroutines](capitulos/15-goroutines.md), [Canales](capitulos/16-canales.md), [`select`](capitulos/17-select.md), [Compartir sin chocar](capitulos/18-carreras.md), [Cuando se atasca](capitulos/19-context.md) y [Patrones](capitulos/20-patrones.md). Y los cinco de la quinta: [El planificador](capitulos/21-planificador.md), [El recolector de basura](capitulos/22-recolector.md), [Paquetes y módulos](capitulos/23-paquetes.md), [Pruebas](capitulos/24-pruebas.md) y [Rendimiento: medir](capitulos/25-medir.md). Y los dos proyectos: [Contar palabras, con goroutines](capitulos/26-palabras.md) y [Un chat en directo](capitulos/27-chat.md). Y el [laboratorio](capitulos/laboratorio.md), para ver por dentro tus propios programas. El índice entero:

| Parte | Capítulos |
|---|---|
| I · Primeros pasos | Compilar y ejecutar: `go run` y `go build` · Variables y tipos: `:=` y el valor cero · Números y conversiones: cuando no caben · Decidir y repetir: un solo `for` · Funciones: varios resultados y `defer` |
| II · Los datos en la memoria | Slices: una ventana a un array · Textos: `string`, bytes y `rune` · Mapas · Punteros y adónde va cada dato · `struct` y métodos |
| III · Dar forma al programa | Interfaces: lo que sabe hacer · Errores: `if err != nil` · Closures e iteradores · Genéricos |
| IV · Varias cosas a la vez | Goroutines: lanzar y esperar · Canales: entregar en mano · `select`: esperar a varios · Compartir sin chocar: carreras y `Mutex` · Cuando se atasca: bloqueos y `context` · Patrones: repartir el trabajo |
| V · Por dentro y como profesional | El planificador · El recolector de basura · Paquetes y módulos · Pruebas: `go test` · Rendimiento: medir |
| Proyectos | Contar palabras, con goroutines · Un chat en directo |

:::{note} Cómo citar este libro
Chanes Espigares, A. (2026). *Mirar y ver · Go · cómo piensa tu código* (versión 0.1.0). AC Institut. [https://doi.org/10.5281/zenodo.25641612](https://zenodo.org/records/25641612)

Esa versión está guardada en Zenodo y no cambia. Para recomendar el libro, usa [https://doi.org/10.5281/zenodo.25641611](https://zenodo.org/records/25641611), que lleva siempre a la última.
:::

:::{note} Licencia
Texto, diagramas y diseño: [CC BY-NC-ND 4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.es) © Antonio Chanes Espigares. Además, los programas de ejemplo del libro pueden copiarse, modificarse y compartirse libremente para aprender o enseñar.
:::
