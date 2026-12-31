package charts

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

// Format writes charts.json the one way it is written, each row on a line of its own.
func Format(file File) ([]byte, error) {
	var out bytes.Buffer
	fmt.Fprintf(&out, "{\n  \"version\": %d,\n  \"charts\": [", file.Version)
	for at, chart := range file.Charts {
		if at > 0 {
			out.WriteString(",\n")
		}
		if err := chart.format(&out); err != nil {
			return nil, err
		}
	}
	out.WriteString("\n  ]\n}\n")
	return out.Bytes(), nil
}

func (c Chart) format(out *bytes.Buffer) error {
	out.WriteString("\n    {\n")
	for _, pair := range [][2]string{{"file", c.File}, {"title", c.Title}, {"unit", c.Unit}, {"date", c.Date}, {"computer", c.Computer}} {
		if pair[0] == "computer" && pair[1] == "" {
			continue
		}
		text, err := inline(pair[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "      %q: %s,\n", pair[0], text)
	}
	if c.Groups == nil {
		if err := lines(out, c.Rows, "      "); err != nil {
			return err
		}
		out.WriteString("\n    }")
		return nil
	}
	out.WriteString("      \"groups\": [")
	for at, group := range c.Groups {
		if at > 0 {
			out.WriteString(",")
		}
		title, err := inline(group.Title)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "\n        {\n          \"title\": %s,\n", title)
		if err := lines(out, group.Rows, "          "); err != nil {
			return err
		}
		out.WriteString("\n        }")
	}
	out.WriteString("\n      ]\n    }")
	return nil
}

func lines(out *bytes.Buffer, rows []Row, indent string) error {
	out.WriteString(indent + "\"rows\": [")
	for at, row := range rows {
		text, err := inline(row)
		if err != nil {
			return err
		}
		if at > 0 {
			out.WriteString(",")
		}
		fmt.Fprintf(out, "\n%s  %s", indent, text)
	}
	out.WriteString("\n" + indent + "]")
	return nil
}

func inline(value any) ([]byte, error) {
	return json.Marshal(value, jsontext.SpaceAfterColon(true), jsontext.SpaceAfterComma(true))
}
