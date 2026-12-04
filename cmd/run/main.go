// Command run runs both parts of a day.
//
//	go run ./cmd/run 3          run day 3 on inputs/day_03
//	go run ./cmd/run 3 -sample  run day 3 on inputs/day_03_sample
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"aoc/days"
	"aoc/internal/cli"
)

func main() {
	cli.Exit(cli.ChdirToRoot())
	cli.Exit(run(os.Args[1:]))
}

func run(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	sample := fs.Bool("sample", false, "use the sample input")
	day, err := cli.ParseDay(fs, args)
	if err != nil {
		return err
	}

	d, ok := days.All[day]
	if !ok {
		return fmt.Errorf("day %d does not exist, create it with: go run ./cmd/new %d", day, day)
	}

	raw, err := os.ReadFile(cli.InputPath(day, *sample))
	if err != nil {
		return err
	}
	input := string(raw)

	for _, p := range []struct {
		name  string
		solve func(string) any
	}{{"one", d.PartOne}, {"two", d.PartTwo}} {
		start := time.Now()
		result := p.solve(input)
		fmt.Printf("Part %s: %v (%s)\n", p.name, result, time.Since(start).Round(time.Microsecond))
	}
	return nil
}
