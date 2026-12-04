package days

// Day holds both parts of a puzzle. Each part gets the raw input file.
type Day struct {
	PartOne func(input string) any
	PartTwo func(input string) any
}
