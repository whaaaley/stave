package charts

import (
	"errors"
	"os"
	"strings"
	"testing"
)

const small = `{
  "version": 1,
  "charts": [
    {
      "file": "time.svg",
      "title": "Time to sort",
      "unit": "ms",
      "date": "2026-12-30",
      "computer": "a PC",
      "rows": [
        {"name": "quicksort", "value": 12.5, "ours": true},
        {"name": "bubblesort", "value": 81}
      ]
    }
  ]
}
`

func TestParseReadsAChart(t *testing.T) {
	file, err := Parse([]byte(small))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Charts) != 1 || len(file.Charts[0].Rows) != 2 {
		t.Fatalf("read %+v", file)
	}
	row := file.Charts[0].Rows[0]
	if row.Name != "quicksort" || *row.Value != 12.5 || !row.Ours {
		t.Errorf("read %+v", row)
	}
}

func TestParseNamesTheLineOfAMistake(t *testing.T) {
	long := strings.Repeat("a", 45)
	for name, c := range map[string]struct {
		old, new string
		line     int
		says     string
	}{
		"a misspelled key":                {`"unit"`, `"units"`, 7, `"units"`},
		"a key twice":                     {`"unit": "ms",`, `"unit": "ms", "unit": "s",`, 7, "unit"},
		"broken JSON":                     {`"unit": "ms",`, `"unit": "ms"`, 8, ""},
		"a number for a text":             {`"unit": "ms"`, `"unit": 5`, 7, "unit"},
		"another form":                    {`"version": 1`, `"version": 2`, 2, "version"},
		"no form":                         {`"version": 1,`, ``, 1, "version"},
		"a long title":                    {`Time to sort`, long, 6, "45 characters"},
		"no title":                        {`"title": "Time to sort",`, ``, 4, "title"},
		"an unknown unit":                 {`"ms"`, `"msec"`, 7, "msec"},
		"no unit":                         {`"unit": "ms",`, ``, 4, "unit"},
		"a date in another form":          {`2026-12-30`, `30.12.2026`, 8, "30.12.2026"},
		"no computer":                     {`"computer": "a PC",`, ``, 4, "computer"},
		"a file outside":                  {`time.svg`, `../time.svg`, 5, "../time.svg"},
		"a file that is no SVG":           {`time.svg`, `time.png`, 5, "time.png"},
		"a second spelling of a file":     {`time.svg`, `./time.svg`, 5, "./time.svg"},
		"a name Windows keeps for itself": {`time.svg`, `assets/AUX.svg`, 5, "AUX"},
		"a sign Windows refuses":          {`time.svg`, `a:b.svg`, 5, "a:b.svg"},
		"a row without a value":           {`"bubblesort", "value": 81`, `"bubblesort"`, 12, "value"},
		"a value below 0":                 {`81`, `-81`, 12, "-81"},
		"no row of ours":                  {`, "ours": true`, ``, 10, "ours"},
		"low without high":                {`81`, `81, "low": 80`, 12, "high"},
		"a low above the value":           {`81`, `81, "low": 82, "high": 90`, 12, "low"},
		"a long name":                     {`bubblesort`, long, 12, "45 characters"},
		"the same name twice":             {`bubblesort`, `quicksort`, 12, "quicksort"},
		"a count outside lines":           {`81`, `81, "count": {"files": ["*.go"]}`, 12, "lines"},
		"rows and groups":                 {`"rows"`, `"groups": [], "rows"`, 4, "groups"},
		"something behind the chart":      {"  ]\n}\n", "  ]\n}\n{}\n", 17, ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(strings.Replace(small, c.old, c.new, 1)))
			var problem *Problem
			if !errors.As(err, &problem) {
				t.Fatalf("no problem, but %v", err)
			}
			if problem.Line != c.line || !strings.Contains(problem.Reason, c.says) || problem.Next == "" {
				t.Errorf("line %d: %s\nnext: %s\nwant line %d with %q", problem.Line, problem.Reason, problem.Next, c.line, c.says)
			}
		})
	}
}

func TestParseRefusesTwoChartsInOneFile(t *testing.T) {
	first := small[strings.Index(small, "    {"):strings.Index(small, "\n  ]\n}")]
	_, err := Parse([]byte(strings.Replace(small, first, first+",\n"+first, 1)))
	var problem *Problem
	if !errors.As(err, &problem) || problem.Line != 16 {
		t.Errorf("got %+v", problem)
	}
}

func TestParseNeedsAVersionToClone(t *testing.T) {
	text := strings.NewReplacer(`"ms"`, `"lines"`, `81`, `81, "count": {"files": ["*.go"], "repository": "https://example.com/a"}`).Replace(small)
	_, err := Parse([]byte(text))
	var problem *Problem
	if !errors.As(err, &problem) || problem.Line != 12 || !strings.Contains(problem.Reason, "version") {
		t.Errorf("got %+v", problem)
	}
}

func TestFormatKeepsWhatParseRead(t *testing.T) {
	file, err := Parse([]byte(small))
	if err != nil {
		t.Fatal(err)
	}
	text, err := Format(file)
	if err != nil || string(text) != small {
		t.Errorf("%v\n%s", err, text)
	}
}

func TestTheReferencesExampleIsWrittenAsFormatWritesIt(t *testing.T) {
	doc, err := os.ReadFile("../../docs/reference.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(doc), "```json\n")
	example, _, _ := strings.Cut(rest, "```")
	file, err := Parse([]byte(example))
	if err != nil {
		t.Fatal(err)
	}
	text, err := Format(file)
	if err != nil || string(text) != example {
		t.Errorf("%v\n%s", err, text)
	}
}

func TestFormatWritesGroups(t *testing.T) {
	text := strings.Replace(small, `      "rows": [
        {"name": "quicksort", "value": 12.5, "ours": true},
        {"name": "bubblesort", "value": 81}
      ]`, `      "groups": [
        {
          "title": "1,000 lines & more",
          "rows": [
            {"name": "quicksort", "value": 12.5, "ours": true},
            {"name": "bubblesort", "value": 81}
          ]
        }
      ]`, 1)
	file, err := Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Format(file)
	if err != nil || string(got) != text {
		t.Errorf("%v\n%s", err, got)
	}
}

func TestParseRefusesTwoChartsWhoseFilesDifferInCaseAlone(t *testing.T) {
	first := small[strings.Index(small, "    {"):strings.Index(small, "\n  ]\n}")]
	_, err := Parse([]byte(strings.Replace(small, first, first+",\n"+strings.Replace(first, "time.svg", "Time.svg", 1), 1)))
	var problem *Problem
	if !errors.As(err, &problem) || problem.Line != 16 {
		t.Errorf("got %+v", problem)
	}
}

func TestParseRefusesAFileBelowAnotherChartsFile(t *testing.T) {
	first := small[strings.Index(small, "    {"):strings.Index(small, "\n  ]\n}")]
	below := strings.Replace(first, "time.svg", "time.svg/detail.svg", 1)
	for _, both := range []string{first + ",\n" + below, below + ",\n" + first} {
		_, err := Parse([]byte(strings.Replace(small, first, both, 1)))
		var problem *Problem
		if !errors.As(err, &problem) || problem.Line != 16 {
			t.Errorf("got %+v", problem)
		}
	}
}
