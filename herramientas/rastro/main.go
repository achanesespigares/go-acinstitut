// rastro traza un programa de Go con Delve, el depurador de Go.
//
// Pone un punto de parada en cada línea del programa y lo deja correr de una parada a la siguiente,
// sea de la goroutine que sea. En cada parada apunta:
//   - qué goroutine está en marcha y qué línea va a ejecutar,
//   - todas las goroutines del programa: su estado, a qué esperan y su pila, con sus variables,
//   - qué hora es en el reloj del programa,
//   - lo que ha escrito hasta ese momento.
//
// Lo lee todo de la memoria del programa de verdad: no calcula nada.
//
// Uso:  rastro EJECUTABLE FUENTE.go SALIDA TRAZA.json
package main

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/go-delve/delve/pkg/proc"
	"github.com/go-delve/delve/service"
	"github.com/go-delve/delve/service/api"
	"github.com/go-delve/delve/service/debugger"
	"github.com/go-delve/delve/service/rpc2"
	"github.com/go-delve/delve/service/rpccommon"
)

const (
	maxPasos = 600
	salidaGo = 1257894000000000000 // el reloj simulado empieza siempre el 10 de noviembre de 2009 a las 23:00
)

// Variable es una variable, un elemento o un campo.
type Variable struct {
	Nombre    string     `json:"nombre,omitempty"`
	Tipo      string     `json:"tipo"`
	Clase     string     `json:"clase"`
	Valor     string     `json:"valor,omitempty"`
	Texto     *string    `json:"texto,omitempty"`
	Dir       uint64     `json:"dir,omitempty"`
	Bytes     string     `json:"bytes,omitempty"`
	Ptr       uint64     `json:"ptr,omitempty"`
	Len       *int64     `json:"len,omitempty"`
	Cap       *int64     `json:"cap,omitempty"`
	Argumento bool       `json:"argumento,omitempty"`
	Escapa    bool       `json:"escapa,omitempty"`
	Linea     int64      `json:"linea,omitempty"`
	Elementos []Variable `json:"elementos,omitempty"`
	Debajo    []string   `json:"debajo,omitempty"` // un slice de enteros: todo el array de debajo, hasta cap
	Pares     []Par      `json:"pares,omitempty"`
	Dentro    *Variable  `json:"dentro,omitempty"`
	Cerrado   bool       `json:"cerrado,omitempty"` // un canal cerrado con close
	Fallada   bool       `json:"fallada,omitempty"` // una prueba (*testing.T) que ya ha fallado
	Saltada   bool       `json:"saltada,omitempty"` // una prueba que se ha saltado con t.Skip
	Medida    []int64    `json:"medida,omitempty"`  // una medida (*testing.B): b.N, la vuelta de b.Loop y su meta
}

type Par struct {
	Clave Variable `json:"clave"`
	Valor Variable `json:"valor"`
}

type Marco struct {
	Funcion   string     `json:"funcion"`
	Linea     int        `json:"linea"`
	Variables []Variable `json:"variables"`
	Pendiente []int      `json:"pendiente,omitempty"` // las líneas de los defer que aún no se han hecho, del último al primero
}

type Goroutine struct {
	ID     int64   `json:"id"`
	Nombre string  `json:"nombre"`
	Estado string  `json:"estado"`
	Espera string  `json:"espera,omitempty"`
	Pila   []Marco `json:"pila"`
	// una goroutine del runtime que está ejecutando código del programa (capítulo 22)
	Sistema bool `json:"sistema,omitempty"`
	// desde el capítulo 25: dónde está su pila [lo, hi), para no confundir con la cámara lo que el
	// compilador ha dejado en la pila
	Zona []uint64 `json:"zona,omitempty"`
}

type Paso struct {
	G          int64       `json:"g"`
	Linea      int         `json:"linea"`
	Reloj      int64       `json:"reloj,omitempty"` // milésimas de segundo
	Goroutines []Goroutine `json:"goroutines"`
	Escribe    string      `json:"escribe,omitempty"`
	Vuelve     bool        `json:"vuelve,omitempty"`   // acaba de volver de una función del programa, a media línea
	Devuelve   []Variable  `json:"devuelve,omitempty"` // lo que devuelve el return de esta línea, si se sabe
	// desde el capítulo 21: las goroutines listas, en el orden en que van a tener turno. Siguiente es la
	// de runnext (la que se cuela), Cola la del único P y Global la de toda la cocina (sched.runq)
	Siguiente int64   `json:"siguiente,omitempty"`
	Cola      []int64 `json:"cola,omitempty"`
	Global    []int64 `json:"global,omitempty"`
	// desde el capítulo 23: las variables del paquete, las que se declaran fuera de toda función
	Paquete []Variable `json:"paquete,omitempty"`
}

type Fin struct {
	Motivo  string `json:"motivo"` // acaba, panico o atasco
	Codigo  int    `json:"codigo"`
	Linea   int    `json:"linea,omitempty"`
	Reloj   int64  `json:"reloj,omitempty"`
	Escribe string `json:"escribe,omitempty"`
}

type rastreador struct {
	globales  []string    // las variables del paquete (capítulo 23)
	lineaInit int         // por dónde va main.init, que prepara esas variables
	lineaDe   map[int]int // la línea de cada punto de parada: en main.init, Delve no la sabe
	cl        *rpc2.RPCClient
	fuente    string
	lineas    []string
	salida    string
	leido     int
	bucles    map[int]bool // las cabeceras de los for que hacen algo entre vuelta y vuelta
	cuentan   map[int]bool // las cabeceras de los for con tres partes: for i := 0; i < 3; i++
	ultimo    []Goroutine
	saltar    map[int]bool // las líneas «func f(…) {»: ahí los argumentos aún no están en su sitio
	// donde empiezan una función sin nombre y un for … range: dentro de la función sin nombre (o del
	// cuerpo del for, que con range sobre una función también es una función), en esa línea aún no
	// están en su sitio las variables que se lleva de fuera
	literal, rangos map[int]bool
	// donde empieza la función sin nombre de un defer: ahí sí se para, como hasta ahora (el capítulo 12
	// cuenta que se entra en ella)
	difiere map[int]bool
	// la llave que cierra un for con range sobre lo que devuelve una llamada: al acabar un iterador,
	// Go para ahí un momento, en la función de fuera, y no es ningún paso que se vea en el programa
	cierraRango map[int]bool
	nombres     map[int64]string
	veces       map[string]int
	// las líneas con return: lo que devuelven, y si es una sola llamada (return f(x))
	retornos   map[int][]string
	unaLlamada map[int]bool
	vueltas    map[uint64]bool // justo después de llamar a una función del programa
}

func falla(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// escrito devuelve lo que ha escrito el programa desde la última vez. Con el reloj simulado, cada
// escritura lleva delante una cabecera: 0 0 P B, la hora (8 bytes) y la longitud (4 bytes).
func (r *rastreador) escrito() string {
	b, _ := os.ReadFile(r.salida)
	b = b[min(r.leido, len(b)):]
	var out strings.Builder
	n := 0
	for n < len(b) {
		if len(b)-n < 16 || string(b[n:n+4]) != "\x00\x00PB" {
			break
		}
		t := int(binary.BigEndian.Uint32(b[n+12 : n+16]))
		if len(b)-n-16 < t {
			break
		}
		out.Write(b[n+16 : n+16+t])
		n += 16 + t
	}
	r.leido += n
	return out.String()
}

func (r *rastreador) reloj() int64 {
	v, err := r.cl.EvalVariable(api.EvalScope{GoroutineID: -1}, "runtime.faketime", api.LoadConfig{})
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(v.Value, 10, 64)
	return (n - salidaGo) / 1e6
}

var tamanos = map[reflect.Kind]int{
	reflect.Bool: 1, reflect.Int8: 1, reflect.Uint8: 1, reflect.Int16: 2, reflect.Uint16: 2,
	reflect.Int32: 4, reflect.Uint32: 4, reflect.Float32: 4, reflect.Int: 8, reflect.Uint: 8,
	reflect.Int64: 8, reflect.Uint64: 8, reflect.Float64: 8, reflect.Uintptr: 8,
	reflect.Pointer: 8, reflect.Chan: 8, reflect.Map: 8, reflect.Func: 8,
	reflect.String: 16, reflect.Interface: 16, reflect.Slice: 24,
}

// medida devuelve cuántos bytes ocupa un valor y a qué múltiplo tiene que empezar. En un struct,
// cada campo empieza donde dice su dirección, y el total se redondea al múltiplo mayor de sus
// campos: lo que sobra es relleno.
func medida(v api.Variable) (int, int) {
	k := v.Kind
	if t := tamanos[k]; t > 0 {
		if k == reflect.Int || k == reflect.Uint {
			if x := bits.FindString(v.RealType); x != "" {
				n, _ := strconv.Atoi(x)
				t = n / 8
			}
		}
		a := t
		if a > 8 {
			a = 8
		}
		return t, a
	}
	switch k {
	case reflect.Struct:
		fin, al := 0, 1
		for _, h := range v.Children {
			t, a := medida(h)
			if h.Addr < v.Addr {
				return 0, 0
			}
			if e := int(h.Addr-v.Addr) + t; e > fin {
				fin = e
			}
			if a > al {
				al = a
			}
		}
		return (fin + al - 1) / al * al, al
	case reflect.Array:
		if len(v.Children) == 0 {
			return 0, 1
		}
		t, a := medida(v.Children[0])
		return t * int(v.Len), a
	}
	return 0, 0
}

// cubre marca los bytes de v que guardan datos de verdad, y no relleno
func cubre(v api.Variable, base uint64, usado []bool) {
	if v.Kind == reflect.Struct || v.Kind == reflect.Array {
		for _, h := range v.Children {
			cubre(h, base, usado)
		}
		return
	}
	t, _ := medida(v)
	for i := int(v.Addr - base); i < int(v.Addr-base)+t; i++ {
		if i >= 0 && i < len(usado) {
			usado[i] = true
		}
	}
}

var paquete = regexp.MustCompile(`\b(main|command-line-arguments)\.`)
var sinNombre = regexp.MustCompile(`\.func\d+$`) // una función sin nombre: main.cobrar.func1
var cuerpoFor = regexp.MustCompile(`-range\d+$`) // el cuerpo de un for con range sobre una función
var bits = regexp.MustCompile(`(8|16|32|64)$`)

func (r *rastreador) variable(v api.Variable, hondo int) Variable {
	o := Variable{Nombre: v.Name, Tipo: paquete.ReplaceAllString(v.Type, ""), Dir: v.Addr,
		Argumento: v.Flags&api.VariableArgument != 0, Escapa: v.Flags&api.VariableEscaped != 0, Linea: v.DeclLine}
	// desde el capítulo 24: el t de una prueba, *testing.T, es enorme por dentro. Se guarda solo lo que
	// importa: cómo se llama la prueba, si ya ha fallado y si ha acabado
	if conPrueba && v.Type == "*testing.T" {
		o.Clase, o.Ptr = "prueba", uint64(v.Base)
		if len(v.Children) == 1 {
			if n := busca(v.Children[0], "name"); n != nil {
				o.Valor = n.Value
			}
			if f := busca(v.Children[0], "failed"); f != nil {
				o.Fallada = f.Value == "true"
			}
			if f := busca(v.Children[0], "skipped"); f != nil {
				o.Saltada = f.Value == "true"
			}
		}
		return o
	}
	// y el b de una medida, *testing.B: su nombre, b.N y por qué vuelta va b.Loop() (vuelta y meta)
	if conPrueba && v.Type == "*testing.B" {
		o.Clase, o.Ptr = "banco", uint64(v.Base)
		if len(v.Children) == 1 {
			if n := busca(v.Children[0], "name"); n != nil {
				o.Valor = n.Value
			}
			// b.loop.i lleva en sus bits altos las marcas de b.Loop (el reloj parado): fuera
			num := func(x *api.Variable) int64 {
				if x == nil {
					return 0
				}
				n, _ := strconv.ParseUint(x.Value, 10, 64)
				return int64(n & (1<<56 - 1))
			}
			o.Medida = []int64{num(busca(v.Children[0], "N")), 0, 0}
			if l := busca(v.Children[0], "loop"); l != nil {
				o.Medida[1] = num(busca(*l, "i"))
				o.Medida[2] = num(busca(*l, "n"))
			}
		}
		return o
	}
	k := v.Kind
	t := tamanos[k]
	// Delve llama Int a todos los enteros con signo y Uint a todos los demás: el tamaño lo dice el tipo
	if k == reflect.Int || k == reflect.Uint {
		if x := bits.FindString(v.RealType); x != "" {
			n, _ := strconv.Atoi(x)
			t = n / 8
		}
	}
	if t > 0 && v.Addr != 0 {
		if b, _, err := r.cl.ExamineMemory(v.Addr, t); err == nil {
			o.Bytes = hex.EncodeToString(b)
		}
	}
	hijos := func() []Variable {
		out := []Variable{}
		for _, h := range v.Children {
			x := r.variable(h, hondo+1)
			x.Linea = 0
			out = append(out, x)
		}
		return out
	}
	n, c := v.Len, v.Cap
	switch {
	case k >= reflect.Int && k <= reflect.Uintptr:
		o.Clase, o.Valor = "entero", v.Value
	case k == reflect.Float32 || k == reflect.Float64:
		o.Clase, o.Valor = "real", v.Value
	case k == reflect.Bool:
		o.Clase, o.Valor = "bool", v.Value
	case k == reflect.String:
		t := v.Value
		o.Clase, o.Texto, o.Len, o.Ptr = "string", &t, &n, uint64(v.Base)
		// sus bytes, uno a uno: así se ve que la ó son dos
		if n > 0 && n <= 64 && v.Base != 0 {
			if b, _, err := r.cl.ExamineMemory(uint64(v.Base), int(n)); err == nil {
				for _, x := range b {
					o.Debajo = append(o.Debajo, strconv.Itoa(int(x)))
				}
			}
		}
	case k == reflect.Slice:
		o.Clase, o.Len, o.Cap, o.Ptr, o.Elementos = "slice", &n, &c, uint64(v.Base), hijos()
		o.Debajo = r.debajo(o.Tipo, o.Ptr, c)
	case k == reflect.Array:
		o.Clase, o.Len, o.Elementos = "array", &n, hijos()
	case k == reflect.Struct:
		o.Clase, o.Elementos = "struct", hijos()
		// sus bytes, todos: los de cada campo y el relleno que queda entre ellos. Lo que hay en el
		// relleno no se usa nunca, y cambia de un ordenador a otro: se guarda como ceros
		if t, _ := medida(v); t > 0 && t <= 256 && v.Addr != 0 {
			if b, _, err := r.cl.ExamineMemory(v.Addr, t); err == nil {
				usado := make([]bool, len(b))
				cubre(v, v.Addr, usado)
				for i := range b {
					if !usado[i] {
						b[i] = 0
					}
				}
				o.Bytes = hex.EncodeToString(b)
			}
		}
	case k == reflect.Map:
		o.Clase, o.Len = "mapa", &n
		for i := 0; i+1 < len(v.Children); i += 2 {
			o.Pares = append(o.Pares, Par{r.variable(v.Children[i], hondo+1), r.variable(v.Children[i+1], hondo+1)})
		}
		sort.SliceStable(o.Pares, func(i, j int) bool { return clave(o.Pares[i].Clave) < clave(o.Pares[j].Clave) })
	case k == reflect.Pointer:
		o.Clase = "puntero"
		if len(v.Children) > 0 {
			o.Ptr = v.Children[0].Addr
			if hondo < 3 && o.Ptr != 0 && !v.Children[0].OnlyAddr {
				d := r.variable(v.Children[0], hondo+1)
				o.Dentro = &d
			}
		}
	case k == reflect.Chan:
		// un canal es la dirección de una ficha, hchan, que dice cuántos valores tiene guardados y cuántos caben.
		// Lo guardado está en buf, un array de dataqsiz casillas usado en círculo: el primero en salir está
		// en recvx. Se guarda en el orden en que van a salir.
		var recvx int64
		var buf []api.Variable
		for _, h := range v.Children {
			x, err := strconv.ParseInt(h.Value, 10, 64)
			switch {
			case err == nil && h.Name == "qcount":
				n = x
			case err == nil && h.Name == "dataqsiz":
				c = x
			case err == nil && h.Name == "recvx":
				recvx = x
			case err == nil && h.Name == "closed":
				o.Cerrado = x != 0
			case h.Name == "buf" && len(h.Children) == 1:
				buf = h.Children[0].Children
			}
		}
		o.Clase, o.Len, o.Cap = "canal", &n, &c
		if c > 0 && int64(len(buf)) == c {
			for i := int64(0); i < n; i++ {
				x := r.variable(buf[(recvx+i)%c], hondo+2)
				x.Linea, x.Dir = 0, 0
				o.Elementos = append(o.Elementos, x)
			}
		}
		if len(o.Bytes) == 16 {
			b, _ := hex.DecodeString(o.Bytes)
			o.Ptr = binary.LittleEndian.Uint64(b)
		}
	case k == reflect.Interface:
		o.Clase = "interfaz"
		if len(v.Children) > 0 && v.Children[0].Kind != reflect.Invalid {
			d := r.variable(v.Children[0], hondo+1)
			o.Dentro = &d
		}
	case k == reflect.Func:
		o.Clase, o.Valor = "funcion", corto(v.Value)
		// una closure se lleva variables de fuera: Delve las da como campos de la ficha de la
		// closure. Una que se lleva por referencia se llama &n, y es un puntero a la variable de
		// verdad; una que nadie cambia después se lleva copiada, con su nombre
		if len(v.Children) > 0 {
			o.Elementos = hijos()
		}
		if b, _ := hex.DecodeString(o.Bytes); len(b) == 8 {
			o.Ptr = binary.LittleEndian.Uint64(b)
		}
	default:
		o.Clase, o.Valor = "otro", v.Value
	}
	return o
}

// debajo lee el array que hay debajo de un slice de enteros, también los huecos que aún no se ven
// (de len a cap): así se ve dónde pondrá append lo siguiente.
func (r *rastreador) debajo(tipo string, ptr uint64, c int64) []string {
	tam := map[string]int{"[]int": 8, "[]int64": 8, "[]uint64": 8, "[]int32": 4, "[]rune": 4, "[]uint32": 4, "[]int16": 2, "[]uint16": 2, "[]int8": 1, "[]uint8": 1, "[]byte": 1}[tipo]
	if tam == 0 || ptr == 0 || c <= 0 || c > 64 {
		return nil
	}
	b, _, err := r.cl.ExamineMemory(ptr, int(c)*tam)
	if err != nil || len(b) < int(c)*tam {
		return nil
	}
	con := !strings.Contains(tipo, "uint") && tipo != "[]byte"
	out := []string{}
	for i := 0; i < int(c); i++ {
		x := b[i*tam : (i+1)*tam]
		var u uint64
		for j := tam - 1; j >= 0; j-- {
			u = u<<8 | uint64(x[j])
		}
		if con {
			out = append(out, strconv.FormatInt(int64(u<<(64-8*tam))>>(64-8*tam), 10))
		} else {
			out = append(out, strconv.FormatUint(u, 10))
		}
	}
	return out
}

func clave(v Variable) string {
	if v.Texto != nil {
		return *v.Texto
	}
	if n, err := strconv.ParseInt(v.Valor, 10, 64); err == nil {
		return fmt.Sprintf("%020d", n)
	}
	return v.Valor
}

var (
	esperas = map[int64]string{14: "duerme", 19: "recibir", 20: "entregar", 18: "select", 25: "grupo", 22: "candado", 23: "candado", 24: "candado", 21: "aviso"}
	lanza   = regexp.MustCompile(`\bgo\s+([\w.]+)\(`)
)

// corto quita el «main.» del nombre de una función: main.main.func1 es main.func1, y main.cobrar.func1
// es cobrar.func1
func corto(f string) string {
	f = strings.TrimPrefix(f, pref)
	// cada func init() del programa es, por dentro, init.0, init.1…: para el lector, todas se llaman init
	if conPaquete && initN.MatchString(f) {
		return "init"
	}
	return f
}

var initN = regexp.MustCompile(`^init\.\d+$`)

// paquete lee las variables del paquete, en el orden en que están escritas
func (r *rastreador) paquete(g int64) []Variable {
	cfg := api.LoadConfig{FollowPointers: true, MaxVariableRecurse: 3, MaxStringLen: 128, MaxArrayValues: 64, MaxStructFields: -1}
	out := []Variable{}
	for _, n := range r.globales {
		v, err := r.cl.EvalVariable(api.EvalScope{GoroutineID: g}, pref+n, cfg)
		if err != nil || v.Unreadable != "" {
			continue
		}
		x := r.variable(*v, 0)
		x.Nombre = n
		out = append(out, x)
	}
	return out
}

// contador lee la variable de un for de tres partes cuando el programa está en su cabecera, entre
// vuelta y vuelta. Delve no la enseña ahí, porque se declara en esa misma línea, pero sigue viva y
// en el mismo sitio de la memoria que en la vuelta anterior.
func (r *rastreador) contador(id int64, m Marco) []Variable {
	out := []Variable{}
	for _, g := range r.ultimo {
		if g.ID != id || len(g.Pila) == 0 || g.Pila[0].Funcion != m.Funcion {
			continue
		}
		for _, v := range g.Pila[0].Variables {
			if v.Linea != int64(m.Linea) {
				continue
			}
			x, err := r.cl.EvalVariable(api.EvalScope{GoroutineID: -1}, fmt.Sprintf("*(*%s)(%#x)", v.Tipo, v.Dir), api.LoadConfig{MaxStringLen: 128})
			falla(err)
			x.Name, x.DeclLine, x.Addr = v.Nombre, v.Linea, v.Dir
			out = append(out, r.variable(*x, 0))
		}
	}
	return out
}

// colas lee las colas del planificador: runnext, la cola del P (de runqhead a runqtail) y la global,
// una lista enlazada por schedlink. Solo cuenta las goroutines del programa (las de gs).
func (r *rastreador) colas(gs []Goroutine) (siguiente int64, local, global []int64) {
	sc, cfg := api.EvalScope{GoroutineID: -1}, api.LoadConfig{}
	num := func(e string) uint64 {
		v, err := r.cl.EvalVariable(sc, e, cfg)
		if err != nil {
			return 0
		}
		n, _ := strconv.ParseUint(v.Value, 10, 64)
		return n
	}
	nuestra := map[int64]bool{}
	for _, g := range gs {
		nuestra[g.ID] = true
	}
	pon := func(l []int64, p uint64) []int64 {
		if id := int64(num(fmt.Sprintf("(*runtime.g)(%#x).goid", p))); p != 0 && nuestra[id] {
			l = append(l, id)
		}
		return l
	}
	if l := pon(nil, num("runtime.allp[0].runnext")); len(l) > 0 {
		siguiente = l[0]
	}
	for i, t := num("runtime.allp[0].runqhead"), num("runtime.allp[0].runqtail"); i < t; i++ {
		local = pon(local, num(fmt.Sprintf("runtime.allp[0].runq[%d]", i%256)))
	}
	for p, n := num("runtime.sched.runq.head"), 0; p != 0 && n < 1000; p, n = num(fmt.Sprintf("(*runtime.g)(%#x).schedlink", p)), n+1 {
		global = pon(global, p)
	}
	return
}

func (r *rastreador) goroutines(activa int64) []Goroutine {
	gs, _, _, _, err := r.cl.ListGoroutinesWithFilter(0, 400, []api.ListGoroutinesFilter{{Kind: api.GoroutineUser}}, nil, nil)
	falla(err)
	// desde el capítulo 22: las goroutines del runtime que están ejecutando código del programa (la de
	// las limpiezas de runtime.AddCleanup, por ejemplo) también cuentan
	sistema := map[int64]bool{}
	if conColas {
		deUsuario := map[int64]bool{}
		for _, g := range gs {
			deUsuario[g.ID] = true
		}
		todas, _, _, _, err := r.cl.ListGoroutinesWithFilter(0, 400, nil, nil, nil)
		falla(err)
		for _, g := range todas {
			if deUsuario[g.ID] {
				continue
			}
			marcos, err := r.cl.Stacktrace(g.ID, 40, 0, 0, nil)
			if err != nil {
				continue
			}
			for _, f := range marcos {
				if f.File == r.fuente && f.Function != nil {
					gs, sistema[g.ID] = append(gs, g), true
					break
				}
			}
		}
	}
	sort.Slice(gs, func(i, j int) bool { return gs[i].ID < gs[j].ID })
	cfg := api.LoadConfig{FollowPointers: true, MaxVariableRecurse: 3, MaxStringLen: 128, MaxArrayValues: 64, MaxStructFields: -1}
	out := []Goroutine{}
	var zonas map[int64][]uint64
	if conZonas {
		zonas = r.zonas()
	}
	for _, g := range gs {
		o := Goroutine{ID: g.ID, Pila: []Marco{}, Zona: zonas[g.ID]}
		switch {
		case g.ID == activa:
			o.Estado = "marcha"
		case g.Status == 4:
			o.Estado = "espera"
			o.Espera = esperas[g.WaitReason]
			if o.Espera == "" {
				o.Espera = strconv.FormatInt(g.WaitReason, 10)
			}
		case g.Status == 6:
			continue
		default:
			o.Estado = "lista"
		}
		marcos, err := r.cl.Stacktrace(g.ID, 40, 0, api.StacktraceReadDefers, nil)
		falla(err)
		visto := false
		for i, f := range marcos {
			// lo que prepara las variables del paquete antes de main: Go lo junta en una función, main.init,
			// que Delve no sabe en qué línea está. Se sabe por el punto de parada en el que ha parado
			if conPaquete && f.Function != nil && f.Function.Name() == pref+"init" {
				o.Pila = append(o.Pila, Marco{Funcion: "main.init", Linea: r.lineaInit, Variables: []Variable{}})
				visto = true
				continue
			}
			if f.File != r.fuente || f.Function == nil || strings.Contains(f.Function.Name(), ".gowrap") {
				continue
			}
			m := Marco{Funcion: corto(f.Function.Name()), Linea: f.Line, Variables: []Variable{}}
			ambito := api.EvalScope{GoroutineID: g.ID, Frame: i}
			as, _ := r.cl.ListFunctionArgs(ambito, cfg)
			ls, _ := r.cl.ListLocalVariables(ambito, cfg)
			for _, v := range append(as, ls...) {
				if strings.HasPrefix(v.Name, "~") || strings.HasPrefix(v.Name, ".") {
					continue
				}
				x := r.variable(v, 0)
				// el t que se lleva una función sin nombre llega sin cargar por dentro: se lee aparte
				if x.Clase == "prueba" && x.Valor == "" {
					c := api.LoadConfig{MaxStringLen: 128}
					if n, err := r.cl.EvalVariable(ambito, v.Name+".name", c); err == nil {
						x.Valor = n.Value
					}
					if f, err := r.cl.EvalVariable(ambito, v.Name+".failed", c); err == nil {
						x.Fallada = f.Value == "true"
					}
					if f, err := r.cl.EvalVariable(ambito, v.Name+".skipped", c); err == nil {
						x.Saltada = f.Value == "true"
					}
				}
				m.Variables = append(m.Variables, x)
			}
			for _, d := range f.Defers {
				if d.DeferLoc.File == r.fuente {
					m.Pendiente = append(m.Pendiente, d.DeferLoc.Line)
				}
			}
			if len(o.Pila) == 0 && g.ID == activa && r.cuentan[f.Line] {
				m.Variables = append(m.Variables, r.contador(g.ID, m)...)
			}
			o.Pila = append(o.Pila, m)
			visto = true
		}
		if r.nombres[g.ID] == "" && sistema[g.ID] {
			// la goroutine del runtime que hace las limpiezas (runtime.AddCleanup)
			r.nombres[g.ID] = "runtime"
			if g.GoStatementLoc.Function != nil && strings.Contains(strings.ToLower(g.GoStatementLoc.Function.Name()), "cleanup") {
				r.nombres[g.ID] = "limpiezas"
			}
		}
		if r.nombres[g.ID] == "" && conPrueba && len(o.Pila) > 0 {
			// una prueba se llama como su t: TestTabla, o TestTabla/cero para una subprueba
			for _, v := range o.Pila[len(o.Pila)-1].Variables {
				if (v.Clase == "prueba" || v.Clase == "banco") && v.Valor != "" {
					r.nombres[g.ID] = v.Valor
				}
			}
			if r.nombres[g.ID] == "" {
				r.nombres[g.ID] = o.Pila[len(o.Pila)-1].Funcion
			}
		}
		if r.nombres[g.ID] == "" {
			n := "main"
			if g.ID != 1 {
				n = "goroutine"
				if l := g.GoStatementLoc.Line; g.GoStatementLoc.File == r.fuente && l > 0 && l <= len(r.lineas) {
					if x := lanza.FindStringSubmatch(r.lineas[l-1]); x != nil && x[1] != "func" {
						n = x[1]
					}
				}
				r.veces[n]++
				if r.veces[n] > 1 || n == "goroutine" {
					n = fmt.Sprintf("%s %d", n, r.veces[n])
				}
			}
			r.nombres[g.ID] = n
		}
		o.Nombre, o.Sistema = r.nombres[g.ID], sistema[g.ID]
		// la que ya no tiene nada del programa en su pila y ya había empezado, ha acabado
		if !visto && (sistema[g.ID] || g.ID != activa && o.Estado != "lista") {
			continue
		}
		out = append(out, o)
	}
	return out
}

// entreVueltas para también en la cabecera de un for al acabar cada vuelta. La cabecera está partida
// en dos en el código máquina: lo que se hace una vez, al llegar, y lo que se hace entre vuelta y
// vuelta (mesa++). Delve solo para en la primera parte; aquí se busca la segunda.
func (r *rastreador) entreVueltas(dir uint64, linea int) {
	ins, err := r.cl.DisassemblePC(api.EvalScope{GoroutineID: -1}, dir, api.IntelFlavour)
	falla(err)
	antes, visto := 0, false
	for _, x := range ins {
		if x.Loc.PC == dir {
			visto = true
		} else if visto && x.Loc.Line == linea && antes != linea {
			r.cl.CreateBreakpoint(&api.Breakpoint{Addr: x.Loc.PC})
		}
		antes = x.Loc.Line
	}
}

// alVolver pone un punto de parada justo después de cada llamada a una función del programa: así se ve
// la vuelta, con lo que devuelve, antes de que se guarde en una variable o se use.
func (r *rastreador) alVolver(funcion string) {
	locs, _, err := r.cl.FindLocation(api.EvalScope{GoroutineID: -1}, funcion, false, nil)
	if err != nil || len(locs) == 0 {
		return
	}
	ins, err := r.cl.DisassemblePC(api.EvalScope{GoroutineID: -1}, locs[0].PC, api.IntelFlavour)
	falla(err)
	for i, x := range ins {
		if d := x.DestLoc; d != nil && d.Function != nil && strings.HasPrefix(x.Text, "call ") && strings.HasPrefix(d.Function.Name(), pref) && d.File == r.fuente && i+1 < len(ins) {
			if _, err := r.cl.CreateBreakpoint(&api.Breakpoint{Addr: ins[i+1].Loc.PC}); err == nil {
				r.vueltas[ins[i+1].Loc.PC] = true
			}
		}
	}
}

// devuelve lee lo que va a devolver el return de la línea en la que está la goroutine, si se puede
// leer sin ejecutar nada (return a, return a / b; no return f(a)).
func (r *rastreador) devuelve(g int64, linea int) []Variable {
	cfg := api.LoadConfig{FollowPointers: true, MaxVariableRecurse: 3, MaxStringLen: 128, MaxArrayValues: 64, MaxStructFields: -1}
	out := []Variable{}
	for _, e := range r.retornos[linea] {
		v, err := r.cl.EvalVariable(api.EvalScope{GoroutineID: g}, e, cfg)
		if err != nil || v.Unreadable != "" {
			return nil
		}
		x := r.variable(*v, 0)
		x.Nombre, x.Dir, x.Bytes = e, 0, ""
		out = append(out, x)
	}
	return out
}

// enSuSitio avanza instrucción a instrucción, sin salir de la línea, hasta que los argumentos de la
// función estén guardados en su marco. Al entrar, todavía están en registros del procesador, y Delve
// les da una dirección inventada (0xbeef…).
func (r *rastreador) enSuSitio(st *api.DebuggerState) *api.DebuggerState {
	cfg := api.LoadConfig{}
	for i := 0; i < 40 && st.SelectedGoroutine != nil; i++ {
		as, err := r.cl.ListFunctionArgs(api.EvalScope{GoroutineID: st.SelectedGoroutine.ID}, cfg)
		falso := false
		for _, a := range as {
			falso = falso || a.Addr>>48 == 0xbeef
		}
		if err != nil || !falso {
			return st
		}
		linea := st.SelectedGoroutine.UserCurrentLoc.Line
		n, err := r.cl.StepInstruction(false)
		if err != nil || n.Exited || n.SelectedGoroutine == nil || n.SelectedGoroutine.UserCurrentLoc.Line != linea {
			return n
		}
		st = n
	}
	return st
}

// busca un campo por su nombre dentro de un struct, también en los que lleva incrustados (common)
func busca(v api.Variable, nombre string) *api.Variable {
	for i := range v.Children {
		h := &v.Children[i]
		if h.Name == nombre {
			return h
		}
		if h.Kind == reflect.Struct {
			if x := busca(*h, nombre); x != nil {
				return x
			}
		}
	}
	return nil
}

// desde el capítulo 24 (pruebas), el programa es un archivo _test.go: trazar.py lo compila con
// go test -c, y el paquete se llama command-line-arguments en lugar de main
var conPrueba = os.Getenv("RASTRO_PRUEBA") != ""

var pref = func() string {
	if conPrueba {
		return "command-line-arguments."
	}
	return "main."
}()

// desde el capítulo 21 (el planificador), trazar.py pide también las colas: RASTRO_COLAS=1
var conColas = os.Getenv("RASTRO_COLAS") != ""

// desde el capítulo 23 (paquetes y módulos), también las variables del paquete y lo que pasa antes de main
var conPaquete = os.Getenv("RASTRO_PAQUETE") != ""

// desde el capítulo 25, cada goroutine lleva los límites de su pila (runtime.allgs: g.stack)
var conZonas = os.Getenv("RASTRO_ZONAS") != ""

func (r *rastreador) zonas() map[int64][]uint64 {
	z := map[int64][]uint64{}
	v, err := r.cl.EvalVariable(api.EvalScope{GoroutineID: -1}, "runtime.allgs",
		api.LoadConfig{FollowPointers: true, MaxVariableRecurse: 2, MaxStructFields: -1, MaxArrayValues: 400})
	if err != nil {
		return z
	}
	num := func(x *api.Variable) uint64 {
		if x == nil {
			return 0
		}
		n, _ := strconv.ParseUint(x.Value, 10, 64)
		return n
	}
	for _, p := range v.Children {
		if len(p.Children) != 1 {
			continue
		}
		g := p.Children[0]
		id, st := busca(g, "goid"), busca(g, "stack")
		if id == nil || st == nil {
			continue
		}
		z[int64(num(id))] = []uint64{num(busca(*st, "lo")), num(busca(*st, "hi"))}
	}
	return z
}

func main() {
	if len(os.Args) < 5 {
		falla(fmt.Errorf("uso: rastro EJECUTABLE FUENTE.go SALIDA TRAZA.json"))
	}
	fuente := os.Args[2]
	texto, err := os.ReadFile(fuente)
	falla(err)
	r := &rastreador{fuente: fuente, salida: os.Args[3], lineas: strings.Split(string(texto), "\n"),
		bucles: map[int]bool{}, lineaDe: map[int]int{}, cuentan: map[int]bool{}, saltar: map[int]bool{}, nombres: map[int64]string{}, veces: map[string]int{},
		retornos: map[int][]string{}, unaLlamada: map[int]bool{}, vueltas: map[uint64]bool{}, literal: map[int]bool{}, rangos: map[int]bool{}, cierraRango: map[int]bool{}, difiere: map[int]bool{}}
	fs := token.NewFileSet()
	arbol, err := parser.ParseFile(fs, fuente, texto, 0)
	falla(err)
	ast.Inspect(arbol, func(n ast.Node) bool {
		switch f := n.(type) {
		case *ast.FuncDecl:
			if f.Body != nil && fs.Position(f.Body.Lbrace).Line != fs.Position(f.Body.Rbrace).Line {
				r.saltar[fs.Position(f.Pos()).Line] = true
			}
		case *ast.ForStmt:
			if l := fs.Position(f.Pos()).Line; f.Post != nil && fs.Position(f.Body.Rbrace).Line > l {
				r.bucles[l], r.cuentan[l] = true, true
			}
		case *ast.ReturnStmt:
			l := fs.Position(f.Pos()).Line
			for _, e := range f.Results {
				r.retornos[l] = append(r.retornos[l], string(texto[fs.Position(e.Pos()).Offset:fs.Position(e.End()).Offset]))
			}
			if len(f.Results) == 1 {
				_, r.unaLlamada[l] = f.Results[0].(*ast.CallExpr)
			}
		case *ast.RangeStmt:
			if l := fs.Position(f.Pos()).Line; fs.Position(f.Body.Rbrace).Line > l {
				r.bucles[l] = true
			}
			r.rangos[fs.Position(f.Pos()).Line] = true
			if _, ok := f.X.(*ast.CallExpr); ok {
				r.cierraRango[fs.Position(f.Body.Rbrace).Line] = true
			}
		case *ast.FuncLit:
			r.literal[fs.Position(f.Pos()).Line] = true
		case *ast.File:
			for _, d := range f.Decls {
				if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.VAR {
					for _, sp := range gd.Specs {
						for _, n := range sp.(*ast.ValueSpec).Names {
							if n.Name != "_" {
								r.globales = append(r.globales, n.Name)
							}
						}
					}
				}
			}
		case *ast.DeferStmt:
			if _, ok := f.Call.Fun.(*ast.FuncLit); ok {
				r.difiere[fs.Position(f.Call.Fun.Pos()).Line] = true
			}
		}
		return true
	})
	// una instrucción partida en varias líneas (una carta escrita ficha a ficha) es un solo paso: no se
	// para en las líneas de en medio, salvo que haya allí otra instrucción (la de una función de dentro)
	empiezan, dentroDeFunc, partidas := map[int]bool{}, map[int]bool{}, [][2]int{}
	ast.Inspect(arbol, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			for l := fs.Position(s.Body.Lbrace).Line; l <= fs.Position(s.Body.Rbrace).Line; l++ {
				dentroDeFunc[l] = true
			}
		case ast.Stmt:
			empiezan[fs.Position(s.Pos()).Line] = true
			switch s.(type) {
			case *ast.AssignStmt, *ast.DeclStmt, *ast.ExprStmt, *ast.ReturnStmt, *ast.IncDecStmt, *ast.SendStmt, *ast.GoStmt, *ast.DeferStmt:
				if a, b := fs.Position(s.Pos()).Line, fs.Position(s.End()).Line; b > a {
					partidas = append(partidas, [2]int{a, b})
				}
			}
		}
		return true
	})
	for _, ab := range partidas {
		for l := ab[0] + 1; l <= ab[1]; l++ {
			if !empiezan[l] && !dentroDeFunc[l] {
				r.saltar[l] = true
			}
		}
	}
	// el programa arranca siempre con el mismo entorno, para que su memoria sea siempre igual
	os.Clearenv()
	os.Setenv("GOMAXPROCS", "1")
	os.Setenv("GODEBUG", "asyncpreemptoff=1")
	falla(os.WriteFile(r.salida, nil, 0o644))
	redir := proc.OutputRedirect{Path: r.salida}
	l, c := service.ListenerPipe()
	s := rpccommon.NewServer(&service.Config{Listener: l, ProcessArgs: append([]string{os.Args[1]}, os.Args[5:]...), APIVersion: 2,
		// sin direcciones al azar: algunas cosas que Go monta al ejecutar (como la tabla de métodos de un
		// error metido en otro) van a memoria del sistema, que sin esto cambiaría en cada ejecución
		Debugger: debugger.Config{WorkingDir: ".", Backend: "native", DisableASLR: true, Stdout: redir, Stderr: redir}})
	falla(s.Run())
	r.cl = rpc2.NewClientFromConn(c)
	for i := range r.lineas {
		if !r.saltar[i+1] {
			bp, err := r.cl.CreateBreakpoint(&api.Breakpoint{File: fuente, Line: i + 1})
			if err == nil {
				r.lineaDe[bp.ID] = i + 1
			}
			if err == nil && r.bucles[i+1] {
				// en una función genérica, la línea está en cada copia (una por forma): en todas. Con
				// bp.Addr solo se ponía en una, y cuál dependía del orden de las direcciones (el CI fallaba)
				dirs := bp.Addrs
				if len(dirs) == 0 {
					dirs = []uint64{bp.Addr}
				}
				for _, d := range dirs {
					r.entreVueltas(d, i+1)
				}
			}
		}
	}
	for _, d := range arbol.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil {
			r.alVolver(pref + f.Name.Name)
		}
	}
	pasos, fin, cortado := []Paso{}, Fin{Motivo: "acaba"}, false
	for {
		var st *api.DebuggerState
		for st = range r.cl.Continue() {
		}
		if st.Exited {
			fin.Codigo = st.ExitStatus
			break
		}
		falla(st.Err)
		if t := st.CurrentThread; t != nil && t.Breakpoint != nil {
			if n := t.Breakpoint.Name; n == proc.UnrecoveredPanic || n == proc.FatalThrow {
				fin.Motivo, fin.Codigo = "panico", 2
				if n == proc.FatalThrow {
					fin.Motivo = "atasco"
				}
				fin.Reloj = r.reloj()
				break
			}
		}
		if g := st.SelectedGoroutine; g != nil && g.UserCurrentLoc.File == fuente {
			pc := st.CurrentThread
			if n := r.enSuSitio(st); n != st {
				if n.Exited {
					fin.Codigo = n.ExitStatus
					break
				}
				st, st.CurrentThread = n, pc
			}
		}
		g := st.SelectedGoroutine
		if conPaquete && g != nil && g.UserCurrentLoc.Function != nil && g.UserCurrentLoc.Function.Name() == pref+"init" {
			if t := st.CurrentThread; t != nil && t.Breakpoint != nil && r.lineaDe[t.Breakpoint.ID] > 0 {
				r.lineaInit = r.lineaDe[t.Breakpoint.ID]
				g.UserCurrentLoc.File, g.UserCurrentLoc.Line = fuente, r.lineaInit
			}
		}
		if g == nil || g.UserCurrentLoc.File != fuente {
			continue
		}
		// al entrar en una función sin nombre, o en el cuerpo de un for con range sobre una función, no se
		// para en su primera línea: se para en la siguiente, con todo ya en su sitio
		if fn := g.UserCurrentLoc.Function; fn != nil {
			l, n := g.UserCurrentLoc.Line, fn.Name()
			if (r.literal[l] && !r.difiere[l] && sinNombre.MatchString(n)) || (r.rangos[l] && cuerpoFor.MatchString(n)) || (r.cierraRango[l] && !cuerpoFor.MatchString(n)) {
				continue
			}
			// en la primera línea de una función sin nombre, una función que recibe (como el yield de un
			// iterador) puede no haber llegado aún a su sitio, y saldría como nil: se para en la siguiente
			if sinNombre.MatchString(n) {
				as, err := r.cl.ListFunctionArgs(api.EvalScope{GoroutineID: g.ID}, api.LoadConfig{})
				pendiente := false
				for _, a := range as {
					pendiente = pendiente || (a.Kind == reflect.Func && (a.Value == "" || a.Addr>>48 == 0xbeef))
				}
				if err == nil && pendiente {
					continue
				}
			}
		}
		// la cabecera de un for puede tener varios trozos seguidos (sumar uno, preguntar): es un solo paso
		if n := len(pasos); n > 0 && r.bucles[g.UserCurrentLoc.Line] && pasos[n-1].G == g.ID && pasos[n-1].Linea == g.UserCurrentLoc.Line {
			continue
		}
		if len(pasos) == maxPasos {
			cortado = true
			break
		}
		p := Paso{G: g.ID, Linea: g.UserCurrentLoc.Line, Reloj: r.reloj(), Goroutines: r.goroutines(g.ID), Escribe: r.escrito()}
		if t := st.CurrentThread; t != nil && r.vueltas[t.PC] {
			p.Vuelve = true
			// return f(x): devuelve lo mismo que acaba de devolver f
			if n := len(pasos); r.unaLlamada[p.Linea] && n > 0 {
				p.Devuelve = pasos[n-1].Devuelve
			}
		} else if len(r.retornos[p.Linea]) > 0 {
			p.Devuelve = r.devuelve(g.ID, p.Linea)
		}
		if conColas {
			p.Siguiente, p.Cola, p.Global = r.colas(p.Goroutines)
		}
		if conPaquete {
			p.Paquete = r.paquete(g.ID)
		}
		pasos = append(pasos, p)
		r.ultimo = pasos[len(pasos)-1].Goroutines
	}
	if fin.Motivo == "acaba" && len(pasos) > 0 {
		fin.Reloj = pasos[len(pasos)-1].Reloj
	}
	fin.Escribe = r.escrito()
	todo := map[string]any{"pasos": pasos, "fin": fin, "cortado": cortado}
	if conColas {
		todo["colas"] = true
	}
	b, err := json.Marshal(todo)
	falla(err)
	falla(os.WriteFile(os.Args[4], b, 0o644))
	r.cl.Detach(true)
}
