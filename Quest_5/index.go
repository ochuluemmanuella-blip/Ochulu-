package main

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}
	if len(s) == 0 {
		return -1
	}
	runS := []rune(s)
	runF := []rune(toFind)

	if len(runF) > len(runS) {
		return -1
	}

	for i := 0; i <= len(runS)-len(runF); i++ {
		match := true
		for j := 0; j < len(runF); j++ {
			if runS[i+j] != runF[j] {
				match = false
			}
		}
		if match {
			return i
		}
	}
	return -1
}
