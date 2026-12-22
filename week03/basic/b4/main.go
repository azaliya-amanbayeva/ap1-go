package main

import(
	"fmt"
	"sync"
)

func squares(nums []int) []int {
	res := make([]int, len(nums))
    var wg sync.WaitGroup

    for i, n := range nums {
        wg.Add(1)
        go func(i, n int) {
            defer wg.Done()
            res[i] = n * n
        }(i, n)
    }
    wg.Wait()
    return res
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println(squares(nums))
}