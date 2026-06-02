package bench

import (
	"testing"
)

// -------------------------------------------------------------------
// Approach 1: The "Map & Nested Struct" Approach
// Uses a map for action counts and a sub-struct for PowerUps.
// -------------------------------------------------------------------

type PowerUp struct {
	Type     uint8
	Duration uint8
}

type PlayerMap struct {
	Score        uint32
	IsPoison     bool
	Power        PowerUp
	ActionCounts map[string]int
}

// -------------------------------------------------------------------
// Approach 2: The "Bit-Packed" Approach
// We assume we have 4 types of actions (Jump, Shoot, Run, Block).
// We pack EVERYTHING into a single uint64.
// -------------------------------------------------------------------

type PlayerPacked uint64

// Bit Layout:
// 0-6   : JumpCount (7 bits, 0-127)
// 7-13  : ShootCount (7 bits)
// 14-20 : RunCount (7 bits)
// 21-27 : BlockCount (7 bits)
// 28-35 : PowerDuration (8 bits)
// 36-39 : PowerType (4 bits)
// 40    : IsPoison (1 bit)
// 41-60 : Score (20 bits, up to 1M)
func (p PlayerPacked) ActionCount(action string) int {
	switch action {
	case "jump":  return int(p & 0x7F)
	case "shoot": return int((p >> 7) & 0x7F)
	case "run":   return int((p >> 14) & 0x7F)
	case "block": return int((p >> 21) & 0x7F)
	}
	return 0
}

func (p PlayerPacked) PowerDuration() uint8 { return uint8((p >> 28) & 0xFF) }
func (p PlayerPacked) IsPoison() bool       { return (p & (1 << 40)) != 0 }
func (p PlayerPacked) Score() uint32        { return uint32((p >> 41) & 0xFFFFF) }

const NumPlayersMap = 100_000 // Maps are very expensive, so we use a smaller count

var mapResult uint32
var packedResult uint32

func BenchmarkMapAccess(b *testing.B) {
	players := make([]PlayerMap, NumPlayersMap)
	for i := range players {
		players[i].Score = uint32(i % 100)
		players[i].IsPoison = true
		players[i].Power = PowerUp{Type: 1, Duration: 10}
		// Allocate a map for every single player!
		players[i].ActionCounts = map[string]int{
			"jump": 5,
			"shoot": 2,
		}
	}

	b.ResetTimer()

	var total uint32
	for i := 0; i < b.N; i++ {
		for j := 0; j < NumPlayersMap; j++ {
			p := &players[j]
			if p.IsPoison {
				total += p.Score
				total += uint32(p.Power.Duration)
				// HASHING OVERHEAD: The CPU has to hash the string "jump", 
				// find the bucket, and handle potential collisions.
				total += uint32(p.ActionCounts["jump"])
			}
		}
	}
	mapResult = total
}

func BenchmarkPackedAccess(b *testing.B) {
	players := make([]PlayerPacked, NumPlayersMap)
	for i := range players {
		var p PlayerPacked
		p |= (1 << 40)                   // IsPoison
		p |= PlayerPacked(i%100) << 41   // Score
		p |= 10 << 28                    // PowerDuration
		p |= 5 << 0                      // JumpCount
		p |= 2 << 7                      // ShootCount
		players[i] = p
	}

	b.ResetTimer()

	var total uint32
	for i := 0; i < b.N; i++ {
		for j := 0; j < NumPlayersMap; j++ {
			p := players[j]
			if p.IsPoison() {
				total += p.Score()
				total += uint32(p.PowerDuration())
				// SIMPLE MATH: No hashing, just a shift and a mask.
				total += uint32(p.ActionCount("jump"))
			}
		}
	}
	packedResult = total
}
