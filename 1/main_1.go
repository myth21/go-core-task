package main

import (
	"crypto/sha256"
	"fmt"
	"strconv"
)

const salt = "go-2024"

func main() {

	// 1. Cоздание переменнных
	var numDecimal int = 32           // Десятичная система
	var numOctal int = 040            // Восьмеричная система
	var numHexadecimal int = 0x20     // Шестнадцатиричная система
	var decimal int = 0b100000        // Двоичная система
	var pi float64 = 3.14             // Тип float64
	var name string = "Golang"        // Тип string
	var isActive bool = true          // Тип bool
	var complexNum complex64 = 1 + 2i // Тип complex64

	// 2. Определить тип каждой переменной и вывести его на экран
	fmt.Printf("numDecimal: %T\n", numDecimal)
	fmt.Printf("numOctal: %T\n", numOctal)
	fmt.Printf("numHexadecimal: %T\n", numHexadecimal)
	fmt.Printf("decimal: %T\n", decimal)
	fmt.Printf("pi: %T\n", pi)
	fmt.Printf("name: %T\n", name)
	fmt.Printf("isActive: %T\n", isActive)
	fmt.Printf("complexNum: %T\n", complexNum)
	// reflect для этой задачи избыточен

	// 3. Преобразовать все переменные в строковый тип и объеденить их в одну строку
	row := ""
	row += strconv.Itoa(numDecimal)
	row += strconv.Itoa(numOctal)
	row += strconv.Itoa(numHexadecimal)
	row += strconv.Itoa(decimal)
	row += strconv.FormatFloat(pi, 'f', -1, 64)
	row += name
	row += strconv.FormatBool(isActive)
	row += strconv.FormatComplex(complex128(complexNum), 'f', -1, 64)

	saltedRow := addSaltInMiddle(row)
	result := hashSHA256(saltedRow)

	// 5.3 Вывести результат
	fmt.Printf("%x\n", result)
}

func addSaltInMiddle(row string) string {
	// 4. Преобразовать эту строку в срез рун
	runes := []rune(row)
	runeSalt := []rune(salt)

	middle := len(runes) / 2

	result := make([]rune, 0, len(runes)+len(runeSalt))
	result = append(result, runes[:middle]...)
	// 5.1 Добавить в середину соль "go-2024"
	result = append(result, runeSalt...)
	result = append(result, runes[middle:]...)

	return string(result)
}

func hashSHA256(saltedRow string) [32]byte {
	// 5.2 Вычисляем SHA256 от байтового представления строки
	return sha256.Sum256([]byte(saltedRow))
}
