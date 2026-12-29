---
title: 'Testing: go test'
subtitle: The tasting, card in hand
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

Every dish on the menu has its **spec card**: a croqueta weighs 30 grams, and it comes out golden and at 70 degrees Celsius on the inside. As long as nobody touches the recipe, you can take it on faith. But the day the oil changes, or the flour, or the cook, the head chef holds a **tasting**: she prepares each dish, weighs it, sticks the thermometer in and compares it with its card. Whatever doesn't match, she writes down, and moves on to the next dish. If a dish comes out raw, there's no point in checking it any further: she sets it aside and goes on to the next one.

She doesn't hold the tasting because she distrusts anybody, but because it's the only way to know, after a change, that everything is still as it was. And she doesn't do it by heart: the card says what has to come out.

## The question

So far, to know whether a program worked, you had to run it and look at what it printed. How do you write a test that checks it on its own, that says exactly what has failed, and that you can repeat with one command every time something changes?

## The idea

| | In the kitchen | In Go |
|---|---|---|
| **the card** | what has to come out | a function `TestX(t *testing.T)`, in a file that ends in `_test.go` |
| **the tasting** | trying all the dishes, one after another | `go test` |
| **write it down and go on** | “it comes out at 65 degrees”, and on to the next point | `t.Errorf`: the test fails, but it goes on |
| **set the dish aside** | if it comes out raw, you don't go on | `t.Fatalf`: the test fails and is cut short there |
| **the card with many rows** | the same check, for each size | a table of cases, and `t.Run` for each row |
| **what nobody tastes** | the dishes that nobody looks at | what **coverage** says that no test has run |

A test is a program that asks a question **you already know the answer to**: “what does `Tip(80)` give?” If the answer isn't the one you expected, the test says so.

From this chapter on, the viewer understands test files: it runs them with `go test -v`, as you would, and shows how the `testing` package calls each test.

## Building it

### 1 · The first test

:::{tip} Predict
This file has no `main`. Who calls `TestTip`? What does `go test -v` print?
:::

```go
package main

import "testing"

func Tip(bill int) int {
	return bill / 10
}

func TestTip(t *testing.T) {
	got := Tip(80)
	if got != 8 {
		t.Errorf("Tip(80) = %d; want 8", got)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/24-pruebas-1.json","config":{"etiqueta":"go test","idea":"A function that asks, and testing that calls it.","titulo":"The first tasting"}}
```

The **`testing`** package calls it. In the files that end in `_test.go`, `go test` looks for the functions that start with `Test` and receive a `*testing.T`, compiles them together with the package into a separate executable, with a `main` that Go writes for you, and gets it running. That `main` calls each test, **each one in its own goroutine** (the lane in the viewer has the same name as the test).

The test does the usual things: it calls `Tip(80)`, stores what it gives in `got` and compares it with what it has to give. Since `Tip` gives 8, the test doesn't call anybody, and it finishes. `testing` prints `--- PASS: TestTip` and, since everything went well, `PASS`. The last line is added by `go test`: the package, and how long it took.

The name `got` is a custom in Go, and so is the message `Tip(80) = …; want 8`: what was called, what it gave and what was expected. When a test fails a year from now, that message is all you'll have.

The `_test.go` files don't go into the normal program: `go build` doesn't look at them. And since this test is in the same package as `Tip`, it could also use what starts with a lowercase letter.

### 2 · When it fails

:::{tip} Predict
`Tip` divides by 10, and the test checks three bills. Which one fails? Does the third one get checked, after a failure?
:::

```go
package main

import "testing"

func Tip(bill int) int {
	return bill / 10
}

func TestTip(t *testing.T) {
	got := Tip(80)
	if got != 8 {
		t.Errorf("Tip(80) = %d; want 8", got)
	}
	got = Tip(95)
	if got != 10 {
		t.Errorf("Tip(95) = %d; want 10", got)
	}
	got = Tip(0)
	if got != 0 {
		t.Errorf("Tip(0) = %d; want 0", got)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/24-pruebas-2.json","config":{"etiqueta":"t.Errorf","idea":"A failure written down, and the test that goes on.","titulo":"Write it down and go on"}}
```

The one for 95 fails: `95 / 10` gives 9 (integer division throws away the decimals, chapter 3), and the tip of 9.50 € would have to round up to 10. At step 10, `t.Errorf` writes down in `t` that the test has failed and prints the message, with the file and the line. But it **doesn't stop it**: the test goes on, and also checks the bill of 0, which is fine.

At the end, `testing` prints `--- FAIL: TestTip` and `FAIL`, and `go test` ends with code 1. That number is what gets checked by the systems that run the tests on their own every time someone pushes a change: 0, all good; anything else, something has broken.

`t.Errorf` is `t.Logf` (print) plus `t.Fail` (write down the failure). That's why you use it when the rest of the test still makes sense: that way you see **all** the failures at once, and not just the first one.

You fix the tip by rounding: `(bill + 5) / 10`. That's what the next sections use.

### 3 · A table of cases

:::{tip} Predict
The cases go in a table, and each one is tested with `t.Run`. How many goroutines are there at once, at most? What is each subtest called?
:::

```go
package main

import "testing"

func Tip(bill int) int {
	return (bill + 5) / 10
}

func TestTip(t *testing.T) {
	cases := []struct {
		name string
		bill int
		want int
	}{
		{"round", 80, 8},
		{"uneven bill", 95, 10},
		{"zero", 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Tip(c.bill)
			if got != c.want {
				t.Errorf("Tip(%d) = %d; want %d", c.bill, got, c.want)
			}
		})
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/24-pruebas-3.json","config":{"etiqueta":"t.Run","idea":"One row of the card, one subtest.","titulo":"The card with rows"}}
```

Up to two at once. `t.Run` starts each row as a **subtest**, in a goroutine all to itself and with its own `t`, and `TestTip` **waits** for it to finish before moving on to the next row (in its lane: “waiting for its subtest”). If a row fails, that subtest fails, and its parent test along with it; the other rows go on.

The name of each subtest is its test's name, a slash and the name of the row: `TestTip/round`, `TestTip/uneven_bill` (spaces become `_`). With that name you can run just one of them:

```text
$ go test -count=1 -v -run TestTip/uneven_bill
=== RUN   TestTip
=== RUN   TestTip/uneven_bill
--- PASS: TestTip (0.00s)
    --- PASS: TestTip/uneven_bill (0.00s)
PASS
ok  	kitchen	…
```

(`-run` takes a regular expression, one for each level separated by `/`: `TestTip/e` picks the two rows that have an `e`, exercise 3.)

The **table of cases** is the most common way of testing in Go: a slice of a `struct` without a name, with what is given and what is expected, and a `for` that goes over them. Adding a case means adding a line. And the `c` of each pass is a different one each time (since Go 1.22, chapter 13), so each subtest sees its own row.

### 4 · Cutting it short or going on

:::{tip} Predict
`Table("4z")` returns an error. The test calls `t.Fatalf` and, below that, it still compares `n`. Does it get to compare it? And does the `defer` at the beginning get done?
:::

```go
package main

import (
	"strconv"
	"testing"
)

func Table(s string) (int, error) {
	return strconv.Atoi(s)
}

func TestTable(t *testing.T) {
	defer func() {
		t.Log("I clear the table")
	}()
	n, err := Table("4z")
	if err != nil {
		t.Fatalf("Table(%q): %v", "4z", err)
	}
	if n != 4 {
		t.Errorf("Table(%q) = %d; want 4", "4z", n)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/24-pruebas-4.json","config":{"etiqueta":"t.Fatalf","idea":"A failure that cuts the test short, and the defer that gets done all the same.","titulo":"Setting the dish aside"}}
```

It doesn't get to compare `n`. `t.Fatalf` writes down the failure, prints the message and **cuts the test short**: it calls `runtime.Goexit`, which ends the test's goroutine right there (step 7). But it isn't a panic, or a `return` halfway through: before it goes, the goroutine does its `defer`s, and that's why `I clear the table` is printed after the failure. Then `testing` moves on to the next test, if there is one.

Comparing `n` after the error would make no sense: with this error, `n` is 0, and the second failure would only be misleading. The rule of thumb: **`Fatalf` when what comes next depends on this** (the file couldn't be opened, it couldn't be read), and `Errorf` for everything else.

A warning from the `testing` documentation: `t.Fatalf` (and `t.FailNow`, which does the same without a message) has to be called from the test's goroutine, never from another one that the test has started. `runtime.Goexit` ends the goroutine **it's called from**: from another one, it would end that one, and the test would go on as if nothing had happened.

To clean up what a test leaves behind there's also `t.Cleanup(f)`: it writes `f` down for when the test finishes, after its `defer`s (exercise 8).

### 5 · What `go test` can do

:::{tip} Predict
Without `-v`, what does `go test` print if everything goes well? And what if you run it twice in a row?
:::

With the code in `tip.go` and the tests in `tip_test.go`, inside a module `kitchen` (all of this is in `checks/24-testing-a`):

**Without `-v`**, if everything goes well, it says hardly anything. In the package's folder, plain `go test`:

```text
$ go test
PASS
ok  	kitchen	…
```

With a list of packages (`./...` means all the ones in the module), just the package's line. And if nothing has changed, the second time it doesn't run anything: `go test` **saves the result** and repeats it, with `(cached)` in place of the time:

```text
$ go test ./...
ok  	kitchen	…
$ go test ./...
ok  	kitchen	(cached)
```

(Only with a list of packages; plain `go test` doesn't save anything. To force it to run, `-count=1`.) If it fails, on the other hand, it always prints what failed, with or without `-v`.

**Coverage.** `-cover` counts how much of the code the tests have run:

```text
$ go test -count=1 -cover
PASS
coverage: 40.0% of statements
ok  	kitchen	…
```

Only 40%: in `tip.go` there's also a function `Shorten`, and no test calls it (exercise 4 gets to 100%). With `-coverprofile=c.out` and `go tool cover -html=c.out` you can see in color, line by line, what has been run. But just because a line has been run doesn't mean it's right: 100% is no guarantee, and 40% is certainly a warning.

**`go vet`, built in.** Before it runs the tests, `go test` applies part of `go vet` (chapter 15): only the checks that are almost never wrong. A test with `t.Errorf("Tip(80) = %d", "eight")` doesn't even run:

```text
$ go test -count=1
# kitchen
# [kitchen]
./vet_test.go:6:22: (*testing.common).Errorf format %d has arg "eight" of wrong type string
FAIL	kitchen [build failed]
```

**From outside.** A test file can declare `package kitchen_test`: then it's another package, which imports `kitchen` and only sees what starts with a capital letter, the way whoever uses it would (chapter 23). If it tries to use `round`, the unexported helper function:

```text
# kitchen_test [kitchen.test]
./outside_test.go:13:14: name round not exported by package kitchen
FAIL	kitchen [build failed]
```

**Helpers.** If several tests repeat the same check, you move it to a function, `check(t, 94, 10)`. But then the failure message points to the line inside `check`, which is the same for all of them: `helper_test.go:7`. With `t.Helper()` at the beginning of `check`, it points to the line of the test that called it, which is the one that matters: `helper_test.go:14`.

And a folder called **`testdata`** is for whatever the tests need (sample files): `go` doesn't look at it when compiling.

::::{div}
:class: afondo
### 6 · Examples that get checked

:::{tip} Predict
A function `ExampleTip` prints `Tip(95)`, and below that it has the comment `// Output: 10`. Is it just documentation?
:::

```go
func ExampleTip() {
	fmt.Println(Tip(95))
	// Output: 10
}

func ExampleShorten() {
	fmt.Println(Shorten("croquetas"))
	// Output: croq
}
```

No: `go test` runs it, picks up what it prints and compares it with the comment, letter by letter. If it doesn't match, it fails, and says what came out and what was expected:

```text
$ go test -count=1 -run Example -v
=== RUN   ExampleTip
--- PASS: ExampleTip (0.00s)
=== RUN   ExampleShorten
--- FAIL: ExampleShorten (0.00s)
got:
cro
want:
croq
FAIL
```

`Shorten` leaves three **bytes**, not four letters: the example was wrong, and `go test` caught it. That's why the examples in Go's documentation don't go stale: if the code changes and the example no longer gives what it says, the test fails. And the documentation at `pkg.go.dev` shows them next to the function they name, `Tip` in `ExampleTip`.

Without the comment `// Output:`, the example is compiled but not run. With `// Unordered output:`, it's compared without looking at the order of the lines, for what comes out of a map.
::::

::::{div}
:class: afondo
### 7 · Let the machine look for it: *fuzzing*

:::{tip} Predict
`Shorten` cuts a dish down to its first three bytes. The tests with `"croquetas"` and `"egg"` pass. Is there any dish that makes it fail?
:::

Instead of writing the cases one by one, you can write a **property**, something that has to hold for any input, and let Go make up the inputs. Here: if the dish is valid UTF-8, the shortened version has to be too (chapter 7).

```go
func FuzzShorten(f *testing.F) {
	f.Add("croquetas")
	f.Add("egg")
	f.Fuzz(func(t *testing.T, dish string) {
		if !utf8.ValidString(dish) {
			t.Skip()
		}
		if a := Shorten(dish); !utf8.ValidString(a) {
			t.Errorf("Shorten(%q) = %q, which isn't UTF-8", dish, a)
		}
	})
}
```

With a normal `go test`, only the inputs from `f.Add` (the “seed”) are tried, and they pass. With `go test -fuzz=FuzzShorten`, Go starts changing those inputs like mad, taking out, putting in and swapping bytes, and keeps the ones that take the program to new places. When this chapter was written, in a tenth of a second it found this:

```text
--- FAIL: FuzzShorten (0.09s)
    --- FAIL: FuzzShorten (0.00s)
        receipt_test.go:16: Shorten("00ŋ") = "00\xc5", which isn't UTF-8

    Failing input written to testdata/fuzz/FuzzShorten/22ebf1f77441e4ec
    To re-run:
    go test -run=FuzzShorten/22ebf1f77441e4ec
```

`ŋ` takes up two bytes, and the cut splits it down the middle: half a letter. (It uses randomness: you'll get a different string, but with the same thing in it.) The good part is that it saves the input in `testdata`, and from then on a normal `go test` **always** tries it, without any randomness:

```text
$ go test -count=1 -run FuzzShorten
--- FAIL: FuzzShorten (0.00s)
    --- FAIL: FuzzShorten/22ebf1f77441e4ec (0.00s)
        fuzz_test.go:16: Shorten("00ŋ") = "00\xc5", which isn't UTF-8
FAIL
```

The fix is to count letters and not bytes: `[]rune(dish)` (exercise 5). *Fuzzing* arrived in Go 1.18, and Go was the first major language to bring it inside its own tool.

But it doesn't find everything. With `Tip` and the property “if the bill isn't negative, the tip isn't either”, the same *fuzzing* ran for 30 seconds, more than two million tests, without finding anything. And there are bills that make it fail (exercise 7): they're so close to the edge that chance doesn't get there.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| A test | `func TestX(t *testing.T)` in a `_test.go` | a method `test_x` of a `unittest.TestCase` class | a function with `#[test]` |
| Checking | `if got != want { t.Errorf(…) }`: no comparison functions | `self.assertEqual(got, want)` | `assert_eq!(got, want)` |
| When it fails | `Errorf` goes on; `Fatalf` cuts it short | `assertEqual` cuts the test short (inside `subTest`, only that case) | `assert_eq!` cuts the test short: it's a panic |
| Several cases | a table and `t.Run` | `with self.subTest(…)` | a loop, or a third-party package |
| Examples that are checked | `ExampleX` with `// Output:` | `doctest`, in the documentation | the examples in `///`, which `cargo test` runs |
| Made-up inputs | `go test -fuzz`, built in | Hypothesis, a third-party package | `cargo fuzz`, a third-party tool |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** Automated tests as we know them come from Smalltalk: Kent Beck described his small testing framework in “Simple Smalltalk Testing” (*The Smalltalk Report*, October 1994). As Martin Fowler tells it, the version for Java, **JUnit**, was born on a flight from Zurich to Atlanta, on the way to the 1997 OOPSLA conference, with Beck and Erich Gamma programming together ([“Xunit”](https://martinfowler.com/bliki/Xunit.html)). Go didn't copy that family: it has no `assert`, just `if` and `t.Errorf`, so that a test is ordinary code. And *fuzzing* arrived with Go 1.18, on March 15, 2022 ([“Go 1.18 is released!”](https://go.dev/blog/go1.18)).
- **Math.** A test checks **one** case: it's a “there exists”. What you want to know is a “for all”: for every bill, the tip is right. No number of cases turns one into the other (that's why Dijkstra used to say that testing can show the presence of bugs, but never their absence). A property, like the one for *fuzzing*, is closer to the “for all”, but it's checked with a sample.
- **Back of the envelope.** Why does *fuzzing* find half a letter right away, and not the bill that overflows? There are $2^{24}$ strings of three bytes, some 16.8 million: at the 70,000 tests per second it managed on this computer, it would go through all of them in 4 minutes. There are $2^{63}$ `int` bills from 0 up: at the same rate, more than 4 million years. And only the 5 largest fail.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/pruebas","texto":"In Rust, cargo test, and Clippy, the red pencil in the margin."},
{"libro":"python","ruta":"/chapters/testing-and-debugging","texto":"In Python, testing and debugging: assert, unittest and the tracebacks of the errors."},
{"libro":"haskell","ruta":"/capitulos/quickcheck","texto":"In Haskell, QuickCheck: properties with made-up inputs, the ancestor of fuzzing."},
{"libro":"c","ruta":"/chapters/testing","texto":"In C there's nothing built in: you put the tests together by hand."}
]}
```

## What is still missing

Tests say whether the code does **what it should**. But two versions can do the same thing and take very different amounts of time: which of the two versions of `Shorten`, the one with bytes or the one with letters, is faster, and by how much? Looking at the clock once doesn't help: each run takes a slightly different time. To measure for real, `go test` has another kind of function, **benchmarks**, `BenchmarkX` (chapter 25).

## Exercises

1. **Predict.** Two tests with the same two checks, both of which fail: one with `t.Errorf` in both, and the other with `t.Fatalf` in the first. How many messages does each one print?

2. **Write** `TestShorten` with a table of cases and `t.Run`: `"egg"` gives `"egg"`, `"croquetas"` gives `"cro"` and `"té"` gives `"té"`. Does it pass? What are the subtests called?

3. **Predict.** With the rows `round`, `uneven bill` and `zero`, which subtests does `go test -v -run TestTip/e` run?

4. **Coverage.** With the tests from exercise 2, plus one for `Tip`, what coverage does `go test -cover` give?

5. **Write** a test that checks that `Shorten("piña")` gives `"piñ"`. Does it pass? Fix `Shorten` so that it counts letters.

6. **Write** an example, `ExampleShorten`, that shows `Shorten("croquetas")` and `Shorten("egg")`, with its `// Output:`.

::::{div}
:class: afondo
7. **On the edge.** *Fuzzing* didn't find any bill with a negative tip. Think about it (chapter 3): for which bills, from 0 up, is `(bill + 5) / 10` negative? Write a test that proves it, with `math.MaxInt`.

8. **Predict.** In what order are the lines printed?

   ```text
   func TestCleanUp(t *testing.T) {
       t.Cleanup(func() { t.Log("1: I wash the dishes") })
       defer func() { t.Log("2: I turn off the heat") }()
       t.Cleanup(func() { t.Log("3: I clear the table") })
       t.Fatal("it's burned")
       t.Log("4: I plate it")
   }
   ```
::::

## Answers

1. The one with `t.Errorf` prints both messages; the one with `t.Fatalf`, only the first, because the test is cut short there:

   ```text
   --- FAIL: TestErrorf (0.00s)
       kitchen_test.go:7: Tip(80) = 8; want 9
       kitchen_test.go:10: Tip(95) = 10; want 11
   --- FAIL: TestFatalf (0.00s)
       kitchen_test.go:16: Tip(80) = 8; want 9
   ```

2. For example:

   ```text
   func TestShorten(t *testing.T) {
       cases := []struct{ dish, want string }{
           {"egg", "egg"},
           {"croquetas", "cro"},
           {"té", "té"},
       }
       for _, c := range cases {
           t.Run(c.dish, func(t *testing.T) {
               if got := Shorten(c.dish); got != c.want {
                   t.Errorf("Shorten(%q) = %q; want %q", c.dish, got, c.want)
               }
           })
       }
   }
   ```

   It passes: `"té"` is three bytes, and it isn't cut. The subtests are `TestShorten/egg`, `TestShorten/croquetas` and `TestShorten/té`.

3. `TestTip/uneven_bill` and `TestTip/zero`: `e` is looked for anywhere in the name, not just at the beginning, and `round` doesn't have one.

4. `coverage: 100.0% of statements`: now both branches of `Shorten` are run, and `Tip` too.

5. It doesn't pass: `Shorten("piña") = "pi\xc3"; want "piñ"`. The `ñ` is two bytes. Fixed:

   ```text
   func Shorten(dish string) string {
       letters := []rune(dish)
       if len(letters) <= 3 {
           return dish
       }
       return string(letters[:3])
   }
   ```

6. For example:

   ```text
   func ExampleShorten() {
       fmt.Println(Shorten("croquetas"))
       fmt.Println(Shorten("egg"))
       // Output:
       // cro
       // egg
   }
   ```

7. For the five largest ones, from `math.MaxInt - 4` to `math.MaxInt`: when you add 5, the `int` goes past the maximum and wraps around to the negatives (chapter 3). `Tip(math.MaxInt)` gives `-922337203685477580`. A test with `math.MaxInt - 5`, `math.MaxInt - 4` and `math.MaxInt` fails for the last two. One way to fix it: `bill/10 + (bill%10+5)/10`, which never adds up anything big.

8. `it's burned`, `2: I turn off the heat`, `3: I clear the table`, `1: I wash the dishes`. `4: I plate it` isn't printed: `t.Fatal` cuts the test short. First the goroutine's `defer`s are done, and then, once the test has finished, the `t.Cleanup`s, from the last one written down to the first.
