package flags

import (
	"fmt"
	"sync"
	"testing"
)

const users = 100_000

func userID(i int) string {
	return fmt.Sprintf("user-%d", i)
}

// The bucket must be the same on every machine and in every Go version, or two
// servers would give one user two answers. So this test pins real values.
func TestBucketIsFixed(t *testing.T) {
	tests := []struct {
		flag, userID string
		want         uint32
	}{
		{"new-checkout", "user-1", 83},
		{"new-checkout", "user-42", 0},
		{"new-search", "user-42", 28},
	}
	for _, tt := range tests {
		if got := Bucket(tt.flag, tt.userID); got != tt.want {
			t.Errorf("Bucket(%q, %q) = %d, want %d", tt.flag, tt.userID, got, tt.want)
		}
	}
}

func TestBucketRange(t *testing.T) {
	for i := range users {
		if b := Bucket("new-checkout", userID(i)); b > 99 {
			t.Fatalf("bucket %d is outside 0 to 99", b)
		}
	}
}

// Every bucket must hold close to 1% of the users.
func TestBucketsAreEven(t *testing.T) {
	var counts [100]int
	for i := range users {
		counts[Bucket("new-checkout", userID(i))]++
	}
	for b, n := range counts {
		if n < 850 || n > 1150 {
			t.Errorf("bucket %d holds %d of %d users, want about 1,000", b, n, users)
		}
	}
}

func TestOffByDefault(t *testing.T) {
	flag := New("new-checkout")
	for i := range users {
		if flag.Enabled(userID(i)) {
			t.Fatalf("a new flag is on for %s", userID(i))
		}
	}
}

func TestOnForEveryoneAt100(t *testing.T) {
	flag := New("new-checkout")
	flag.SetPercent(100)
	for i := range users {
		if !flag.Enabled(userID(i)) {
			t.Fatalf("the flag is off for %s at 100%%", userID(i))
		}
	}
}

func TestSetPercentAbove100(t *testing.T) {
	flag := New("new-checkout")
	flag.SetPercent(250)
	if got := flag.Percent(); got != 100 {
		t.Errorf("Percent() = %d, want 100", got)
	}
}

// A user who has the flag at a low percent must keep it at every higher
// percent.
func TestUsersStayInWhenPercentGrows(t *testing.T) {
	const users = 10_000
	flag := New("new-checkout")
	wasOn := make([]bool, users)
	for percent := uint32(1); percent <= 100; percent++ {
		flag.SetPercent(percent)
		for i := range users {
			on := flag.Enabled(userID(i))
			if wasOn[i] && !on {
				t.Fatalf("%s lost the flag at %d%%", userID(i), percent)
			}
			wasOn[i] = on
		}
	}
}

// Run with "go test -race". Readers call Enabled while a writer changes the
// percent, as request handlers and an operator do in a real service.
func TestConcurrentUse(t *testing.T) {
	flag := New("new-checkout")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 10_000 {
				flag.Enabled(userID(i))
			}
		})
	}
	wg.Go(func() {
		for percent := range uint32(101) {
			flag.SetPercent(percent)
		}
	})
	wg.Wait()
}
