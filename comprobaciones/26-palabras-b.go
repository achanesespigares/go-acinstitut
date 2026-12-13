// Capítulo 26: el contador con iterador y con pliegos (apartados 5 a 9) sobre el libro entero, los
// datos de los ejercicios y las medidas. Los tiempos cambian de una máquina a otra: solo se escriben
// las comparaciones que ganan por mucho.
package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

// la versión del apartado 4, con la lista entera
func contarLista(texto string) map[string]int {
	cuenta := map[string]int{}
	for _, p := range strings.FieldsFunc(strings.ToLower(texto), noLetra) {
		cuenta[p]++
	}
	return cuenta
}

// la del apartado 5, con el iterador
func contar(texto string) map[string]int {
	cuenta := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(texto), noLetra) {
		cuenta[p]++
	}
	return cuenta
}

// apartado 8: dónde se puede cortar sin partir una letra ni una palabra
func corte(texto string, i int) int {
	for i < len(texto) && !utf8.RuneStart(texto[i]) {
		i++
	}
	for i < len(texto) {
		r, n := utf8.DecodeRuneInString(texto[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}

// apartado 6: k pliegos, cada uno en su goroutine
func contarEn(texto string, k int) map[string]int {
	pliegos := make(chan map[string]int)
	ini := 0
	for j := 1; j <= k; j++ {
		fin := len(texto)
		if j < k {
			fin = corte(texto, max(ini, j*len(texto)/k))
		}
		go func(trozo string) { pliegos <- contar(trozo) }(texto[ini:fin])
		ini = fin
	}
	total := map[string]int{}
	for range k {
		for p, n := range <-pliegos {
			total[p] += n
		}
	}
	return total
}

// apartado 9 (A fondo): un solo mapa para todos, con candado
func contarCandado(texto string, k int) map[string]int {
	cuenta := map[string]int{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	ini := 0
	for j := 1; j <= k; j++ {
		fin := len(texto)
		if j < k {
			fin = corte(texto, max(ini, j*len(texto)/k))
		}
		trozo := texto[ini:fin]
		wg.Go(func() {
			for p := range strings.FieldsFuncSeq(strings.ToLower(trozo), noLetra) {
				mu.Lock()
				cuenta[p]++
				mu.Unlock()
			}
		})
		ini = fin
	}
	wg.Wait()
	return cuenta
}

type Par struct {
	Palabra string
	Veces   int
}

func ordenar(cuenta map[string]int) []Par {
	pares := make([]Par, 0, len(cuenta))
	for p, n := range cuenta {
		pares = append(pares, Par{p, n})
	}
	slices.SortFunc(pares, func(a, b Par) int {
		return cmp.Or(cmp.Compare(b.Veces, a.Veces), strings.Compare(a.Palabra, b.Palabra))
	})
	return pares
}

func resumen(cuenta map[string]int) string {
	total := 0
	for _, n := range cuenta {
		total += n
	}
	return fmt.Sprintf("%d palabras, %d distintas", total, len(cuenta))
}

func iguales(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for p, n := range a {
		if b[p] != n {
			return false
		}
	}
	return true
}

func main() {
	libro, err := os.ReadFile("quijote.txt")
	if err != nil {
		panic(err)
	}
	texto := string(libro)
	uno := contarLista(texto)
	fmt.Println("Con la lista:", resumen(uno))
	fmt.Println("Con el iterador, lo mismo:", iguales(uno, contar(texto)))
	for _, k := range []int{1, 2, 3, 4, 8} {
		fmt.Printf("Con %d pliegos, lo mismo: %v\n", k, iguales(uno, contarEn(texto, k)))
	}
	fmt.Println("Con un mapa y candado, lo mismo:", iguales(uno, contarCandado(texto, 2)))

	// apartado 8: la mitad justa y el corte bueno
	m := len(texto) / 2
	fmt.Println("\nEl libro:", len(texto), "bytes; la mitad,", m, "; el corte bueno,", corte(texto, m))
	fmt.Printf("Alrededor de la mitad: %q | %q\n", texto[m-10:m], texto[m:m+10])
	malo := contar(texto[:m])
	for p, n := range contar(texto[m:]) {
		malo[p] += n
	}
	fmt.Println("Cortando en la mitad justa:", resumen(malo), "; c:", malo["c"]-uno["c"], "de más, aber:", malo["aber"]-uno["aber"], "de más")
	c1 := corte(texto, len(texto)/3)
	fmt.Println("Con 3 pliegos: un tercio,", len(texto)/3, "→ corte en", c1, "; dos tercios,", 2*len(texto)/3, "→ corte en", corte(texto, max(c1, 2*len(texto)/3)))

	// ejercicios
	fmt.Println("\nEjercicio 2:", uno["quijote"], uno["sancho"], uno["dulcinea"], uno["rocinante"], uno["go"])
	unaVez, larga := 0, ""
	for p, n := range uno {
		if n == 1 {
			unaVez++
		}
		lp, ll := utf8.RuneCountInString(p), utf8.RuneCountInString(larga)
		if lp > ll || lp == ll && p < larga {
			larga = p
		}
	}
	fmt.Println("Ejercicio 3: salen una vez", unaVez, "; la más larga", larga, utf8.RuneCountInString(larga), "letras,", len(larga), "bytes")
	o := ordenar(uno)
	fmt.Print("Ejercicio 5 (Zipf), puesto × veces:")
	for _, i := range []int{1, 2, 10, 100, 1000} {
		fmt.Printf(" %d·%d(%s)=%d", i, o[i-1].Veces, o[i-1].Palabra, i*o[i-1].Veces)
	}
	fmt.Println()
	f := "la ñora cabe"
	c6 := sinRuneStart(f, 4)
	seis := contar(f[:c6])
	for p, n := range contar(f[c6:]) {
		seis[p] += n
	}
	fmt.Printf("Ejercicio 6: sin RuneStart, el corte de %q en 4 cae en %d: %q | %q, y se cuenta %v\n", f, c6, f[:c6], f[c6:], seis)

	// medidas (lo que tarda de verdad cambia; se comparan solo las que ganan por mucho)
	mide := func(f func()) testing.BenchmarkResult {
		return testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				f()
			}
		})
	}
	lista := mide(func() { contarLista(texto) })
	iter := mide(func() { contar(texto) })
	dos := mide(func() { contarEn(texto, 2) })
	cand := mide(func() { contarCandado(texto, 2) })
	fmt.Println("\nMedidas:")
	fmt.Println("  la lista pide más de 5 veces la memoria del iterador:", lista.AllocedBytesPerOp() > 5*iter.AllocedBytesPerOp())
	fmt.Println("  la lista pide más de 20 MB por vuelta:", lista.AllocedBytesPerOp() > 20<<20)
	fmt.Println("  el iterador tarda menos que la lista:", iter.NsPerOp() < lista.NsPerOp())
	fmt.Println("  dos pliegos tardan menos que uno:", dos.NsPerOp() < iter.NsPerOp())
	fmt.Println("  un mapa con candado y dos goroutines tarda más que dos pliegos:", cand.NsPerOp() > dos.NsPerOp())
}

// el corte del ejercicio 6, sin el primer bucle
func sinRuneStart(texto string, i int) int {
	for i < len(texto) {
		r, n := utf8.DecodeRuneInString(texto[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}
