package pawnwise

import (
	"math/rand"
	"sort"
	"time"
)

const (
	MateScore = 30000
	Infinity  = 1 << 20
)

var (
	zPiece  [2][6][64]uint64
	zSide   uint64
	zCastle [16]uint64
	zEp     [64]uint64
)

func init() {
	rng := rand.New(rand.NewSource(20261214))
	next := func() uint64 { return rng.Uint64() }
	for c := 0; c < 2; c++ {
		for pt := 0; pt < 6; pt++ {
			for sq := 0; sq < 64; sq++ {
				zPiece[c][pt][sq] = next()
			}
		}
	}
	zSide = next()
	for i := 0; i < 16; i++ {
		zCastle[i] = next()
	}
	for i := 0; i < 64; i++ {
		zEp[i] = next()
	}
}

func (p *Position) Key() uint64 {
	var k uint64
	for c := White; c <= Black; c++ {
		for pt := Pawn; pt <= King; pt++ {
			for b := p.piece[c][pt]; b != 0; b &= b - 1 {
				k ^= zPiece[c][pt][trailingZeros(b)]
			}
		}
	}
	if p.side == Black {
		k ^= zSide
	}
	k ^= zCastle[p.castling&15]
	if p.ep != NoSquare {
		k ^= zEp[p.ep]
	}
	return k
}

const (
	flagExact uint8 = iota
	flagLower
	flagUpper
)

type ttEntry struct {
	key   uint64
	depth int
	score int
	flag  uint8
	move  Move
}

type Searcher struct {
	tt       map[uint64]ttEntry
	nodes    int
	deadline time.Time
	stopped  bool
}

func NewSearcher() *Searcher { return &Searcher{tt: map[uint64]ttEntry{}} }

func (s *Searcher) Nodes() int { return s.nodes }

func (s *Searcher) outOfTime() bool {
	if s.stopped {
		return true
	}
	if s.nodes&2047 != 0 {
		return false
	}
	if !s.deadline.IsZero() && time.Now().After(s.deadline) {
		s.stopped = true
	}
	return s.stopped
}

func moveScore(p *Position, m Move, ttMove Move) int {
	if m.From == ttMove.From && m.To == ttMove.To && m.Promo == ttMove.Promo {
		return 1 << 20
	}
	score := 0
	if m.Capture {
		_, victim, ok := p.pieceAt(int(m.To))
		if ok {
			score = 10*pieceValue[victim] - pieceValue[pieceTypeAt(p, m.From)]
		} else {
			score = 10 * pieceValue[Pawn]
		}
	}
	if m.Promo != NoPiece {
		score += pieceValue[m.Promo]
	}
	return score
}

func pieceTypeAt(p *Position, sq uint8) PieceType {
	_, pt, ok := p.pieceAt(int(sq))
	if !ok {
		return Pawn
	}
	return pt
}

func (s *Searcher) order(p *Position, moves []Move, ttMove Move) {
	sort.SliceStable(moves, func(i, j int) bool {
		return moveScore(p, moves[i], ttMove) > moveScore(p, moves[j], ttMove)
	})
}

func (s *Searcher) quiesce(p *Position, alpha, beta, ply, qdepth int) int {
	s.nodes++
	if s.outOfTime() || qdepth >= 4 {
		return p.Evaluate()
	}
	stand := p.Evaluate()
	if stand >= beta {
		return beta
	}
	if stand > alpha {
		alpha = stand
	}
	for _, m := range p.pseudoMoves() {
		if !m.Capture && m.Promo == NoPiece {
			continue
		}
		if m.Capture && !m.EnPass {
			_, victim, ok := p.pieceAt(int(m.To))
			if ok && stand+pieceValue[victim]+200 < alpha {
				continue
			}
		}
		next := p.MakeMove(m)
		if next.inCheck(p.side) {
			continue
		}
		score := -s.quiesce(next, -beta, -alpha, ply+1, qdepth+1)
		if score >= beta {
			return beta
		}
		if score > alpha {
			alpha = score
		}
	}
	return alpha
}

func (s *Searcher) negamax(p *Position, depth, alpha, beta, ply int) int {
	if s.outOfTime() {
		return p.Evaluate()
	}
	moves := p.LegalMoves()
	if len(moves) == 0 {
		if p.inCheck(p.side) {
			return -MateScore + ply
		}
		return 0
	}
	if depth == 0 {
		if ply <= 1 {
			return p.Evaluate()
		}
		return s.quiesce(p, alpha, beta, ply, 0)
	}
	s.nodes++

	key := p.Key()
	ttMove := Move{}
	if e, ok := s.tt[key]; ok {
		ttMove = e.move
		if e.depth >= depth {
			switch e.flag {
			case flagExact:
				return e.score
			case flagLower:
				if e.score >= beta {
					return e.score
				}
			case flagUpper:
				if e.score <= alpha {
					return e.score
				}
			}
		}
	}

	s.order(p, moves, ttMove)
	best := -Infinity
	bestMove := moves[0]
	origAlpha := alpha
	for _, m := range moves {
		score := -s.negamax(p.MakeMove(m), depth-1, -beta, -alpha, ply+1)
		if s.stopped {
			break
		}
		if score > best {
			best = score
			bestMove = m
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			break
		}
	}
	if !s.stopped {
		flag := flagExact
		if best <= origAlpha {
			flag = flagUpper
		} else if best >= beta {
			flag = flagLower
		}
		s.tt[key] = ttEntry{key: key, depth: depth, score: best, flag: flag, move: bestMove}
	}
	return best
}

type Result struct {
	Best  Move
	Score int
	Depth int
	Nodes int
	PV    []Move
}

func (s *Searcher) Search(p *Position, depth int, budget time.Duration) Result {
	s.nodes = 0
	s.stopped = false
	s.deadline = time.Time{}
	if budget > 0 {
		s.deadline = time.Now().Add(budget)
	}
	moves := p.LegalMoves()
	if len(moves) == 0 {
		return Result{}
	}
	best := Result{Best: moves[0]}
	for d := 1; d <= depth; d++ {
		res := s.searchRoot(p, d)
		if s.stopped && d > 1 {
			break
		}
		res.Depth = d
		res.Nodes = s.nodes
		best = res
		if abs(res.Score) > MateScore-100 {
			break
		}
		if s.outOfTime() {
			break
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (s *Searcher) searchRoot(p *Position, depth int) Result {
	moves := p.LegalMoves()
	key := p.Key()
	ttMove := Move{}
	if e, ok := s.tt[key]; ok {
		ttMove = e.move
	}
	s.order(p, moves, ttMove)
	alpha, beta := -Infinity, Infinity
	bestScore := -Infinity
	bestMove := moves[0]
	for _, m := range moves {
		score := -s.negamax(p.MakeMove(m), depth-1, -beta, -alpha, 1)
		if s.stopped {
			break
		}
		if score > bestScore {
			bestScore = score
			bestMove = m
		}
		if score > alpha {
			alpha = score
		}
	}
	if bestScore == -Infinity {
		bestMove = s.staticBest(p, moves)
		bestScore = p.MakeMove(bestMove).Evaluate()
	}
	return Result{Best: bestMove, Score: bestScore}
}

func (s *Searcher) staticBest(p *Position, moves []Move) Move {
	best := moves[0]
	bestScore := -Infinity
	for _, m := range moves {
		if score := p.MakeMove(m).Evaluate(); score > bestScore {
			bestScore = score
			best = m
		}
	}
	return best
}

func (s *Searcher) BestMove(p *Position, budget time.Duration) Move {
	return s.Search(p, 64, budget).Best
}

func (m Move) String() string {
	s := squareName(int(m.From)) + squareName(int(m.To))
	switch m.Promo {
	case Queen:
		s += "q"
	case Rook:
		s += "r"
	case Bishop:
		s += "b"
	case Knight:
		s += "n"
	}
	return s
}

func squareName(sq int) string {
	return string([]byte{byte('a' + sq%8), byte('1' + sq/8)})
}
