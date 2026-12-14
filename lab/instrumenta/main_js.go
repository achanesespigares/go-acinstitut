//go:build js

// En el navegador: deja dos funciones globales, goInstrumenta(codigo) y goFormatea(codigo)
// (lo que hace gofmt), que devuelven {codigo} o {error}.
package main

import (
	"go/format"
	"syscall/js"
)

func main() {
	js.Global().Set("goInstrumenta", js.FuncOf(func(this js.Value, args []js.Value) any {
		out, err := Instrumenta(args[0].String())
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"codigo": out}
	}))
	js.Global().Set("goFormatea", js.FuncOf(func(this js.Value, args []js.Value) any {
		out, err := format.Source([]byte(args[0].String()))
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"codigo": string(out)}
	}))
	select {}
}
