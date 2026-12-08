package insert

import (
	"fmt"
	"slices"
)

func InsertNum(num int) {
	scores := []int{50, 75, 66, 20, 32, 90}
	idx := slices.Index(scores, 66)
	before66 := scores[:idx+1]
	ans := make([]int, len(before66))
	copy(ans, before66)
	ans = append(ans, num)

	after66 := scores[idx+1:]
	ans = append(ans, after66...)
	fmt.Println(ans)
	for i := 0; i < len(ans); i++ {
		fmt.Println(ans[i])
	}
}
