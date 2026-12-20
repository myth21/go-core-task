package main

func main() {
	// Для проверки запустите тесты
}

func intersection(slice1, slice2 []int) (bool, []int) {

	// Используем map как множество (Set)
	// bool занимает 1 байт, а struct{} имеет нулевой размер (0 байт)
	// Нам важно только наличие ключа, поэтому используем struct{}
	set := make(map[int]struct{})
	for _, v := range slice1 {
		set[v] = struct{}{}
	}

	// Используем bool, чтобы удобно проверять наличие обработанного элемента
	seen := make(map[int]bool)
	result := []int{}

	for _, v := range slice2 {

		if _, exists := set[v]; !exists {
			continue
		}

		if seen[v] {
			continue
		}

		// Предполагаем, что результат должен содержать только уникальные значения
		seen[v] = true
		result = append(result, v)
	}

	return len(result) > 0, result
}
