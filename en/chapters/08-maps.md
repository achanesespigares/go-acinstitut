---
title: Maps
subtitle: Going straight there, by name
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

At closing time, someone goes over the day's tickets to find out how many times each dish has been ordered. They don't make a list and go through the whole thing every time. They have a notebook with **one line per dish**: “bravas” comes up, they go straight to the line for bravas and add a tally mark. If the dish didn't have a line yet, they start one.

A restaurant's coat check does the same. They don't look at every hanger for your coat: with your claim check they go **straight** to yours.

## The question

How do you keep values so that you can find them by name, without going through anything?

## The idea

With a **map**: a table that keeps **key → value** pairs. You ask for a value by its key, `orders["bravas"]`, and Go goes straight to it.

- `map[string]int` is a map with `string` keys and `int` values.
- A key is never repeated. If you store something again under the same one, the value changes.
- If you ask for a key that isn't there, it gives you the **zero value** of the type of the values, without complaining.

Internally, Go turns the key into a number, its *hash*, and that number tells it where to look. It's the claim check from the coat check.

## Building it

### 1 · Counting dishes

```go
package main

import "fmt"

func main() {
	tickets := []string{"bravas", "croquetas", "bravas", "soup", "bravas"}
	orders := map[string]int{}
	for _, c := range tickets {
		orders[c]++
	}
	fmt.Println(orders)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-1.json","config":{"etiqueta":"map","idea":"Watch the table for orders: when a new key appears and when only its value changes.","titulo":"The notebook of orders"}}
```

`map[string]int{}` creates an empty map. And `orders[c]++` does all the work: if the dish isn't there yet, its value is 0, and Go adds 1 to it. It's the zero value from chapter 2, working in your favor again.

When it prints a whole map, `fmt.Println` sorts the keys. In the viewer's table they're sorted too, so that they're easier to read. But inside the map there is no order: you'll see it in section 6.

### 2 · Is it there or not?

:::{tip} Predict
If `orders["tortilla"]` gives 0, does it mean that none have been ordered, or that it isn't on the menu? (A Spanish tortilla is a thick potato omelet.)
:::

```go
package main

import "fmt"

func main() {
	orders := map[string]int{"bravas": 3, "soup": 0}
	n := orders["tortilla"]
	t, hasTortilla := orders["tortilla"]
	s, hasSoup := orders["soup"]
	fmt.Println(n, t, hasTortilla, s, hasSoup)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-2.json","config":{"etiqueta":"v, ok","idea":"The soup is 0 and so is the tortilla. How do you tell them apart?","titulo":"Zero soups or no soup"}}
```

With a single variable you can't know: the soup is there and it's 0, and the tortilla isn't there and also gives 0. That's why you ask with **two** variables, `v, ok := m[k]`. The second one is a `bool` that says whether the key was there.

It's almost always called `ok`, and you read it like this: “give me the value and tell me whether it was there”.

### 3 · Changing, deleting and counting

```go
package main

import "fmt"

func main() {
	menu := map[string]int{"bravas": 6, "soup": 5, "flan": 4}
	menu["soup"] = 6
	delete(menu, "flan")
	fmt.Println(len(menu), menu)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-3.json","config":{"etiqueta":"delete","idea":"The prices, in euros. Look at the table after each line.","titulo":"Changing the menu"}}
```

Storing something under a key that is already there changes its value. `delete` removes the key and its value, and if the key wasn't there, nothing happens. `len` counts the keys.

### 4 · A map without a table

:::{tip} Predict
On which line does it crash?
:::

```go
package main

import "fmt"

func main() {
	var prices map[string]int
	fmt.Println(prices["bravas"], len(prices))
	prices["bravas"] = 6
	fmt.Println(prices)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-4.json","config":{"etiqueta":"nil","idea":"prices takes up 8 bytes, and they're all zero: it doesn't point to any table yet.","titulo":"The notebook that doesn't exist"}}
```

A map variable is 8 bytes: the address of its table. With `var`, that address is zero, `nil`: there is no table. You can read from it, and it gives the zero value; but when it comes to writing there's nowhere to do it, and Go panics: `assignment to entry in nil map`.

That's why maps are created with `map[string]int{}` or with `make(map[string]int)`.

### 5 · What gets passed is the table

:::{tip} Predict
Remember the slices from chapter 6. Will the prices in `main` go up?
:::

```go
package main

import "fmt"

func raise(prices map[string]int) {
	for dish := range prices {
		prices[dish]++
	}
}

func main() {
	prices := map[string]int{"bravas": 6, "soup": 5}
	raise(prices)
	fmt.Println(prices)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-5.json","config":{"etiqueta":"function","idea":"The two prices variables point to the same table. Compare their bytes.","titulo":"One euro more"}}
```

Yes. `raise` receives a copy of the variable, but that copy is the address of the table, and the table is the same one. As with slices, what gets copied is the address, not what is at that address.

### 6 · No order

Going through a map with `for … range` gives you all its pairs, but **in no particular order**, and Go changes the order on purpose each time. That way nobody writes a program that depends on an order that isn't promised.

If you need an order, you sort the keys and go through those:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	orders := map[string]int{"soup": 1, "bravas": 3, "croquetas": 2}
	for _, dish := range slices.Sorted(maps.Keys(orders)) {
		fmt.Println(dish, orders[dish])
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-6.json","config":{"etiqueta":"order","idea":"maps.Keys gives the keys; slices.Sorted puts them in alphabetical order.","titulo":"The menu, in order"}}
```

`maps.Keys` gives the keys, in no particular order, and `slices.Sorted` returns them in a sorted slice. Going through that slice always gives the same order.

So that it can always show you the same thing, the viewer runs the programs with fixed randomness. On your computer, the order of a `range` over a map will change from one run to the next: exercise 8 checks it.

::::{div}
:class: afondo
### 7 · Inside a map

**Not everything works as a key.** The key has to be something you can compare with `==`: numbers, strings, booleans, arrays… A slice doesn't work:

```go
package main

import "fmt"

func main() {
	prices := map[[]string]int{}
	fmt.Println(prices)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/08-mapas-7.json","config":{"etiqueta":"does not compile","idea":"A slice can change after you store it. Where would it be then?","titulo":"A key that won't do","traduce":{"invalid map key type []string":"a `[]string` can't be the key of a map"}}}
```

**The table.** Since Go 1.24, maps are **Swiss tables**. The pairs are kept in groups of 8 slots, and each group has 8 control bytes with a few bits of each key's *hash*. To search, Go first looks at those bytes, all 8 at once, and only compares the whole key where they match. When 7 out of every 8 slots in the table are full, it grows. It's in the `internal/runtime/maps` package in Go's code.

**With several tasks at once**, you can't carelessly write to a map from two goroutines: Go may stop the program with `fatal error: concurrent map writes`. That's chapter 18.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Creating one | `map[string]int{}` | `{}` | `HashMap::new()` |
| Adding one | `m[k]++` | `m[k] = m.get(k, 0) + 1` | `*m.entry(k).or_insert(0) += 1` |
| Reading a key that isn't there | the zero value | `KeyError` | `m.get(k)` gives `None` |
| Is it there? | `v, ok := m[k]` | `k in m` | `m.contains_key(k)` |
| Order when you go through it | random | order of arrival | random |

Checked with Go 1.27, Python 3.13 and Rust 1.97. Since Python 3.7, a dictionary remembers the order in which its keys arrived.
:::

## Connections

- **Math.** A map is a **function** from a finite set, the set of its keys, to the set of values. And two keys landing in the same place in the table happens sooner than you'd think: it's the **birthday paradox**, which says that with 23 people it's already more likely than not that two of them share a birthday. That's why every *hash* table is designed for collisions.
- **History.** In January 1953, Hans Peter Luhn, of IBM, proposed, in an internal memo, sorting information into **buckets** so that it could be found quickly: that's the origin of *hash* tables. [IEEE Spectrum](https://spectrum.ieee.org/hans-peter-luhn-and-the-birth-of-the-hashing-algorithm) tells the story. Before computers, Luhn had worked in the textile industry.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/hash-tables","texto":"The hash table built by hand: the function, the buckets and the collisions."},
{"libro":"rust","ruta":"/capitulos/colecciones","texto":"HashMap, which also uses a Swiss table internally."},
{"libro":"python","ruta":"/chapters/dictionaries","texto":"Dictionaries that remember the order in which the keys arrived."}
]}
```

## What is still missing

Each dish has a name, a price, allergens and whether it's on the set menu. You can make a map for each thing: `price["bravas"]`, `allergens["bravas"]`… But the day you change the name of a dish you'll have to change it in every one of them. Couldn't you keep **everything about a dish together**, on a single card?

But first, a question you've been carrying around since chapter 5: how does a function change a variable that belongs to whoever calls it, if it only gets copies? Slices and maps do it because they have an **address** inside. That's the next chapter.

## Exercises

1. **Letters.** Count how many times each letter appears in `"patatas"`, with a `map[rune]int`. How many a's and how many t's? How many keys does it have?

2. **Predict.** What does it print?

   ```text
   stock := map[string]int{"bread": 3}
   stock["bread"]--
   stock["wine"]--
   fmt.Println(stock, len(stock))
   ```

3. **The other way around.** Starting from `price := map[string]int{"bravas": 6, "soup": 5}`, build another map that goes from the price to the dish.

4. **The most ordered.** With `orders := map[string]int{"bravas": 3, "soup": 1, "croquetas": 2}`, find the dish that is ordered the most by going through the map.

5. **Words.** Count the words in `"one of bravas and one of croquetas"` with `strings.Fields` and a map.

6. **The menu in order.** Print the dishes in `price` with their price, in alphabetical order.

::::{div}
:class: afondo
7. **A set.** Go doesn't have a “set” type. How would you keep the different dishes in `[]string{"soup", "flan", "soup"}` with a map? How many are there?

8. **Randomness, checked.** Take the map `orders` from exercise 4, go through it 1000 times and write down, in another map, which dish comes first each time. How many different dishes get to be first?
::::

## Answers

1. 3 a's, 2 t's and 4 keys (p, a, t, s):

   ```text
   letters := map[rune]int{}
   for _, r := range "patatas" {
       letters[r]++
   }
   fmt.Println(letters['a'], letters['t'], len(letters))
   ```

2. `map[bread:2 wine:-1] 2`. The wine wasn't there: its zero value, 0, minus one, gives −1. Watch out: `--` on a key that isn't there creates it.
3. You go through it and store it the other way around:

   ```text
   dish := map[int]string{}
   for p, e := range price {
       dish[e] = p
   }
   ```

   You get `map[5:soup 6:bravas]`. If two dishes cost the same, one would replace the other.

4. You keep the best one so far:

   ```text
   best, times := "", 0
   for p, n := range orders {
       if n > times {
           best, times = p, n
       }
   }
   ```

   It gives `bravas 3`.

5. `map[and:1 bravas:1 croquetas:1 of:2 one:2]`:

   ```text
   count := map[string]int{}
   for _, w := range strings.Fields("one of bravas and one of croquetas") {
       count[w]++
   }
   ```

6. As in section 6:

   ```text
   for _, p := range slices.Sorted(maps.Keys(price)) {
       fmt.Println(p, price[p])
   }
   ```

   It prints `bravas 6` and `soup 5`.

::::{div}
:class: afondo
7. With a `map[string]bool`, setting each dish to `true`: repeated keys overwrite each other. There are 2.

   ```text
   seen := map[string]bool{}
   for _, w := range []string{"soup", "flan", "soup"} {
       seen[w] = true
   }
   fmt.Println(len(seen))
   ```

8. All three. Each time you go through it, it starts at a random place:

   ```text
   first := map[string]int{}
   for range 1000 {
       for p := range orders {
           first[p]++
           break
       }
   }
   fmt.Println(len(first))
   ```
::::
