package main

import (
	"fmt"
	"math"
)

type Counter struct{ n []int }
func (c *Counter) Inc() { c.n[0] = 22 }
func (c *Counter) Inc2() { c.n[0] = 21 }
type Incrementer interface{ Inc() }

func main() {
    c := Counter{[]int{12}}
    c.Inc()
    var item Incrementer = &c
    item.Inc()
	math.NaN()
    fmt.Println(math.NaN())
	b := math.NaN()
	a := map[float64]int{b:2}
	clear()
	fmt.Println(len(a))
}