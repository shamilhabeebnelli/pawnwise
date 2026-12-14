package pawnwise

import (
	"errors"
	"strconv"
	"strings"
)

type Color uint8

const (
	White Color = iota
	Black
)

type PieceType uint8

const (
	Pawn PieceType = iota
	Knight
	Bishop
	Rook
	Queen
	King
	NoPiece PieceType = 255
)

const NoSquare = -1

const (
	castleWK uint8 = 1 << iota
	castleWQ
	castleBK
	castleBQ
)

type Move struct {
	From, To uint8
	Promo    PieceType
	Capture  bool
	Double   bool
	EnPass   bool
	CastleK  bool
	CastleQ  bool
}

type Position struct {
	piece    [2][6]uint64
	occ      [2]uint64
	side     Color
	castling uint8
	ep       int
	halfmove int
	fullmove int
}

func bit(sq int) uint64 { return 1 << uint(sq) }

func (p *Position) all() uint64 { return p.occ[White] | p.occ[Black] }

func (p *Position) put(c Color, pt PieceType, sq int) {
	p.piece[c][pt] |= bit(sq)
	p.occ[c] |= bit(sq)
}

func (p *Position) clear(c Color, pt PieceType, sq int) {
	p.piece[c][pt] &^= bit(sq)
	p.occ[c] &^= bit(sq)
}

func (p *Position) pieceAt(sq int) (Color, PieceType, bool) {
	b := bit(sq)
	for c := White; c <= Black; c++ {
		if p.occ[c]&b == 0 {
			continue
		}
		for pt := Pawn; pt <= King; pt++ {
			if p.piece[c][pt]&b != 0 {
				return c, pt, true
			}
		}
	}
	return White, NoPiece, false
}

func (p *Position) kingSquare(c Color) int {
	k := p.piece[c][King]
	if k == 0 {
		return NoSquare
	}
	return trailingZeros(k)
}

func trailingZeros(b uint64) int {
	n := 0
	for b&1 == 0 {
		b >>= 1
		n++
	}
	return n
}

var pieceLetters = [2][6]byte{
	{'P', 'N', 'B', 'R', 'Q', 'K'},
	{'p', 'n', 'b', 'r', 'q', 'k'},
}

var letterPiece = map[byte]struct {
	c  Color
	pt PieceType
}{
	'P': {White, Pawn}, 'N': {White, Knight}, 'B': {White, Bishop},
	'R': {White, Rook}, 'Q': {White, Queen}, 'K': {White, King},
	'p': {Black, Pawn}, 'n': {Black, Knight}, 'b': {Black, Bishop},
	'r': {Black, Rook}, 'q': {Black, Queen}, 'k': {Black, King},
}

var ErrBadFEN = errors.New("pawnwise: bad fen")

func ParseFEN(fen string) (*Position, error) {
	fields := strings.Fields(fen)
	if len(fields) < 4 {
		return nil, ErrBadFEN
	}
	p := &Position{ep: NoSquare, fullmove: 1}
	rows := strings.Split(fields[0], "/")
	if len(rows) != 8 {
		return nil, ErrBadFEN
	}
	for r, row := range rows {
		rank := 7 - r
		file := 0
		for i := 0; i < len(row); i++ {
			ch := row[i]
			if ch >= '1' && ch <= '8' {
				file += int(ch - '0')
				continue
			}
			lp, ok := letterPiece[ch]
			if !ok || file > 7 {
				return nil, ErrBadFEN
			}
			p.put(lp.c, lp.pt, rank*8+file)
			file++
		}
		if file != 8 {
			return nil, ErrBadFEN
		}
	}
	switch fields[1] {
	case "w":
		p.side = White
	case "b":
		p.side = Black
	default:
		return nil, ErrBadFEN
	}
	if fields[2] != "-" {
		for i := 0; i < len(fields[2]); i++ {
			switch fields[2][i] {
			case 'K':
				p.castling |= castleWK
			case 'Q':
				p.castling |= castleWQ
			case 'k':
				p.castling |= castleBK
			case 'q':
				p.castling |= castleBQ
			default:
				return nil, ErrBadFEN
			}
		}
	}
	if fields[3] != "-" {
		if len(fields[3]) != 2 {
			return nil, ErrBadFEN
		}
		file := int(fields[3][0] - 'a')
		rank := int(fields[3][1] - '1')
		if file < 0 || file > 7 || rank < 0 || rank > 7 {
			return nil, ErrBadFEN
		}
		p.ep = rank*8 + file
	}
	if len(fields) > 4 {
		if v, err := strconv.Atoi(fields[4]); err == nil {
			p.halfmove = v
		}
	}
	if len(fields) > 5 {
		if v, err := strconv.Atoi(fields[5]); err == nil {
			p.fullmove = v
		}
	}
	return p, nil
}

func (p *Position) FEN() string {
	var b strings.Builder
	for rank := 7; rank >= 0; rank-- {
		empty := 0
		for file := 0; file < 8; file++ {
			sq := rank*8 + file
			c, pt, ok := p.pieceAt(sq)
			if !ok {
				empty++
				continue
			}
			if empty > 0 {
				b.WriteByte(byte('0' + empty))
				empty = 0
			}
			b.WriteByte(pieceLetters[c][pt])
		}
		if empty > 0 {
			b.WriteByte(byte('0' + empty))
		}
		if rank > 0 {
			b.WriteByte('/')
		}
	}
	if p.side == White {
		b.WriteString(" w ")
	} else {
		b.WriteString(" b ")
	}
	if p.castling == 0 {
		b.WriteByte('-')
	} else {
		if p.castling&castleWK != 0 {
			b.WriteByte('K')
		}
		if p.castling&castleWQ != 0 {
			b.WriteByte('Q')
		}
		if p.castling&castleBK != 0 {
			b.WriteByte('k')
		}
		if p.castling&castleBQ != 0 {
			b.WriteByte('q')
		}
	}
	b.WriteByte(' ')
	if p.ep == NoSquare {
		b.WriteByte('-')
	} else {
		b.WriteByte(byte('a' + p.ep%8))
		b.WriteByte(byte('1' + p.ep/8))
	}
	b.WriteByte(' ')
	b.WriteString(strconv.Itoa(p.halfmove))
	b.WriteByte(' ')
	b.WriteString(strconv.Itoa(p.fullmove))
	return b.String()
}

func (p *Position) InCheck() bool { return p.inCheck(p.side) }

func (p *Position) SideToMove() Color { return p.side }

func (p *Position) PieceCount(c Color, pt PieceType) int { return popcount(p.piece[c][pt]) }
