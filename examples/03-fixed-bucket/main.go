// Slide 05: give each user a fixed bucket.
//
// Bucket hashes the flag name and the user ID to a number from 0 to 99. The
// same user always gets the same number, so the answer never changes between
// requests. About 1% of the users are in bucket 0.
package main

import (
	"fmt"
	"os"

	flags "github.com/danielmesquitta/go-feature-flag-rollout"
)

const (
	requests = 10_000
	users    = 100_000
)

func main() {
	failed := false

	// One user, many requests: the bucket is always the same.
	first := flags.Bucket("new-checkout", "user-42")
	for range requests {
		if b := flags.Bucket("new-checkout", "user-42"); b != first {
			fmt.Printf("FAIL: user-42 moved from bucket %d to bucket %d\n", first, b)
			failed = true
			break
		}
	}
	fmt.Printf("user-42 sent %d requests: bucket %d every time\n", requests, first)

	// Many users: about 1% of them are in bucket 0.
	inBucket0 := 0
	for i := range users {
		if flags.Bucket("new-checkout", fmt.Sprintf("user-%d", i)) == 0 {
			inBucket0++
		}
	}
	share := 100 * float64(inBucket0) / users
	fmt.Printf("users in bucket 0: %d of %d (%.2f%%)\n", inBucket0, users, share)

	if share < 0.85 || share > 1.15 {
		fmt.Println("FAIL: bucket 0 must hold about 1% of the users")
		failed = true
	}
	if failed {
		os.Exit(1)
	}
}
