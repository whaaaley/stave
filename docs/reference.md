# Reference

## The data file

`charts.json` in the project's root holds every chart of the project. People and scripts change this file, and yardstick draws the pictures from it.

```json
{
  "version": 1,
  "charts": [
    {
      "file": "assets/results-time.svg",
      "title": "Time to compare 1,000 files, median",
      "unit": "ms",
      "date": "2026-12-30",
      "computer": "Core i7-8700K, linux amd64",
      "rows": [
        {"name": "parity", "version": "v0.3.50", "value": 25.362, "low": 23.873, "high": 33.091, "ours": true},
        {"name": "diffutils", "version": "3.10", "value": 11.41, "low": 11.007, "high": 15.448}
      ]
    },

    {
      "file": "assets/results-memory.svg",
      "title": "Peak memory, median",
      "unit": "MiB",
      "date": "2026-12-30",
      "computer": "Core i7-8700K, linux amd64",
      "rows": [
        {"name": "parity", "version": "v0.3.50", "value": 6.797, "low": 6.383, "high": 7.191, "ours": true},
        {"name": "diffutils", "version": "3.10", "value": 1.75, "low": 1.652, "high": 1.852}
      ]
    },

    {
      "file": "assets/results-size.svg",
      "title": "Lines of code",
      "unit": "lines",
      "date": "2026-12-30",
      "rows": [
        {"name": "parity", "value": 4562, "ours": true, "count": {"files": ["*.go"]}},
        {"name": "copier", "version": "v9.19.1", "value": 4687, "count": {"files": ["*.py"], "repository": "https://github.com/copier-org/copier"}}
      ]
    }
  ]
}
```

### A chart

| Key | Holds |
| --- | --- |
| `file` | the SVG, seen from the data file's folder, in letters, digits, `.`, `_`, `-` and spaces |
| `title` | what is measured, at most 44 characters, so it fits a phone |
| `unit` | `ns`, `us`, `ms`, `s`, `B`, `KiB`, `MiB`, `GiB`, `lines`, or empty for a plain number |
| `date` | the day the numbers were taken, as `2026-12-30` |
| `computer` | what they were measured on. Only a chart in `lines` goes without |
| `rows` | the bars, from top to bottom |
| `groups` | in place of `rows`: several sets of bars, each with a `title` and `rows` of its own |

Two sets of bars in one chart look like this, with numbers made up:

```json
"groups": [
  {
    "title": "1,000 lines",
    "rows": [
      {"name": "quicksort", "value": 12.5, "ours": true},
      {"name": "bubblesort", "value": 81}
    ]
 },
  {
    "title": "10,000 lines",
    "rows": [
      {"name": "quicksort", "value": 140, "ours": true},
      {"name": "bubblesort", "value": 8200}
    ]
 }
]
```

### A row

| Key | Holds |
| --- | --- |
| `name` | what the bar stands for. With `version` at most 28 characters |
| `version` | its version, drawn behind the name |
| `value` | the length of the bar, 0 or more |
| `low`, `high` | the smallest and largest run, both or neither. They are kept, not drawn |
| `ours` | `true` for the project's own bars, which are blue |
| `measured` | the name in the measuring tool's output, when it isn't `name` |
| `count` | for `lines`: which files `yardstick count` counts |

`count.files` are patterns as [git reads them](https://git-scm.com/docs/gitglossary#Documentation/gitglossary.txt-pathspec), such as `*.go` or `:!benches/*`.
Without `count.repository` they are the project's own tracked files. With it, `version` is the tag that gets cloned.

A key that isn't listed here is refused, and so is one that is missing. Yardstick never fills in a value by itself.

## Commands

| Command | What it does |
| --- | --- |
| `yardstick draw` | draws every SVG that `charts.json` names |
| `yardstick check` | writes nothing, and fails when an SVG isn't what the data draws, or when the project's own lines changed |
| `yardstick count` | counts the lines of every row with `count`, writes them into the data and draws |
| `yardstick read <chart> <tool> <file>` | puts what a measuring tool wrote into the chart's rows and draws |

Each works on `charts.json` in the current folder. `<chart>` is the chart's `file`.

### What `read` takes

| `<tool>` | The file | A row's name there | It fills in |
| --- | --- | --- | --- |
| `hyperfine` | from `hyperfine --export-json` | the command, or its `-n` name | median, min and max |
| `benchstat` | from `benchstat -format csv`, with one input file | the benchmark, as in `Parse/parity` | the center and its interval |
| `time` | from `/usr/bin/time -v`, several runs in one file | the whole command | the peak memory: median, min and max |

`read` changes `value`, `low` and `high` alone. Each row of the chart has to be in the file, or it changes nothing. Set `version`, `date` and `computer` yourself.

### What counts as a line

Only tracked files count, so run `git add` on a new file first. Those that match count, without:

- blank lines, comments and generated files
- tests: files named so or in a folder of tests, and in Rust each module behind `#[cfg(test)]` or `#[cfg(all(test, …))]`, in the same file, in one of its own or in a folder
- the folders `vendor`, `third_party`, `testdata`, `fixtures` and `grammars`

Yardstick doesn't read `Cargo.toml`. When that names an unusual file as a program, such as `tool/start.rs`, and both `tool/start/checks.rs` and `tool/checks.rs` are there, `mod checks;` is taken for the first.

## The look

The bars of the project are blue and all others gray, on a white page and on a dark one. The name stands at the left, the value at the right.

The longest bar of a group fills its room, and the others follow. Each group has a scale of its own.

The text is 13 px on every screen, and only the bars get shorter on a narrow one. For that, show the picture at the width of the page:

```html
<img src="assets/results-time.svg" width="100%" alt="Time to compare 1,000 files">
```

Values in a group have the same number of decimals, enough to show two digits of the smallest one.

## Exit status

| It exits | When |
| --- | --- |
| 0 | everything is drawn, or every picture is up to date |
| 1 | `check` found a picture that isn't |
| 2 | the data or another file can't be read, for the reason on stderr |

A mistake in the data names its line:

```
yardstick: charts.json:9: the title has 51 characters, and 44 fit a phone
next: shorten it, then run yardstick draw
```
