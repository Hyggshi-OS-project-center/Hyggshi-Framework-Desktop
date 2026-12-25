package hfd

import (
	"net/url"
	"regexp"
	"strings"
)

// appOrigin matches the pages HFD serves from Options.Assets.
const appOrigin = "hfd://app/*"

// bridgeOrigins returns the patterns whose pages get window.hfd.
func bridgeOrigins(opts Options) []string {
	if opts.AllowOrigins != nil {
		return opts.AllowOrigins
	}
	origins := []string{appOrigin}
	if o := originPattern(opts.DevURL); o != "" {
		origins = append(origins, o)
	}
	return origins
}

// navigationOrigins returns the patterns the main frame may navigate to. The
// app's own pages are always included, even when the bridge is disabled.
func navigationOrigins(opts Options) []string {
	list := []string{appOrigin}
	if o := originPattern(opts.DevURL); o != "" {
		list = append(list, o)
	}
	list = append(list, opts.AllowOrigins...)
	return append(list, opts.AllowNavigation...)
}

// originPattern turns a URL into "scheme://host[:port]/*" ("" if it has no host).
func originPattern(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host + "/*"
}

var portInPattern = regexp.MustCompile(`^([^/]*://(?:\[[^\]]*\]|[^/:]*)):[^/]*`)

// webkitPattern drops the port: WebKit's user-script allow list cannot match
// one, and silently injects nothing. The exact pattern, port included, is still
// enforced by the runtime script and by the IPC check in Go.
func webkitPattern(pattern string) string {
	return portInPattern.ReplaceAllString(pattern, "$1")
}

// globRegexp converts a pattern with '*' (any string, including '/') → regexp.
func globRegexp(pattern string) *regexp.Regexp {
	parts := strings.Split(pattern, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	// cannot fail: everything except the joiners is quoted
	return regexp.MustCompile("^" + strings.Join(parts, ".*") + "$")
}

func compileOrigins(patterns []string) []*regexp.Regexp {
	res := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		res = append(res, globRegexp(p))
	}
	return res
}

func matchesAny(res []*regexp.Regexp, uri string) bool {
	for _, re := range res {
		if re.MatchString(uri) {
			return true
		}
	}
	return false
}
