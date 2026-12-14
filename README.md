# pawnwise

A chess engine in Go, compiled to WebAssembly so it can be played in the browser.

The engine is a normal Go library: bitboard board, legal move generation, perft
that matches the published numbers, and a search that plays. The same code
builds to a wasm binary for the demo page.

## What is here

- `board.go` - position, FEN in and out, castling rights, en passant square
- `movegen.go` - legal move generation and perft
- `perft_test.go` - perft against the reference counts (start position, Kiwipete, position 3)

## Perft

The move generator is checked against the counts published on the Chess
Programming Wiki:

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

## Licence

GPL-3.0 for the engine, LGPL-3.0 for the library parts. See `COPYING` and `COPYING.lesser`.
