package round_robin_test

import (
	"fmt"

	"github.com/pschlump/pluto/round_robin"
)

func ExampleSchedule() {
	rounds := round_robin.Schedule([]string{"a", "b", "c", "d"})
	for i, round := range rounds {
		fmt.Printf("round %d:", i+1)
		for _, match := range round.Matches {
			fmt.Printf(" %s-%s", match.A, match.B)
		}
		fmt.Println()
	}
	// Output:
	// round 1: a-d b-c
	// round 2: a-c d-b
	// round 3: a-b c-d
}

func ExampleSchedule_bye() {
	rounds := round_robin.Schedule([]string{"a", "b", "c"})
	for i, round := range rounds {
		fmt.Printf("round %d: bye=%s", i+1, round.Bye)
		for _, match := range round.Matches {
			fmt.Printf(" match=%s-%s", match.A, match.B)
		}
		fmt.Println()
	}
	// Output:
	// round 1: bye=a match=b-c
	// round 2: bye=b match=a-c
	// round 3: bye=c match=a-b
}
