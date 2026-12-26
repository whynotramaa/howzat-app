//go:build js && wasm

package main

import "syscall/js"

func main() {
	b := newBridge()
	js.Global().Set("howzatEngine", js.ValueOf(map[string]any{
		"open":    js.FuncOf(func(_ js.Value, a []js.Value) any { return b.open(a[0].String()) }),
		"append":  js.FuncOf(func(_ js.Value, a []js.Value) any { return b.append(a[0].Int(), a[1].String()) }),
		"check":   js.FuncOf(func(_ js.Value, a []js.Value) any { return b.check(a[0].Int(), a[1].String()) }),
		"history": js.FuncOf(func(_ js.Value, a []js.Value) any { return b.history(a[0].Int()) }),
		"close":   js.FuncOf(func(_ js.Value, a []js.Value) any { return b.close(a[0].Int()) }),
	}))
	select {}
}
