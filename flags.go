// Package flags is a small feature flag with a percentage rollout.
//
// A flag is a number from 0 to 100. Each user gets a fixed bucket from 0 to 99
// for each flag. The flag is on for a user when the bucket is below the number.
package flags

import (
	"crypto/sha256"
	"encoding/binary"
	"sync/atomic"
)

// Bucket returns the bucket of one user for one flag, from 0 to 99. There are
// 100 buckets, so one bucket holds about 1% of the users.
//
// The result depends only on the two strings. So every request, every server
// and every restart gives the same user the same bucket, with nothing to store.
//
// The flag name is part of the hash input, so each flag splits the users in a
// different way. See examples/05-flag-name-in-hash.
//
// SHA-256 is slower than a hash made for hash tables, but it spreads the users
// evenly over the buckets, whatever the IDs look like.
func Bucket(flag, userID string) uint32 {
	key := []byte(flag + ":" + userID)
	sum := sha256.Sum256(key)
	n := binary.BigEndian.Uint32(sum[:4])
	return n % 100
}

// Flag is one feature flag. It is safe to use from many goroutines.
type Flag struct {
	name string
	// Request handlers read percent while an operator changes it, so it is an
	// atomic value. A plain uint32 here would be a data race.
	percent atomic.Uint32
}

// New returns a flag that is off for every user.
func New(name string) *Flag {
	return &Flag{name: name}
}

// Name returns the name of the flag.
func (f *Flag) Name() string {
	return f.name
}

// Percent returns the share of users for which the flag is on, from 0 to 100.
func (f *Flag) Percent() uint32 {
	return f.percent.Load()
}

// SetPercent turns the flag on for percent% of the users. The next call to
// Enabled uses the new value. A value above 100 counts as 100.
func (f *Flag) SetPercent(percent uint32) {
	f.percent.Store(min(percent, 100))
}

// Enabled reports whether the flag is on for this user.
//
// A bucket never changes, so a user who has the flag at 1% still has it at
// 10%: the bucket is still below the percent.
func (f *Flag) Enabled(userID string) bool {
	b := Bucket(f.name, userID)
	return b < f.percent.Load()
}
