package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	// ЧТЕНИЕ ФАЙЛА
	file, err := os.ReadFile("file.txt")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(file))

	// СОЗДАНИЕ СЕРВЕРА С ВЫВОДОМ ТЕКУЩЕГО ВРЕМНЕИ
	timehandler := func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(time.Now())
	}
	http.HandleFunc("/time", timehandler)

	http.ListenAndServe(":8080", nil)

}

func containsDuplicate(nums []int) bool {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[j] == nums[i] {
				return true
			}
		}
	}
	return false
}

func bubbleSort(arr []int) {
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}
