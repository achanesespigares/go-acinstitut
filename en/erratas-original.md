# Erratas del original en español

Lo que han visto los seis revisores de la edición en inglés (29·XII·2026) al comprobar cada afirmación ejecutándola con Go 1.27.5. El español no se ha tocado: lo decide Tony.
En inglés están ya corregidas (ver `en/diferencias.txt`), salvo las que dicen «en inglés, igual».

## Las que más importan

- `capitulos/23-paquetes.md`, ejercicio 6 y su solución. «Con `go get A@v1.3.0` no cambia nada… Go no puede bajar de ahí». Sí puede: escribe `downgraded a v1.5.0 => v1.3.0` y, para lograrlo, baja también B o, si no hay una versión de B a la que le valga, la quita de `go.mod` (`removed b v1.0.0`), y el programa deja de compilar. Lo que no cambia nada es escribir v1.3.0 a mano en `go.mod` y pasar `go mod tidy`. Comprobado con un proxy local.
- `capitulos/15-goroutines.md`, solución del ejercicio 6. «Pánico… El tercer `Done` deja el contador en −1». No siempre: con `wg.Add(2)`, `main` deja de esperar al segundo `Done` y, si acaba antes, no hay pánico y se pierde un plato. Con el programa del apartado 3 no lo hay nunca; con tres `go wg.Done()` a pelo, unas veces sí y otras no (entre 4 y 65 de cada 200 ejecuciones, según la prueba). La comprobación no lo ve porque hace los tres `Done` en `main`.
- `capitulos/25-medir.md`, apartado 8. «Por eso con `b.Loop` sale medio nanosegundo: el tiempo de hacer de verdad la cuenta». El desensamblado (`go tool objdump -s 'BenchmarkPropina$'`) enseña que cada vuelta solo guarda un 10: la cuenta la trae hecha el compilador. `b.Loop` conserva el resultado, no la operación. Las «40 veces» del apartado 5 y el «medio centenar» del 9 comparan con ese bucle casi vacío.
- `capitulos/24-pruebas.md`, apartado 7. Con la propiedad «nunca negativa», el fuzzing falla enseguida, porque también prueba cuentas negativas (`Propina(-71) = -6`). Hay que saltárselas («si la cuenta no es negativa…»). Entonces hay 2^63 cuentas, y son más de 4 millones de años, no 8. El ejercicio 7 tendría que decir «de 0 en adelante».
- `capitulos/14-genericos.md`, apartado 6. La **forma** no es «cuánto ocupa y dónde lleva punteros»: así, `int` y `float64` compartirían copia, y no la comparten (`go tool nm` lo enseña, y la solución del ejercicio 7 cuenta bien: cuatro). Dos tipos tienen la misma forma si están hechos del mismo tipo de base, o si los dos son punteros.

## Datos y números

- `capitulos/02-variables.md`, apartado 9. «Mientras no tiene tipo, no tiene límite». Casi: el compilador se para en 512 bits (`const b = 1 << 600` da `constant shift overflow`).
- `capitulos/03-numeros.md`, tabla de los tres lenguajes. `fmt.Println(0.1 + 0.2)` escribe `0.3` en Go, porque son constantes; `0.30000000000000004` sale con variables. Y «la fila de los decimales es la única igual en los tres»: la de 7,99 a entero también lo es.
- `capitulos/04-decidir.md`, Seguridad. «En 2014, los iPhone y los Mac dejaron de comprobar bien…». Es cuando se descubrió; la página enlazada dice que ya estaba en OS X 10.9 y en algún iOS 6.
- `capitulos/06-slices.md`, Historia. La nota de Dijkstra (EWD831) tiene tres páginas, no una.
- `capitulos/06-slices.md`, Matemáticas. Las copias «nunca llegan al número de valores» solo si es una potencia de 2: con 5 valores son 7. Lo que nunca llegan es al doble.
- `capitulos/07-textos.md`, idea del visualizador 8. «6x para las corrientes»: la s es 73 y el espacio, 20.
- `capitulos/07-textos.md`, Matemáticas. «Ningún comienzo de letra se confunde con un trozo de otra» no es la propiedad de los códigos prefijo ni la de Huffman; es «ninguna letra completa es el comienzo de otra». (UTF-8 cumple las dos.)
- `capitulos/07-textos.md`, apartado 1. Un texto guarda cuántos **bytes** hay, no cuántas letras. Apartado 5: «hay 5 casillas», y el visualizador dibuja 32 (`cap 32`), sin explicarlo (en inglés, igual).
- `capitulos/09-punteros.md`, solución 5. «Hay que guardarlo antes en una variable»: desde Go 1.26 también vale `new(5)`.
- `capitulos/09-punteros.md`, apartado 5. `go build -gcflags=-m` escribe otras tres líneas antes de las que se enseñan; «la primera línea» no es la primera que ve el lector.
- `capitulos/10-struct.md`, apartado 1. «Go hace que cada ficha mida un múltiplo de 8»: solo las que tienen campos de 8 bytes. Una con dos `bool` mide 2.
- `capitulos/12-errores.md`, apartado 1. «Con un error, `n` vale `0`»: si el número no cabe, `Atoi` devuelve el mayor `int`. Lo mismo en `capitulos/24-pruebas.md`, apartado 4: «con un error, `n` vale 0».
- `capitulos/18-carreras.md`, apartado 7. «Con esta pieza se construyen… y también `Add`»: `Add` es otra instrucción (`LOCK XADDQ`), como dice el apartado 5.
- `capitulos/22-recolector.md`, solución 7. `w.Value() != nil` da `false`, no `nil`. Apartado 3: `avisar` no «deja» el 4 en el canal, lo entrega: no tiene búfer.
- `capitulos/24-pruebas.md`, apartado 6. `go doc` no enseña los ejemplos (con `-ex`, solo su nombre); `pkg.go.dev`, sí.
- `capitulos/25-medir.md`, tabla. «Python no borra nada»: las cuentas con constantes, sí. «`b.Loop` mantiene llamadas y resultados»: mantiene argumentos y resultados, no la llamada. Apartado 5: 1792 no es «el tamaño de táper más cercano» a 1600 (es 1536), sino el siguiente.
- `capitulos/26-palabras.md`, apartado 7. El blanco está en el byte 8, no en el 7 (el visualizador lo dice), y en el 1 084 148 hay un blanco, no un salto de línea. Solución 1: falta la `Y` entre las letras que pasan a minúsculas.

## Capítulos y pasos mal citados

- `capitulos/01-compilar.md`: lo de las variables con `7 / 2.0` está en el capítulo 2, no en el 3. Y «el planificador, que reparte el trabajo entre las goroutines» es al revés (capítulo 21).
- `capitulos/08-mapas.md`, La grieta: con el nombre como clave son tres sitios, no cuatro. `capitulos/09-punteros.md`, La grieta: por lo mismo, dos mapas y no tres.
- `capitulos/10-struct.md`: en el apartado 6, el capítulo 8 no dice que un mapa mueva sus valores al crecer; en el 8, lo de que un slice no se puede comparar está en el capítulo 8, no en el 6.
- `capitulos/11-interfaces.md`: el capítulo 7 usa `strconv.Atoi` con "3", no con "4z". Y «Go no las calcula todas al compilar: hace cada una la primera vez»: hoy el compilador hace las que puede.
- `capitulos/17-select.md`, solución 4: solo hay un `case`; lo que cabe y no cabe son los platos.
- `capitulos/18-carreras.md`, apartado 5: el ejercicio 4 no comprueba `atomic`, usa un candado.
- `capitulos/21-planificador.md`, apartado 4: `cortar` está lista del paso 7 al 16, no al 17.
- `capitulos/23-paquetes.md`, La idea: `go get golang.org/x/sync`, `sync.OnceValue`, `undefined: init` y el ciclo de inicialización no están en `23-paquetes-a` (el ciclo de `import`, sí).
- `capitulos/25-medir.md`, apartado 9: los textos de C son el capítulo 8 del libro de C, no el 7.
- `capitulos/27-chat.md`: el lema de La idea es del capítulo 16, no del 20; `ReadMemStats` sale en el 22, no en el 21.
- `datos/coleccion.json`: el libro de C++ sale como no publicado, y ya lo está. Y `index.md` no lo nombra entre los de la colección (en inglés, igual).

## Visualizadores (en inglés, igual: el código es el mismo)

- `widgets/traza-go.mjs`, línea 945: con `nuevos[i] = f(p)` dice «Y también cambia `nuevos`, porque mira el mismo array», y nadie más ha cambiado nada (capítulo 13, visualizador 1; capítulo 14, visualizador 1). En inglés se ha escrito de forma que no sea falso.
- `widgets/traza-go.mjs`, línea 572: corta las expresiones con un paréntesis dentro: enseña `time.After(time.Duration(segundos)` sin el final (19-context-3 y 19-context-4). Serviría `(?:\((?:[^()]|\([^()]*\))*\))?`.
- `widgets/traza-go.mjs`: cuando una closure se lleva varias variables, la frase se enreda («`quedan`: la variable misma, no una copia y `wg`: …»). En inglés va entre paréntesis.

## Laboratorio y web (en inglés, igual, salvo la cabecera)

- `lab/instrumenta`: si una función sin nombre va en una sola línea, como `wg.Go(func() { cocinar(i) })`, el laboratorio no sabe ponerle los avisos: escribe `func() { _lab_P(); cocinar(i) _lab_P(); }`, sin el punto y coma, y no hay pasos, solo la salida. Repartida en tres líneas, funciona.
- `lab/instrumenta` y `widgets/laboratorio.mjs`: el límite son 3000 avisos, no 3000 pasos: un bucle de 5000 vueltas se corta en el paso 2001, y el mensaje dice «se dibujan los 3000 primeros».
- Cabecera de la web en español: se sale entre 1 y 173 px con ventanas de 640 a 840 px, y 7 px a 320 (medido con Chromium). En inglés no se sale.
- `.github/workflows/publicar.yml`: no tiene el paso «Mapa del sitio», y `sitemap.xml` y `robots.txt` llevan `http://pre.render` en lugar de la dirección de la web.

## De matiz (en inglés, igual)

- `capitulos/05-funciones.md`, apartado 6: `defer` «se hace siempre», salvo con `os.Exit` y con el desbordamiento de pila del ejercicio 8.
- `capitulos/08-mapas.md`, apartado 7: un mapa pequeño llena sus 8 huecos antes de crecer; lo de 7 de cada 8 vale para los demás.
- `capitulos/07-textos.md` y `09-punteros.md`, tablas, columna de Rust: con un `String` sí se puede cambiar un trozo (`replace_range`), y `wrapping_add` no necesita `unsafe`.
- `capitulos/02-variables.md`, Seguridad: no se ha podido abrir la página de Microsoft para comprobar el «entre el 5 y el 10 %».
- `comprobaciones/27-chat-b.go`, ejercicio 1: el orden de «[Ana] Luis: dos» y «[Luis] Luis: dos» cambia de una ejecución a otra (son dos goroutines, y con varios fogones no está prometido). El trabajo de GitHub que compara lo grabado puede fallar por eso alguna vez.
