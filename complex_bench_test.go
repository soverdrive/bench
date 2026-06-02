package bench

import (
	"testing"
)

// -------------------------------------------------------------------
// Approach 1: The "Complex Struct" Approach
// Contains a slice (non-atomic). This adds "Pointer Chasing" overhead.
// -------------------------------------------------------------------

type PlayerComplex struct {
	Score   uint32
	IsPoison bool
	// In Go, a slice is a 24-byte header (pointer, len, cap).
	// The actual data [1, 2, 3, 4] is stored somewhere else in RAM.
	History []uint8 
}

// -------------------------------------------------------------------
// Approach 2: The "Bit-Packed" Approach
// We pack the score, flags, AND the last 4 history entries into 64 bits.
// -------------------------------------------------------------------

type PlayerFlat uint64

func (p PlayerFlat) IsPoison() bool { return (p & (1 << 63)) != 0 }
func (p PlayerFlat) Score() uint32  { return uint32((p >> 32) & 0x7FFFFFFF) }
// Get the Nth history entry (0-3)
func (p PlayerFlat) History(n int) uint8 {
	return uint8((p >> (uint(n) * 8)) & 0xFF)
}

const NumPlayersComplex = 1_000_000 // 1 Million (Slices use lots of memory)

var complexResult uint32
var flatResult uint32

func BenchmarkComplexAccess(b *testing.B) {
	players := make([]PlayerComplex, NumPlayersComplex)
	for i := range players {
		players[i].Score = uint32(i % 100)
		players[i].IsPoison = (i%2 == 0)
		// Each slice allocation creates a new object on the heap!
		players[i].History = []uint8{1, 2, 3, 4}
	}

	b.ResetTimer()

	var total uint32
	for i := 0; i < b.N; i++ {
		for j := 0; j < NumPlayersComplex; j++ {
			p := &players[j]
			if p.IsPoison {
				total += p.Score
				// POINTER CHASE: The CPU has to find the address of 'History',
				// then jump to a DIFFERENT memory address to read the values.
				total += uint32(p.History[0])
			}
		}
	}
	complexResult = total
}

func BenchmarkFlatAccess(b *testing.B) {
	players := make([]PlayerFlat, NumPlayersComplex)
	for i := range players {
		var p PlayerFlat
		p |= (1 << 63) // Poison
		p |= PlayerFlat(i%100) << 32 // Score
		p |= 1 << 0 // History 0
		p |= 2 << 8 // History 1
		p |= 3 << 16 // History 2
		p |= 4 << 24 // History 3
		players[i] = p
	}

	b.ResetTimer()

	var total uint32
	for i := 0; i < b.N; i++ {
		for j := 0; j < NumPlayersComplex; j++ {
			p := players[j]
			if p.IsPoison() {
				total += p.Score()
				// NO JUMP: The history is already in the register.
				// Just a quick shift and mask.
				total += uint32(p.History(0))
			}
		}
	}
	flatResult = total
}
