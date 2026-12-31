---
name: yardstick
description: "Draws a project's bar charts of time, memory and lines of code from charts.json. Use when a chart in a README is old or missing, when new benchmark numbers from hyperfine, benchstat or GNU time belong in one, when `yardstick check` fails, or when a script that draws such a chart could go."
---

# yardstick

- Change numbers in `charts.json` and run `yardstick draw`. Never edit one of its SVGs, since the next run writes over it.
- `yardstick check` exits 1 for an SVG that isn't what the data draws. `yardstick draw` mends that, and `yardstick count` mends an old line count.
- Put measured numbers in with `yardstick read <chart> hyperfine|benchstat|time <file>`, then set `version`, `date` and `computer` by hand.
- Mark the project's own rows with `"ours": true`.
- A title has at most 44 characters, and a name with its version at most 28.
- Show a chart with `<img src="..." width="100%" alt="...">`, so its text keeps its size on a phone.
- Exit 2 prints a reason and a `next:` line. Fix what it names, and invent no number.
