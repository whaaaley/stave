package count

import (
	"path"
	"regexp"
	"strings"
)

// A test module's mark, then blank lines, comments and other attributes, then the module, which stands there or in a file of its own.
var testModule = regexp.MustCompile(`(?m)^[ \t]*#\[cfg\(test\)\][ \t\r]*\n(?:[ \t]*(?://[^\n]*|#\[[^\n]*\])?[ \t\r]*\n)*[ \t]*(?:pub(?:\([^)\n]*\))? )?mod (\w+)[ \t]*([;{])`)

// testModules gives the Rust files and the folders, with a slash at their end, that stand behind #[cfg(test)] in another file.
func testModules(files []Text) []string {
	var found []string
	for _, file := range files {
		if path.Ext(file.Path) != ".rs" {
			continue
		}
		folder := path.Dir(file.Path)
		if own := strings.TrimSuffix(path.Base(file.Path), ".rs"); own != "main" && own != "lib" && own != "mod" {
			folder = path.Join(folder, own)
		}
		for _, module := range testModule.FindAllSubmatch(file.Body, -1) {
			if string(module[2]) == ";" {
				at := path.Join(folder, string(module[1]))
				found = append(found, at+".rs", at+"/")
			}
		}
	}
	return found
}

// withoutTests takes the test modules out of a Rust file.
func withoutTests(body []byte) []byte {
	var kept []byte
	for {
		at := testModule.FindSubmatchIndex(body)
		if at == nil {
			return append(kept, body...)
		}
		kept = append(kept, body[:at[0]]...)
		if body[at[4]] == ';' {
			kept = append(kept, body[at[0]:at[1]]...)
			body = body[at[1]:]
			continue
		}
		body = body[at[1]+afterBlock(body[at[1]:]):]
	}
}

// What may hold a brace that opens and closes nothing: a comment, a text or a character.
var (
	lineComment = regexp.MustCompile(`^//[^\n]*`)
	rawText     = regexp.MustCompile(`^b?c?r(#*)"`)
	text        = regexp.MustCompile(`^"(?:[^"\\]|\\(?s:.))*"`)
	character   = regexp.MustCompile(`^'(?:[^'\\\n]|\\[^\n][^'\n]*)'`)
	word        = regexp.MustCompile(`^\w+`)
)

// afterBlock is how far a block reaches whose opening brace stands just before the code, its closing brace included.
func afterBlock(code []byte) int {
	depth := 1
	for at := 0; at < len(code); {
		rest := code[at:]
		if raw := rawText.FindSubmatch(rest); raw != nil {
			end := strings.Index(string(rest[len(raw[0]):]), `"`+string(raw[1]))
			if end < 0 {
				return len(code)
			}
			at += len(raw[0]) + end + 1 + len(raw[1])
			continue
		}
		if skipped := lineComment.Find(rest); skipped != nil {
			at += len(skipped)
			continue
		}
		if skipped := text.Find(rest); skipped != nil {
			at += len(skipped)
			continue
		}
		if skipped := character.Find(rest); skipped != nil {
			at += len(skipped)
			continue
		}
		if skipped := word.Find(rest); skipped != nil {
			at += len(skipped)
			continue
		}
		if strings.HasPrefix(string(rest[:min(2, len(rest))]), "/*") {
			at += blockComment(rest)
			continue
		}
		at++
		if rest[0] == '{' {
			depth++
		}
		if rest[0] == '}' {
			depth--
		}
		if depth == 0 {
			return at
		}
	}
	return len(code)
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
