package hfd

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
)

// newToken generates a per-launch capability token (32 random bytes, hex-encoded).
// Every IPC request from JS must carry this token — compared with constant-time
// equality to prevent timing attacks.
func newToken() string {
	buf := make([]byte, 32)
	rand.Read(buf)
	return hex.EncodeToString(buf)
}

// compileOrigins converts AllowOrigins glob patterns (with '*' matching any
// string, including '/') into compiled regexps for fast URI matching.
func compileOrigins(patterns []string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		out = append(out, globToRegexp(p))
	}
	return out
}

// resolveOrigins applies the default origin policy:
//
//	nil → [hfd://app/*] (+ devURL/* when DevURL is set).
//	[]  → block all (empty list).
func resolveOrigins(opts Options) []string {
	if opts.AllowOrigins != nil {
		return opts.AllowOrigins
	}
	origins := []string{"hfd://app/*"}
	if opts.DevURL != "" {
		origins = append(origins, opts.DevURL+"/*")
	}
	return origins
}

// uriAllowed returns true if uri matches at least one compiled origin pattern.
func uriAllowed(uri string, allowed []*regexp.Regexp) bool {
	for _, re := range allowed {
		if re.MatchString(uri) {
			return true
		}
	}
	return false
}

// globToRegexp converts a glob pattern with '*' (any string, including '/')
// into a compiled regexp. The special characters in the literal parts are
// escaped with regexp.QuoteMeta.
func globToRegexp(pattern string) *regexp.Regexp {
	parts := strings.Split(pattern, "*")
	var b strings.Builder
	b.WriteString("^")
	for i, p := range parts {
		b.WriteString(regexp.QuoteMeta(p))
		if i < len(parts)-1 {
			b.WriteString(".*")
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		// a pattern can hardly fail to compile (QuoteMeta is safe);
		// if it somehow does → reject everything.
		return regexp.MustCompile(`^\x00\x00$`)
	}
	return re
}
