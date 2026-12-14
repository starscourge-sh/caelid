import "slices"

func twoSum(nums []int, target int) []int {
	result := []int{}

	for i, value := range nums {
	a := value
	b := target - a

	idxOfB := slices.Index(nums, b)
	
	if idxOfB > -1 &&  idxOfB != i {
		result = []int{i, idxOfB}
		slices.Sort(result)
	}
   }
   
	return result
}
