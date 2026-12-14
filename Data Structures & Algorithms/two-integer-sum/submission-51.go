import "slices"

func twoSum(nums []int, target int) []int {
   // indexes of values that when added gets us 'target'
   // nums[x] + nums[y] = target
   // x != y
   // target - nums[y] = nums[x]

   // we have:
   //	- target
   //	- nums[y] (via iteration)
   //		- means: if (target-nums[y]) exists in nums and y is not its index, then we have found second pair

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
