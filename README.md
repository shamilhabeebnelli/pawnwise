# pawnwise

A chess engine in Go, compiled to WebAssembly so it can be played in the browser.

**Play it: [shamilhabeebnelli.github.io/pawnwise](https://shamilhabeebnelli.github.io/pawnwise/)**

## What is in it

- `board.go` - bitboard position, FEN in and out, castling rights, en passant square
- `movegen.go` - legal move generation (castling, en passant, promotions, pins) and perft
- `eval.go` - material plus piece-square evaluation
- `search.go` - alpha-beta with quiescence, a transposition table on zobrist keys, iterative deepening with a time budget
- `uci.go` - a UCI loop, so it can be driven by any chess GUI or arena
- `cmd/pawnwise` - the UCI binary
- `cmd/wasm` + `web/` - the same engine built to WebAssembly, with the board page it runs on

## Run it

```
go test ./...                      # perft and search tests
go run ./cmd/pawnwise              # UCI, speaks on stdin and stdout
```

To build the browser version yourself:

```
GOOS=js GOARCH=wasm go build -o web/pawnwise.wasm ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
python3 -m http.server -d web 8000
```

Then open `http://localhost:8000`.

## Perft

The move generator is checked against the counts published on the Chess Programming Wiki, and these are the numbers the tests assert:

| Position | Depth | Nodes |
| --- | --- | --- |
| start | 1 | 20 |
| start | 2 | 400 |
| start | 3 | 8,902 |
| start | 4 | 197,281 |
| start | 5 | 4,865,609 |
| Kiwipete | 1 | 48 |
| Kiwipete | 2 | 2,039 |
| Kiwipete | 3 | 97,862 |
| Kiwipete | 4 | 4,085,603 |
| position 3 | 1 | 14 |
| position 3 | 2 | 191 |
| position 3 | 3 | 2,812 |
| position 3 | 4 | 43,238 |
| position 3 | 5 | 674,624 |

## How strong is it

It is a real engine, not a strong one. It reaches depth 3 in about a second in the browser and plays legal, sensible developing moves; it does not have an opening book, null-move pruning, late move reductions or SEE, and the evaluation is material plus piece-square tables only. A club player will beat it. The point of the project is the engine underneath: correct move generation proven by perft, a real search, and a portable build.

## Licence

GPL-3.0 for the engine, LGPL-3.0 for the library parts. See `COPYING` and `COPYING.lesser`.
