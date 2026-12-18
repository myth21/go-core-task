package main

import (
	"fmt"
	"slices"
)

func main() {

	originalSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println("Original:", originalSlice)
	fmt.Println("Even numbers:", sliceExample(originalSlice))
	fmt.Println("Add element:", addElements(originalSlice, 11))

	copiedSlice := copySlice(originalSlice)
	copiedSlice[0] = 100

	fmt.Println("Original after copy modification:", originalSlice)
	fmt.Println("Modified copy:", copiedSlice)
	fmt.Println("Remove element at index 2:", removeElement(originalSlice, 2))
}

func sliceExample(slice []int) []int {

	evenSlice := []int{}
	for _, v := range slice {

		if v%2 == 0 {
			evenSlice = append(evenSlice, v)
		}
	}

	return evenSlice
}

func addElements(slice []int, number int) []int {

	// Клонируем слайс, чтобы append работал с отдельным базовым массивом.
	// Без клонирования append может использовать исходный массив,
	// если в нём достаточно свободной ёмкости (cap), и записать туда новый элемент.
	newSlice := slices.Clone(slice)

	return append(newSlice, number)
}

func copySlice(slice []int) []int {

	newSlice := make([]int, len(slice))
	copy(newSlice, slice)

	return newSlice
}

func removeElement(slice []int, index int) []int {

	if index < 0 || index >= len(slice) {
		return slice
	}

	newSlice := slices.Clone(slice)
	newSlice = slices.Delete(newSlice, index, index+1)

	return newSlice
}
