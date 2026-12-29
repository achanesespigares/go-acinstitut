---
title: Slices
subtitle: A window onto an array
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

Above the stove in a kitchen there is a **ticket rail**: a bar with hooks where the orders hang, in a row. The rail has the hooks it has, and not one more.

Whoever is cooking looks only at the part of the rail where there are tickets. A new one comes in and it goes on the next free hook. What if there are none left? A longer rail is brought in, all the tickets are moved over, in order, and new ones keep going up there.

## The question

How do you keep a row of values under a single name, and how do you make it grow?

## The idea

Go has two pieces, and it pays not to mix them up.

- An **array** is the rail: a row of values of the same type, one after another in memory, with a fixed size that is part of its type. `[4]int` is four integers, and it will always be four.
- A **slice** is the part of the rail you look at: a **window** onto an array. It's three pieces of data: where it starts, how many values you can see (its length, `len`) and how many slots there are up to the end of the array (its capacity, `cap`).

You almost always work with slices. The array stays underneath, and Go swaps it for a bigger one when needed.

Positions are counted **from 0**: in a row of 4, they go from 0 to 3.

## Building it

### 1 · An array: a fixed size

```go
package main

import "fmt"

func main() {
	var sales [4]int
	sales[0] = 120
	sales[3] = 80
	backup := sales
	backup[0] = 1
	fmt.Println(sales, backup, len(sales))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-1.json","config":{"etiqueta":"array","idea":"Look at the addresses: each value is 8 bytes after the one before. And the backup is somewhere else.","titulo":"Four values in a row"}}
```

The four values start at 0, like any variable in Go. They're **side by side** in memory: each `int` takes up 8 bytes, so the one at position 1 is 8 bytes after the one at position 0. That's why it's so fast to get to the one you want: you just add.

And `backup := sales` **copies the whole array**, all four values. Changing the copy doesn't touch the original.

### 2 · One step too many

:::{tip} Predict
What happens when this runs?
:::

```go
package main

import "fmt"

func main() {
	sales := [4]int{120, 95, 80, 60}
	total := 0
	for i := 0; i <= 4; i++ {
		total += sales[i]
	}
	fmt.Println(total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-2.json","config":{"etiqueta":"panic","idea":"The condition of the for says <=. How many passes does it make?","titulo":"The table that doesn't exist"}}
```

It makes five passes, and on the fifth it asks for position 4, which doesn't exist. Go checks each position before reading it and, if it's out of range, it **panics**: `index out of range [4] with length 4`. In C, the same program would read whatever was in the memory next door, without a warning.

If the position were a fixed number, `sales[4]`, it wouldn't even compile.

### 3 · A slice: the window

You write a slice like an array, but without the size between the brackets.

```go
package main

import "fmt"

func main() {
	sales := []int{120, 95, 80}
	total := 0
	for i, c := range sales {
		fmt.Println("Table", i, ":", c)
		total += c
	}
	fmt.Println("Total:", total, "from", len(sales), "tables")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-3.json","config":{"etiqueta":"slice","idea":"sales isn't the numbers: it's 24 bytes that say where the array is, how many you can see and how many fit.","titulo":"The sales of each table"}}
```

Look at the bytes of `sales`: there are 24, three numbers of 8. The first is the address of the array underneath, the second is `len` and the third is `cap`. The values are in the array, somewhere else.

`for i, c := range sales` goes through the slice, giving on each pass the position, `i`, and the value, `c`. If you only want the values, `for _, c := range sales`.

### 4 · Making room

With `append` you add to the end. It returns the new slice, and you have to store it: `sales = append(sales, 60)`.

:::{tip} Predict
When the 60 is added, will it fit in the array that is already there?
:::

```go
package main

import "fmt"

func main() {
	sales := []int{120, 95, 80}
	sales = append(sales, 60)
	sales = append(sales, 40)
	fmt.Println(sales, len(sales), cap(sales))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-4.json","config":{"etiqueta":"append","idea":"Look at the address of the array underneath. Does it change both times?","titulo":"A longer rail"}}
```

The first time it didn't fit: the array only had room for 3. Go allocates one with room for 6, somewhere else, copies the three values and adds the fourth. That's the new rail. The second time there was a free slot, and the 40 goes on the next hook, with no move.

That's why `append` returns the slice: the window may now be looking at another array.

### 5 · Two windows, one array

With `sales[1:3]` you open a window onto a part: from position 1 to position 3, **not including it**.

:::{tip} Predict
If you change `evening`, does `sales` change?
:::

```go
package main

import "fmt"

func main() {
	sales := []int{120, 95, 80, 60, 40}
	evening := sales[1:3]
	evening[0] = 99
	fmt.Println(sales)
	fmt.Println(evening, len(evening), cap(evening))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-5.json","config":{"etiqueta":"[1:3]","idea":"evening has no array of its own: its window opens onto the one sales has.","titulo":"The evening shift"}}
```

Yes. `evening` doesn't copy anything: it's another window onto **the same array**. Its position 0 is position 1 of `sales`. When you change it, both of them see the change.

Its length is 2, which is `3 - 1`. Its capacity is 4: the slots from where it starts to the end of the array.

### 6 · What a function gets is the window

:::{tip} Predict
What does it print? Remember chapter 5: arguments are copies.
:::

```go
package main

import "fmt"

func tip(sales []int) {
	for i := range sales {
		sales[i] += 5
	}
}

func main() {
	sales := []int{120, 95, 80}
	tip(sales)
	fmt.Println(sales)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-6.json","config":{"etiqueta":"function","idea":"There are two sales, one in each frame. Compare the address of the array underneath.","titulo":"The tip"}}
```

`[125 100 85]`. It's true that `tip` receives a copy, but a copy **of the window**: the 24 bytes with the address, `len` and `cap`. The array underneath is the same one, and what the function changes can be seen from `main`.

With an array, `[3]int`, that wouldn't happen: the whole array would be copied, as in section 1.

::::{div}
:class: afondo
### 7 · How much it grows

```go
package main

import "fmt"

func main() {
	var tickets []int
	for i := range 5 {
		tickets = append(tickets, i)
	}
	fmt.Println(len(tickets), cap(tickets))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/06-slices-7.json","config":{"etiqueta":"growing","idea":"Count how many times it moves, and what size each new array is.","titulo":"Tickets, one at a time"}}
```

A slice with nothing in it, `var tickets []int`, is `nil`: it has no array. The first `append` allocates one with room for 1; then come arrays with room for 2, for 4 and for 8. While the slice is small, Go **doubles** the capacity in each move. From 256 on it grows more slowly, toward one quarter more each time: the rule is in the function `nextslicecap`, in Go's source code.

The viewer shows the program without optimizations. Compiled as usual, since Go 1.26 the compiler can set aside a 32-byte space on the stack for the first `append`, if the slice doesn't leave the function: room for four `int`s, and the first moves disappear. You'll see it in exercise 8.

If you know beforehand how many you're going to put in, you avoid the moves by setting aside the room all at once: `make([]int, 0, 12)` creates a slice of length 0 and capacity 12.

**A function that takes as many as you give it.** With three dots, `func total(sales ...int) int`, it can be called as `total(120, 95, 80)`, and inside, `sales` is a `[]int`. That's how `fmt.Println` works. If you already have the slice, you pass it with the dots after it: `total(sales...)`.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| A row with a fixed size | `[4]int` | (there isn't one) | `[i64; 4]` |
| A row that grows | `[]int` | `list` | `Vec<i64>` |
| Adding | `s = append(s, x)` | `s.append(x)` | `v.push(x)` |
| A part of it | `s[1:3]`, shares | `s[1:3]`, copies | `&v[1..3]`, shares |
| Out of range | panic | `IndexError` | panic |
| Length | `len(s)` | `len(s)` | `v.len()` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. Watch out for the fourth row: in Python, changing the part doesn't change the list. In Go, it does.
:::

## Connections

- **Math.** Doubling the capacity is cheap. To put in 8 values one at a time, the moves copy 1 + 2 + 4 = 7. In general, 1 + 2 + 4 + … + $2^{k-1}$ = $2^k - 1$: it never reaches twice the number of values. It's the geometric series, and that's why an `append` costs, on average, the same no matter how many values there are.
- **History.** Why do we count from 0, and why does `[1:3]` include the 1 but not the 3? In 1982, Edsger W. Dijkstra gave his reasons in a three-page handwritten note, [Why numbering should start at zero](https://www.cs.utexas.edu/~EWD/transcriptions/EWD08xx/EWD831.html). With the start inside and the end outside, the length is the difference between the two numbers, and two parts in a row fit together without overlapping: `[0:3]` and `[3:5]`.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/arrays","texto":"Arrays without a length and without checks: sales + 4 is just an address."},
{"libro":"rust","ruta":"/capitulos/trozos","texto":"A &[T] slice is also a window, and Rust keeps an eye on who can change it."},
{"libro":"python","ruta":"/chapters/going-through-lists","texto":"Lists, where a slice is a copy."},
{"libro":"haskell","ruta":"/capitulos/listas","texto":"Lists that don't change: adding means making another one."}
]}
```

## What is still missing

The names of the dishes are rows too, rows of letters. But try it: `len("croqueta")` gives 8, as many as its letters, and `len("jamón")` (Spanish cured ham) gives 6. Where does the sixth one come from? A string isn't a row of letters, but of something smaller.

## Exercises

1. **The average.** Write `func average(sales []int) int`, which returns the average of the sales, as an integer. Try it with `[]int{120, 95, 80, 60, 40}`.

2. **Predict.** What are `s`, `len(s)` and `cap(s)` at the end?

   ```text
   s := make([]int, 2, 5)
   s = append(s, 7)
   ```

3. **The best table.** Write `func best(sales []int) (int, int)`, which returns the position and the value of the highest sales.

4. **Array or slice.** What does it print?

   ```text
   a := [3]int{1, 2, 3}
   b := a
   b[0] = 9
   x := []int{1, 2, 3}
   y := x
   y[0] = 9
   fmt.Println(a, x)
   ```

5. **Turning it around.** Write `func reverse(s []int)`, which reverses the slice without creating another one. Hint: the swap from chapter 2, from both ends.

6. **The good tables.** Starting from `sales`, use `append` to build a new slice with only the ones above 90.

::::{div}
:class: afondo
7. **An `append` that never gets there.** What does it print?

   ```text
   func another(sales []int) {
       sales = append(sales, 50)
   }

   func main() {
       sales := []int{120, 95, 80}
       another(sales)
       fmt.Println(sales)
   }
   ```

8. **Moves.** If you put 1000 values one at a time into a slice that starts as `nil`, how many times does it move to a new array? Write a program that counts them, by watching when `cap` changes.
::::

## Answers

1. You add them up and divide by `len`:

   ```text
   func average(sales []int) int {
       total := 0
       for _, c := range sales {
           total += c
       }
       return total / len(sales)
   }
   ```

   With those five values it gives 79 (395 divided by 5). Watch out: with an empty slice, it would divide by zero.

2. `[0 0 7]`, length 3 and capacity 5. `make` leaves two zeros, and the 7 goes in the next slot, with no move.
3. You go through it keeping the best one so far:

   ```text
   func best(sales []int) (int, int) {
       pos := 0
       for i, c := range sales {
           if c > sales[pos] {
               pos = i
           }
       }
       return pos, sales[pos]
   }
   ```

   With the sales from exercise 1 it returns `0, 120`.

4. `[1 2 3] [9 2 3]`. `b` is a copy of the whole array; `y` is another window onto `x`'s array.
5. Two positions that move toward each other:

   ```text
   func reverse(s []int) {
       for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
           s[i], s[j] = s[j], s[i]
       }
   }
   ```

   Since it receives the window, it changes the slice of whoever calls it.

6. You start with an empty slice:

   ```text
   good := []int{}
   for _, c := range sales {
       if c > 90 {
           good = append(good, c)
       }
   }
   ```

   With the sales from exercise 1 you get `[120 95]`.

::::{div}
:class: afondo
7. `[120 95 80]`. The array was full, so `append` moves to a new one, but it only changes the window in `another`, which is a copy. The one in `main` is still looking at the old array, the one with room for 3. That's why functions that add things return the slice, as `append` itself does.
8. With Go 1.27, 10 times, with capacities 4, 8, 16, 32, 64, 128, 256, 512, 848 and 1280. The first array already has room for 4: it's the space set aside on the stack from section 7. And from 256 on it no longer doubles.

   ```text
   var s []int
   moves, before := 0, cap(s)
   for i := range 1000 {
       s = append(s, i)
       if cap(s) != before {
           moves++
           before = cap(s)
       }
   }
   fmt.Println(moves, cap(s))
   ```
::::
