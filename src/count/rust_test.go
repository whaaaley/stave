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
		"an example in a text":                               {map[string]string{"src/lib.rs": "mod keep;\nconst A: &str = r#\"\n" + mark + "mod keep;\n\"#;\n", "src/keep.rs": one}, 6},
		"an example in a comment":                            {map[string]string{"src/lib.rs": "mod keep;\n/*\n" + mark + "mod keep;\n*/\n", "src/keep.rs": one}, 2},
		"a path of its own":                                  {map[string]string{"src/lib.rs": mark + "#[path = \"support.rs\"]\nmod checks;\n", "src/support.rs": one + one, "src/checks.rs": one}, 4},
		"a path from a file with a folder":                   {map[string]string{"src/a.rs": mark + "#[path = \"b/support.rs\"]\nmod checks;\n", "src/b/support.rs": "mod part;\n", "src/b/part.rs": one}, 3},
		"a module of a test module":                          {map[string]string{"src/lib.rs": mark + "mod checks;\n", "src/checks.rs": "mod part;\n", "src/checks/part.rs": one, "src/checks/other.rs": one}, 3},
		"a module inside another":                            {map[string]string{"src/lib.rs": "mod feature {\n" + mark + "mod checks;\n}\n", "src/feature/checks.rs": one, "src/checks.rs": one + one}, 6},
		"a module inside another of a file":                  {map[string]string{"src/a.rs": "mod feature {\n" + mark + "mod checks;\n}\n", "src/a/feature/checks/mod.rs": one}, 4},
		"a path inside another module":                       {map[string]string{"src/lib.rs": "mod feature {\n" + mark + "#[path = \"c.rs\"]\nmod checks;\n}\n", "src/feature/c.rs": one, "src/c.rs": one}, 6},
		"a folder given to an inline module":                 {map[string]string{"src/lib.rs": "#[path = \"other\"]\nmod feature {\n" + mark + "mod checks;\n}\n", "src/other/checks.rs": one}, 5},
		"all on one line":                                    {map[string]string{"src/lib.rs": "#[cfg(test)] mod checks { fn helper() {} }\n#[cfg( test )] #[allow(unused)] pub(crate) mod more;\nfn a() {}\n", "src/more.rs": one}, 2},
		"a test module inside another":                       {map[string]string{"src/lib.rs": "mod feature {\n  fn a() {}\n  #[cfg(test)]\n  mod checks {\n    fn b() {}\n  }\n}\n"}, 3},
		"a brace on the next line":                           {map[string]string{"src/lib.rs": mark + "mod checks\n{\n  fn b() {}\n}\n"}, 0},
		"spaces where Rust takes them":                       {map[string]string{"src/lib.rs": "# [ cfg (test) ] mod checks { fn helper() {} }\n# [ cfg ( test , ) ]\n# [ path = \"c.rs\" ]\nmod more;\nfn a() {}\n", "src/c.rs": one}, 4},
		"a test and something else":                          {map[string]string{"src/lib.rs": "#[cfg(all(test, unix))]\nmod a {}\n#[cfg(all(not(windows), test))]\nmod b {}\n#[cfg(any(test, unix))]\nmod c {}\n#[cfg(not(test))]\nmod d {}\n"}, 4},
		"a raw name":                                         {map[string]string{"src/lib.rs": mark + "mod r#try;\n", "src/try.rs": one}, 2},
		"a program of its own":                               {map[string]string{"src/bin/report.rs": mark + "mod checks;\n", "src/bin/checks/mod.rs": "mod part;\n", "src/bin/checks/part.rs": one}, 2},
		"a program beside a folder of the same name":         {map[string]string{"src/bin/report.rs": mark + "mod checks;\n", "src/bin/checks.rs": one, "src/bin/report/checks.rs": one}, 3},
		"a build script and a program that Cargo.toml names": {map[string]string{"build.rs": mark + "mod checks;\n", "checks.rs": one, "tool/start.rs": mark + "mod more;\n", "tool/more.rs": one}, 4},
		"a module with a file of the same name beside it":    {map[string]string{"src/lib.rs": "mod a;\nmod checks;\n", "src/a.rs": mark + "mod checks;\n", "src/checks.rs": one, "src/a/checks.rs": one}, 5},
		"a module for tests and for the program":             {map[string]string{"src/lib.rs": mark + "mod a;\n#[cfg(not(test))]\nmod a;\n", "src/a.rs": "mod b;\n", "src/a/b.rs": one}, 6},
	} {
		t.Run(name, func(t *testing.T) {
			var files []Text
			for path, body := range c.files {
				files = append(files, Text{path, []byte(body)})
			}
			if got := Lines(Project{files, files}); got != c.want {
				t.Errorf("counted %d, want %d", got, c.want)
			}
		})
	}
}

func TestLinesAsksFilesThatAreNotCounted(t *testing.T) {
	checks := Text{"src/checks.rs", []byte(one)}
	if got := Lines(Project{[]Text{checks}, []Text{checks, {"src/lib.rs", []byte(mark + "mod checks;\n")}}}); got != 0 {
		t.Errorf("counted %d", got)
	}
}
