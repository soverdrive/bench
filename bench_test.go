package bench

import (
	"testing"
)

// -------------------------------------------------------------------
// Approach 1: The "Large Struct" Approach
// Easy to read, but takes up more memory (32 bytes per player)
// -------------------------------------------------------------------

type PlayerStruct struct {
	IsAlive  bool   // 1 byte
	IsPoison bool   // 1 byte
	IsStun   bool   // 1 byte
	Padding  byte   // 1 byte (Go pads structs for memory alignment)
	Score    uint32 // 4 bytes
	Action1  uint8  // 1 byte
	Action2  uint8  // 1 byte
	Action3  uint8  // 1 byte
	Action4  uint8  // 1 byte
	// 12 bytes total, but Go will pad this to 16 or 32 bytes depending on OS/arch
}

// -------------------------------------------------------------------
// Approach 2: The "Bit-Packed" Approach
// Harder to read, but extremely memory dense (8 bytes per player)
// -------------------------------------------------------------------

// PlayerBits packs all the data above into a single 64-bit integer.
// Layout:
// Bits 0-7   : Action 1
// Bits 8-15  : Action 2
// Bits 16-23 : Action 3
// Bits 24-31 : Action 4
// Bits 32-60 : Score (29 bits, max score 536,870,911)
// Bit 61     : IsAlive
// Bit 62     : IsPoison
// Bit 63     : IsStun
type PlayerBits uint64

// Bitwise helper functions
func (p PlayerBits) IsAlive() bool   { return (p & (1 << 61)) != 0 }
func (p PlayerBits) IsPoison() bool  { return (p & (1 << 62)) != 0 }
func (p PlayerBits) Score() uint32   { return uint32((p >> 32) & 0x1FFFFFFF) }
func (p PlayerBits) Action1() uint8  { return uint8(p & 0xFF) }

// -------------------------------------------------------------------
// The Benchmark Setup
// We create a massive array of players to simulate the "Memory Wall"
// -------------------------------------------------------------------

const NumPlayers = 10_000_000 // 10 Million Players

// We need global variables to prevent the compiler from optimizing the loops away
var structResult uint32
var bitsResult uint32

func BenchmarkStructAccess(b *testing.B) {
	// 1. Allocate 10 million Structs
	// ~320 MB of RAM (depending on padding)
	players := make([]PlayerStruct, NumPlayers)
	for i := range players {
		players[i].Score = uint32(i % 100)
		players[i].IsPoison = (i%2 == 0)
	}

	b.ResetTimer() // Don't count setup time

	var total uint32
	for i := 0; i < b.N; i++ {
		// Simulate a game loop where we check every player
		for j := 0; j < NumPlayers; j++ {
			// Memory Access: The CPU has to load the struct fields from RAM/Cache
			if players[j].IsPoison {
				total += players[j].Score
			}
		}
	}
	structResult = total // Prevent dead-code elimination
}

func BenchmarkBitsAccess(b *testing.B) {
	// 1. Allocate 10 million Bit-Packed integers
	// Exactly 80 MB of RAM
	players := make([]PlayerBits, NumPlayers)
	for i := range players {
		var p PlayerBits
		// Pack the score
		p |= PlayerBits(i%100) << 32
		// Pack the poison flag
		if i%2 == 0 {
			p |= (1 << 62)
		}
		players[i] = p
	}

	b.ResetTimer() // Don't count setup time

	var total uint32
	for i := 0; i < b.N; i++ {
		// Simulate a game loop where we check every player
		for j := 0; j < NumPlayers; j++ {
			// CPU Access: The CPU loads a single 64-bit chunk, then does math
			p := players[j]
			if p.IsPoison() {
				total += p.Score()
			}
		}
	}
	bitsResult = total // Prevent dead-code elimination
}
