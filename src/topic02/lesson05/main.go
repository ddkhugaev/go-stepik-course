package main

import "fmt"

func main() {
	// Продвинутое форматирование: ширина, выравнивание и знаки

	// резервирование места под вывод чисел
	fmt.Printf("|%d|\n", 12)
	fmt.Printf("|%5d|\n", 12)
	fmt.Printf("|%5d|\n", 123)
	fmt.Printf("|%5d|\n", 12345)
	fmt.Printf("|%5d|\n", 123456)
	fmt.Println()

	// с минусом прижимается к левому краю
	fmt.Printf("|%-5d|\n", 12)
	fmt.Printf("|%-5d|\n", 123)
	fmt.Printf("|%-5d|\n", 12345)
	fmt.Println()

	// пример создания таблицы
	fmt.Printf("%-10s %5s %8s\n", "Товар", "Кол-во", "Цена")
	fmt.Printf("%-10s %5d %8.2f\n", "Яблоки", 10, 150.50)
	fmt.Printf("%-10s %5d %8.2f\n", "Бананы", 5, 89.99)
	fmt.Printf("%-10s %5d %8.2f\n", "Апельсины", 20, 120.00)
	fmt.Println()

	// можно не просто оставлять пробелы для выравнивания
	// можно заполнять нулями
	fmt.Printf("%03d\n", 7)
	fmt.Printf("%05d\n", 42)
	fmt.Printf("%06d\n", 123)
	fmt.Println()

	// отрицательные числа - знак минус занимает место
	fmt.Printf("%05d\n", -42)
	fmt.Printf("%04d\n", -7)
	fmt.Println()

	// например, можно использовать для создания имен файлов
	fileNumber := 5
	fmt.Printf("document_%03d.txt\n", fileNumber)
	fmt.Println()

	// форматирование времени
	hours := 19
	minutes := 5
	seconds := 3
	fmt.Printf("%02d:%02d:%02d\n", hours, minutes, seconds)
	fmt.Println()

	// по умолчанию %f выводит 6 знаков после запятой
	// этим можно управлять
	// при этом применяется математическое округление
	pi := 3.14159265359
	fmt.Printf("%f\n", pi)
	fmt.Printf("%.2f\n", pi)
	fmt.Printf("%.4f\n", pi)
	fmt.Printf("%.0f\n", pi)
	fmt.Println()

	price := 123.45
	fmt.Printf("|%8.2f|\n", price)
	fmt.Println()
}
