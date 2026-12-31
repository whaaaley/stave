// Package count counts lines of code, without tests, comments, blank lines and generated files.
package count

import (
	"path"
	"regexp"
	"strings"
)

// Text is one file of the project: its path below the root, with slashes, and what it holds.
type Text struct {
	Path string
	Body []byte
}

var (
	others       = regexp.MustCompile(`(^|/)(vendor|third_party|testdata|fixtures|grammars)/`)
	testFile     = regexp.MustCompile(`(^|/)(tests?|__tests__)/|[._]tests?\.[a-z]+$|(^|/)(tests?|test_[^/]*)\.(rs|py|c)$`)
	generated    = regexp.MustCompile(`Code generated|@generated`)
	moduleBegins = regexp.MustCompile(`^(pub(\([a-z]+\))? )?mod [a-z_]+ *\{`)
	moduleNamed  = regexp.MustCompile(`(?m)^#\[cfg\(test\)\]\r?\n(?:pub(?:\(\w+\))? )?mod (\w+);`)
)

func Lines(files []Text) int {
	tests := testModules(files)
	total := 0
	for _, file := range files {
		if !others.MatchString(file.Path) && !testFile.MatchString(file.Path) && !tests[file.Path] {
			total += lines(file)
		}
	}
	return total
}

// testModules gives the Rust files that stand behind #[cfg(test)] in another file.
func testModules(files []Text) map[string]bool {
	found := map[string]bool{}
	for _, file := range files {
		if path.Ext(file.Path) != ".rs" {
			continue
		}
		folder := path.Dir(file.Path)
		if own := strings.TrimSuffix(path.Base(file.Path), ".rs"); own != "main" && own != "lib" && own != "mod" {
			folder = path.Join(folder, own)
		}
		for _, module := range moduleNamed.FindAllSubmatch(file.Body, -1) {
			found[path.Join(folder, string(module[1])+".rs")] = true
		}
	}
	return found
}

func lines(file Text) int {
	python, rust := path.Ext(file.Path) == ".py", path.Ext(file.Path) == ".rs"
	count, inBlock, marked := 0, false, false
	for line := range strings.Lines(string(file.Body)) {
		line = strings.Trim(line, " \t\r\n")
		hash := python && strings.HasPrefix(line, "#")
		opens := strings.HasPrefix(line, "/*")
		if (inBlock || opens || hash || strings.HasPrefix(line, "//")) && generated.MatchString(line) {
			return 0
		}
		if inBlock {
			if _, rest, ends := strings.Cut(line, "*/"); ends {
				inBlock = false
				if rest != "" {
					count++
				}
			}
			continue
		}
		if line == "" || hash || strings.HasPrefix(line, "//") {
			continue
		}
		if opens {
			inBlock = !strings.Contains(line, "*/")
			continue
		}
		if marked && moduleBegins.MatchString(line) {
			// What follows is the file's test module, and the line before it was its mark.
			return count - 1
		}
		marked = rust && strings.HasPrefix(line, "#[cfg(test)]")
		count++
	}
	return count
}
