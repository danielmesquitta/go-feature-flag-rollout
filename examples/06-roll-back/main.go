// Slide 09: roll back without a deploy.
//
// The new checkout has a bug: it fails for every user who reaches it. At 1%
// only the users in the rollout see the error. SetPercent(0) hides the new
// code again, and the errors stop at the next request.
package main

import (
	"errors"
	"fmt"
	"os"

	flags "github.com/danielmesquitta/go-feature-flag-rollout"
)

const users = 100_000

var newCheckout = flags.New("new-checkout")

var errTotal = errors.New("new checkout: wrong total")

func checkout(userID string) error {
	if newCheckout.Enabled(userID) {
		return checkoutV2(userID)
	}
	return checkoutV1(userID)
}

func checkoutV1(userID string) error { return nil }

// checkoutV2 has the bug.
func checkoutV2(userID string) error { return errTotal }

// failedCheckouts sends one checkout for each user and counts the errors.
func failedCheckouts() int {
	failed := 0
	for i := range users {
		if err := checkout(fmt.Sprintf("user-%d", i)); err != nil {
			failed++
		}
	}
	return failed
}

func main() {
	atZero := failedCheckouts()
	fmt.Printf("deployed at 0%%:     %5d of %d checkouts failed\n", atZero, users)

	newCheckout.SetPercent(1) // release to 1%
	atOne := failedCheckouts()
	fmt.Printf("released to 1%%:     %5d of %d checkouts failed\n", atOne, users)

	newCheckout.SetPercent(0) // roll back
	afterRollBack := failedCheckouts()
	fmt.Printf("rolled back to 0%%:  %5d of %d checkouts failed\n", afterRollBack, users)

	if atZero != 0 || afterRollBack != 0 {
		fmt.Println("FAIL: at 0% no user may reach the new checkout")
		os.Exit(1)
	}
	if atOne < 850 || atOne > 1150 {
		fmt.Println("FAIL: at 1% about 1,000 of 100,000 users reach the new checkout")
		os.Exit(1)
	}
}
