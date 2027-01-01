---
title: struct and methods
subtitle: The card for each dish
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In a kitchen, each dish has its **card**: a piece of cardboard with the name, the price and whether it has gluten. It's all together. When the head chef raises a price, she changes that card, and not three lists that have to be kept in the same order.

And the card also says what you do with the dish: how to raise its price, or whether it can be served to someone with celiac disease.

## The question

How do you put several pieces of data of different types together under a single name? And how do you teach that piece of data to do things?

## The idea

A **`struct`** is a card with **fields**, each with its own name and type. First you describe the card, just once; then you fill out as many as you need.

| You write | What it does |
|---|---|
| `type Dish struct { Name string; Price int }` | describes the card: a new type, `Dish` |
| `Dish{Name: "tortilla", Price: 8}` | fills out a card |
| `t.Price` | a field of the card `t` |
| `func (p *Dish) Raise(n int)` | a **method**: a function that goes with the card |

In memory, the fields come one after another, in the order they were written. And a card is a value, like a number: when you assign it or pass it to a function, all of it is copied.

## Building it

### 1 · The card

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	tortilla := Dish{Name: "tortilla", Price: 8}
	var empty Dish
	fmt.Println(tortilla)
	fmt.Println(empty)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-1.json","config":{"etiqueta":"struct","idea":"Look at the bytes of the card: which field takes up each part, and what is left unused at the end.","titulo":"The piece of cardboard"}}
```

`type Dish struct` doesn't create any card: it describes what they're like. The cards appear in `main`.

In `tortilla` nothing has been said about `Gluten`, and it's `false`. In `empty` nothing has been said about anything: each field has its **zero value**, like any variable from chapter 2. That's why `empty` is printed as `{ 0 false}`: an empty string, a 0 and a `false`.

Look at the bytes. `Name` takes up 16, the address of the letters and how many there are (chapter 7); `Price` takes up 8, and `Gluten` takes up 1. That's 25, but the card takes up **32**. The 7 at the end are **padding**: Go makes the size of a card with 8-byte fields a multiple of 8, so that in a row of cards those fields always land on an address that is a multiple of 8, which is how the processor reads them fastest. Whatever is in the padding is never used.

You can ask for the size with the `unsafe` package: `unsafe.Sizeof(tortilla)` gives `32`, and `unsafe.Offsetof(tortilla.Gluten)`, where the field starts, gives `24`.

The fields start with a capital letter for a reason you'll see in chapter 23: what starts with a capital letter can be seen from other packages.

### 2 · Copying a card

:::{tip} Predict
The price of `backup` is changed. What is the price of `tortilla`?
:::

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	tortilla := Dish{Name: "tortilla", Price: 8}
	backup := tortilla
	backup.Price = 9
	fmt.Println(tortilla.Price, backup.Price)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-2.json","config":{"etiqueta":"copy","idea":"Compare the addresses of tortilla and backup.","titulo":"Another piece of cardboard"}}
```

`backup := tortilla` makes another card, somewhere else, with the 32 bytes copied. Changing one doesn't touch the other: it prints `8 9`. It's the same thing that happened with arrays in chapter 6, and the opposite of slices and maps, which have an address inside.

The `Name` of both of them looks at the same letters, because what is copied is the 16 bytes of the string, not the letters. But it makes no difference: a string can't be changed (chapter 7).

### 3 · A function that changes the card

For a function to change a card that belongs to whoever calls it, you pass it the card's address, as in chapter 9.

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func raise(p *Dish, n int) {
	p.Price += n
}

func main() {
	tortilla := Dish{Name: "tortilla", Price: 8}
	raise(&tortilla, 2)
	fmt.Println(tortilla.Price)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-3.json","config":{"etiqueta":"*Dish","idea":"p is a pointer, and yet you write p.Price, without a *.","titulo":"For the tortilla's card"}}
```

`p` is a `*Dish`, an address. Strictly, you should write `(*p).Price`: go to the card and get its price. But it's so common that Go lets you write `p.Price` and puts in the `*` for you.

Passing the address has another advantage: 8 bytes are copied, and not the whole card. With big cards, that makes a difference.

### 4 · Methods

A function that works with a card can be written **next to the card**. Then it's called a method, and the card goes before the name, in parentheses: it's the **receiver**.

:::{tip} Predict
`tortilla.Raise(2)` has no `&`. What does `Raise` receive, the card or its address?
:::

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func (p *Dish) Raise(n int) {
	p.Price += n
}

func (p Dish) GlutenFree() bool {
	return !p.Gluten
}

func main() {
	tortilla := Dish{Name: "tortilla", Price: 8}
	tortilla.Raise(2)
	fmt.Println(tortilla.Price, tortilla.GlutenFree())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-4.json","config":{"etiqueta":"methods","idea":"Look at what p is in each of the two methods.","titulo":"What you do with the dish"}}
```

There are two kinds of receiver:

| Receiver | What it receives | What for |
|---|---|---|
| `(p *Dish)` | the address of the card | to change it |
| `(p Dish)` | a copy of the card | to look at it |

`tortilla.Raise(2)` is really `(&tortilla).Raise(2)`: since `Raise` asks for an address, Go takes it for you. On the stack, the frame is called `(*Dish).Raise`: the method `Raise` of `*Dish`. `GlutenFree`, on the other hand, receives a copy, and works on it without touching `tortilla`. It prints `10 true`.

Here there is one method of each kind, so that you can see the difference. In a real program it's done differently: if any method of a type needs a pointer, all of them get a pointer. [Go's frequently asked questions](https://go.dev/doc/faq#methods_on_values_or_pointers) recommend it, so that nobody has to remember which one copies and which one doesn't.

### 5 · The menu: a row of cards

:::{tip} Predict
In the first loop, `p` goes up by one euro, and you can see it: it prints 9 and 10. What does the menu look like afterward?
:::

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	menu := []Dish{
		{"tortilla", 8, false},
		{"croquetas", 9, true},
	}
	for _, p := range menu {
		p.Price++
		fmt.Println(p.Name, p.Price)
	}
	fmt.Println(menu)
	for i := range menu {
		menu[i].Price++
	}
	fmt.Println(menu)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-5.json","config":{"etiqueta":"[]Dish","idea":"In the first loop, what changes: p or menu?","titulo":"The whole menu"}}
```

Inside a `[]Dish` you don't have to repeat `Dish` on each card. And the fields can be given without a name, but then all of them have to be there, and in order.

The first loop doesn't change anything in the menu. On each pass, `p` is a **copy** of the card: it raises the copy, and that's why it prints `tortilla 9` and `croquetas 10`. But the menu is still the same, `[{tortilla 8 false} {croquetas 9 true}]`.

The second loop does change it, because `menu[i]` is the real card, the one in the array: at the end it prints `[{tortilla 9 false} {croquetas 10 true}]`.

### 6 · A card inside a map

:::{tip} Predict
Does it compile?
:::

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	menu := map[string]Dish{
		"bravas": {"bravas", 6, false},
	}
	menu["bravas"].Price = 7
	fmt.Println(menu)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-6.json","config":{"etiqueta":"does not compile","idea":"With a slice you could. What is different about a map?","titulo":"The card at the coat check","traduce":{"cannot assign to struct field menu[\"bravas\"].Price in map":"you can't change a field of a card that is inside a map"}}}
```

When a map grows (chapter 8), it moves its values around. That's why a value in a map doesn't have a fixed address, and Go won't let you change part of it: `menu["bravas"]` gives you a copy. It won't let you take its address either: `&menu["bravas"]` doesn't compile.

There are two fixes. You can get the card, change it and store it again:

```text
p := menu["bravas"]
p.Price = 7
menu["bravas"] = p
```

Or you can store the addresses of the cards in the map, `map[string]*Dish`. Then `menu["bravas"].Price = 7` does compile, because what is being changed isn't in the map: it's where the address points.

::::{div}
:class: afondo
### 7 · A card inside another card

:::{tip} Predict
`Special`, the dish of the day, doesn't have any methods. Does `today.Raise(1)` compile?
:::

```go
package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func (p *Dish) Raise(n int) {
	p.Price += n
}

type Special struct {
	Dish
	Day string
}

func main() {
	today := Special{Dish{"lentils", 9, false}, "Thursday"}
	today.Raise(1)
	fmt.Println(today.Name, today.Price, today.Day)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-7.json","config":{"etiqueta":"embedding","idea":"Compare the address of today with the address of today.Dish.","titulo":"The dish of the day"}}
```

`Dish` is inside `Special` without a field name: it's **embedded**. Its field is called the same as its type, `today.Dish`, but there's no need to write it: `today.Price` is `today.Dish.Price`, and `today.Raise(1)` is `today.Dish.Raise(1)`. The fields and methods of `Dish` are **promoted** to `Special`. It prints `lentils 10 Thursday`.

And `Raise` receives the address of `today.Dish`, which is the same as the address of `today`: the dish is the first thing on the card.

It looks like inheritance, but it isn't. A `Special` isn't a `Dish`: `var p Dish = today` doesn't compile (`cannot use today (variable of struct type Special) as Dish value`). You have to write `today.Dish`. Go has no inheritance: to treat different types the same way, it looks at what they can do, and that's chapter 11.

### 8 · Comparing cards

```go
package main

import "fmt"

type Dish struct {
	Name      string
	Price     int
	Allergens []string
}

func main() {
	a := Dish{"croquetas", 9, []string{"gluten", "milk"}}
	b := a
	fmt.Println(a == b)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/10-struct-8.json","config":{"etiqueta":"==","idea":"If you take out Allergens, it compiles and prints true.","titulo":"Are they the same card?","traduce":{"invalid operation: a == b (struct containing []string cannot be compared)":"you can't use `==` to compare two cards that have a slice inside"}}}
```

Two cards are compared with `==` field by field, and they're equal if all their fields are. But that's only possible if all the fields can be compared, and a slice can't be (chapter 8). With `Name`, `Price` and `Gluten`, it works: two cards with the same data give `true`.

And what can be compared with `==` can be the **key of a map**. A `map[Dish]int` with the `Dish` from section 1 compiles; with this one it doesn't, for the same reason as `map[[]string]int` in chapter 8.

**Tags.** After a field you can write a string between backquotes. The compiler does nothing with it, but other packages read it. The most common one is `encoding/json`, which writes a card in the JSON format:

```text
type Dish struct {
	Name   string `json:"name"`
	Price  int    `json:"price"`
	Gluten bool   `json:"-"`
}
```

With these tags, the tortilla is written as `{"name":"tortilla","price":8}`: with the names in lowercase, and without `Gluten`, because `"-"` says to skip it. `json` only sees the fields that start with a capital letter; one called `price` would be left out, with or without a tag.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Describing the card | `type Dish struct {…}` | `class Dish`, or `@dataclass` | `struct Dish {…}` |
| A field you don't give | its zero value | an error, unless it has a default value | an error: you have to give all of them |
| `b := a` | another card, copied | the same one, with two names | it moves: `a` can no longer be used |
| A method that changes it | a `*Dish` receiver | `self`, always the same one | `&mut self` |
| `a == b` | field by field, if possible | the same card, except with `@dataclass` | only if you ask for it, with `derive(PartialEq)` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, `b = a` doesn't copy anything: changing `b.price` changes `a.price`.
:::

## Connections

- **History.** The card and the `nil` from chapter 9 were born in the same paper. In July 1965, Tony Hoare wrote [“Record Handling”](https://archive.computerhistory.org/resources/text/algol/ACM_Algol_bulletin/1061032/p39-hoare.pdf), which was published in the *ALGOL Bulletin*: he proposed keeping each object as a **record** with fields, joining records to one another with references and, for when there was nothing to point to, a special value: `null`. The records of ALGOL W came from there, and that's where the `struct`s of C and Go come from.
- **Math.** A card is a **Cartesian product**. A `Dish` is an element of strings × integers × {`false`, `true`}: a triple, with a name for each position. That's why `struct`s are also called **product types**: a card with two `bool` fields has 2 × 2 = 4 possible values. And the padding is another calculation: rounding 25 up to the next multiple of 8, which is 32.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/struct","texto":"The same fields and the same padding, but without methods."},
{"libro":"rust","ruta":"/chapters/structs","texto":"&self looks, &mut self changes and self takes the card: three receivers."},
{"libro":"python","ruta":"/chapters/classes","texto":"Classes with self, where a card is never copied on its own."}
]}
```

## What is still missing

`fmt.Println` prints a number, a string, a card or a whole menu. What is the type of what it receives? And if you wanted a function `total` that adds up the prices of dishes, drinks and set menus, which are different cards but can all tell you their price, what type would you give it? You need to talk about a type by **what it can do**, and not by what it's like inside.

## Exercises

1. **Your card.** Write a `type Table struct` with two integer fields, `Number` and `Diners`. Create table 7 with 4 diners and print it with `fmt.Println`.

2. **Predict.** What does it print?

   ```text
   var m Table
   fmt.Println(m)
   ```

3. **Predict.** What does it print?

   ```text
   a := Table{1, 4}
   b := a
   b.Diners = 6
   fmt.Println(a.Diners, b.Diners)
   ```

4. **A method.** Write `func (m *Table) Seat(n int)`, which adds `n` diners. Try it with table 3, which has 2, and seat 3 more there.

5. **Predict.** What does it print? Why?

   ```text
   func (m Table) Clear() {
       m.Diners = 0
   }

   func main() {
       table := Table{2, 5}
       table.Clear()
       fmt.Println(table.Diners)
   }
   ```

6. **Fix it.** This doesn't compile. Fix it in the two ways from section 6.

   ```text
   tables := map[int]Table{1: {1, 4}}
   tables[1].Diners = 2
   ```

::::{div}
:class: afondo
7. **Order matters.** How big is each card? Check it with `unsafe.Sizeof`, and explain the difference.

   ```text
   type A struct {
       x bool
       y int64
       z bool
   }

   type B struct {
       y int64
       x bool
       z bool
   }
   ```

8. **Embedding.** With the `Table` from exercise 4, what does it print?

   ```text
   type Patio struct {
       Table
       Heater bool
   }

   func main() {
       t := Patio{Table{9, 2}, true}
       t.Seat(2)
       fmt.Println(t.Diners, t)
   }
   ```
::::

## Answers

1. It prints `{7 4}`:

   ```text
   type Table struct {
       Number int
       Diners int
   }

   func main() {
       m := Table{Number: 7, Diners: 4}
       fmt.Println(m)
   }
   ```

2. `{0 0}`: both fields, with their zero value.
3. `4 6`. `b` is another card, copied from `a`.
4. It ends up with 5 diners:

   ```text
   func (m *Table) Seat(n int) {
       m.Diners += n
   }
   ```

   With `table := Table{3, 2}` and `table.Seat(3)`, `table.Diners` is 5.

5. `5`. `Clear` has a value receiver: it receives a copy of `table` and clears the copy. With `(m *Table)` it would print `0`.
6. The error is `cannot assign to struct field tables[1].Diners in map`. First way, get it, change it and store it:

   ```text
   m := tables[1]
   m.Diners = 2
   tables[1] = m
   ```

   Second way, store addresses: `tables := map[int]*Table{1: {1, 4}}`. Then `tables[1].Diners = 2` compiles.

::::{div}
:class: afondo
7. `A` is 24 bytes and `B` is 16. In `A`, `x` takes up one byte, but `y` has to start at a multiple of 8: there are 7 bytes of padding; after `z`, another 7 to finish on a multiple of 8. In `B`, `y` goes first and `x` and `z` go together, with 6 bytes of padding at the end. Putting the big fields first saves memory.
8. `4 {{9 4} true}`. `t.Seat(2)` is `t.Table.Seat(2)`, and it receives the address of `t.Table`. `Println` prints the embedded table as a card inside another one.
::::
