//go:build js && wasm

package main

import (
	"syscall/js"
	"time"

	"github.com/shamilhabeebnelli/pawnwise"
)

func main() {
	api := js.Global().Get("Object").New()
	api.Set("startFen", js.FuncOf(func(js.Value, []js.Value) any {
		return "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	}))
	api.Set("legalMoves", js.FuncOf(func(_ js.Value, args []js.Value) any {
		p, err := pawnwise.ParseFEN(args[0].String())
		if err != nil {
			return js.Null()
		}
		moves := p.LegalMoves()
		out := make([]any, len(moves))
		for i, m := range moves {
			out[i] = m.String()
		}
		return js.ValueOf(out)
	}))
	api.Set("apply", js.FuncOf(func(_ js.Value, args []js.Value) any {
		p, err := pawnwise.ParseFEN(args[0].String())
		if err != nil {
			return ""
		}
		want := args[1].String()
		for _, m := range p.LegalMoves() {
			if m.String() == want {
				return p.MakeMove(m).FEN()
			}
		}
		return ""
	}))
	api.Set("bestMove", js.FuncOf(func(_ js.Value, args []js.Value) any {
		p, err := pawnwise.ParseFEN(args[0].String())
		if err != nil {
			return js.Null()
		}
		ms := 600
		if len(args) > 1 && args[1].Type() == js.TypeNumber {
			ms = args[1].Int()
		}
		res := pawnwise.NewSearcher().Search(p, 64, time.Duration(ms)*time.Millisecond)
		out := js.Global().Get("Object").New()
		out.Set("move", res.Best.String())
		out.Set("score", res.Score)
		out.Set("depth", res.Depth)
		out.Set("nodes", res.Nodes)
		return out
	}))
	api.Set("evaluate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		p, err := pawnwise.ParseFEN(args[0].String())
		if err != nil {
			return 0
		}
		return p.Evaluate()
	}))
	api.Set("inCheck", js.FuncOf(func(_ js.Value, args []js.Value) any {
		p, err := pawnwise.ParseFEN(args[0].String())
		if err != nil {
			return false
		}
		return p.InCheck()
	}))
	js.Global().Set("pawnwise", api)
	select {}
}
