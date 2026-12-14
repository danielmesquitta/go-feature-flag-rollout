// Slide 08: a different 1% for each flag.
//
// Two flags are at 1%: new-checkout and new-search. If the bucket comes from
// the user ID alone, both flags choose the same users. Those users get every
// new feature first, and every new bug.
//
// With the flag name in the hash input, each flag chooses its own 1%.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"

	flags "github.com/danielmesquitta/go-feature-flag-rollout"
)

const users = 100_000

// bucketByUser ignores the flag name. This is the mistake.
func bucketByUser(flag, userID string) uint32 {
	sum := sha256.Sum256([]byte(userID))
	return binary.BigEndian.Uint32(sum[:4]) % 100
}

// count returns how many users get new-checkout at 1%, and how many of those
// users also get new-search at 1%. A flag at 1% is on for bucket 0.
func count(bucket func(flag, userID string) uint32) (checkout, both int) {
	for i := range users {
		userID := fmt.Sprintf("user-%d", i)
		if bucket("new-checkout", userID) != 0 {
			continue
		}
		checkout++
		if bucket("new-search", userID) == 0 {
			both++
		}
	}
	return checkout, both
}

func main() {
	fmt.Println("users who get new-checkout at 1%, and how many also get new-search:")

	checkout, both := count(bucketByUser)
	fmt.Printf("hash of user ID:             %4d users, %4d also get new-search\n",
		checkout, both)
	if both != checkout {
		fmt.Println("FAIL: without the flag name, both flags must choose the same users")
		os.Exit(1)
	}

	checkout, both = count(flags.Bucket)
	fmt.Printf("hash of flag name + user ID: %4d users, %4d also get new-search\n",
		checkout, both)
	// Two separate 1% groups share about 1% of 1% of the users: about 10 of
	// 100,000.
	if both > 40 {
		fmt.Println("FAIL: the two flags must choose mostly different users")
		os.Exit(1)
	}
}
