// Slides 06 and 07: compare the bucket with the percent, then raise the
// percent while the program runs.
//
// SetPercent changes one number in memory. No build and no deploy. A user who
// has the flag at 1% keeps it at 10%, 50% and 100%, because the bucket of the
// user never changes.
package main

import (
	"fmt"
	"os"

	flags "github.com/danielmesquitta/go-feature-flag-rollout"
)

const users = 100_000

func main() {
	newCheckout := flags.New("new-checkout")
	failed := false

	wasOn := make([]bool, users)
	for _, percent := range []uint32{0, 1, 10, 50, 100} {
		newCheckout.SetPercent(percent)

		on, lost := 0, 0
		for i := range users {
			enabled := newCheckout.Enabled(fmt.Sprintf("user-%d", i))
			if enabled {
				on++
			}
			if wasOn[i] && !enabled {
				lost++
			}
			wasOn[i] = enabled
		}

		share := 100 * float64(on) / users
		fmt.Printf("%3d%%: on for %6d users (%6.2f%%), users who lost the feature: %d\n",
			percent, on, share, lost)

		if lost != 0 {
			fmt.Println("FAIL: nobody may lose the feature when the percent grows")
			failed = true
		}
		if diff := share - float64(percent); diff < -0.5 || diff > 0.5 {
			fmt.Printf("FAIL: the share must be close to %d%%\n", percent)
			failed = true
		}
	}

	if failed {
		os.Exit(1)
	}
}
