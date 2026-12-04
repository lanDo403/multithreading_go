package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	size := 10
	data := generateRandomElements(size)
	if len(data) != size {
		t.Fatalf("длина слайса = %d, ожидали %d", len(data), size)
	}
	for i, value := range data {
		if value <= 0 {
			t.Errorf("data[%d] = %d, ожидали положительное число", i, value)
		}
	}

	for _, size := range []int{0, -1} {
		if got := len(generateRandomElements(size)); got != 0 {
			t.Errorf("при размере %d длина слайса = %d, ожидали 0", size, got)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "несколько элементов", data: []int{3, 10, 4}, want: 10},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{7}, want: 7},
		{name: "отрицательные элементы", data: []int{-5, -2, -8}, want: -2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maximum(test.data); got != test.want {
				t.Errorf("maximum(%v) = %d, ожидали %d", test.data, got, test.want)
			}
		})
	}
}
