package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const data = `{
  "version": 1,
  "charts": [
    {
      "file": "assets/time.svg",
      "title": "Time to sort",
      "unit": "ms",
      "date": "2026-12-30",
      "computer": "a PC",
      "rows": [
        {"name": "quicksort", "value": 12.5, "ours": true},
        {"name": "bubblesort", "value": 81}
      ]
    },

    {
      "file": "size.svg",
      "title": "Lines of code",
      "unit": "lines",
      "date": "2026-12-30",
      "rows": [
        {"name": "shop", "value": 2, "ours": true, "count": {"files": ["*.go"]}},
        {"name": "other", "version": "v1", "value": 9, "count": {"files": ["*.go"], "repository": "OTHER"}}
      ]
    }
  ]
}
`

func repository(t *testing.T, files map[string]string) string {
	t.Helper()
	folder := t.TempDir()
	for path, body := range files {
		write(t, filepath.Join(folder, path), body)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"},
		{"-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "maintenance.auto=false", "-c", "core.hooksPath=/none", "commit", "-qm", "a"}, {"tag", "v1"}} {
		command := exec.Command("git", args...)
		command.Dir = folder
		if out, err := command.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	return folder
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func project(t *testing.T) {
	t.Helper()
	other := repository(t, map[string]string{"a.go": "package a\n\nvar x = 1\nvar y = 2\n"})
	t.Chdir(repository(t, map[string]string{"main.go": "package main\n\nfunc main() {}\n"}))
	write(t, "charts.json", strings.Replace(data, "OTHER", filepath.ToSlash(other), 1))
}

func run(t *testing.T, want int, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := Run(args, &stdout, &stderr); code != want {
		t.Fatalf("%v exits %d, not %d\n%s%s", args, code, want, stdout.String(), stderr.String())
	}
	return stdout.String() + stderr.String()
}

func TestDrawThenCheck(t *testing.T) {
	project(t)
	if says := run(t, 1, "check"); !strings.Contains(says, "assets/time.svg") || !strings.Contains(says, "size.svg") {
		t.Error(says)
	}
	run(t, 0, "draw")
	run(t, 0, "check")
	if !strings.Contains(read(t, "assets/time.svg"), ">quicksort<") {
		t.Error("no chart")
	}
}

func TestCheckFindsANumberThatChanged(t *testing.T) {
	project(t)
	run(t, 0, "draw")
	write(t, "charts.json", strings.Replace(read(t, "charts.json"), "81", "82", 1))
	before := read(t, "assets/time.svg")
	says := run(t, 1, "check")
	if !strings.Contains(says, "assets/time.svg") || strings.Contains(says, "size.svg") || !strings.Contains(says, "next: run yardstick draw") {
		t.Error(says)
	}
	if read(t, "assets/time.svg") != before {
		t.Error("check wrote the chart")
	}
}

func TestCheckFindsLinesThatChanged(t *testing.T) {
	project(t)
	run(t, 0, "draw")
	write(t, "main.go", "package main\n\nfunc main() {}\n\nvar x = 1\n")
	if says := run(t, 1, "check"); !strings.Contains(says, "shop has 3 lines") || !strings.Contains(says, "next: run yardstick count") {
		t.Error(says)
	}
}

func TestCountCountsBothAndDraws(t *testing.T) {
	project(t)
	write(t, "main.go", "package main\n\nfunc main() {}\n\nvar x = 1\n")
	run(t, 0, "count")
	run(t, 0, "check")
	text := read(t, "charts.json")
	if !strings.Contains(text, `"shop", "value": 3`) || !strings.Contains(text, `"version": "v1", "value": 3`) {
		t.Error(text)
	}
}

func TestCountSaysWhichRowMatchesNoLine(t *testing.T) {
	project(t)
	text := strings.Replace(read(t, "charts.json"), `["*.go"]}`, `["*.rs"]}`, 1)
	write(t, "charts.json", text)
	if says := run(t, 2, "count"); !strings.Contains(says, "shop") || !strings.Contains(says, "*.rs") {
		t.Error(says)
	}
	if read(t, "charts.json") != text {
		t.Error("the data changed")
	}
}

func TestCountSaysWhichRepositoryIsMissing(t *testing.T) {
	project(t)
	write(t, "charts.json", strings.Replace(read(t, "charts.json"), `"v1"`, `"v2"`, 1))
	if says := run(t, 2, "count"); !strings.Contains(says, "v2") {
		t.Error(says)
	}
}

func TestReadFillsOneChartAndDraws(t *testing.T) {
	project(t)
	write(t, "run.json", `{"results":[{"command":"quicksort","median":0.0111,"min":0.011,"max":0.012},{"command":"bubblesort","median":0.09,"min":0.08,"max":0.1}]}`)
	run(t, 0, "draw")
	run(t, 0, "read", "assets/time.svg", "hyperfine", "run.json")
	run(t, 0, "check")
	if text := read(t, "charts.json"); !strings.Contains(text, `"value": 11.1, "low": 11, "high": 12`) {
		t.Error(text)
	}
}

func TestMistakesSayWhatToDo(t *testing.T) {
	project(t)
	write(t, "run.json", `{"results":[]}`)
	for _, args := range [][]string{{}, {"paint"}, {"draw", "more"}, {"read"}, {"read", "none.svg", "hyperfine", "run.json"},
		{"read", "assets/time.svg", "stopwatch", "run.json"}, {"read", "assets/time.svg", "hyperfine", "none.json"}} {
		if says := run(t, 2, args...); !strings.HasPrefix(says, "yardstick: ") || !strings.Contains(says, "\nnext: ") {
			t.Errorf("%v: %s", args, says)
		}
	}
}

func TestAMistakeInTheDataNamesItsLine(t *testing.T) {
	project(t)
	write(t, "charts.json", strings.Replace(data, `"ms"`, `"hours"`, 1))
	if says := run(t, 2, "draw"); !strings.HasPrefix(says, "yardstick: charts.json:7: ") {
		t.Error(says)
	}
}

func TestNoDataFileSaysSo(t *testing.T) {
	t.Chdir(t.TempDir())
	if says := run(t, 2, "check"); !strings.Contains(says, "charts.json") {
		t.Error(says)
	}
}

func TestCountLeavesOutATestThatAnUncountedFileNames(t *testing.T) {
	t.Chdir(repository(t, map[string]string{"src/lib.rs": "#[cfg(test)]\nmod checks;\n", "src/checks.rs": "fn x() {}\n", "src/keep.rs": "fn y() {}\n"}))
	write(t, "charts.json", `{"version": 1, "charts": [{"file": "size.svg", "title": "Lines of code", "unit": "lines", "date": "2026-12-30", "rows": [{"name": "a", "value": 9, "ours": true, "count": {"files": ["src/checks.rs", "src/keep.rs"]}}]}]}`)
	run(t, 0, "count")
	if text := read(t, "charts.json"); !strings.Contains(text, `"value": 1,`) {
		t.Error(text)
	}
}
