package main

func ComputeScore(job Job, skills []string, loc string, expected int) int {
	score := 0

	jobSkillSet := map[string]bool{}
	for _, s := range job.Skills {
		jobSkillSet[s] = true
	}

	for _, s := range skills {
		if jobSkillSet[s] {
			score += 10
		}
	}

	if loc == job.Location {
		score += 20
	}

	if expected > job.MaxSalary {
		score -= 5
	}

	return score
}
