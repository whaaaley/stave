package measured

import (
	_ "embed"
	"math"
	"strings"
	"testing"

	"github.com/whaaaley/yardstick/src/charts"
)

var (
	//go:embed testdata/hyperfine.json
	hyperfineJSON []byte
	//go:embed testdata/time.txt
	timeText []byte
	//go:embed testdata/benchstat.csv
	benchstatCSV []byte
)

func chart(unit string, names ...string) charts.Chart {
	c := charts.Chart{Unit: unit}
	for _, name := range names {
		value := 1.0
		c.Rows = append(c.Rows, charts.Row{Name: name, Value: &value})
	}
	return c
}

func near(got *float64, want float64) bool { return got != nil && math.Abs(*got-want) <= want/1000 }

func filled(t *testing.T, tool string, text []byte, c charts.Chart) charts.Chart {
	t.Helper()
	results, err := Read(tool, text)
	if err != nil {
		t.Fatal(err)
	}
	if err := Fill(&c, results); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHyperfineFillsMedianAndSpread(t *testing.T) {
	c := chart("ms", "quick", "sleep")
	c.Rows[1].Measured = "sleep 0.01"
	c = filled(t, "hyperfine", hyperfineJSON, c)
	if !near(c.Rows[0].Value, 0.474736) || !near(c.Rows[0].Low, 0.458716) || !near(c.Rows[0].High, 0.568837) || !near(c.Rows[1].Value, 10.78214) {
		t.Errorf("%v %v %v %v", *c.Rows[0].Value, *c.Rows[0].Low, *c.Rows[0].High, *c.Rows[1].Value)
	}
}

func TestBenchstatFillsTheTableOfTheUnit(t *testing.T) {
	c := filled(t, "benchstat", benchstatCSV, chart("ns", "Parse/ours", "Parse/theirs"))
	if !near(c.Rows[0].Value, 74.21) || !near(c.Rows[0].Low, 74.21*0.84) || !near(c.Rows[0].High, 74.21*1.16) {
		t.Errorf("%v %v %v", *c.Rows[0].Value, *c.Rows[0].Low, *c.Rows[0].High)
	}
	if c := filled(t, "benchstat", benchstatCSV, chart("B", "Parse/ours", "Parse/theirs")); *c.Rows[1].Value != 128 {
		t.Error(*c.Rows[1].Value)
	}
	if c := filled(t, "benchstat", benchstatCSV, chart("", "Parse/ours")); *c.Rows[0].Value != 1 {
		t.Error(*c.Rows[0].Value)
	}
}

func TestBenchstatWithoutAnIntervalLeavesOutTheSpread(t *testing.T) {
	c := filled(t, "benchstat", []byte(",b.txt,\n,sec/op,CI\nParse-8,1e-3,∞\n"), chart("ms", "Parse"))
	if *c.Rows[0].Value != 1 || c.Rows[0].Low != nil || c.Rows[0].High != nil {
		t.Errorf("%+v", c.Rows[0])
	}
}

func TestTimeFillsThePeakMemory(t *testing.T) {
	c := filled(t, "time", timeText, chart("KiB", "sleep 0.01", "git --version"))
	if *c.Rows[0].Low > *c.Rows[0].Value || *c.Rows[0].Value > *c.Rows[0].High || *c.Rows[0].Value < 1000 {
		t.Errorf("%v %v %v", *c.Rows[0].Low, *c.Rows[0].Value, *c.Rows[0].High)
	}
}

func TestTimeTakesTheMedianOfTheRuns(t *testing.T) {
	var text strings.Builder
	for _, peak := range []string{"3072", "1024", "2048", "4096"} {
		text.WriteString("\tCommand being timed: \"a\"\n\tMaximum resident set size (kbytes): " + peak + "\n")
	}
	c := filled(t, "time", []byte(text.String()), chart("MiB", "a"))
	if *c.Rows[0].Low != 1 || *c.Rows[0].Value != 2.5 || *c.Rows[0].High != 4 {
		t.Errorf("%v %v %v", *c.Rows[0].Low, *c.Rows[0].Value, *c.Rows[0].High)
	}
}

func TestFillChangesNothingWhenARowIsMissing(t *testing.T) {
	results, err := Read("hyperfine", hyperfineJSON)
	if err != nil {
		t.Fatal(err)
	}
	c := chart("ms", "quick", "quicker")
	err = Fill(&c, results)
	if err == nil || !strings.Contains(err.Error(), `"quicker"`) || !strings.Contains(err.Error(), `"sleep 0.01"`) {
		t.Errorf("says %v", err)
	}
	if *c.Rows[0].Value != 1 {
		t.Error("the first row changed")
	}
}

func TestFillRefusesOneNameForTwoRows(t *testing.T) {
	results, _ := Read("hyperfine", hyperfineJSON)
	c := chart("ms", "quick", "other")
	c.Rows[1].Measured = "quick"
	if err := Fill(&c, results); err == nil {
		t.Error("two rows took the same numbers")
	}
}

func TestFillRefusesAUnitTheToolDoesNotMeasure(t *testing.T) {
	results, _ := Read("hyperfine", hyperfineJSON)
	c := chart("MiB", "quick")
	if err := Fill(&c, results); err == nil {
		t.Error("a time became memory")
	}
}

func TestReadRefusesWhatIsNoResult(t *testing.T) {
	for _, tool := range []string{"hyperfine", "benchstat", "time", "stopwatch"} {
		if _, err := Read(tool, []byte("hello\n")); err == nil {
			t.Errorf("%s took hello", tool)
		}
	}
}

func TestBenchstatRefusesTwoInputFiles(t *testing.T) {
	if _, err := Read("benchstat", []byte(",a.txt,,b.txt,,,\n,sec/op,CI,sec/op,CI,vs base,P\nParse-8,1,0%,2,0%,+100%,p=0.002\n")); err == nil {
		t.Error("which file's numbers were taken?")
	}
}
