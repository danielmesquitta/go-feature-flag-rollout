# Deploy is not release

[![CI](https://github.com/danielmesquitta/go-feature-flag-rollout/actions/workflows/ci.yml/badge.svg)](https://github.com/danielmesquitta/go-feature-flag-rollout/actions/workflows/ci.yml)

## What this shows

To deploy is to put new code on the servers. To release is to let users reach
that code. A feature flag separates the two steps: the code reads a value at
run time and chooses the old path or the new path.

This repository has a small feature flag in Go with a percentage rollout. You
ship the new code turned off, turn it on for 1% of the users, raise the
percent, and turn it off again without a new deploy.

Each user gets a fixed bucket from 0 to 99 for each flag. The flag is on when
the bucket is below the percent. All the code is in [`flags.go`](flags.go).

## Requirements

- Go 1.27 or later. I tested with `go1.27.5` on Linux.
- `make` is optional. The section "Check everything" lists the same steps
  without it.
- `go test -race` needs a C compiler, such as `gcc`.

## Run an example

```sh
git clone https://github.com/danielmesquitta/go-feature-flag-rollout.git
cd go-feature-flag-rollout
go run ./examples/04-raise-percent
```

The example raises the percent of one flag while the program runs. It counts
the users who have the feature, and the users who lost it after a change:

```text
  0%: on for      0 users (  0.00%), users who lost the feature: 0
  1%: on for    982 users (  0.98%), users who lost the feature: 0
 10%: on for   9943 users (  9.94%), users who lost the feature: 0
 50%: on for  49928 users ( 49.93%), users who lost the feature: 0
100%: on for 100000 users (100.00%), users who lost the feature: 0
```

The numbers are the same on every machine, because a bucket depends only on
the flag name and the user ID.

## The examples

Run one with `go run ./examples/<name>`. Each example prints what happens and
exits with an error if the result is wrong.

| Example | Slide | What it shows |
| --- | --- | --- |
| `examples/01-ship-it-off` | 03 | A new flag is at 0%. The new checkout is in the program, but none of 100,000 users reaches it. |
| `examples/02-random-per-request` | 04 | The wrong way: a random number for each request. One user gets the new checkout on about 100 of 10,000 requests. |
| `examples/03-fixed-bucket` | 05 | `Bucket` hashes the flag name and the user ID. One user gets the same bucket on every request. About 1% of the users are in bucket 0. |
| `examples/04-raise-percent` | 06 and 07 | `SetPercent` changes the percent at run time. Nobody loses the feature when the percent grows. |
| `examples/05-flag-name-in-hash` | 08 | Two flags at 1%. Without the flag name in the hash, both flags choose the same users. |
| `examples/06-roll-back` | 09 | The new checkout has a bug. `SetPercent(0)` stops the errors without a deploy. |

Example 02 uses random numbers, so its counts change on every run:

```text
user-42 sent 10000 requests
new checkout: 107 requests
old checkout: 9893 requests
```

Example 05 prints how many users two flags share:

```text
users who get new-checkout at 1%, and how many also get new-search:
hash of user ID:              999 users,  999 also get new-search
hash of flag name + user ID:  982 users,    9 also get new-search
```

Example 06 prints the failed checkouts before, during and after the release:

```text
deployed at 0%:         0 of 100000 checkouts failed
released to 1%:       982 of 100000 checkouts failed
rolled back to 0%:      0 of 100000 checkouts failed
```

## What this flag does not do

The percent lives in the memory of one process. In production, every server
must read the same value from a shared store, such as a database, a
configuration service or a feature flag service. Flag services such as
[Unleash](https://docs.getunleash.io/concepts/stickiness) and
[LaunchDarkly](https://launchdarkly.com/docs/home/releases/percentage-rollouts)
choose the users in the same way: they hash the user and the flag into a
bucket.

## Check everything

```sh
make check
```

The same steps without `make`:

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 ./...
for example in examples/*/; do go run "./$example" || break; done
```

The tests in `flags_test.go` check that a bucket never changes, that the
buckets hold about the same number of users, and that many goroutines can read
a flag while another one changes it.

## Sources

- [Feature Toggles (aka Feature Flags)](https://martinfowler.com/articles/feature-toggles.html), by Pete Hodgson
- [Canarying Releases](https://sre.google/workbook/canarying-releases/), in the Google SRE Workbook
- [Stickiness](https://docs.getunleash.io/concepts/stickiness), in the Unleash documentation
- [Percentage rollouts](https://launchdarkly.com/docs/home/releases/percentage-rollouts), in the LaunchDarkly documentation
- [`crypto/sha256`](https://pkg.go.dev/crypto/sha256#Sum256)
- [`sync/atomic.Uint32`](https://pkg.go.dev/sync/atomic#Uint32)
- [`math/rand/v2.Uint32N`](https://pkg.go.dev/math/rand/v2#Uint32N)

## License

[MIT](LICENSE)
