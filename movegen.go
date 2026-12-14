package pawnwise

var knightAttacks [64]uint64
var kingAttacks [64]uint64

var knightSteps = [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
var kingSteps = [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}

var bishopDirs = [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
var rookDirs = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func onBoard(file, rank int) bool { return file >= 0 && file < 8 && rank >= 0 && rank < 8 }

func fileGap(from, to int) int {
	d := to%8 - from%8
	if d < 0 {
		return -d
	}
	return d
}

func init() {
	for sq := 0; sq < 64; sq++ {
		file, rank := sq%8, sq/8
		for _, s := range knightSteps {
			if onBoard(file+s[0], rank+s[1]) {
				knightAttacks[sq] |= bit((rank+s[1])*8 + file + s[0])
			}
		}
		for _, s := range kingSteps {
			if onBoard(file+s[0], rank+s[1]) {
				kingAttacks[sq] |= bit((rank+s[1])*8 + file + s[0])
			}
		}
	}
}

func rayAttacks(sq int, occ uint64, dirs [4][2]int) uint64 {
	var out uint64
	file, rank := sq%8, sq/8
	for _, d := range dirs {
		f, r := file+d[0], rank+d[1]
		for onBoard(f, r) {
			target := bit(r*8 + f)
			out |= target
			if occ&target != 0 {
				break
			}
			f += d[0]
			r += d[1]
		}
	}
	return out
}

func (p *Position) bishopAttacks(sq int) uint64 { return rayAttacks(sq, p.all(), bishopDirs) }
func (p *Position) rookAttacks(sq int) uint64   { return rayAttacks(sq, p.all(), rookDirs) }

func (p *Position) attacks(sq int, by Color) bool {
	if knightAttacks[sq]&p.piece[by][Knight] != 0 {
		return true
	}
	if kingAttacks[sq]&p.piece[by][King] != 0 {
		return true
	}
	bishops := p.piece[by][Bishop] | p.piece[by][Queen]
	if bishops != 0 && rayAttacks(sq, p.all(), bishopDirs)&bishops != 0 {
		return true
	}
	rooks := p.piece[by][Rook] | p.piece[by][Queen]
	if rooks != 0 && rayAttacks(sq, p.all(), rookDirs)&rooks != 0 {
		return true
	}
	pawns := p.piece[by][Pawn]
	if pawns != 0 {
		var targets uint64
		if by == White {
			targets = ((pawns << 7) &^ fileH) | ((pawns << 9) &^ fileA)
		} else {
			targets = ((pawns >> 7) &^ fileA) | ((pawns >> 9) &^ fileH)
		}
		if targets&bit(sq) != 0 {
			return true
		}
	}
	return false
}

const (
	fileA uint64 = 0x0101010101010101
	fileH uint64 = 0x8080808080808080
	rank2 uint64 = 0x000000000000FF00
	rank7 uint64 = 0x00FF000000000000
)

func (p *Position) inCheck(c Color) bool {
	k := p.kingSquare(c)
	if k == NoSquare {
		return false
	}
	return p.attacks(k, c^1)
}

func (p *Position) pseudoMoves() []Move {
	var moves []Move
	us, them := p.side, p.side^1
	own := p.occ[us]
	enemy := p.occ[them]

	addPawn := func(from, to int, capture, double, ep bool) {
		if to >= 56 || to < 8 {
			for _, promo := range []PieceType{Queen, Rook, Bishop, Knight} {
				moves = append(moves, Move{From: uint8(from), To: uint8(to), Promo: promo, Capture: capture, EnPass: ep})
			}
			return
		}
		moves = append(moves, Move{From: uint8(from), To: uint8(to), Capture: capture, Double: double, EnPass: ep})
	}

	pawns := p.piece[us][Pawn]
	for b := pawns; b != 0; b &= b - 1 {
		from := trailingZeros(b)
		if us == White {
			one := from + 8
			if one < 64 && p.all()&bit(one) == 0 {
				addPawn(from, one, false, false, false)
				if from >= 8 && from < 16 && p.all()&bit(from+16) == 0 {
					addPawn(from, from+16, false, true, false)
				}
			}
			for _, d := range []int{7, 9} {
				to := from + d
				if to < 0 || to > 63 || fileGap(from, to) != 1 {
					continue
				}
				if enemy&bit(to) != 0 {
					addPawn(from, to, true, false, false)
				} else if to == p.ep && p.ep != NoSquare {
					addPawn(from, to, true, false, true)
				}
			}
		} else {
			one := from - 8
			if one >= 0 && p.all()&bit(one) == 0 {
				addPawn(from, one, false, false, false)
				if from >= 48 && from < 56 && p.all()&bit(from-16) == 0 {
					addPawn(from, from-16, false, true, false)
				}
			}
			for _, d := range []int{-7, -9} {
				to := from + d
				if to < 0 || to > 63 || fileGap(from, to) != 1 {
					continue
				}
				if enemy&bit(to) != 0 {
					addPawn(from, to, true, false, false)
				} else if to == p.ep && p.ep != NoSquare {
					addPawn(from, to, true, false, true)
				}
			}
		}
	}

	for b := p.piece[us][Knight]; b != 0; b &= b - 1 {
		from := trailingZeros(b)
		for t := knightAttacks[from] &^ own; t != 0; t &= t - 1 {
			to := trailingZeros(t)
			moves = append(moves, Move{From: uint8(from), To: uint8(to), Capture: enemy&bit(to) != 0})
		}
	}
	for b := p.piece[us][King]; b != 0; b &= b - 1 {
		from := trailingZeros(b)
		for t := kingAttacks[from] &^ own; t != 0; t &= t - 1 {
			to := trailingZeros(t)
			moves = append(moves, Move{From: uint8(from), To: uint8(to), Capture: enemy&bit(to) != 0})
		}
	}
	for _, pt := range []PieceType{Bishop, Rook, Queen} {
		for b := p.piece[us][pt]; b != 0; b &= b - 1 {
			from := trailingZeros(b)
			var targets uint64
			switch pt {
			case Bishop:
				targets = p.bishopAttacks(from)
			case Rook:
				targets = p.rookAttacks(from)
			case Queen:
				targets = p.bishopAttacks(from) | p.rookAttacks(from)
			}
			for t := targets &^ own; t != 0; t &= t - 1 {
				to := trailingZeros(t)
				moves = append(moves, Move{From: uint8(from), To: uint8(to), Capture: enemy&bit(to) != 0})
			}
		}
	}

	if us == White {
		if p.castling&castleWK != 0 && p.all()&(bit(5)|bit(6)) == 0 &&
			!p.attacks(4, Black) && !p.attacks(5, Black) && !p.attacks(6, Black) {
			moves = append(moves, Move{From: 4, To: 6, CastleK: true})
		}
		if p.castling&castleWQ != 0 && p.all()&(bit(1)|bit(2)|bit(3)) == 0 &&
			!p.attacks(4, Black) && !p.attacks(3, Black) && !p.attacks(2, Black) {
			moves = append(moves, Move{From: 4, To: 2, CastleQ: true})
		}
	} else {
		if p.castling&castleBK != 0 && p.all()&(bit(61)|bit(62)) == 0 &&
			!p.attacks(60, White) && !p.attacks(61, White) && !p.attacks(62, White) {
			moves = append(moves, Move{From: 60, To: 62, CastleK: true})
		}
		if p.castling&castleBQ != 0 && p.all()&(bit(57)|bit(58)|bit(59)) == 0 &&
			!p.attacks(60, White) && !p.attacks(59, White) && !p.attacks(58, White) {
			moves = append(moves, Move{From: 60, To: 58, CastleQ: true})
		}
	}
	return moves
}

func (p *Position) MakeMove(m Move) *Position {
	next := *p
	us := p.side
	them := us ^ 1
	_, pt, _ := p.pieceAt(int(m.From))
	next.clear(us, pt, int(m.From))

	if m.EnPass {
		capSq := int(m.To) - 8
		if us == Black {
			capSq = int(m.To) + 8
		}
		next.clear(them, Pawn, capSq)
	} else if m.Capture {
		_, cpt, ok := p.pieceAt(int(m.To))
		if ok {
			next.clear(them, cpt, int(m.To))
		}
	}

	if m.Promo != NoPiece && m.Promo != Pawn {
		next.put(us, m.Promo, int(m.To))
	} else {
		next.put(us, pt, int(m.To))
	}

	if m.CastleK {
		if us == White {
			next.clear(White, Rook, 7)
			next.put(White, Rook, 5)
		} else {
			next.clear(Black, Rook, 63)
			next.put(Black, Rook, 61)
		}
	}
	if m.CastleQ {
		if us == White {
			next.clear(White, Rook, 0)
			next.put(White, Rook, 3)
		} else {
			next.clear(Black, Rook, 56)
			next.put(Black, Rook, 59)
		}
	}

	next.ep = NoSquare
	if m.Double {
		if us == White {
			next.ep = int(m.From) + 8
		} else {
			next.ep = int(m.From) - 8
		}
	}

	switch m.From {
	case 4:
		next.castling &^= castleWK | castleWQ
	case 0:
		next.castling &^= castleWQ
	case 7:
		next.castling &^= castleWK
	case 60:
		next.castling &^= castleBK | castleBQ
	case 56:
		next.castling &^= castleBQ
	case 63:
		next.castling &^= castleBK
	}
	switch m.To {
	case 0:
		next.castling &^= castleWQ
	case 7:
		next.castling &^= castleWK
	case 56:
		next.castling &^= castleBQ
	case 63:
		next.castling &^= castleBK
	}

	if pt == Pawn || m.Capture {
		next.halfmove = 0
	} else {
		next.halfmove = p.halfmove + 1
	}
	if us == Black {
		next.fullmove = p.fullmove + 1
	} else {
		next.fullmove = p.fullmove
	}
	next.side = them
	return &next
}

func (p *Position) LegalMoves() []Move {
	var out []Move
	for _, m := range p.pseudoMoves() {
		next := p.MakeMove(m)
		if !next.inCheck(p.side) {
			out = append(out, m)
		}
	}
	return out
}

func (p *Position) Perft(depth int) uint64 {
	if depth == 0 {
		return 1
	}
	moves := p.LegalMoves()
	if depth == 1 {
		return uint64(len(moves))
	}
	var nodes uint64
	for _, m := range moves {
		nodes += p.MakeMove(m).Perft(depth - 1)
	}
	return nodes
}
