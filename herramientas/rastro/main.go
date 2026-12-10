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
	Pares     []Par      `json:"pares,omitempty"`
	Dentro    *Variable  `json:"dentro,omitempty"`
}

type Par struct {
	Clave Variable `json:"clave"`
	Valor Variable `json:"valor"`
}

type Marco struct {
	Funcion   string     `json:"funcion"`
	Linea     int        `json:"linea"`
	Variables []Variable `json:"variables"`
}

type Goroutine struct {
	ID     int64   `json:"id"`
	Nombre string  `json:"nombre"`
	Estado string  `json:"estado"`
	Espera string  `json:"espera,omitempty"`
	Pila   []Marco `json:"pila"`
}

type Paso struct {
	G          int64       `json:"g"`
	Linea      int         `json:"linea"`
	Reloj      int64       `json:"reloj,omitempty"` // milésimas de segundo
	Goroutines []Goroutine `json:"goroutines"`
	Escribe    string      `json:"escribe,omitempty"`
}

type Fin struct {
	Motivo  string `json:"motivo"` // acaba, panico o atasco
	Codigo  int    `json:"codigo"`
	Linea   int    `json:"linea,omitempty"`
	Reloj   int64  `json:"reloj,omitempty"`
	Escribe string `json:"escribe,omitempty"`
}

type rastreador struct {
	cl      *rpc2.RPCClient
	fuente  string
	lineas  []string
	salida  string
	leido   int
	saltar  map[int]bool // las líneas «func f(…) {»: ahí los argumentos aún no están en su sitio
	nombres map[int64]string
	veces   map[string]int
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

var paquete = regexp.MustCompile(`\bmain\.`)
var bits = regexp.MustCompile(`(8|16|32|64)$`)

func (r *rastreador) variable(v api.Variable, hondo int) Variable {
	o := Variable{Nombre: v.Name, Tipo: paquete.ReplaceAllString(v.Type, ""), Dir: v.Addr,
		Argumento: v.Flags&api.VariableArgument != 0, Escapa: v.Flags&api.VariableEscaped != 0, Linea: v.DeclLine}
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
	case k == reflect.Slice:
		o.Clase, o.Len, o.Cap, o.Ptr, o.Elementos = "slice", &n, &c, uint64(v.Base), hijos()
	case k == reflect.Array:
		o.Clase, o.Len, o.Elementos = "array", &n, hijos()
	case k == reflect.Struct:
		o.Clase, o.Elementos = "struct", hijos()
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
		// un canal es la dirección de una ficha, hchan, que dice cuántos valores tiene guardados y cuántos caben
		for _, h := range v.Children {
			if x, err := strconv.ParseInt(h.Value, 10, 64); err == nil && h.Name == "qcount" {
				n = x
			} else if err == nil && h.Name == "dataqsiz" {
				c = x
			}
		}
		o.Clase, o.Len, o.Cap = "canal", &n, &c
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
		o.Clase, o.Valor = "funcion", paquete.ReplaceAllString(v.Value, "")
	default:
		o.Clase, o.Valor = "otro", v.Value
	}
	return o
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

func corto(f string) string { return paquete.ReplaceAllString(f, "") }

func (r *rastreador) goroutines(activa int64) []Goroutine {
	gs, _, _, _, err := r.cl.ListGoroutinesWithFilter(0, 400, []api.ListGoroutinesFilter{{Kind: api.GoroutineUser}}, nil, nil)
	falla(err)
	sort.Slice(gs, func(i, j int) bool { return gs[i].ID < gs[j].ID })
	cfg := api.LoadConfig{FollowPointers: true, MaxVariableRecurse: 3, MaxStringLen: 128, MaxArrayValues: 64, MaxStructFields: -1}
	out := []Goroutine{}
	for _, g := range gs {
		o := Goroutine{ID: g.ID, Pila: []Marco{}}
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
		marcos, err := r.cl.Stacktrace(g.ID, 40, 0, 0, nil)
		falla(err)
		visto := false
		for i, f := range marcos {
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
				m.Variables = append(m.Variables, r.variable(v, 0))
			}
			o.Pila = append(o.Pila, m)
			visto = true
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
		o.Nombre = r.nombres[g.ID]
		// la que ya no tiene nada del programa en su pila y ya había empezado, ha acabado
		if !visto && g.ID != activa && o.Estado != "lista" {
			continue
		}
		out = append(out, o)
	}
	return out
}

func main() {
	if len(os.Args) != 5 {
		falla(fmt.Errorf("uso: rastro EJECUTABLE FUENTE.go SALIDA TRAZA.json"))
	}
	fuente := os.Args[2]
	texto, err := os.ReadFile(fuente)
	falla(err)
	r := &rastreador{fuente: fuente, salida: os.Args[3], lineas: strings.Split(string(texto), "\n"),
		saltar: map[int]bool{}, nombres: map[int64]string{}, veces: map[string]int{}}
	fs := token.NewFileSet()
	arbol, err := parser.ParseFile(fs, fuente, texto, 0)
	falla(err)
	ast.Inspect(arbol, func(n ast.Node) bool {
		switch f := n.(type) {
		case *ast.FuncDecl:
			if f.Body != nil && fs.Position(f.Body.Lbrace).Line != fs.Position(f.Body.Rbrace).Line {
				r.saltar[fs.Position(f.Pos()).Line] = true
			}
		}
		return true
	})
	// el programa arranca siempre con el mismo entorno, para que su memoria sea siempre igual
	os.Clearenv()
	os.Setenv("GOMAXPROCS", "1")
	os.Setenv("GODEBUG", "asyncpreemptoff=1")
	falla(os.WriteFile(r.salida, nil, 0o644))
	redir := proc.OutputRedirect{Path: r.salida}
	l, c := service.ListenerPipe()
	s := rpccommon.NewServer(&service.Config{Listener: l, ProcessArgs: []string{os.Args[1]}, APIVersion: 2,
		Debugger: debugger.Config{WorkingDir: ".", Backend: "native", Stdout: redir, Stderr: redir}})
	falla(s.Run())
	r.cl = rpc2.NewClientFromConn(c)
	for i := range r.lineas {
		if !r.saltar[i+1] {
			r.cl.CreateBreakpoint(&api.Breakpoint{File: fuente, Line: i + 1})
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
		g := st.SelectedGoroutine
		if g == nil || g.UserCurrentLoc.File != fuente {
			continue
		}
		if len(pasos) == maxPasos {
			cortado = true
			break
		}
		pasos = append(pasos, Paso{G: g.ID, Linea: g.UserCurrentLoc.Line, Reloj: r.reloj(), Goroutines: r.goroutines(g.ID), Escribe: r.escrito()})
	}
	if fin.Motivo == "acaba" && len(pasos) > 0 {
		fin.Reloj = pasos[len(pasos)-1].Reloj
	}
	fin.Escribe = r.escrito()
	b, err := json.Marshal(map[string]any{"pasos": pasos, "fin": fin, "cortado": cortado})
	falla(err)
	falla(os.WriteFile(os.Args[4], b, 0o644))
	r.cl.Detach(true)
}
