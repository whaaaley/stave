package cli

import (
	"fmt"
	"io"
)

const page = `NAME
    yardstick - draws a project's charts from one data file

SYNOPSIS
    yardstick draw
    yardstick check
    yardstick count
    yardstick read <chart> hyperfine|benchstat|time <file>
    yardstick --version
    yardstick help

DESCRIPTION
    draw writes every SVG that charts.json in the current folder
    names. The same data gives the same picture on every computer.

    check writes nothing. It fails when an SVG is not what the data
    draws, or when the project's own lines of code changed.

    count counts the lines of code of each row that holds count,
    writes them into charts.json and draws. A row of another project
    is cloned from its repository at the row's version.

    read puts what a measuring tool wrote into the rows of one chart
    and draws. It measures nothing itself. The file comes from:

        hyperfine    hyperfine --export-json <file>
        benchstat    benchstat -format csv <results>
        time         /usr/bin/time -v, for the peak memory

OPTIONS
    --version, -v
        Print the version yardstick was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    everything is drawn, or every picture is up to date
    1    check found a picture that is not
    2    a file could not be read or written, for the reason on stderr

FILES
    charts.json
        The charts: file, title, unit, date, computer and rows, each
        with name, version and value.
`

// failure is a reason for no answer, and what to do about it.
type failure struct{ reason, next string }

func Run(args []string, stdout, stderr io.Writer) int {
	text, problem := answer(args)
	if problem != nil {
		fmt.Fprintf(stderr, "yardstick: %s\nnext: %s\n", problem.reason, problem.next)
		return 2
	}
	if _, err := io.WriteString(stdout, text); err != nil {
		fmt.Fprintf(stderr, "yardstick: can't print the answer: %v\nnext: run it again, and read all it prints\n", err)
		return 2
	}
	return 0
}

func answer(args []string) (string, *failure) {
	switch {
	case len(args) == 0:
		return "", &failure{"no command is given", "run yardstick draw, or yardstick help for all it does"}
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		return page, nil
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		return "yardstick " + version() + "\n", nil
	}
	return "", &failure{fmt.Sprintf("%q is no command", args[0]), "run yardstick draw, or yardstick help for all it does"}
}
