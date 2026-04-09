package helper

type Ant struct {
	ID   int
	Path []string
	Step int
}

func Divisionofants(bestSet [][]string, totalAnts int) []Ant {
	if len(bestSet) == 0 {
		return []Ant{}
	}

	allAnts := make([]Ant, totalAnts)
	// track how many ants used a path
	pathUsage := make([]int, len(bestSet))

	for id := 1; id <= totalAnts; id++ {
		bestIdx := 0
		minScore := len(bestSet[0]) + pathUsage[0]

		// 2. compair with other paths
		for i := 1; i < len(bestSet); i++ {
			score := len(bestSet[i]) + pathUsage[i]
			if score < minScore {
				minScore = score
				bestIdx = i
			}
		}

		// 3. Assignng the ant to the path that has the best score
		allAnts[id-1] = Ant{
			ID:   id,
			Path: bestSet[bestIdx],
			Step: 0,
		}

		// 4. Update usage paths 
		pathUsage[bestIdx]++
	}

	return allAnts
}
