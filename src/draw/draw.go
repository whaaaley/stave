// Package draw turns a chart's data into its SVG.
package draw

import (
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/whaaaley/yardstick/src/charts"
)

const style = `<style>.label, .value, .title, .group { font: 13px ui-sans-serif, system-ui, sans-serif; fill: #6e7781 } .title { font-size: 14px; font-weight: 600 } .group { font-weight: 600 } .value { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px } .theirs { fill: #8c959f; fill-opacity: 0.6 } .ours { fill: #2f81f7 }</style>`

const (
	letter = 7.5 // px, the widest a character of a name or a value gets on average
	space  = 12  // px, between a name, its bar and its value
	step   = 22  // px, from one row to the next
	bar    = 14  // px, the height of a bar
)

// SVG draws the chart. It has no viewBox, so its text keeps its size at every width and only the bars, whose widths are percentages, get shorter.
func SVG(chart charts.Chart) string {
	var texts, bars, label strings.Builder
	left, right := columns(chart)
	y := 16
	for at, set := range chart.Sets() {
		if at > 0 {
			label.WriteString("; ")
			y += space
		}
		if set.Title != "" {
			y += step + 2
			fmt.Fprintf(&texts, "<text x=\"0\" y=\"%d\" class=\"group\">%s</text>\n", y, escape(set.Title))
			label.WriteString(set.Title + ": ")
			y -= 4
		}
		y += 6
		decimals, most := scale(set.Rows)
		for i, row := range set.Rows {
			y += step
			value := shown(*row.Value, decimals, chart.Unit)
			fmt.Fprintf(&texts, "<text x=\"0\" y=\"%d\" class=\"label\">%s</text>\n", y, escape(row.Label()))
			fmt.Fprintf(&texts, "<text x=\"100%%\" y=\"%d\" text-anchor=\"end\" class=\"value\">%s</text>\n", y, value)
			if share := *row.Value / most; share > 0 {
				// The bars stand in a picture of their own that is as wide as the page and begins behind the names. A bar that is moved left by its share of both columns ends where it should, and the edge cuts off what stands out.
				fmt.Fprintf(&bars, "<rect x=\"%.2f\" y=\"%d\" width=\"%.3f%%\" height=\"%d\" rx=\"3\" class=\"%s\"/>\n", -share*float64(left+right), y-bar+3, share*100, bar, class(row))
			}
			if i > 0 {
				label.WriteString(", ")
			}
			label.WriteString(row.Label() + " " + value)
		}
	}
	height := y + 6
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"100%%\" height=\"%d\" role=\"img\" aria-label=\"%s\">\n%s\n<text x=\"0\" y=\"16\" class=\"title\">%s</text>\n%s<svg x=\"%d\" y=\"0\" width=\"100%%\" height=\"%d\">\n%s</svg>\n</svg>\n",
		height, escape(chart.Title+": "+label.String()), style, escape(chart.Title), texts.String(), left, height, bars.String())
}

// columns gives the room for the names at the left and for the values at the right, the same for all groups.
func columns(chart charts.Chart) (left, right int) {
	for _, set := range chart.Sets() {
		decimals, _ := scale(set.Rows)
		for _, row := range set.Rows {
			left = max(left, utf8.RuneCountInString(row.Label()))
			right = max(right, utf8.RuneCountInString(shown(*row.Value, decimals, chart.Unit)))
		}
	}
	return int(letter*float64(left)) + space, int(letter*float64(right)) + space
}

// scale gives the decimals that show two digits of the smallest value above 0, none when all are whole, and the largest value.
func scale(rows []charts.Row) (decimals int, most float64) {
	whole, least := true, math.Inf(1)
	for _, row := range rows {
		value := *row.Value
		most = max(most, value)
		whole = whole && value == math.Trunc(value)
		if value > 0 {
			least = min(least, value)
		}
	}
	if whole {
		return 0, max(most, 1)
	}
	return max(0, 1-int(math.Floor(math.Log10(least)))), most
}

func shown(value float64, decimals int, unit string) string {
	number := strconv.FormatFloat(value, 'f', decimals, 64)
	whole, rest, _ := strings.Cut(number, ".")
	for at := len(whole) - 3; at > 0; at -= 3 {
		whole = whole[:at] + "," + whole[at:]
	}
	if rest != "" {
		whole += "." + rest
	}
	switch unit {
	case "", "lines":
		return whole
	case "us":
		return whole + " µs"
	}
	return whole + " " + unit
}

func class(row charts.Row) string {
	if row.Ours {
		return "ours"
	}
	return "theirs"
}

func escape(text string) string {
	var out strings.Builder
	if err := xml.EscapeText(&out, []byte(text)); err != nil {
		return ""
	}
	return out.String()
}
