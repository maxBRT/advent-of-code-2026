# aoc2026-go

Advent of Code 2026 in Go.

```sh
go run ./cmd/new 3          # create days/day03/day03.go and empty inputs/day_03, inputs/day_03_sample
go run ./cmd/run 3 -sample  # run both parts on the sample
go run ./cmd/run 3          # run both parts on the real input
```

Both commands work from any folder inside the project.

Paste your input into `inputs/day_03` and the example from the puzzle into `inputs/day_03_sample`.
The inputs folder is git-ignored.

`days/days.go` maps day numbers to their packages. `./cmd/new` rewrites it from the `days/dayNN` folders, so don't edit it by hand.
The run command builds every day, so one day that doesn't compile stops all of them. The new command doesn't, so you can always scaffold.
