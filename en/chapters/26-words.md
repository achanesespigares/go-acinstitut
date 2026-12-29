---
title: 'Project: counting words, with goroutines'
subtitle: The printing house in Barcelona
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In the second part of *Don Quixote* (chapter LXII), Don Quixote is walking through Barcelona and sees, written over a door, “Books printed here”. He has never seen a printing house, so in he goes. Inside, each typesetter is at his case with his sheet, and Don Quixote sees them, in Cervantes' words, “drawing sheets in one place, correcting in another, setting up type here, revising there” (the translation is John Ormsby's, from 1885). A single typesetter doesn't make a book: it's split into **sheets**, each one works on his own sheet at the same time as the others, and in the end it all comes together in one book.

In this project, the book is *Don Quixote* itself, in the original Spanish, and the job is counting its words: how many there are, how many different ones and which ones come up the most. First a single typesetter will do it: one goroutine, the one for `main`. Then it will be split into sheets, each one in its own goroutine, with a condition that any typesetter knows: **you don't cut a sheet in the middle of a word**.

## The question

How many words does *Don Quixote* have, and which ones come up the most? And if you split the book between two goroutines, do you finish counting earlier? How much earlier?

## The idea

| | In the printing house | In Go |
|---|---|---|
| **the original** | the whole book, on the table | `os.ReadFile("quijote.txt")`: all of its bytes, all at once |
| **the words** | whatever is between blanks and punctuation | `strings.FieldsFunc`, cutting where there's no letter (`unicode.IsLetter`), and in lowercase |
| **the count** | a tally mark per word, in a table | a `map[string]int` (chapter 8) |
| **the final list** | from the most repeated to the least | `slices.SortFunc` |
| **the sheets** | each typesetter with his part | one goroutine per piece, and a channel to return what it has counted (chapters 16 and 20) |
| **not splitting a word** | cutting at a blank | moving the cut forward to something that isn't a letter, without splitting its bytes (chapter 7) |

The text, the rules and the output are the same as in the C, Rust and Haskell books in this collection, so that they can be compared. The text is `textos/quijote.txt`: the transcription from [Project Gutenberg](https://www.gutenberg.org/ebooks/2000) (eBook #2000), in the public domain, without its notices at the beginning and at the end, in UTF-8 and with 2,168,288 bytes. A **word** is a run of letters, in lowercase and with its accents (`á` isn't `a`). Everything else cuts: blanks, punctuation, dashes and numbers. And the output has to be exactly this (`que` is “that”, `de` is “of” and `y` is “and”):

```text
383633 words, 22943 different
  20769 que
  18410 de
  18272 y
  10492 la
   9876 a
   8285 en
   8265 el
   6346 no
   4769 los
   4752 se
```

## Building it

### 1 · The words in a phrase

:::{tip} Predict
Which words come out of `"¡Él, SEÑOR! Él."` (“Him, SIR! Him.”)? How many?
:::

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func notLetter(r rune) bool {
	return !unicode.IsLetter(r)
}

func main() {
	phrase := "¡Él, SEÑOR! Él."
	lower := strings.ToLower(phrase)
	words := strings.FieldsFunc(lower, notLetter)
	fmt.Println(len(words), words)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/26-palabras-1.json","config":{"etiqueta":"FieldsFunc","idea":"Cutting where there's no letter.","titulo":"A phrase into words"}}
```

Three: `él`, `señor` and `él`. First, `strings.ToLower` turns the whole text into lowercase, with its `É` and its `Ñ`, which take up two bytes in UTF-8 (chapter 7). Then, `strings.FieldsFunc` goes over it **letter by letter**, not byte by byte, and asks `notLetter` about each one: where it says `true`, it cuts. What is left between two cuts is a word. Cuts in a row (`, ` or `! `) don't leave empty words: `FieldsFunc` skips them.

What counts as a letter is decided by `unicode.IsLetter`, with the Unicode rules. The project's common specification says something shorter: from `a` to `z`, from `A` to `Z`, and whatever goes from `À` to `ÿ` except `×` and `÷`. With this book it makes no difference, because it doesn't have a single letter from outside that list (the characters that aren't ASCII are `í ó á é — ñ ú ¿ ¡ » É ü « Á Í Ú Ó ï ù Ñ à`). With a book in Greek, it would.

### 2 · Counting and sorting

:::{tip} Predict
In what order do `the`, `inn`, `hills`, `plain` and `and` come out?
:::

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Pair struct {
	Word  string
	Times int
}

func main() {
	words := strings.Fields("the inn and the hills and the plain")
	counts := map[string]int{}
	for _, p := range words {
		counts[p]++
	}
	pairs := []Pair{}
	for p, n := range counts {
		pairs = append(pairs, Pair{p, n})
	}
	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Or(cmp.Compare(b.Times, a.Times), strings.Compare(a.Word, b.Word))
	})
	fmt.Println(pairs)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/26-palabras-2.json","config":{"etiqueta":"map and SortFunc","idea":"A tally mark per word, and the list from highest to lowest.","titulo":"The table of tally marks"}}
```

`the` (3), `and` (2) and then `hills`, `inn` and `plain`, all three with 1. Counting is the `counts[p]++` from chapter 8: if the word isn't there, the map gives 0 and 1 is added to it.

A map has no order (chapter 8), so for the list everything goes into a slice of pairs, and it's sorted with `slices.SortFunc`. The comparison function returns a negative number if `a` goes before `b`, a positive one if it goes after and 0 if it makes no difference. First it compares `Times`, **backward** (`b` with `a`), so that the list goes from most to least. If they tie, `cmp.Or` moves on to the second comparison: the one for the strings, in the order of their bytes, which is what the specification asks for (the `strcmp` from the C book). That's why `hills` goes before `inn`, and `inn` before `plain`.

### 3 · The whole book

:::{tip} Predict
The program reads 2,168,288 bytes. How long will it take to count them? How much memory will it ask for?
:::

With the pieces from sections 1 and 2, and `os.ReadFile` to read the file:

```go
package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

func notLetter(r rune) bool {
	return !unicode.IsLetter(r)
}

func countWords(text string) map[string]int {
	counts := map[string]int{}
	for _, p := range strings.FieldsFunc(strings.ToLower(text), notLetter) {
		counts[p]++
	}
	return counts
}

type Pair struct {
	Word  string
	Times int
}

func sortWords(counts map[string]int) []Pair {
	pairs := make([]Pair, 0, len(counts))
	for p, n := range counts {
		pairs = append(pairs, Pair{p, n})
	}
	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Or(cmp.Compare(b.Times, a.Times), strings.Compare(a.Word, b.Word))
	})
	return pairs
}

func main() {
	book, err := os.ReadFile("quijote.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	counts := countWords(string(book))
	total := 0
	for _, n := range counts {
		total += n
	}
	fmt.Printf("%d words, %d different\n", total, len(counts))
	for _, p := range sortWords(counts)[:10] {
		fmt.Printf("%7d %s\n", p.Times, p.Word)
	}
}
```

With `go run words.go`, next to `quijote.txt`, it prints **exactly** the output in the specification, `383633 words, 22943 different` and the first ten. It has been checked with `diff` against the reference program in Python, and it's the same one that the C and Rust books give. If the file isn't there, `os.ReadFile` returns an error, and the program prints `open quijote.txt: no such file or directory` and ends with code 1 (chapter 12).

`os.ReadFile` returns `[]byte`, and `string(book)` converts it into a string. That conversion **doesn't check** that the bytes are valid UTF-8: if they aren't, when you go over them you get `U+FFFD` runes (chapter 7), which aren't letters, and which cut words. With this file that doesn't happen.

How long does it take? With what you know from chapter 25, you write a benchmark with `b.Loop` that calls `countWords` with the book already read. On this computer (the Xeon at 2.3 GHz, with two cores), the median of ten measurements:

```text
List-2        65.93m ± 13%    43.60Mi ± 0%    177 allocs/op
```

About **66 milliseconds**, and **almost 44 MiB** asked of the fridge: twenty times what the book takes up. The memory profile (`-memprofile`) says where they come from: `strings.FieldsFunc` asks for 91% of them. To return the list of the 383,633 words, it keeps growing it with `append` (chapter 6), and every time the list runs out of room, it copies all of it to a bigger place. The final list alone takes up 383,633 × 16 bytes, about 6 MB. And all that to use it once and throw it away.

### 4 · Without making the list

:::{tip} Predict
Now `for p := range` loops over `strings.FieldsFuncSeq`, which doesn't return a list. When is `notLetter` called: all at the beginning, or little by little?
:::

```go
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func notLetter(r rune) bool {
	return !unicode.IsLetter(r)
}

func main() {
	phrase := "¡Él, SEÑOR! Él."
	counts := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(phrase), notLetter) {
		counts[p]++
	}
	fmt.Println(counts)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/26-palabras-3.json","config":{"etiqueta":"FieldsFuncSeq","idea":"Asking for the next word only when it's needed.","titulo":"One word at a time"}}
```

Little by little. `strings.FieldsFuncSeq` (Go 1.24) doesn't make any list: it returns an **iterator** (chapter 13). The `for` asks it for a word, the iterator looks at letters (calling `notLetter`) until it has one, gives it to the body of the `for`, which counts it, and only then goes on to look for the next one. At any given moment there's **one** word, and it's a piece of the text in lowercase: not even its bytes are copied.

In `countWords`, the change is one line:

```go
for p := range strings.FieldsFuncSeq(strings.ToLower(text), notLetter) {
	counts[p]++
}
```

And measured as before:

```text
List-2        65.93m ± 13%    43.60Mi ± 0%    177 allocs/op
Iterator-2    23.68m ±  1%     3.737Mi ± 0%   147 allocs/op
```

Almost **three times faster**, and with twelve times less memory: about 2 MB for the text in lowercase and whatever the map needs to grow. The time you save is the time spent copying the list again and again, and the collector's, which no longer has to sweep it up (chapter 22). The output is the same, word for word.

One consequence of not copying: the keys of the map are pieces of the text in lowercase, so as long as the map exists, the whole text stays in the fridge (like the `small` from chapter 22). Here it doesn't matter, because the program ends right away.

### 5 · Two typesetters

:::{tip} Predict
Two goroutines count one sheet each and send their map through the same channel. Which one gets to `main` first? Does it matter?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"strings"
	"unicode"
)

func notLetter(r rune) bool {
	return !unicode.IsLetter(r)
}

func countWords(text string) map[string]int {
	counts := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(text), notLetter) {
		counts[p]++
	}
	return counts
}

func typesetter(sheet string, sheets chan<- map[string]int) {
	counts := countWords(sheet)
	sheets <- counts
}

func main() {
	runtime.GOMAXPROCS(1)
	text := "Sí, no; sí."
	half := 4
	sheets := make(chan map[string]int)
	go typesetter(text[:half], sheets)
	go typesetter(text[half:], sheets)
	total := map[string]int{}
	for range 2 {
		part := <-sheets
		for p, n := range part {
			total[p] += n
		}
	}
	fmt.Println(total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/26-palabras-4.json","config":{"etiqueta":"sheets","idea":"Each one counts its own sheet, and main puts the counts together.","titulo":"Two typesetters, two sheets","nombres":{"typesetter":"typesetter 1"}}}
```

The **second** typesetter's sheet gets there first: in the viewer there's only one burner (`runtime.GOMAXPROCS(1)`, so that the trace always comes out the same), and the last goroutine to be started cuts in line (chapter 21). And it doesn't matter: adding gives the same result in any order, so `total` ends up with `sí: 2` and `no: 1` whichever gets there first. That's the beauty of splitting it up this way: each typesetter works **only with what is his**, in his own map, without touching anything that another one touches, and the only thing they share is the channel (the motto from chapter 16: don't communicate by sharing memory; share memory by communicating).

With several cores, for real, the two typesetters count at the same time. For the whole book, with `k` sheets cut where they should be (the `cut` from section 7):

```go
func countIn(text string, k int) map[string]int {
	sheets := make(chan map[string]int)
	start := 0
	for j := 1; j <= k; j++ {
		end := len(text)
		if j < k {
			end = cut(text, max(start, j*len(text)/k))
		}
		go func(piece string) { sheets <- countWords(piece) }(text[start:end])
		start = end
	}
	total := map[string]int{}
	for range k {
		for p, n := range <-sheets {
			total[p] += n
		}
	}
	return total
}
```

It's the splitting up and the merging from chapter 20 (*fan-out* and *fan-in*), with an unbuffered channel: each typesetter waits with his map in hand until `main` picks it up. With 1, 2, 3, 4 and 8 sheets, the count comes out **identical** to a single typesetter's, word for word.

### 6 · How much earlier?

:::{tip} Predict
This computer has two cores. With two sheets, will it take half the time? And with four?
:::

Ten measurements of each one, with `benchstat` (chapter 25):

```text
           │ benchmarks.txt │
           │     sec/op     │
Iterator-2     23.68m ±  1%
Sheets/1-2     26.23m ±  2%
Sheets/2-2     16.65m ±  1%
Sheets/4-2     17.30m ±  7%
```

With two sheets, **16.7 ms**: 1.4 times faster than the iterator without goroutines, not 2. And with four you gain nothing more: there are only two cores, so two of the four typesetters wait their turn (chapter 21), and splitting it up further only adds work.

Why isn't it half? `Sheets/1` tells you part of it: with a single sheet, the same work takes 2.5 ms more than the iterator, which is what it costs to **put together** the counts in `total`, something `main` does on its own, at the end. That part isn't split up. And the two typesetters share the memory, the cache and the collector. It's Amdahl's law from chapter 21: whatever isn't split up sets the limit.

All in all, counting all of *Don Quixote*, from one end to the other, takes less than 17 thousandths of a second on this computer. The reference program in Python, the one from the specification, takes about 0.2 seconds.

::::{div}
:class: afondo
### 7 · Cutting without splitting

:::{tip} Predict
In `"la ñora cabe"` (“the ñora fits”; a ñora is a small dried pepper), byte 4 is in the middle of the `ñ`. What does `text[:4]` print? Where does `cut` cut?
:::

```go
package main

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

func cut(text string, i int) int {
	for i < len(text) && !utf8.RuneStart(text[i]) {
		i++
	}
	for i < len(text) {
		r, n := utf8.DecodeRuneInString(text[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}

func main() {
	text := "la ñora cabe"
	fmt.Printf("%q %q\n", text[:4], text[4:])
	end := cut(text, 4)
	fmt.Printf("%q %q\n", text[:end], text[end:])
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/26-palabras-5.json","config":{"etiqueta":"cut","idea":"Moving the cut forward to something that isn't a letter.","titulo":"A cut that doesn't split anything"}}
```

`text[:4]` is `"la \xc3"`: the first byte of the `ñ` and nothing else (chapter 7). `cut` fixes it in two steps. First it moves forward to the beginning of a letter: `utf8.RuneStart` says whether a byte **starts** a letter (the ones in the middle in UTF-8 are `10xxxxxx`). Then, as long as what is there is a letter, it keeps going: that way it doesn't split a word. It stops at the blank in byte 8, and the sheets are `"la ñora"` and `" cabe"`.

With the whole book it happens for real. The exact middle of the 2,168,288 bytes is 1,084,144, and it lands in the middle of “puede **c|aber** en” (“can fit in”). If you cut there, out come `c` and `aber`: **383,634 words and 22,944 different**, one too many in each count. `cut` moves forward to 1,084,148, the blank after `caber`, and the count comes out right. They're the same numbers that the Rust book found with its program: two languages, the same book and the same bug, at the same byte.

A bug like this is one of the worst kind: nothing breaks, the program doesn't complain, and the output looks right. You only see it if you compare it with a single typesetter's count, word for word.
::::

::::{div}
:class: afondo
### 8 · One map for everybody

:::{tip} Predict
What if the two typesetters write to the **same** map, without a channel? And what if you put a lock on it?
:::

Without a lock, it breaks:

```go
counts := map[string]int{}
for _, piece := range []string{text[:1084148], text[1084148:]} {
	wg.Go(func() {
		for p := range strings.FieldsFuncSeq(strings.ToLower(piece), notLetter) {
			counts[p]++ // both goroutines at once
		}
	})
}
```

On this computer, three times out of three, Go stops the program with `fatal error: concurrent map writes` (chapter 8): a map can't be written to from two goroutines at the same time. And `go run -race` sees it even if it doesn't break, with its `WARNING: DATA RACE` (chapter 18). `go vet`, on the other hand, doesn't say anything: the race only exists at runtime.

With a `sync.Mutex` around `counts[p]++`, the count comes out right. But measure it:

```text
Locked/1-2   26.20m ± 4%
Locked/2-2   28.23m ± 5%
```

With two goroutines it's **slower** than with one, and slower than without goroutines. Each word asks for the lock: 383,633 times, for a job (adding 1) that is much shorter than what it costs to ask for it. The two typesetters spend their time waiting for each other. Giving each one his own map, and putting the maps together at the end, wins: when it comes to sharing, the less and the less often, the better.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Reading the book | `os.ReadFile`: bytes; `string(…)` doesn't check the UTF-8 | `open(…, encoding="utf-8").read()`: it decodes it and checks it | `fs::read_to_string`: it checks it |
| Splitting | `strings.FieldsFunc`, or `FieldsFuncSeq` without a list | `c.isalpha()`, and `split()` | `split(\|c\| !c.is_alphabetic())`, and taking out the empty ones |
| Counting | `map[string]int` and `counts[p]++` | `collections.Counter` | `HashMap` and `entry` |
| Each word | a piece of the text, without copying | a new string | a `&str` borrowed from the text |
| Splitting up the work | goroutines and a channel | with the GIL, threads don't count at the same time: processes, or the Python without the GIL | `thread::scope` |

The output of all three is the same, character by character. Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** In the same chapter LXII, Don Quixote sees that in the printing house they're correcting a book called “The Second Part of the Ingenious Gentleman Don Quixote of La Mancha”, “by one of Tordesillas”. It's the false sequel that Alonso Fernández de Avellaneda published in 1614, while Cervantes was writing his own, which came out in 1615: Cervantes puts the false book inside his own to make fun of it. And splitting up a job into pieces, counting each piece separately and putting the counts together is exactly **MapReduce**, the system Google used to process its data on thousands of machines at once: the example that Dean and Ghemawat's article starts with ([OSDI 2004](https://research.google/pubs/mapreduce-simplified-data-processing-on-large-clusters/)) is counting the words in many documents.
- **Math.** **Zipf's law**: the word in place $r$ appears about $C/r$ times, so the place multiplied by the number of times always gives more or less the same. In *Don Quixote*: $2 \cdot 18{,}410 = 36{,}820$, $10 \cdot 4752 = 47{,}520$, $100 \cdot 388 = 38{,}800$ and $1000 \cdot 36 = 36{,}000$. Only `que` gets away, with 20,769. And 11,151 words, almost half of the different ones, appear just once.
- **Back of the envelope.** If with two cores it comes out 1.4 times faster, how much of the work is split up? With Amdahl, $1 / ((1-p) + p/2) = 1.42$ gives $p \approx 0.6$: 40% hasn't been split up, or has been split up badly. With a hundred cores, that 40% would leave the program, at most, 2.5 times faster.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/words","texto":"In C, the same project: reading the file by hand, a hash table that grows and freeing it all."},
{"libro":"rust","ruta":"/capitulos/palabras","texto":"In Rust, translating the program from C, without copies and with two threads."},
{"libro":"haskell","ruta":"/capitulos/palabras","texto":"In Haskell, the same book counted with pure functions."},
{"libro":"python","ruta":"/chapters/dictionaries","texto":"In Python, dictionaries, and Counter for counting."}
]}
```

## What is still missing

Here everything was in its place from the beginning: the whole book, in a file, and the program knew how much work there was before it started. What if you don't know when things are going to arrive, or how many, or from whom? Several people connected over the network, each one writing whenever they like, and everything that one of them writes has to get to the rest. It's the last project (chapter 27): **a live chat**, with a goroutine for each person and a channel in the middle.

## Exercises

1. **Predict.** With the program from section 1 and the phrase `"¿Quién? ¡Yo, Sancho Panza!"` (“Who? Me, Sancho Panza!”), what does it print?

2. **Look it up.** How many times do `quijote`, `sancho`, `dulcinea` and `rocinante` (Don Quixote's horse) appear in the book? And `go`?

3. **Write.** How many words appear just once? Which is the longest one, counting letters (`utf8.RuneCountInString`)?

4. **Run it.** With 3 sheets, on which bytes do the cuts land? How far do they move from the exact third?

5. **Zipf.** For places 1, 2, 10, 100 and 1000 on the list, print the word, how many times it appears and the place multiplied by that number.

6. **Break it.** Take out the first loop from `cut`, the one with `utf8.RuneStart`. Where does it now cut `"la ñora cabe"` at byte 4? Which words come out when you count the two sheets?

::::{div}
:class: afondo
7. **Measure.** Why don't you gain anything with 4 sheets on this computer? What number of sheets makes sense on yours? Hint: `runtime.NumCPU()`.

8. **Explain.** With the lock from section 8, two goroutines take longer than one. What would you change so that each one asked for the lock just once?
::::

## Answers

1. `4 [quién yo sancho panza]`: `¿`, `?`, `¡`, `,` and `!` aren't letters, and `Q`, `Y`, `S` and `P` become lowercase.

2. `quijote` 2241, `sancho` 2174, `dulcinea` 286 and `rocinante` 207 (in lowercase, which is how the program counts). `go` doesn't appear even once.

3. 11,151 appear just once. The longest one is `bienintencionadamente` (“with good intentions”), with 21 letters (and 21 bytes: it has no accents).

4. The exact third is byte 722,762 and the cut lands on 722,766; two thirds is byte 1,445,525, and the cut lands on 1,445,530. They move 4 and 5 bytes: whatever is left of the word they landed in.

5. 1 · `que` 20,769 → 20,769; 2 · `de` 18,410 → 36,820; 10 · `se` (“himself”, “herself”) 4752 → 47,520; 100 · `mis` (“my”) 388 → 38,800; 1000 · `obligado` (“obliged”) 36 → 36,000.

6. At 4. `utf8.DecodeRuneInString` with a byte from the middle of a letter returns `U+FFFD`, which isn't a letter, so `cut` believes that it's already in a good place. The sheets are `"la \xc3"` and `"\xb1ora cabe"`, and what gets counted is `la`, `ora` and `cabe`: the `ñora` has been lost without anything complaining.

7. Because there are only two cores: with four goroutines counting, two are always waiting their turn, and all you add is more splitting up and putting together. In general, as many sheets as cores the program can use (`runtime.GOMAXPROCS(0)`, which is normally `runtime.NumCPU()`): more doesn't help in a job that only uses the processor.

8. Have each goroutine count in its own map, without a lock, and at the end ask for the lock **once** to add its map to the shared one. It's almost the same thing that `countIn` does with the channel: the channel is also a way of taking turns, but only once per sheet.
