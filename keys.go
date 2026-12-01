package sendora

import "strings"

const testKeyPrefix = "sk_test_"

// IsTestKey reports whether token is a test server's key, whose mail goes
// through everything but delivery and so reaches nobody. Check a key at
// startup to refuse a test key where mail must arrive, and the other way
// round in CI. The check reads the key's prefix, sk_test_, as given, and
// calls nothing. So an account key and a live key are no test key, and nor
// is a key with whitespace before it, which a client would strip.
func IsTestKey(token string) bool {
	return strings.HasPrefix(token, testKeyPrefix)
}
