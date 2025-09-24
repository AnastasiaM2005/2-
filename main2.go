package main

import (
	"fmt"
)

// 1
func chetn(n int) string {
	if n%2 == 0 {
		return "четное"
	} else {
		return "нечетное"
	}
}

// 2
func znak(num int) string {
	if num > 0 {
		return "Positive"
	} else if num < 0 {
		return "Negative"
	} else {
		return "Zero"
	}
}

// 4
func length(s string) int {
	return len(s)
}

// 5
type Rectangle struct { //создается новый тип данных с именем Rectangle
	//struct - ключевое слово для определения структуры
	Width  float64 //поля
	Height float64
}

func (r Rectangle) S() float64 {
	return r.Width * r.Height
}

// 6
func average(a, b int) float64 {
	return float64(a+b) / 2.0
}
func main() {
	fmt.Println("1.Проверка четности числа")
	var num int //создание переменной
	fmt.Print("число: ")
	//чтение ввода,Scan-для ввода,&num-адрес переменной
	fmt.Scan(&num)
	result := chetn(num)
	fmt.Printf("Число %d является %s\n\n", num, result)
	fmt.Println("2. Проверка знака числа")
	test := []int{5, -3, 0, 10, -7}
	for _, n := range test { //без индекса
		m := znak(n)
		fmt.Printf("Число %d: %s\n", n, m)
	}
	fmt.Println()

	fmt.Println("3.Вывод чисел от 1 до 10")
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println("\n4. Длина строки")
	tests := []string{"лала", "пурум", "Тест", ""}
	for _, s := range tests {
		l := length(s) / 2
		fmt.Printf("Строка: '%s' Длина: %d\n", s, l)
	}
	fmt.Println()
	fmt.Println("5. Площадь прямоугольника")
	//экземпляр структуры Rectangle
	f := Rectangle{Width: 5.5, Height: 2.5}
	s := f.S()
	fmt.Printf("прямоугольник: ширина=%.1f, высота=%.1f\n", f.Width, f.Height)
	fmt.Printf("площадь: %.2f\n\n", s)
	fmt.Println("6. Среднее значение двух чисел")
	var x, y int
	fmt.Print("Введите первое число: ")
	fmt.Scan(&x)
	fmt.Print("Введите второе число: ")
	fmt.Scan(&y)
	userAvg := average(x, y)
	fmt.Printf("Среднее значение чисел %d и %d: %.2f\n", x, y, userAvg)
}
