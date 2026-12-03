package main

import "fmt"

// Дан массив nums и число target. Верните индексы двух разных элементов, сумма которых равна target.

func main() {

	target := 1001

	nums := []int{1, 2, 3, 1000, 60, 5064, 6, 23}

	i1 := 0
	i2 := 0
	// 1 решение влом
	// for i := range nums {
	// 	for j := range nums {
	// 		if i != j && nums[i]+nums[j] == target {
	// 			i1 = i
	// 			i2 = j
	// 			break
	// 		}
	// 	}
	// 	if i1 != 0 && i2 != 0 {
	// 		break
	// 	}
	// }
	//

	// 2 решение сука ну я хуй знает гандон нарметов ПРОСТО ОТСОСАЛ ПО АЛГОРИТМАМ РАНЬШЕ БЫЛ БОГОМ В НИХ
	diff := make(map[int]int)
	for i := range nums {
		//1001 - 1 = 1000

		// 1001 - 1000 = 1

		diff[target-nums[i]] = nums[i]

		if diff[nums[i]-target]+diff[target-nums[i]] == target {
			fmt.Println("ЕСТЬ ЧИСЛО")
		}
	}
	fmt.Println(diff)

	//
	fmt.Println(i1, "i1")
	fmt.Println(i2, "i2")

}
