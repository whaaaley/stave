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
	others    = regexp.MustCompile(`(^|/)(vendor|third_party|testdata|fixtures|grammars)/`)
	testFile  = regexp.MustCompile(`(^|/)(tests?|__tests__)/|[._]tests?\.[a-z]+$|(^|/)(tests?|test_[^/]*)\.(rs|py|c)$`)
	generated = regexp.MustCompile(`Code generated|@generated`)
)

// Project holds the files to count, and all Rust files, since one that is not counted may say that another is a test.
type Project struct{ Chosen, Rust []Text }

func Lines(project Project) int {
	files := project.Chosen
	sources := map[string]source{}
	for _, file := range append(files[:len(files):len(files)], project.Rust...) {
		if path.Ext(file.Path) == ".rs" {
			sources[file.Path] = parse(file.Body)
		}
	}
	tests := testModules(sources)
	total := 0
	for _, file := range files {
		if others.MatchString(file.Path) || testFile.MatchString(file.Path) || tests[file.Path] {
			continue
		}
		if rust, ok := sources[file.Path]; ok {
			file.Body = rust.withoutTests()
		}
		total += lines(file)
	}
	return total
}

func lines(file Text) int {
	python := path.Ext(file.Path) == ".py"
	count, inBlock := 0, false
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
		count++
	}
	return count
}
