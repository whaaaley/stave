package draw

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/whaaaley/stave/src/charts"
)

func row(name, version string, value float64) charts.Row {
	return charts.Row{Name: name, Version: version, Value: &value}
}

func ours(row charts.Row) charts.Row {
	row.Ours = true
	return row
}

func wellFormed(t *testing.T, svg string) {
	t.Helper()
	decoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		if _, err := decoder.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Fatalf("%v\n%s", err, svg)
		}
	}
}

func has(t *testing.T, svg string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(svg, part) {
			t.Errorf("lacks %s\n%s", part, svg)
		}
	}
}

func TestSVGDrawsNamesBarsAndValues(t *testing.T) {
	svg := SVG(charts.Chart{Title: "Time to compare", Unit: "ms", Rows: []charts.Row{ours(row("parity", "v0.3.50", 25.362)), row("copier", "9.19.1", 1759.979)}})
	wellFormed(t, svg)
	has(t, svg, `>Time to compare<`, `>parity v0.3.50<`, `>copier 9.19.1<`, `>25 ms<`, `>1,760 ms<`, `class="ours"`, `class="theirs"`,
		`aria-label="Time to compare: parity v0.3.50 25 ms, copier 9.19.1 1,760 ms"`)
	if strings.Count(svg, `class="ours"`) != 1 {
		t.Error("one bar alone is ours")
	}
}

func TestSVGKeepsItsTextSizeAtEveryWidth(t *testing.T) {
	svg := SVG(charts.Chart{Title: "Time", Unit: "ms", Rows: []charts.Row{ours(row("a", "", 1))}})
	if strings.Contains(svg, "viewBox") {
		t.Error("a viewBox shrinks the text with the picture")
	}
	has(t, svg, `width="100%"`)
}

func TestSVGShowsTwoDigitsOfTheSmallestValue(t *testing.T) {
	for _, c := range []struct {
		small, large float64
		first, then  string
	}{
		{0.546, 74.7, ">0.55 s<", ">74.70 s<"},
		{0.0312, 2, ">0.031 s<", ">2.000 s<"},
		{1.093, 1.919, ">1.1 s<", ">1.9 s<"},
		{95.255, 3821.3, ">95 s<", ">3,821 s<"},
		{2, 1234567, ">2 s<", ">1,234,567 s<"},
		{0, 2.25, ">0.0 s<", ">2.2 s<"},
	} {
		has(t, SVG(charts.Chart{Unit: "s", Rows: []charts.Row{ours(row("a", "", c.small)), row("b", "", c.large)}}), c.first, c.then)
	}
}

func TestSVGWritesAPlainNumberWithoutAUnit(t *testing.T) {
	for _, unit := range []string{"", "lines"} {
		has(t, SVG(charts.Chart{Unit: unit, Rows: []charts.Row{ours(row("a", "", 4562))}}), ">4,562<")
	}
	has(t, SVG(charts.Chart{Unit: "us", Rows: []charts.Row{ours(row("a", "", 12))}}), ">12 µs<")
}

func TestSVGDrawsNoBarForNothing(t *testing.T) {
	svg := SVG(charts.Chart{Rows: []charts.Row{ours(row("a", "", 22)), row("b", "", 0)}})
	if strings.Count(svg, "<rect") != 1 {
		t.Error(svg)
	}
	wellFormed(t, SVG(charts.Chart{Rows: []charts.Row{ours(row("a", "", 0))}}))
}

func TestSVGGivesEachGroupItsHeadingAndScale(t *testing.T) {
	svg := SVG(charts.Chart{Title: "Time", Unit: "ms", Groups: []charts.Group{
		{Title: "1,000 files", Rows: []charts.Row{ours(row("a", "", 10)), row("b", "", 20)}},
		{Title: "10,000 files", Rows: []charts.Row{ours(row("a", "", 100)), row("b", "", 200)}},
	}})
	wellFormed(t, svg)
	has(t, svg, ">1,000 files<", ">10,000 files<", "Time: 1,000 files: a 10 ms, b 20 ms; 10,000 files: a 100 ms, b 200 ms")
	if strings.Count(svg, `calc(100.000%`) != 2 || strings.Count(svg, `calc(50.000%`) != 2 {
		t.Error("each group's longest bar fills its room\n" + svg)
	}
}

func TestSVGEscapesText(t *testing.T) {
	svg := SVG(charts.Chart{Title: `a < b & "c"`, Rows: []charts.Row{ours(row("<x>", "", 1))}})
	wellFormed(t, svg)
}

func TestSVGRoundsBothEndsOfABar(t *testing.T) {
	svg := SVG(charts.Chart{Unit: "ms", Rows: []charts.Row{ours(row("parity", "", 25)), row("copier", "", 100)}})
	if strings.Contains(svg, `<rect x="-`) || strings.Count(svg, "<svg") != 1 {
		t.Error("an edge cuts off the left end of a bar\n" + svg)
	}
	has(t, svg, `<rect x="57"`, `rx="3"`, `style="width:calc(25.000% - 28.50px)"`, `style="width:calc(100.000% - 114.00px)"`)
}
