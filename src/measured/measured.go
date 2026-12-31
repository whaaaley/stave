// Package measured reads what hyperfine, benchstat and GNU time write.
package measured

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/whaaaley/yardstick/src/charts"
)

// numbers are a value and, when both are known, its smallest and largest run, in seconds, bytes or a plain count.
type numbers struct {
	value, low, high float64
	spread           bool
}

type kind string

const (
	seconds kind = "a time"
	bytes   kind = "an amount of memory"
	plain   kind = "a plain number"
)

// Results holds what a tool measured, by kind and then by the name the tool gives it.
type Results struct {
	tool  string
	kinds map[kind]map[string]numbers
}

func (r Results) add(k kind, name string, n numbers) {
	if r.kinds[k] == nil {
		r.kinds[k] = map[string]numbers{}
	}
	r.kinds[k][name] = n
}

// scales says what one of each unit is in seconds, bytes or ones.
var scales = map[string]struct {
	kind kind
	one  float64
}{
	"ns": {seconds, 1e-9}, "us": {seconds, 1e-6}, "ms": {seconds, 1e-3}, "s": {seconds, 1},
	"B": {bytes, 1}, "KiB": {bytes, 1 << 10}, "MiB": {bytes, 1 << 20}, "GiB": {bytes, 1 << 30},
	"": {plain, 1},
}

// The measuring tools, as the command names them.
const (
	hyperfine = "hyperfine"
	benchstat = "benchstat"
	gnuTime   = "time"
)

func Read(tool string, text []byte) (Results, error) {
	results := Results{tool, map[kind]map[string]numbers{}}
	var err error
	switch tool {
	case hyperfine:
		err = readHyperfine(text, results)
	case benchstat:
		err = readBenchstat(text, results)
	case gnuTime:
		err = readTime(text, results)
	default:
		return Results{}, fmt.Errorf("no measuring tool is called %q", tool)
	}
	if err != nil {
		return Results{}, fmt.Errorf("it isn't what %s writes: %w", tool, err)
	}
	if len(results.kinds) == 0 {
		return Results{}, fmt.Errorf("it holds nothing that %s measured", tool)
	}
	return results, nil
}

// Fill puts the results into the chart's rows, or changes nothing when a row has none.
func Fill(chart *charts.Chart, results Results) error {
	scale, known := scales[chart.Unit]
	found := results.kinds[scale.kind]
	if !known || found == nil {
		return fmt.Errorf("the chart's unit is %q, and %s wrote %s", chart.Unit, results.tool, strings.Join(slices.Sorted(names(results.kinds)), " and "))
	}
	rows := chart.All()
	taken := map[string]bool{}
	for _, row := range rows {
		name := cmp.Or(row.Measured, row.Name)
		if _, ok := found[name]; !ok {
			return fmt.Errorf("it has no %q, but %s", name, quoted(slices.Sorted(maps.Keys(found))))
		}
		if taken[name] {
			return fmt.Errorf("two rows of the chart are measured as %q", name)
		}
		taken[name] = true
	}
	for _, row := range rows {
		n := found[cmp.Or(row.Measured, row.Name)]
		row.Value, row.Low, row.High = in(n.value, scale.one), nil, nil
		if n.spread {
			row.Low, row.High = in(n.low, scale.one), in(n.high, scale.one)
		}
	}
	return nil
}

func names(kinds map[kind]map[string]numbers) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range kinds {
			if !yield(string(k)) {
				return
			}
		}
	}
}

func quoted(names []string) string {
	for at, name := range names {
		names[at] = strconv.Quote(name)
	}
	return strings.Join(names, " and ")
}

// in gives the number in the chart's unit, with six digits, which is more than any of the tools knows.
func in(number, one float64) *float64 {
	short, err := strconv.ParseFloat(strconv.FormatFloat(number/one, 'g', 6, 64), 64)
	if err != nil {
		short = number / one
	}
	return &short
}
