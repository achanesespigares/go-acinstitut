// Package main: el instrumentador del laboratorio.
//
// Recibe el programa del lector y devuelve el mismo programa con un aviso antes de cada
// instrucción. El aviso (_lab_P) escribe en la salida, entre los bytes 0x1E y 0x1F, una foto de
// todas las goroutines: su número, su estado y la línea de cada marco. El laboratorio lo manda así
// al Go Playground, y con lo que vuelve (la salida y el reloj de cada escritura) monta una traza
// como las del libro, sin las variables.
//
// Los avisos se escriben en la misma línea de lo que avisan, sin saltos de línea: los números de
// línea del programa no cambian. La línea de cada paso no se pasa como argumento: la dice la foto,
// porque es la línea desde la que se llama al aviso.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

type insercion struct {
	pos   int
	texto string
	orden int // con la misma posición, primero el de orden menor
}

// Instrumenta devuelve el programa con los avisos, o un error si no se puede leer (entonces el
// laboratorio manda el programa tal cual, para que el Playground diga qué falla).
func Instrumenta(src string) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "prog.go", src, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	var ins []insercion
	pon := func(p token.Pos, t string, orden int) { ins = append(ins, insercion{off(p), t, orden}) }

	// los paquetes del aviso, con nombres que no chocan con los del programa
	pon(f.Name.End(), `; import (_lab_rt "runtime"; _lab_os "os"; _lab_sync "sync"; _lab_str "strings")`, 0)

	lista := func(stmts []ast.Stmt) {
		for _, s := range stmts {
			switch s.(type) {
			case *ast.EmptyStmt, *ast.CaseClause, *ast.CommClause:
				// las ramas de un switch o un select no son instrucciones: se avisa dentro de ellas
				continue
			case *ast.ForStmt, *ast.RangeStmt:
				// un bucle se avisa en su cabecera, en cada vuelta (abajo)
				continue
			case *ast.SelectStmt:
				if len(canales(s.(*ast.SelectStmt))) > 0 {
					// un select con casos se avisa en sus casos (como para Delve: primero
					// prepara los casos, uno a uno, y después se queda en el select)
					continue
				}
			}
			pon(s.Pos(), "_lab_P(); ", 1)
		}
	}
	cuerpo := func(t *ast.FuncType, b *ast.BlockStmt) {
		if b == nil || (t.Results != nil && len(t.Results.List) > 0) {
			// una función que devuelve algo no llega nunca a su llave de cierre
			return
		}
		// la llave de cierre, si se llega a ella (si la última instrucción no sale antes)
		if n := len(b.List); n == 0 || !termina(b.List[n-1]) {
			pon(b.Rbrace, "_lab_P(); ", 2)
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			cuerpo(x.Type, x.Body)
		case *ast.FuncLit:
			cuerpo(x.Type, x.Body)
		case *ast.BlockStmt:
			lista(x.List)
		case *ast.CaseClause:
			lista(x.Body)
		case *ast.CommClause:
			lista(x.Body)
		case *ast.ForStmt:
			if x.Cond != nil {
				// la condición se mira en cada vuelta: el aviso va dentro de ella
				pon(x.Cond.Pos(), "_lab_C(", 3)
				pon(x.Cond.End(), ")", 3)
			} else {
				// un for sin condición: un paso en la cabecera en cada vuelta
				pon(x.Body.Lbrace+1, "_lab_P(); ", 0)
			}
		case *ast.RangeStmt:
			// en cada vuelta, la cabecera; al acabar la vuelta, la llave (solo cuenta si el cuerpo
			// es una función, en un range sobre un iterador); al salir, la cabecera otra vez
			l := strconv.Itoa(fset.Position(x.Pos()).Line)
			pon(x.Body.Lbrace+1, "_lab_H(); ", 0)
			pon(x.Body.Rbrace, "_lab_R(); ", 2)
			pon(x.End(), "; _lab_F("+l+")", 5)
		case *ast.SelectStmt:
			cs := canales(x)
			conDefault := false
			for _, c := range x.Body.List {
				if c.(*ast.CommClause).Comm == nil {
					conDefault = true
				}
			}
			for i, c := range cs {
				// con default, el select no espera: no hay paso en su línea
				if i == len(cs)-1 && !conDefault {
					pon(c.Pos(), "_lab_L(_lab_M(), ", 4)
					pon(c.End(), ", "+strconv.Itoa(fset.Position(x.Pos()).Line)+")", 4)
				} else {
					pon(c.Pos(), "_lab_S(_lab_M(), ", 4)
					pon(c.End(), ")", 4)
				}
			}
		case *ast.SwitchStmt:
			if x.Tag == nil {
				// un switch sin nada detrás: cada caso es una condición, y se mira en su línea
				for _, c := range x.Body.List {
					for _, e := range c.(*ast.CaseClause).List {
						pon(e.Pos(), "_lab_C(", 3)
						pon(e.End(), ")", 3)
					}
				}
			}
		}
		return true
	})
	// las variables del paquete que se calculan al arrancar (con una llamada o con otras
	// variables): un paso en su línea, dentro de main.init
	globales := map[string]bool{}
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
			for _, sp := range g.Specs {
				for _, n := range sp.(*ast.ValueSpec).Names {
					globales[n.Name] = true
				}
			}
		}
	}
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
			for _, sp := range g.Specs {
				vs := sp.(*ast.ValueSpec)
				if vs.Type != nil {
					continue
				}
				for _, v := range vs.Values {
					if calcula(v, globales) {
						pon(v.Pos(), "_lab_S(_lab_M(), ", 4)
						pon(v.End(), ")", 4)
					}
				}
			}
		}
	}

	sort.SliceStable(ins, func(i, j int) bool {
		if ins[i].pos != ins[j].pos {
			return ins[i].pos > ins[j].pos
		}
		return ins[i].orden > ins[j].orden
	})
	out := src
	for _, x := range ins {
		out = out[:x.pos] + x.texto + out[x.pos:]
	}
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out + ayudante, nil
}

// canales: las expresiones de canal de los casos de un select
func canales(x *ast.SelectStmt) []ast.Expr {
	var cs []ast.Expr
	for _, c := range x.Body.List {
		switch k := c.(*ast.CommClause).Comm.(type) {
		case *ast.SendStmt:
			cs = append(cs, k.Chan)
		case *ast.ExprStmt:
			if u, ok := k.X.(*ast.UnaryExpr); ok && u.Op == token.ARROW {
				cs = append(cs, u.X)
			}
		case *ast.AssignStmt:
			if u, ok := k.Rhs[0].(*ast.UnaryExpr); ok && u.Op == token.ARROW {
				cs = append(cs, u.X)
			}
		}
	}
	return cs
}

// calcula dice si el valor de una variable del paquete se calcula al arrancar
func calcula(e ast.Expr, globales map[string]bool) bool {
	si := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			si = true
		case *ast.Ident:
			if globales[x.Name] {
				si = true
			}
		case *ast.FuncLit:
			return false
		}
		return !si
	})
	return si
}

// termina dice si una instrucción no deja llegar a lo que va detrás (return, panic, goto, un for
// sin condición, un select vacío): entonces no se pone aviso en la llave de cierre.
func termina(s ast.Stmt) bool {
	switch x := s.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return x.Tok == token.GOTO
	case *ast.ExprStmt:
		if c, ok := x.X.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "panic" {
				return true
			}
		}
	case *ast.ForStmt:
		return x.Cond == nil
	case *ast.SelectStmt:
		return len(x.Body.List) == 0
	}
	return false
}

// ayudante es el aviso. Detrás de 0x1E puede ir una marca: h, la cabecera de un range al empezar
// una vuelta; r, la llave de cierre de su cuerpo; f, la cabecera al salir. Escribe, entre 0x1E y 0x1F, una goroutine tras otra separadas por «|»:
// número, estado y sus marcos del programa (del de arriba al de abajo) como función@línea,
// separados por «;». La primera es la que está en marcha. Con más de 3000 pasos deja de avisar
// y escribe 0x1E ! 0x1F una vez.
const ayudante = `
func init() { _lab_rt.GOMAXPROCS(1) }

var (
	_lab_mu  _lab_sync.Mutex
	_lab_n   int
	_lab_buf = make([]byte, 1<<16)
)

func _lab_C[T ~bool](b T) T { _lab_paso(0, 0); return b }

func _lab_P() { _lab_paso(0, 0) }

func _lab_H() { _lab_paso(0, 'h') }

func _lab_R() { _lab_paso(0, 'r') }

func _lab_F(l int) { _lab_paso(l, 'f') }

func _lab_M() struct{} { _lab_paso(0, 0); return struct{}{} }

func _lab_S[T any](_ struct{}, x T) T { return x }

func _lab_L[T any](_ struct{}, x T, l int) T { _lab_paso(l, 0); return x }

func _lab_paso(linea int, marca byte) {
	_lab_mu.Lock()
	defer _lab_mu.Unlock()
	if _lab_n >= 3000 {
		if _lab_n == 3000 {
			_lab_os.Stdout.Write([]byte("\x1e!\x1f"))
			_lab_n++
		}
		return
	}
	_lab_n++
	n := 0
	for {
		n = _lab_rt.Stack(_lab_buf, true)
		if n < len(_lab_buf) {
			break
		}
		_lab_buf = make([]byte, 2*len(_lab_buf))
	}
	var o _lab_str.Builder
	o.WriteByte(0x1e)
	if marca != 0 {
		o.WriteByte(marca)
	}
	primera := true
	for _, bloque := range _lab_str.Split(string(_lab_buf[:n]), "\n\n") {
		ls := _lab_str.Split(_lab_str.TrimSpace(bloque), "\n")
		if len(ls) == 0 || !_lab_str.HasPrefix(ls[0], "goroutine ") {
			continue
		}
		cab := _lab_str.TrimPrefix(ls[0], "goroutine ")
		i := _lab_str.Index(cab, " [")
		if i < 0 {
			continue
		}
		id, est := cab[:i], _lab_str.TrimSuffix(cab[i+2:], "]:")
		if j := _lab_str.Index(est, ","); j >= 0 {
			est = est[:j]
		}
		var marcos []string
		creador := ""
		for k := 1; k+1 < len(ls); k += 2 {
			fn, lugar := ls[k], _lab_str.TrimSpace(ls[k+1])
			if _lab_str.HasPrefix(fn, "created by ") {
				creador = _lab_str.TrimPrefix(fn, "created by ")
				if j := _lab_str.Index(creador, " in goroutine"); j >= 0 {
					creador = creador[:j]
				}
				break
			}
			if j := _lab_str.LastIndex(fn, "("); j > 0 {
				fn = fn[:j]
			}
			j := _lab_str.Index(lugar, "/prog.go:")
			if j < 0 || _lab_str.HasPrefix(fn, "main._lab_") {
				continue
			}
			l := lugar[j+len("/prog.go:"):]
			if k := _lab_str.Index(l, " "); k >= 0 {
				l = l[:k]
			}
			if primera && len(marcos) == 0 && linea > 0 {
				l = _lab_itoa(linea)
			}
			marcos = append(marcos, _lab_str.TrimPrefix(fn, "main.")+"@"+l)
		}
		if len(marcos) == 0 {
			continue
		}
		if !primera {
			o.WriteByte('|')
		}
		primera = false
		o.WriteString(id + "," + est + "," + _lab_str.Join(marcos, ";"))
		if creador != "" && !_lab_str.HasPrefix(creador, "main.") {
			// la creó Go por su cuenta (las limpiezas de runtime.AddCleanup, un temporizador…)
			o.WriteString("," + creador)
		}
	}
	o.WriteByte(0x1f)
	_lab_os.Stdout.Write([]byte(o.String()))
}

func _lab_itoa(n int) string {
	b := []byte{}
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
`
