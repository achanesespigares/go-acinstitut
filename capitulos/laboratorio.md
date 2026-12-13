---
title: Laboratorio
subtitle: tu programa, con sus goroutines
---

Aquí escribes tus propios programas y los ves por dentro, como los de los capítulos: línea a línea, con cada goroutine en su carril. Hay tres sitios donde ejecutarlos, de más cómodo a más completo. Empieza por el primero.

## 1 · Desde esta página

Elige un ejemplo del libro o escribe el tuyo, y pulsa **Ejecutar**. No se instala nada.

```{anywidget} ../widgets/laboratorio.mjs
{"config":{"ejemplo":"15-goroutines-3"}}
```

El programa no se ejecuta en tu navegador. Viaja al [Go Playground](https://go.dev/play/), el Go en línea del propio proyecto Go, y allí lo compila y lo ejecuta el Go de verdad: hoy, **Go 1.27.5**, el mismo de este libro. La versión sale en la etiqueta del visualizador.

Pero antes de mandarlo, el laboratorio le pone un **aviso** delante de cada instrucción, en la misma línea, para que los números de línea no cambien. Cuando el programa llega a un aviso, el aviso le pregunta a Go por todas las goroutines: en qué estado está cada una (en marcha, lista o esperando, y a qué) y en qué línea va cada una de sus funciones. Lo apunta en lo que escribe el programa, y sigue. Al volver, el laboratorio separa esas fotos de lo que escribe tu programa, las pone en fila y las dibuja con el visualizador de los capítulos.

Dos cosas más, para que se vea como en el libro:

- El Playground tiene un **reloj de mentira**, el mismo del libro: un `time.Sleep(3 * time.Second)` no espera tres segundos, el reloj salta. Por eso los tiempos del visualizador salen exactos.
- El laboratorio le pide a Go **un solo fogón** (`runtime.GOMAXPROCS(1)`, capítulo 21): una goroutine en marcha cada vez, como en los capítulos. Si tu programa pregunta cuántos fogones hay, le dirá 1.

Lo que no tiene el laboratorio es la **memoria**: las variables, los bytes, la cámara del capítulo 22. Para mirar dentro de la memoria hace falta Delve, el depurador, y Delve solo puede ejecutar el programa en tu ordenador. Las trazas de los capítulos se hicieron así. Aquí ves las goroutines, las líneas, el reloj y lo que se escribe.

Para saber si el laboratorio cuenta lo mismo que el libro, se comprueba con todos los programas de los capítulos. Cada uno se ejecuta con los avisos, como aquí, y se compara con su traza de Delve. La cifra de hoy está debajo del visualizador. La salida, el final y el reloj tienen que salir siempre iguales. Los pasos, casi siempre. Cuando no, casi siempre es porque las goroutines se turnan en otro orden: en los capítulos 1 a 20, el libro reparte los turnos por orden de llegada, y el Go de verdad deja colarse a la última que llega, la de `runnext` del capítulo 21.

Los botones hacen lo mismo que en tu ordenador:

| Botón | En tu ordenador | Qué hace |
|---|---|---|
| **Ejecutar** | `go run programa.go` | Compila y ejecuta. Si no compila, recorres los errores, como en los capítulos. |
| **Formatear** | `gofmt -w programa.go` | Escribe el programa como lo escribe todo el mundo en Go, con tabuladores. |
| **Volver al ejemplo** | | Deshace tus cambios y deja el ejemplo como estaba. |

El Playground pone límites, para que nadie lo use mal y siempre haya sitio para todos. Tu programa tiene unos pocos segundos de verdad, poca memoria y ninguna conexión a internet. Y los avisos lo hacen más lento: si pasa de 3000 pasos, se dibujan los 3000 primeros, y la salida entera. Desde esta página, además, no puede leer lo que escribes con el teclado ni un archivo. Por eso no están en la lista los ejemplos que leen el *Quijote* (capítulo 26), el chat de verdad con su red (capítulo 27) ni las pruebas de `go test` (capítulo 24).

:::{note} Tu programa sale de tu ordenador
Para ejecutarlo, el laboratorio lo manda a los servidores del proyecto Go, que pueden guardarlo un tiempo en su caché. No escribas en él nada privado. El programa en el que trabajas se queda guardado en tu navegador, para la próxima vez.
:::

## 2 · En el Playground

Para trabajar allí con todo, usa el enlace que hay al lado de los botones, **Ábrelo en el Go Playground**. Guarda tu programa en el Playground y lo abre con su propio enlace, que puedes compartir.

Allí tienes también la versión de Go en desarrollo y la anterior, `go vet`, las pruebas (un programa con `func TestX` se ejecuta como `go test`) y varios archivos en un mismo programa. Y tu programa se ejecuta con todos los fogones, sin el `GOMAXPROCS(1)` del laboratorio. Lo que no tiene es el visualizador.

## 3 · En tu ordenador

Para trabajar como en el libro, con tus propios archivos, con `go test`, con `-race` y con el depurador, instala Go desde su página de descargas, [go.dev/dl](https://go.dev/dl/). Para tener la misma versión que el libro, elige la **1.27.5**.

- **Linux**: descarga el archivo `.tar.gz` y sigue las instrucciones de [go.dev/doc/install](https://go.dev/doc/install). Se descomprime en `/usr/local/go`, y hay que añadir `/usr/local/go/bin` al `PATH`.
- **macOS**: descarga el paquete `.pkg` y ábrelo.
- **Windows**: descarga el instalador `.msi` y ábrelo.

Comprueba que está escribiendo `go version` en una terminal. Después, cada programa vive en su carpeta, con su módulo (capítulo 23):

```
mkdir mi_programa
cd mi_programa
go mod init mi_programa
go run .
```

Escribe tu programa en un archivo `.go` dentro de la carpeta. `go run -race .` lo ejecuta vigilando las carreras (capítulo 18), y `gofmt -w .` lo formatea. Y para verlo por dentro, como en los visualizadores, instala Delve con `go install github.com/go-delve/delve/cmd/dlv@latest` y empieza con `dlv debug`. Con `break main.main`, `continue`, `next`, `print` y `goroutines` haces a mano lo que hizo Delve con cada programa de este libro.
