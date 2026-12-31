package count

import "testing"

const (
	one  = "fn x() {}\n"
	mark = "#[cfg(test)]\n"
)

func TestLinesFollowsRustsModules(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		want  int
	}{
		"an example in a text":                   {map[string]string{"src/lib.rs": "mod keep;\nconst A: &str = r#\"\n" + mark + "mod keep;\n\"#;\n", "src/keep.rs": one}, 6},
		"an example in a comment":                {map[string]string{"src/lib.rs": "mod keep;\n/*\n" + mark + "mod keep;\n*/\n", "src/keep.rs": one}, 2},
		"a path of its own":                      {map[string]string{"src/lib.rs": mark + "#[path = \"support.rs\"]\nmod checks;\n", "src/support.rs": one + one, "src/checks.rs": one}, 4},
		"a path from a file with a folder":       {map[string]string{"src/a.rs": mark + "#[path = \"b/support.rs\"]\nmod checks;\n", "src/b/support.rs": "mod part;\n", "src/b/part.rs": one}, 3},
		"a module of a test module":              {map[string]string{"src/lib.rs": mark + "mod checks;\n", "src/checks.rs": "mod part;\n", "src/checks/part.rs": one, "src/checks/other.rs": one}, 3},
		"a module for tests and for the program": {map[string]string{"src/lib.rs": mark + "mod a;\n#[cfg(not(test))]\nmod a;\n", "src/a.rs": "mod b;\n", "src/a/b.rs": one}, 6},
	} {
		t.Run(name, func(t *testing.T) {
			var files []Text
			for path, body := range c.files {
				files = append(files, Text{path, []byte(body)})
			}
			if got := Lines(files); got != c.want {
				t.Errorf("counted %d, want %d", got, c.want)
			}
		})
	}
}
