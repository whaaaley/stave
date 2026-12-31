package measured

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func readHyperfine(text []byte, results Results) error {
	var file struct {
		Results []struct {
			Command          string
			Median, Min, Max *float64
		}
	}
	if err := json.Unmarshal(text, &file, json.MatchCaseInsensitiveNames(true)); err != nil {
		return err
	}
	for _, run := range file.Results {
		if run.Median == nil || run.Min == nil || run.Max == nil {
			return fmt.Errorf("%q has no median, min or max", run.Command)
		}
		results.add(seconds, run.Command, numbers{*run.Median, *run.Min, *run.Max, true})
	}
	return nil
}

var (
	processors = regexp.MustCompile(`-\d+$`)
	columns    = map[string]kind{"sec/op": seconds, "B/op": bytes, "allocs/op": plain}
)

// readBenchstat reads its tables, one for each unit. A table begins with a line that names the unit.
func readBenchstat(text []byte, results Results) error {
	var unit kind
	for line := range strings.Lines(string(text)) {
		cells := strings.Split(strings.TrimRight(line, "\r\n"), ",")
		if len(cells) == 1 {
			continue
		}
		if len(cells) > 3 {
			return errors.New("it compares several files, so compare one at a time")
		}
		if cells[0] == "" {
			unit = columns[cells[1]]
			continue
		}
		if unit == "" || cells[0] == "geomean" {
			continue
		}
		value, err := strconv.ParseFloat(cells[1], 64)
		if err != nil {
			return err
		}
		n := numbers{value: value}
		if around, isPercent := strings.CutSuffix(cells[len(cells)-1], "%"); isPercent {
			percent, err := strconv.ParseFloat(around, 64)
			if err != nil {
				return err
			}
			n.low, n.high, n.spread = max(0, value*(1-percent/100)), value*(1+percent/100), true
		}
		results.add(unit, processors.ReplaceAllString(cells[0], ""), n)
	}
	return nil
}

func readTime(text []byte, results Results) error {
	peaks := map[string][]float64{}
	command := ""
	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(line)
		if named, ok := strings.CutPrefix(line, "Command being timed: "); ok {
			command = strings.TrimSuffix(strings.TrimPrefix(named, `"`), `"`)
		}
		if size, ok := strings.CutPrefix(line, "Maximum resident set size (kbytes): "); ok {
			peak, err := strconv.ParseFloat(size, 64)
			if err != nil {
				return err
			}
			peaks[command] = append(peaks[command], peak*1024)
		}
	}
	for command, runs := range peaks {
		slices.Sort(runs)
		middle := (runs[(len(runs)-1)/2] + runs[len(runs)/2]) / 2
		results.add(bytes, command, numbers{middle, runs[0], runs[len(runs)-1], true})
	}
	return nil
}
