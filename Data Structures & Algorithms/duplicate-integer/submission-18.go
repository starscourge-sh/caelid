
func hasDuplicate(nums []int) bool {
	// if there are duplicates then a unique version of array will be shorter than nums
	var seen = map[int]bool{}
	for _, num := range nums {
		if _, ok := seen[num]; ok {
			return true
		}else{
			seen[num] = true
		}
	}
	return false
}
