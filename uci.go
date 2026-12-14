package pawnwise

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

func UCI(in io.Reader, out io.Writer) {
	sc := bufio.NewScanner(in)
	var pos *Position
	searcher := NewSearcher()
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "uci":
			fmt.Fprintln(out, "id name pawnwise")
			fmt.Fprintln(out, "id author Shamil Habeeb")
			fmt.Fprintln(out, "uciok")
		case "isready":
			fmt.Fprintln(out, "readyok")
		case "ucinewgame":
			searcher = NewSearcher()
		case "position":
			fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
			rest := fields[1:]
			if len(rest) > 0 && rest[0] == "fen" {
				end := len(rest)
				for i, f := range rest {
					if f == "moves" {
						end = i
						break
					}
				}
				fen = strings.Join(rest[1:end], " ")
			}
			p, err := ParseFEN(fen)
			if err != nil {
				continue
			}
			for i, f := range rest {
				if f == "moves" {
					for _, ms := range rest[i+1:] {
						for _, m := range p.LegalMoves() {
							if m.String() == ms {
								p = p.MakeMove(m)
								break
							}
						}
					}
					break
				}
			}
			pos = p
		case "go":
			if pos == nil {
				continue
			}
			budget := time.Second
			depth := 64
			for i := 1; i < len(fields)-1; i++ {
				switch fields[i] {
				case "movetime":
					if ms, err := strconv.Atoi(fields[i+1]); err == nil {
						budget = time.Duration(ms) * time.Millisecond
					}
				case "depth":
					if d, err := strconv.Atoi(fields[i+1]); err == nil {
						depth = d
					}
				}
			}
			res := searcher.Search(pos, depth, budget)
			fmt.Fprintf(out, "bestmove %s\n", res.Best)
		case "quit":
			return
		}
	}
}
