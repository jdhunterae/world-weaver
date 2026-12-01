package randomness

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
)

// NewStream returns a new deterministic random generator derived from
// the master seed and identifier. Generators created with identical
// inputs produce identical sequences but maintain independent state.
func NewStream(masterSeed uint64, identifier string) *rand.Rand {
	seed1, seed2 := deriveSeeds(masterSeed, identifier)
	src := rand.NewPCG(seed1, seed2)
	return rand.New(src)
}

// deriveSeeds hashes the big-endian master seed followed by the raw
// identifier bytes using SHA-256. The first 16 bytes of the digest
// are interpreted as two big-endian uint64 PCG seeds.
func deriveSeeds(masterSeed uint64, identifier string) (uint64, uint64) {
	buffer := binary.BigEndian.AppendUint64(nil, masterSeed)
	buffer = append(buffer, []byte(identifier)...)
	digest := sha256.Sum256(buffer)
	return binary.BigEndian.Uint64(digest[0:8]), binary.BigEndian.Uint64(digest[8:16])
}
