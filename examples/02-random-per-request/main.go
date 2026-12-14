// Slide 04: 1% of requests is not 1% of users.
//
// This flag asks for a new random number on every request. So one user gets
// the new checkout on some requests and the old checkout on the others.
//
// This is the wrong way to choose users. Example 03 shows the fix.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
)

const requests = 10_000

// enabled is on for about percent% of the calls. It does not know the user.
func enabled(percent uint32) bool {
	return rand.Uint32N(100) < percent
}

func main() {
	// One user, user-42, sends every request.
	sawNew := 0
	for range requests {
		if enabled(1) {
			sawNew++
		}
	}

	fmt.Printf("user-42 sent %d requests\n", requests)
	fmt.Printf("new checkout: %d requests\n", sawNew)
	fmt.Printf("old checkout: %d requests\n", requests-sawNew)

	// The count changes on every run, but both answers appear. The chance of
	// zero new answers in 10,000 requests is 0.99^10000, about 2 in 10^44.
	if sawNew == 0 || sawNew == requests {
		fmt.Println("FAIL: expected a mix of old and new answers for one user")
		os.Exit(1)
	}
}
