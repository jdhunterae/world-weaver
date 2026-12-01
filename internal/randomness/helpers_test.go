package randomness

import (
	"math/rand/v2"
	"testing"
)

func advanceStream(stream *rand.Rand, iterations int) {
	for i := 0; i < iterations; i++ {
		stream.Uint64()
	}
}

func assertStreamsMatch(t *testing.T, stream1, stream2 *rand.Rand, iterations int) {
	t.Helper()

	for i := 0; i < iterations; i++ {
		value1 := stream1.Uint64()
		value2 := stream2.Uint64()

		if value1 != value2 {
			t.Fatalf("expected %d to match %d, on iteration %d of %d", value1, value2, i+1, iterations)
		}
	}
}

func assertStreamsDiffer(t *testing.T, stream1, stream2 *rand.Rand, iterations int) {
	t.Helper()

	matchCount := 0

	for i := 0; i < iterations; i++ {
		value1 := stream1.Uint64()
		value2 := stream2.Uint64()

		if value1 == value2 {
			matchCount++
		}
	}
	if matchCount == iterations {
		t.Fatalf("expected streams to differ, but they matched on all %d iterations", iterations)
	}
}
