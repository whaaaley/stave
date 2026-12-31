package charts

import (
	"path"
	"regexp"
	"strings"
)

// A picture's path has to mean one file on every system, so it is held to the names that Linux, macOS and Windows all take, whichever this is.
var (
	plainPath = regexp.MustCompile(`^\.?[A-Za-z0-9_-][A-Za-z0-9._ -]*(/\.?[A-Za-z0-9_-][A-Za-z0-9._ -]*)*\.svg$`)
	reserved  = regexp.MustCompile(`(?i)(^|/)(con|prn|aux|nul|com[0-9]|lpt[0-9]) *(\.|/)`)
	loose     = regexp.MustCompile(`[. ]/`)
)

func portable(file string) bool {
	return plainPath.MatchString(file) && path.Clean(file) == file && !reserved.MatchString(file) && !loose.MatchString(file)
}

// same gives one text for all spellings of a path that macOS and Windows take for one file.
func same(file string) string { return strings.ToLower(file) }
