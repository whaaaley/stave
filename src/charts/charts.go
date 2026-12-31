// Package charts holds the form of charts.json, the one file a project's charts are drawn from.
package charts

// Version is the form's own number, which every charts.json names.
const Version = 1

type File struct {
	Version int     `json:"version"`
	Charts  []Chart `json:"charts"`
}

// Chart has either Rows or Groups.
type Chart struct {
	File     string  `json:"file"`
	Title    string  `json:"title"`
	Unit     string  `json:"unit"`
	Date     string  `json:"date"`
	Computer string  `json:"computer,omitempty"`
	Rows     []Row   `json:"rows,omitempty"`
	Groups   []Group `json:"groups,omitempty"`
}

type Group struct {
	Title string `json:"title"`
	Rows  []Row  `json:"rows"`
}

type Row struct {
	Name     string   `json:"name"`
	Version  string   `json:"version,omitempty"`
	Value    *float64 `json:"value"`
	Low      *float64 `json:"low,omitempty"`
	High     *float64 `json:"high,omitempty"`
	Ours     bool     `json:"ours,omitzero"`
	Measured string   `json:"measured,omitempty"`
	Count    *Count   `json:"count,omitempty"`
}

// Count names the files whose lines a row counts: the project's own, or those of a repository at the row's version.
type Count struct {
	Files      []string `json:"files"`
	Repository string   `json:"repository,omitempty"`
}

// Sets gives the chart's groups, or its rows as one group without a title.
func (c Chart) Sets() []Group {
	if c.Groups != nil {
		return c.Groups
	}
	return []Group{{Rows: c.Rows}}
}

// All gives each row of the chart, to read or to change.
func (c Chart) All() []*Row {
	var all []*Row
	for _, set := range c.Sets() {
		for at := range set.Rows {
			all = append(all, &set.Rows[at])
		}
	}
	return all
}

// Label is what stands at the left of the row's bar.
func (r Row) Label() string {
	if r.Version == "" {
		return r.Name
	}
	return r.Name + " " + r.Version
}
