//go:build integration

package json

// RejectUnknownMembers makes every later Read fail on a name that no field
// has. Only the build of the tests against the real API holds it, and they
// call it before their first read, so that a key that the SDK skips fails
// them.
func RejectUnknownMembers() {
	rejectUnknownMembers = true
}
