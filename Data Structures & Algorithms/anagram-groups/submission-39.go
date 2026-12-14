
func createStdString(s string) string {
	split := strings.Split(s, "")
	slices.Sort(split)
	return strings.Join(split, "")
}

func groupAnagrams(strs []string) [][]string {
	result := [][]string{}
	groups := map[string][]string{}

	for _, val := range strs {
		std1 := createStdString(val)
		if _, ok := groups[std1]; ok {
			groups[std1]= append(groups[std1], val)
		} else {
			groups[std1] = []string{val}
		}
	}

	for _, value := range groups {
		result = append(result, value)
	}

	return result
}
