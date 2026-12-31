package count

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// A module with the attributes before it. It stands there or, behind a semicolon, in a file of its own.
var (
	module    = regexp.MustCompile(`((?:#\s*\[(?:[^\[\]]|\[[^\[\]]*\])*\]\s*)*)\b(?:pub\s*(?:\([^)]*\)\s*)?\s)?\s*mod\s+(?:r#)?(\w+)\s*([;{])`)
	forTests  = regexp.MustCompile(`#\s*\[\s*cfg\s*\(\s*(?:all\s*\((?:(?:[^()]|\([^()]*\))*,)?\s*)?test\s*[,)]`)
	pathGiven = regexp.MustCompile(`#\s*\[\s*path\s*=\s*r?#*"([^"]+)"`)
)

// source is one Rust file. Its code is the body with a space for each letter of a comment, a text or a character, so what stands there is no code, and each place is the same in both.
type source struct{ body, code []byte }

// declared is a module in a file of its own: where that file may be, and the folder its own modules lie in.
type declared struct {
	files, folders []string
	test           bool
}

func (d declared) in(sources map[string]source) bool {
	return slices.ContainsFunc(d.files, func(file string) bool {
		_, there := sources[file]
		return there
	})
}

// modules gives those declared between two places of the file, also inside of others. Their files lie in the folder, and a path of their own begins at base.
func (s source) modules(from, to int, base, folder string, test bool) []declared {
	var found []declared
	for from < to {
		at := module.FindSubmatchIndex(s.code[from:to])
		if at == nil {
			break
		}
		attributes, name := s.body[from+at[2]:from+at[3]], string(s.body[from+at[4]:from+at[5]])
		one := declared{test: test || forTests.Match(s.code[from+at[2]:from+at[3]])}
		below, given := path.Join(folder, name), pathGiven.FindSubmatch(attributes)
		if given != nil {
			below = path.Join(base, string(given[1]))
		}
		inline := s.code[from+at[6]] == '{'
		from += at[1]
		if inline {
			end := from + afterBlock(s.code[from:to])
			found = append(found, s.modules(from, end, below, below, one.test)...)
			from = end
			continue
		}
		one.files, one.folders = []string{below + ".rs", below + "/mod.rs"}, []string{below, below}
		if given != nil {
			one.files, one.folders = []string{below}, []string{path.Dir(below)}
		}
		found = append(found, one)
	}
	return found
}

// program finds the files that Cargo starts a program from without being told, by where they lie.
var program = regexp.MustCompile(`(^|/)(src/bin|examples|benches)/[^/]+\.rs$|(^|/)build\.rs$`)

// ownFolders gives where a file's modules may lie, the likelier first: beside it when a program or a folder begins with it, or else in a folder of its name. Cargo.toml can name any file as a program, so neither is certain.
func ownFolders(file string) []string {
	beside, name := path.Dir(file), strings.TrimSuffix(path.Base(file), ".rs")
	if name == "main" || name == "lib" || name == "mod" {
		return []string{beside}
	}
	if program.MatchString(file) {
		return []string{beside, path.Join(beside, name)}
	}
	return []string{path.Join(beside, name), beside}
}

// testModules gives the files that only tests reach: those behind #[cfg(test)], and the modules these declare. One the program declares too is no test.
func testModules(sources map[string]source) map[string]bool {
	tests := map[string]bool{}
	// declares gives what a file declares, each module from the first of the folders that has it.
	declares := func(file string, folders []string) []declared {
		var all []declared
		for _, folder := range folders {
			for at, one := range sources[file].modules(0, len(sources[file].code), path.Dir(file), folder, false) {
				if at == len(all) {
					all = append(all, one)
				}
				if !all[at].in(sources) {
					all[at] = one
				}
			}
		}
		return all
	}
	var follow func(file string, folders []string, all, are bool)
	follow = func(file string, folders []string, all, are bool) {
		for _, one := range declares(file, folders) {
			if !all && one.test != are {
				continue
			}
			for at, target := range one.files {
				if _, there := sources[target]; there && tests[target] != are {
					tests[target] = are
					follow(target, one.folders[at:at+1], are, are)
				}
			}
		}
	}
	for file := range sources {
		follow(file, ownFolders(file), false, true)
	}
	for file := range sources {
		if !tests[file] {
			follow(file, ownFolders(file), false, false)
		}
	}
	return tests
}

// withoutTests takes the test modules out of a Rust file.
func (s source) withoutTests() []byte {
	var kept []byte
	from := 0
	for _, at := range module.FindAllSubmatchIndex(s.code, -1) {
		if at[0] < from || s.code[at[6]] == ';' || !forTests.Match(s.code[at[2]:at[3]]) {
			continue
		}
		kept = append(kept, s.body[from:at[0]]...)
		from = at[1] + afterBlock(s.code[at[1]:])
	}
	return append(kept, s.body[from:]...)
}

// afterBlock is how far a block reaches whose opening brace stands just before the code, its closing brace included.
func afterBlock(code []byte) int {
	depth := 1
	for at, sign := range code {
		if sign == '{' {
			depth++
		}
		if sign == '}' {
			depth--
		}
		if depth == 0 {
			return at + 1
		}
	}
	return len(code)
}

var (
	lineComment = regexp.MustCompile(`^//[^\n]*`)
	text        = regexp.MustCompile(`^"(?:[^"\\]|\\(?s:.))*"`)
	character   = regexp.MustCompile(`^'(?:[^'\\\n]|\\[^\n][^'\n]*)'`)
	rawText     = regexp.MustCompile(`^b?c?r(#*)"`)
	word        = regexp.MustCompile(`^\w+`)
)

func parse(body []byte) source {
	code := append([]byte(nil), body...)
	for at := 0; at < len(body); {
		length, isCode := token(body[at:])
		for i := at; i < at+length && !isCode; i++ {
			if body[i] != '\n' {
				code[i] = ' '
			}
		}
		at += length
	}
	return source{body, code}
}

// token is the length of what the text begins with, and whether that is code.
func token(rest []byte) (length int, isCode bool) {
	if raw := rawText.FindSubmatch(rest); raw != nil {
		end := strings.Index(string(rest[len(raw[0]):]), `"`+string(raw[1]))
		if end < 0 {
			return len(rest), false
		}
		return len(raw[0]) + end + 1 + len(raw[1]), false
	}
	for _, one := range []*regexp.Regexp{lineComment, text, character} {
		if found := one.Find(rest); found != nil {
			return len(found), false
		}
	}
	if len(rest) > 1 && rest[0] == '/' && rest[1] == '*' {
		return blockComment(rest), false
	}
	return max(1, len(word.Find(rest))), true
}

// blockComment is the length of the comment the code begins with. In Rust one comment may hold another.
func blockComment(code []byte) int {
	depth := 0
	for at := 0; at+1 < len(code); at++ {
		pair := string(code[at : at+2])
		if pair == "/*" {
			depth++
			at++
		}
		if pair == "*/" {
			depth--
			at++
		}
		if depth == 0 {
			return at + 1
		}
	}
	return len(code)
}
