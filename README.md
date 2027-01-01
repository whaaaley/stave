<h1 align="center">stave</h1>

<p align="center">
  <a href="https://github.com/whaaaley/stave/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/stave/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/stave"><img src="https://pkg.go.dev/badge/github.com/whaaaley/stave.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Draws a project's charts from one data file.**

A README often shows how fast a program is, how much memory it takes and how long its code is, each as a chart beside the tools that do the same.
Drawn by a script here and by hand there, such charts look different, and an old one goes unnoticed.

Stave keeps the numbers in one file, `charts.json`, and draws every chart from it, all with one look.
When a number changes, you change it there. A check fails while a picture still shows the old one.

<img src="assets/example.svg" width="100%" alt="Time to compare 1,000 files: parity 25 ms, diffutils 11 ms, copier 1,760 ms">

This one shows how long [parity](https://github.com/whaaaley/parity) takes, beside two tools that do a similar job.

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.21 or later, run:

```sh
go install github.com/whaaaley/stave@latest
stave --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

### First run

Save this as `charts.json`:

```json
{
  "version": 1,
  "charts": [
    {
      "file": "time.svg",
      "title": "Time to sort 1,000 lines, median",
      "unit": "ms",
      "date": "2026-12-30",
      "computer": "Core i7-8700K, linux amd64",
      "rows": [
        {"name": "quicksort", "value": 12.5, "ours": true},
        {"name": "bubblesort", "value": 81}
      ]
    }
  ]
}
```

Then draw it, and open `time.svg` in a browser:

```sh
stave draw
```

## Background

GitHub shows an SVG in a README as a picture. It runs no script in it and loads no data for it, so a chart there can't read its numbers when someone looks at it.

A server could draw it on each visit, but then every README needs that server.
Stave draws on your computer instead, and the picture is a file like any other: it works offline, and on every site that shows the README.

A stave is the set of lines that music is written on, and its bars stand there.

## Usage

`stave help` prints this page, and `stave --help` prints the same.

```
NAME
    stave - draws a project's charts from one data file

SYNOPSIS
    stave draw
    stave check
    stave count
    stave read <chart> hyperfine|benchstat|time <file>
    stave --version
    stave help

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
        Print the version stave was built at, such as v0.1.4, or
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
```

## What it does

**One look.** The project's own bars are blue and all others gray, with the name at the left and the value at the right.

**Readable on a phone.** The text keeps its size at every width, and only the bars get shorter. Show a chart with `<img src="time.svg" width="100%" alt="...">`.

**Numbers from the tools you measure with.** Stave reads what [hyperfine](https://github.com/sharkdp/hyperfine), [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) and GNU time write:

```sh
hyperfine -n quicksort './quick' -n bubblesort './bubble' --export-json run.json
stave read time.svg hyperfine run.json
```

**Lines of code.** `stave count` counts them the same way for your project and for those beside it, without tests, comments and blank lines.

**No guesses.** A key that is missing or misspelled stops it, with the line it stands on.

[The reference](docs/reference.md) lists each key of the data file and each command.

## Performance

Stave only draws bars and writes text, so its time is that of reading and writing a few small files.
`count` takes longer, since it clones each repository it compares with.

<img src="assets/results-size.svg" width="100%" alt="Lines of code of stave">

The chart counts the Go code, without tests, blanks, comments or generated code.

## Compared with others

```
                              Stave               A drawing library   A chart service
Where it draws                your computer       your computer       its server
The numbers stand in          charts.json         your own script     the picture's address
Finds a picture that is old   yes                 no                  never old
Text keeps its size           yes                 rarely              no
Kinds of charts               bars                any                 many
```

Choose a library, such as [Vega-Lite](https://vega.github.io/vega-lite/), for a chart that isn't bars.

## Project structure

```
main.go             entry point
src/
  charts/           the form of charts.json, and every mistake in it
  cli/              the command, its usage page and its exit codes
  count/            counts lines of code, here and in a clone
  draw/             a chart's data as an SVG
  measured/         what hyperfine, benchstat and GNU time write
docs/
  reference.md      the data file, the commands and the look
SKILL.md            rules for coding agents that change a chart
AGENTS.md           links to this README, for coding agents
CLAUDE.md           links to this README, for Claude Code
.canon/             stave's rules, checked by canon
.canon-shared/      the canon rules shared word for word with the sibling projects
.hooks/             the maintainer's Git hooks
.parity/            which files stave keeps in step with its sibling projects
countersign.toml    the checks and hooks only the maintainer may approve changes to
.gitattributes      checks every text file out with LF line endings, on every platform
assets/
  example.svg       the chart at the top
  results-size.svg  the lines-of-code chart above
scripts/
  check             runs the lint, test and rule checks
.github/workflows/  the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet on each system, exhaustive, dogtag, and the size chart
scripts/check test       # go test ./...
scripts/check cov        # go test -cover ./..., each package's share
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

When `lint` names a chart, the numbers or the code changed since it was drawn: `go run . count` counts and draws again.
[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and `scripts/check lint` runs it: `go run github.com/whaaaley/dogtag@v0.5.2`.

[Canon](https://github.com/whaaaley/canon) is a separate tool, and has to be installed.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics with `go` among them, and the three badges at the top of the README.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases stave with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.

## Code style

Stave is written in Go without dependencies.
Files that end in `_edge.go` reach outside the program, and no other does. `gofmt` formats the code and `go vet` checks it.

## Unsupported

These were left out on purpose:

- **Measuring.** Hyperfine, benchstat and GNU time do that well.
- **Other kinds of charts.** Bars answer which one is faster, smaller or lighter.
- **A look of your own.** Every chart has the same one.

## Common issues

### A chart is small on GitHub

**Why:** The picture takes the page's width only when the README asks for it.

**Fix:** Show it with an `img` tag:

```html
<img src="time.svg" width="100%" alt="Time to sort 1,000 lines">
```

### A row isn't in the measured file

```
stave: run.json has no "quicksort", but "./quick" and "./bubble"
```

**Why:** Without `-n`, hyperfine names each run by its command.

**Fix:** Name each run as its row is named, or write the command into the row as `measured`:

```json
{"name": "quicksort", "measured": "./quick", "value": 12.5, "ours": true}
```

## License

Stave is released under the [MIT license](LICENSE).
