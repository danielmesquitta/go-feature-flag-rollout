// Slide 03: ship the code turned off.
//
// The new checkout is in the program, so it is deployed. The flag starts at
// 0%, so no user reaches it: it is not released.
package main

import (
	"fmt"
	"os"

	flags "github.com/danielmesquitta/go-feature-flag-rollout"
)

const users = 100_000

var newCheckout = flags.New("new-checkout")

func checkout(userID string) string {
	if newCheckout.Enabled(userID) {
		return checkoutV2(userID)
	}
	return checkoutV1(userID)
}

func checkoutV1(userID string) string { return "old checkout" }

func checkoutV2(userID string) string { return "new checkout" }

func main() {
	reachedNew := 0
	for i := range users {
		if checkout(fmt.Sprintf("user-%d", i)) == "new checkout" {
			reachedNew++
		}
	}

	fmt.Printf("flag %q is at %d%%\n", newCheckout.Name(), newCheckout.Percent())
	fmt.Printf("users who reached the new checkout: %d of %d\n", reachedNew, users)

	if reachedNew != 0 {
		fmt.Println("FAIL: a flag at 0% must hide the new code from every user")
		os.Exit(1)
	}
}
