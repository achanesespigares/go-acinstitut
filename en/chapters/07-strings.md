---
title: Strings
subtitle: Bytes, letters and runes
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

You order a jamón sandwich (*jamón* is Spanish cured ham) and the kitchen ticket comes out like this: `jamÃ³n`. You typed five letters and the printer has put six. It isn't a typo: it's the clue to this chapter.

For the computer, a text isn't a row of letters, but of **bytes**, numbers from 0 to 255. Ordinary letters take up one. The ó takes up two. If whoever reads them doesn't know that those two go together, they take them for two separate letters, and you get `Ã` and `³`.

## The question

What is inside a string, and how do you go through it letter by letter?

## The idea

A `string` in Go is a **row of bytes that can't be changed**. Internally it looks like a slice: the address of its bytes and how many there are, `len`. There's no `cap`, because it doesn't grow.

Those bytes follow a rule, **UTF-8**, which says how each letter is written:

| Letters | Bytes | Example |
|---|---|---|
| The English ones, digits and common signs | 1 | `a` → `61` |
| With accents, the Spanish ñ, Greek… | 2 | `ó` → `c3 b3` |
| Many more, such as Chinese | 3 | `中` → `e4 b8 ad` |
| Emoji and other rare ones | 4 | `🍤` → `f0 9f 8d a4` |

A letter, with its Unicode number, is what Go calls a **rune**: the type `rune`, which is another name for `int32`. And `byte` is another name for `uint8`. In the viewer you'll see the real names, `int32` and `uint8`.

## Building it

### 1 · A string is bytes

```go
package main

import "fmt"

func main() {
	dish := "croqueta"
	n := len(dish)
	first := dish[0]
	fmt.Println(n, first, string(first))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-1.json","config":{"etiqueta":"string","idea":"Below dish, each letter with its byte in hexadecimal and its position.","titulo":"Eight letters, eight bytes"}}
```

`len` counts **bytes**: 8. And `dish[0]` isn't the letter c, but its byte, 99 (`63` in hexadecimal). To see it as a letter again you have to convert it: `string(first)`.

Look at the bytes of `dish` too: there are 16, two numbers of 8. They're the address where the letters are and how many bytes there are. It's like a slice, but without `cap`.

### 2 · The ó takes up two

:::{tip} Predict
What is `len("jamón")`? And `dish[3]`?
:::

```go
package main

import "fmt"

func main() {
	dish := "jamón"
	n := len(dish)
	b := dish[3]
	fmt.Println(n, b)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-2.json","config":{"etiqueta":"UTF-8","idea":"The ó is a single letter made of two bytes, c3 and b3.","titulo":"The mystery of the jamón"}}
```

Six bytes for five letters. And `dish[3]` is 195, the first byte of the ó, which means nothing on its own. It's the `Ã` on the ticket.

A position in a `string` counts bytes, not letters. As soon as there's an accent in the text, this matters.

### 3 · Letter by letter

`for … range` over a string doesn't go byte by byte: it goes **letter by letter**, and on each pass it gives the position where the letter starts and the rune.

:::{tip} Predict
Which positions will you get?
:::

```go
package main

import "fmt"

func main() {
	dish := "jamón"
	for i, r := range dish {
		fmt.Println(i, string(r))
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-3.json","config":{"etiqueta":"range","idea":"Watch i: how much does it move forward each time?","titulo":"Five passes for six bytes"}}
```

0, 1, 2, 3 and **5**. The ó starts at 3 and takes up 3 and 4, so the n is at 5. Five passes, one per letter. And `r` is the rune: 243 is the number of the ó in Unicode.

### 4 · A string can't be changed

```go
package main

import "fmt"

func main() {
	dish := "jamón"
	dish[0] = 'J'
	fmt.Println(dish)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-4.json","config":{"etiqueta":"does not compile","idea":"Single quotes, 'J', make a rune. Double quotes, \"J\", a string.","titulo":"The capital letter that won't go in","traduce":{"cannot assign to dish[0] (neither addressable nor a map index expression)":"`dish[0]` can't be changed: the bytes of a string are off limits"}}}
```

The bytes of a `string` are read-only. That way, two strings can share the same bytes without any risk of one of them changing the other's bytes. You'll see it in section 6.

### 5 · To change it, a row of runes

You convert it to `[]rune`, which is a slice and can be changed, and then you convert it back to a string.

```go
package main

import "fmt"

func main() {
	dish := "jamón"
	letters := []rune(dish)
	letters[0] = 'J'
	dish = string(letters)
	fmt.Println(dish, len(letters), len(dish))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-5.json","config":{"etiqueta":"[]rune","idea":"In letters, each letter takes up a 4-byte box, whichever letter it is.","titulo":"Jamón, with a capital letter"}}
```

In `letters` there are 5 boxes: one per letter, and the ó fits in one like any other. That's why with runes you can count and change letter by letter. When you go back to `string`, Go writes a new string, somewhere else.

If you only want the bytes, `[]byte(dish)` gives you the 6 of them, in a slice that can be changed too.

### 6 · Slices and additions

:::{tip} Predict
Will `dish` change when something is added to `order`?
:::

```go
package main

import "fmt"

func main() {
	order := "jamón with tomato"
	dish := order[:6]
	order += " and croquetas"
	fmt.Println(dish)
	fmt.Println(order)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-6.json","config":{"etiqueta":"+","idea":"Compare the address of the bytes of dish and of order before and after the +=.","titulo":"The order that grows"}}
```

`order[:6]` is a part of the string, as with slices, but counted **in bytes**: the 6 of `jamón`. It doesn't copy anything: `dish` looks at the same bytes as `order`.

Then, `+=` can't make those bytes longer, because they can't be changed. It makes a new string, somewhere else, and `order` now looks there. `dish` is still looking at the same bytes as ever, which nobody has touched.

### 7 · The toolbox

For working with strings there are two packages that people use all the time: `strings`, for searching, splitting or replacing, and `strconv`, for going from string to number and back.

```go
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	ticket := "3 croquetas"
	parts := strings.Fields(ticket)
	n, _ := strconv.Atoi(parts[0])
	dish := strings.ToUpper(parts[1])
	fmt.Println(n*2, dish)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-7.json","config":{"etiqueta":"strings","idea":"\"3\" isn't the number 3: it's a string of one byte, 33. strconv.Atoi converts it.","titulo":"A double serving"}}
```

`strings.Fields` splits the string at the spaces and gives a `[]string`. `strconv.Atoi` turns `"3"` into the number 3. If the string weren't a number, `Atoi` would return 0 and, in its second result, an error, which here is thrown away with `_`. In chapter 12 you'll learn to check it.

::::{div}
:class: afondo
### 8 · Details for professionals

**Four bytes, one letter.** An emoji takes up four. (*Gambas* are shrimp.)

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	tapa := "gambas 🍤"
	fmt.Println(len(tapa), utf8.RuneCountInString(tapa))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/07-textos-8.json","config":{"etiqueta":"emoji","idea":"Look at how each letter starts: 6x or 7x for the ordinary ones, 20 for the space, f0 for the one with four bytes.","titulo":"A four-byte tapa"}}
```

`utf8.RuneCountInString` counts letters, not bytes: 8, compared with the 11 bytes that `len` gives.

**Each byte says what it is.** In UTF-8, the first byte of a letter says how many it has: if it starts with `0`, one; with `110`, two; with `1110`, three; with `11110`, four. The continuation bytes always start with `10`. That's why, wherever you land in the middle of a text, you know whether you're at the start of a letter or halfway through one.

**Don't add strings in a loop.** Each `+=` writes a new string and copies everything that came before. To make one of 1000 bytes by adding them one at a time, 1 + 2 + … + 1000 = 500,500 bytes are copied. `strings.Builder` keeps adding to a `[]byte` that grows like the slices in chapter 6, and only at the end does it give you the string.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| A string is | bytes in UTF-8 | letters | bytes in UTF-8 |
| `len` of `"jamón"` | 6 | 5 | 6, with `.len()` |
| What is at position 3 | the byte 195 | the letter `ó` | it doesn't compile |
| Letter by letter | `for _, r := range s` | `for c in s` | `for c in s.chars()` |
| Changing a letter | it doesn't compile | `TypeError` | you can't |

Checked with Go 1.27, Python 3.13 and Rust 1.97. Python counts letters; Rust and Go count bytes. Rust won't even let you ask about position 3, because it could land halfway through a letter.
:::

## Connections

- **History.** UTF-8 was designed in a restaurant. One night in September 1992, Ken Thompson drew it on a paper placemat in a New Jersey diner, with Rob Pike watching. Pike tells the story in [the history of UTF-8](https://www.cl.cam.ac.uk/~mgk25/ucs/utf-8-history.txt). Years later, the two of them invented Go with Robert Griesemer: that's why Go is UTF-8 from top to bottom.
- **Math.** UTF-8 is a **prefix code**: no whole letter is the beginning of another one. It's the same property that Huffman codes have, the ones used to compress files, and it's what lets you read without separators. With 4 bytes there's room for more than a million different letters.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/strings","texto":"A string ends where a 0 byte appears, and nobody keeps track of its length."},
{"libro":"rust","ruta":"/capitulos/trozos","texto":"String, which is yours, and &str, a borrowed slice: also in UTF-8."},
{"libro":"python","ruta":"/chapters/strings","texto":"Strings that count letters: len(\"jamón\") gives 5."}
]}
```

## What is still missing

At closing time you want to know how many times each dish has been ordered. With what you know, you'd keep two slices, one with the names and another one with the counts, and for each ticket you'd have to go through the names until you found the dish. With three hundred dishes, three hundred comparisons per ticket. Couldn't you go **straight there, by name**, like someone looking up a word in a dictionary?

## Exercises

1. **Letters and bytes.** How many bytes and how many letters are there in `"albóndigas"` (meatballs)? Check it with `len` and with a `for … range` that counts the passes.

2. **Predict.** What does `fmt.Println(len("ñ"), len("n"), len("🍤"))` print?

3. **In capital letters.** What does `strings.ToUpper("jamón")` give? Does the ó get broken?

4. **Palindrome.** Write `func palindrome(s string) bool`, which says whether a string reads the same backward. Try it with `"racecar"`. Hint: convert it to `[]rune` first.

5. **Initials.** With `strings.Fields`, get the first letter of each word in `"patatas bravas with aioli"`.

6. **Adding up the ticket.** The string `"2 3 5"` holds the servings for three tables. Add them up with `strings.Fields` and `strconv.Atoi`.

::::{div}
:class: afondo
7. **Halfway through a letter.** With `s := "jamón"`, what do `s[3:]` and `s[:4]` print?

8. **A thousand x's.** Write a string of 1000 x's with `strings.Builder` and check its length. How many bytes would have been copied doing it with `+=`?
::::

## Answers

1. 11 bytes and 10 letters: the ó takes up two.

   ```text
   letters := 0
   for range "albóndigas" {
       letters++
   }
   fmt.Println(len("albóndigas"), letters)
   ```

2. `2 1 4`.
3. `JAMÓN`. `strings` works letter by letter, not byte by byte, and the ó turns into Ó.
4. With two positions that move toward each other, as in chapter 6:

   ```text
   func palindrome(s string) bool {
       r := []rune(s)
       for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
           if r[i] != r[j] {
               return false
           }
       }
       return true
   }
   ```

   With `"racecar"` it gives `true`.

5. `pbwa`:

   ```text
   initials := ""
   for _, p := range strings.Fields("patatas bravas with aioli") {
       initials += string([]rune(p)[0])
   }
   ```

6. It gives 10:

   ```text
   sum := 0
   for _, p := range strings.Fields("2 3 5") {
       n, _ := strconv.Atoi(p)
       sum += n
   }
   ```

::::{div}
:class: afondo
7. `s[3:]` prints `ón`: it starts right at the beginning of the ó. `s[:4]` keeps the first byte of the ó, which is nothing on its own, and the terminal shows `jam�`. Go lets you cut wherever you want: making sure it's the beginning of a letter is up to you.
8. `b.Len()` gives 1000:

   ```text
   var b strings.Builder
   for range 1000 {
       b.WriteString("x")
   }
   fmt.Println(b.Len())
   ```

   With `+=`, 1 + 2 + … + 1000 = 500,500 bytes would have been copied.
::::
