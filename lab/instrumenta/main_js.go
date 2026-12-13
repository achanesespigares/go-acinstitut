//go:build js

// En el navegador: deja una función global, goInstrumenta(codigo), que devuelve
// {codigo} o {error}.
package main

import "syscall/js"

func main() {
	js.Global().Set("goInstrumenta", js.FuncOf(func(this js.Value, args []js.Value) any {
		out, err := Instrumenta(args[0].String())
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"codigo": out}
	}))
	select {}
}
