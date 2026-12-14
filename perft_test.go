package pawnwise

import "testing"

func TestPerftStart(t *testing.T) {
	cases := []struct {
		depth int
		want  uint64
	}{
		{1, 20}, {2, 400}, {3, 8902}, {4, 197281}, {5, 4865609},
	}
	for _, c := range cases {
		p, err := ParseFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Perft(c.depth); got != c.want {
			t.Fatalf("start depth %d: got %d want %d", c.depth, got, c.want)
		}
	}
}

func TestPerftKiwipete(t *testing.T) {
	cases := []struct {
		depth int
		want  uint64
	}{
		{1, 48}, {2, 2039}, {3, 97862}, {4, 4085603},
	}
	for _, c := range cases {
		p, err := ParseFEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Perft(c.depth); got != c.want {
			t.Fatalf("kiwipete depth %d: got %d want %d", c.depth, got, c.want)
		}
	}
}

func TestPerftPosition3(t *testing.T) {
	cases := []struct {
		depth int
		want  uint64
	}{
		{1, 14}, {2, 191}, {3, 2812}, {4, 43238}, {5, 674624},
	}
	for _, c := range cases {
		p, err := ParseFEN("8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1")
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Perft(c.depth); got != c.want {
			t.Fatalf("position 3 depth %d: got %d want %d", c.depth, got, c.want)
		}
	}
}
