package pawnwise

import (
	"testing"
	"time"
)

func TestFindsMateInOne(t *testing.T) {
	p, err := ParseFEN("7k/6pp/8/8/8/8/5PPP/R6K w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	res := NewSearcher().Search(p, 4, time.Second)
	if res.Best.String() != "a1a8" {
		t.Fatalf("best %s score %d", res.Best, res.Score)
	}
	if res.Score < MateScore-10 {
		t.Fatalf("score %d should be mate", res.Score)
	}
}

func TestFindsMateInTwo(t *testing.T) {
	p, err := ParseFEN("6k1/5ppp/8/8/8/8/5PPP/R5K1 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	res := NewSearcher().Search(p, 5, 3*time.Second)
	if res.Score < MateScore-20 {
		t.Fatalf("expected a forced mate, score %d best %s", res.Score, res.Best)
	}
}

func TestPlaysALegalMoveFromStart(t *testing.T) {
	p, err := ParseFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	res := NewSearcher().Search(p, 4, 2*time.Second)
	found := false
	for _, m := range p.LegalMoves() {
		if m == res.Best {
			found = true
		}
	}
	if !found {
		t.Fatalf("search returned an illegal move %s", res.Best)
	}
	if res.Nodes == 0 {
		t.Fatal("no nodes searched")
	}
}

func TestSearchRespectsBudget(t *testing.T) {
	p, _ := ParseFEN("r1bqkbnr/pppp1ppp/2n5/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4")
	start := time.Now()
	NewSearcher().Search(p, 64, 300*time.Millisecond)
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("search ran %v with a 300ms budget", elapsed)
	}
}

func TestZobristIsStable(t *testing.T) {
	a, _ := ParseFEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")
	b, _ := ParseFEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")
	if a.Key() != b.Key() {
		t.Fatal("same position should have the same key")
	}
	c, _ := ParseFEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R b KQkq - 0 1")
	if a.Key() == c.Key() {
		t.Fatal("side to move must change the key")
	}
}
