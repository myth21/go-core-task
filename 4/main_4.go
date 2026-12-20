package main

import "fmt"

func main() {

	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	result := difference(slice1, slice2)
	fmt.Printf("%v\n", result)
}

func difference(slice1 []string, slice2 []string) []string {

	set := make(map[string]bool)

	for _, v := range slice2 {
		set[v] = true
	}

	result := []string{}

	for _, v := range slice1 {
		_, exists := set[v]
		if !exists {
			result = append(result, v)
		}
	}

	return result
}
