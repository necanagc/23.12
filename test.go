package main

import (
	"fmt"
	"strings"
)

func contains(slice []string, element string) bool {
	for _, v := range slice { // Итерируемся по слайсу
		if v == element { // Если нашли элемент
			return true // Возвращаем true
		}
	}
	return false // Иначе возвращаем false
}

func main() {

	var s string
	fmt.Scan(&s)
	s = strings.ToLower(s)

	s1 := strings.Split(s, " ")

	used := []string{}
	var count int = 0
	for _, i := range s1 {
		if !contains(used, i) {
			used = append(used, i)
			count += 1
		}
	}
	fmt.Println(count)
	fmt.Println("конец программы")
}
