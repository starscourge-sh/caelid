import "slices"

func isAnagram(s string, t string) bool {
	var asciiS = []int{}
	var asciiT = []int{}

	for _, val := range s {
		asciiS = append(asciiS, int(val))
	}
	for _, val := range t {
		asciiT = append(asciiT, int(val))
	}

	slices.Sort(asciiS)
	slices.Sort(asciiT)

	return slices.Equal(asciiS, asciiT)
}
