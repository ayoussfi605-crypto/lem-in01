package helper

func CalculateTurns(paths [][]string, ants int) int {
	if len(paths) == 0 {
		return 1<<31 - 1
	}

	sumLengths := 0
	for _, p := range paths {
		sumLengths += len(p)
	}
	val := (ants + sumLengths - len(paths))

	turns := val / len(paths)

	if val%len(paths) != 0 {
		turns++
	}

	return turns
}
