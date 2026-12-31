package charts

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// What fits a phone 360 px wide, at the size every chart's text has.
const (
	longestTitle = 44
	longestLabel = 28
)

var units = []string{"", "ns", "us", "ms", "s", "B", "KiB", "MiB", "GiB", "lines"}

// Parse reads charts.json. Its error is a *Problem, which names the line.
func Parse(text []byte) (File, error) {
	var file File
	if err := json.Unmarshal(text, &file, json.RejectUnknownMembers(true)); err != nil {
		return File{}, unreadable(text, err)
	}
	if fault := file.fault(present(text)); fault != nil {
		return File{}, &Problem{places(text)[fault.at], fault.reason, fault.next}
	}
	return file, nil
}

// fault is a mistake at a place in the data, given as a JSON pointer.
type fault struct{ at, reason, next string }

func unreadable(text []byte, err error) *Problem {
	var wrong *json.SemanticError
	if errors.As(err, &wrong) {
		key := fmt.Sprintf("%q", wrong.JSONPointer.LastToken())
		line := cmp.Or(places(text)[string(wrong.JSONPointer)], lineAt(text, wrong.ByteOffset))
		if errors.Is(err, json.ErrUnknownName) {
			return &Problem{line, "no key is called " + key, "take it out, or spell it as docs/reference.md does"}
		}
		return &Problem{line, fmt.Sprintf("%s can't be %s", key, cmp.Or(string(wrong.JSONValue), "a "+wrong.JSONKind.String())), "write it as docs/reference.md shows"}
	}
	var broken *jsontext.SyntacticError
	if errors.As(err, &broken) {
		reason := broken.Err.Error()
		if errors.Is(err, jsontext.ErrDuplicateName) {
			reason = fmt.Sprintf("%q stands there twice", broken.JSONPointer.LastToken())
		}
		return &Problem{lineAt(text, broken.ByteOffset), reason, "mend the JSON on that line or just before it"}
	}
	return &Problem{1, err.Error(), "mend the JSON"}
}

// lineAt is the line of the first thing written at or after the offset.
func lineAt(text []byte, offset int64) int {
	at := min(int(offset), len(text))
	at += len(text[at:]) - len(bytes.TrimLeft(text[at:], " \t\r\n"))
	return 1 + bytes.Count(text[:at], []byte("\n"))
}

// places gives the line of each key and each value, by its JSON pointer.
func places(text []byte) map[string]int {
	lines := map[string]int{}
	walk(text, func(pointer string, offset int64) {
		if lines[pointer] == 0 {
			lines[pointer] = 1 + bytes.Count(text[:offset], []byte("\n"))
		}
	})
	return lines
}

// present says which keys and values are written at all, since an empty one and a missing one read alike.
func present(text []byte) func(string) bool {
	there := map[string]bool{}
	walk(text, func(pointer string, _ int64) { there[pointer] = true })
	return func(pointer string) bool { return there[pointer] }
}

func walk(text []byte, visit func(pointer string, offset int64)) {
	decoder := jsontext.NewDecoder(bytes.NewReader(text))
	for {
		if _, err := decoder.ReadToken(); err != nil {
			return
		}
		visit(string(decoder.StackPointer()), decoder.InputOffset())
	}
}

func (f File) fault(there func(string) bool) *fault {
	if !there("/version") {
		return &fault{"", "the version is missing", `begin the file with "version": 1`}
	}
	if f.Version != Version {
		return &fault{"/version", fmt.Sprintf("this yardstick reads version %d of the form, not %d", Version, f.Version), "install the newest yardstick, or write version 1"}
	}
	if len(f.Charts) == 0 {
		return &fault{"", "it holds no charts", "add a chart, as docs/reference.md shows"}
	}
	files := map[string]bool{}
	for at, chart := range f.Charts {
		place := fmt.Sprintf("/charts/%d", at)
		if found := chart.fault(place, there); found != nil {
			return found
		}
		if files[chart.File] {
			return &fault{place + "/file", chart.File + " is already another chart's", "give each chart a file of its own"}
		}
		files[chart.File] = true
	}
	return nil
}

func (c Chart) fault(place string, there func(string) bool) *fault {
	for _, key := range []string{"file", "title", "unit", "date"} {
		if !there(place + "/" + key) {
			return &fault{place, "the chart's " + key + " is missing", "add it, as docs/reference.md shows"}
		}
	}
	if !filepath.IsLocal(filepath.FromSlash(c.File)) || !strings.HasSuffix(c.File, ".svg") || strings.Contains(c.File, `\`) {
		return &fault{place + "/file", fmt.Sprintf("%q is no SVG below this folder", c.File), "name one such as assets/results-time.svg"}
	}
	if c.Title == "" {
		return &fault{place + "/title", "the title is empty", "say what is measured"}
	}
	if long := utf8.RuneCountInString(c.Title); long > longestTitle {
		return &fault{place + "/title", fmt.Sprintf("the title has %d characters, and %d fit a phone", long, longestTitle), "shorten it"}
	}
	if !slices.Contains(units, c.Unit) {
		return &fault{place + "/unit", fmt.Sprintf("no unit is called %q", c.Unit), "take one of ns, us, ms, s, B, KiB, MiB, GiB and lines, or leave it empty"}
	}
	if _, err := time.Parse(time.DateOnly, c.Date); err != nil {
		return &fault{place + "/date", fmt.Sprintf("%q is no date", c.Date), "write it as 2026-12-30"}
	}
	if c.Computer == "" && c.Unit != "lines" {
		return &fault{place, "the chart's computer is missing", "say what the numbers were measured on"}
	}
	if c.Rows != nil && c.Groups != nil {
		return &fault{place, "the chart has both rows and groups", "keep one of them"}
	}
	if c.Groups == nil {
		return set(c.Rows, c.Unit, place, there)
	}
	for at, group := range c.Groups {
		inside := fmt.Sprintf("%s/groups/%d", place, at)
		if long := utf8.RuneCountInString(group.Title); long == 0 || long > longestTitle {
			return &fault{inside, fmt.Sprintf("the group's title has %d characters, not 1 to %d", long, longestTitle), "say in a few words what its bars have in common"}
		}
		if found := set(group.Rows, c.Unit, inside, there); found != nil {
			return found
		}
	}
	if len(c.Groups) == 0 {
		return &fault{place + "/groups", "the chart has no groups", "add one, or use rows"}
	}
	return nil
}

// set checks the bars that stand together.
func set(rows []Row, unit, place string, there func(string) bool) *fault {
	if len(rows) == 0 {
		return &fault{place, "rows is missing or empty", "add a row for each bar"}
	}
	labels := map[string]bool{}
	own := false
	for at, row := range rows {
		inside := fmt.Sprintf("%s/rows/%d", place, at)
		if found := row.fault(inside, unit, there); found != nil {
			return found
		}
		if labels[row.Label()] {
			return &fault{inside, fmt.Sprintf("two rows are called %q", row.Label()), "give each bar a name of its own"}
		}
		labels[row.Label()] = true
		own = own || row.Ours
	}
	if !own {
		return &fault{place + "/rows", "no row is ours", `add "ours": true to the project's own`}
	}
	return nil
}

func (r Row) fault(place, unit string, there func(string) bool) *fault {
	if r.Name == "" {
		return &fault{place, "the row's name is missing", "say what the bar stands for"}
	}
	if long := utf8.RuneCountInString(r.Label()); long > longestLabel {
		return &fault{place, fmt.Sprintf("the name and version have %d characters, and %d fit a phone", long, longestLabel), "shorten them"}
	}
	if r.Value == nil {
		return &fault{place, r.Name + " has no value", "add the measured number"}
	}
	if *r.Value < 0 {
		return &fault{place, fmt.Sprintf("the value %v is below 0", *r.Value), "a bar begins at 0"}
	}
	if (r.Low == nil) != (r.High == nil) {
		return &fault{place, "low and high belong together, and one is missing", "add the other, or take it out"}
	}
	if r.Low != nil && (*r.Low > *r.Value || *r.Value > *r.High) {
		return &fault{place, "the value isn't between low and high", "check the three numbers"}
	}
	if r.Count == nil {
		return nil
	}
	if unit != "lines" {
		return &fault{place, "count belongs in a chart whose unit is lines", "take it out"}
	}
	if len(r.Count.Files) == 0 {
		return &fault{place, "count names no files", `add patterns such as "*.go"`}
	}
	if r.Count.Repository != "" && r.Version == "" {
		return &fault{place, r.Name + " has a repository and no version", "write the tag to count as its version"}
	}
	return nil
}
