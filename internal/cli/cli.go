// Package cli holds what the new and run commands share.
package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// ChdirToRoot moves to the closest parent folder that holds go.mod, because
// paths like days/ and inputs/ are relative to the project root.
func ChdirToRoot() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return os.Chdir(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return fmt.Errorf("no go.mod found above %s", dir)
		}
		dir = parent
	}
}

// ParseDay accepts the day before or after the flags: "3 -sample" and "-sample 3".
func ParseDay(fs *flag.FlagSet, args []string) (int, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return 0, err
		}
		args = fs.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}
	if len(pos) != 1 {
		return 0, fmt.Errorf("expected one day number, got %q", pos)
	}
	var day int
	if _, err := fmt.Sscanf(pos[0], "%d", &day); err != nil || day < 1 || day > 25 {
		return 0, fmt.Errorf("invalid day %q, expected 1 to 25", pos[0])
	}
	return day, nil
}

func InputPath(day int, sample bool) string {
	if sample {
		return fmt.Sprintf("inputs/day_%02d_sample", day)
	}
	return fmt.Sprintf("inputs/day_%02d", day)
}

// Exit prints err and exits with status 1 when err is not nil.
func Exit(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
