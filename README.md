# Mirar y ver · Go · cómo piensa tu código

[![DOI](https://zenodo.org/badge/github/1491334895.svg)](https://doi.org/10.5281/zenodo.25641611)

Libro interactivo para aprender Go viendo cómo piensa cada programa: línea a línea, con la memoria a la vista y cada goroutine en su carril. De Antonio Chanes Espigares, con la marca AC Institut. Se lee en **https://go.antonychanes.com**.

Es parte de la colección «Mirar y ver», con los libros de Python, R, Julia, SageMath, Lean 4, MATLAB, SQL, C, Rust y Haskell. Hecho con Jupyter Book 2 (MyST).

## Comprobado con Go de verdad

Cada visualizador lleva justo encima su programa, en un bloque ```` ```go ````. En cada push, GitHub instala **Go 1.27.5** (`.github/workflows/go.yml`):

1. `herramientas/extraer.py` saca los programas de los capítulos a `programas/`.
2. `herramientas/trazar.py` pone en marcha cada programa con `go run` y guarda lo que sale por la terminal. Si compila, lo traza con `herramientas/rastro`, un programa en Go que usa **Delve**: lo para en cada línea y copia qué hace cada goroutine, sus variables y lo que ha escrito. Para que la traza salga siempre igual, el reloj es simulado (`-tags=faketime`), el azar está fijado y hay un solo procesador. Todo queda en `datos/trazas/`.
3. `herramientas/comprobar.py` ejecuta las comprobaciones de cada capítulo (`comprobaciones/*.go`): cada dato que afirma el texto y no sale en un visualizador.
4. `herramientas/coincide.py` falla si algo no coincide con lo guardado.

## Trabajar con el libro

Requisitos: Node 18 o superior y, para las trazas, Go 1.27.5 y Python 3 (Linux x86-64; el libro se comprueba en Ubuntu 24.04).

```bash
npm ci                                 # instala MyST en la versión fijada
npx myst start                         # vista previa local
python3 herramientas/extraer.py        # programas de los capítulos
python3 herramientas/trazar.py         # trazas
python3 herramientas/comprobar.py      # comprobaciones
python3 herramientas/coincide.py       # ¿coincide con lo guardado?
```

Los enlaces entre libros («El mismo hilo en otros libros», `widgets/hilo.mjs`) se encienden solos cuando un libro se marca como publicado en `datos/coleccion.json`.

## Cómo citarlo

Chanes Espigares, A. (2026). *Mirar y ver · Go · cómo piensa tu código* (versión 0.1.0). AC Institut. <https://doi.org/10.5281/zenodo.25641612>

Ese DOI lleva siempre a la 0.1.0. Para recomendar el libro en general, usa <https://doi.org/10.5281/zenodo.25641611>, que lleva a la última versión.

## Licencia

Texto, diagramas y diseño: [CC BY-NC-ND 4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.es) © Antonio Chanes Espigares. Además, los programas de ejemplo del libro pueden copiarse, modificarse y compartirse libremente para aprender o enseñar.
