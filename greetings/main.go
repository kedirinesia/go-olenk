package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	greetings := "hello there!"
	fmt.Println(strings.Contains(greetings, "hello!"))
	fmt.Println(strings.ReplaceAll(greetings, "there", "guys"))
	fmt.Println(strings.ReplaceAll(greetings, "hello there!", "JANCOK"))
	fmt.Println(strings.Index(greetings, "o"))

	fmt.Println(strings.ToUpper(greetings))

	ages := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	sort.Ints(ages)
	fmt.Println(ages)
	index := sort.SearchInts(ages, 20)
	fmt.Println(index)
	names := []string{"budi", "maman", "sahroni", "bahlil", "nega"}
	sort.Strings(names)
	fmt.Println(names)
	// namaTujuan := "sahronii"
	// if (names != namaTujuan) {

	// }
	fmt.Println(sort.SearchStrings(names, "sahroni"))
}
