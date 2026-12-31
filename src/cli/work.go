package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/whaaaley/yardstick/src/charts"
	counting "github.com/whaaaley/yardstick/src/count"
	"github.com/whaaaley/yardstick/src/draw"
	"github.com/whaaaley/yardstick/src/measured"
)

const dataFile = "charts.json"

func load() (charts.File, []byte, *failure) {
	text, err := charts.ReadFile(dataFile)
	if errors.Is(err, fs.ErrNotExist) {
		return charts.File{}, nil, &failure{"this folder has no " + dataFile, "go to the project's root, or write one as docs/reference.md shows"}
	}
	if err != nil {
		return charts.File{}, nil, &failure{err.Error(), "make the file readable"}
	}
	file, err := charts.Parse(text)
	var problem *charts.Problem
	if errors.As(err, &problem) {
		return charts.File{}, nil, &failure{fmt.Sprintf("%s:%d: %s", dataFile, problem.Line, problem.Reason), problem.Next}
	}
	return file, text, nil
}

// change lets edit change the numbers, then writes the data, where it changed, and every picture.
func change(edit func(charts.File) *failure) (string, *failure) {
	file, before, problem := load()
	if problem != nil {
		return "", problem
	}
	unchanged, err := charts.Format(file)
	if err != nil {
		return "", &failure{err.Error(), "check the texts in " + dataFile}
	}
	if problem := edit(file); problem != nil {
		return "", problem
	}
	text, err := charts.Format(file)
	if err != nil {
		return "", &failure{err.Error(), "check the texts in " + dataFile}
	}
	// A file whose numbers stay the same keeps the form it was written in by hand.
	if !bytes.Equal(text, unchanged) && !bytes.Equal(text, before) {
		if err := charts.WriteFile(dataFile, text); err != nil {
			return "", &failure{err.Error(), "make the file writable"}
		}
	}
	var drawn strings.Builder
	for _, chart := range file.Charts {
		if err := charts.WriteFile(chart.File, []byte(draw.SVG(chart))); err != nil {
			return "", &failure{err.Error(), "make the picture's folder writable"}
		}
		drawn.WriteString("drew " + chart.File + "\n")
	}
	return drawn.String(), nil
}

func check() (string, int, *failure) {
	file, _, problem := load()
	if problem != nil {
		return "", 2, problem
	}
	var old []string
	next := "run yardstick draw"
	for _, chart := range file.Charts {
		picture, err := charts.ReadFile(chart.File)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", 2, &failure{err.Error(), "make the picture readable"}
		}
		if string(picture) != draw.SVG(chart) {
			old = append(old, chart.File+" is not what "+dataFile+" draws")
		}
	}
	for _, chart := range file.Charts {
		for _, row := range chart.All() {
			if row.Count == nil || row.Count.Repository != "" {
				continue
			}
			lines, problem := countRow(row)
			if problem != nil {
				return "", 2, problem
			}
			if float64(lines) != *row.Value {
				old = append(old, fmt.Sprintf("%s has %d lines, but %s says %v", row.Name, lines, dataFile, *row.Value))
				next = "run yardstick count"
			}
		}
	}
	if old != nil {
		return "", 1, &failure{strings.Join(old, "\nyardstick: "), next}
	}
	return "", 0, nil
}

func count(file charts.File) *failure {
	for _, chart := range file.Charts {
		for _, row := range chart.All() {
			if row.Count == nil {
				continue
			}
			lines, problem := countRow(row)
			if problem != nil {
				return problem
			}
			value := float64(lines)
			row.Value, row.Low, row.High = &value, nil, nil
		}
	}
	return nil
}

func countRow(row *charts.Row) (int, *failure) {
	files, err := texts(row)
	if err != nil {
		return 0, &failure{fmt.Sprintf("%s can't be counted: %v", row.Name, err), "check its count and version in " + dataFile}
	}
	lines := counting.Lines(files)
	if lines == 0 {
		return 0, &failure{fmt.Sprintf("%s has no line of code in %s", row.Name, strings.Join(row.Count.Files, " ")), "check the patterns of its count in " + dataFile}
	}
	return lines, nil
}

func texts(row *charts.Row) (counting.Project, error) {
	if row.Count.Repository == "" {
		return counting.Tracked(".", row.Count.Files)
	}
	return counting.Cloned(row.Count.Repository, row.Version, row.Count.Files)
}

func fill(file charts.File, picture, tool, path string) *failure {
	for at := range file.Charts {
		if file.Charts[at].File != picture {
			continue
		}
		text, err := charts.ReadFile(path)
		if err != nil {
			return &failure{err.Error(), "name the file the tool wrote"}
		}
		results, err := measured.Read(tool, text)
		if err != nil {
			return &failure{path + ": " + err.Error(), "name hyperfine, benchstat or time, and the file it wrote"}
		}
		if err := measured.Fill(&file.Charts[at], results); err != nil {
			return &failure{path + ": " + err.Error(), "name the row as the tool does, or add that name to it as measured"}
		}
		return nil
	}
	return &failure{fmt.Sprintf("no chart is called %q", picture), "name one by its file in " + dataFile}
}
