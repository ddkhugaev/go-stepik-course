package main

import "fmt"

// константы можно объявлять вне функций (пакетный уровень)
// публичыно и приватно в зависимости от названия
const PublicConst = "Публичная константа"
const privateConst = "Приватная константа"

func main() {
	// Константы: типизация, iota и битовые флаги

	// можно объявлять внутри функций (локальные)
	const localConst = "локальная"
	fmt.Println(localConst)
	fmt.Println(privateConst)

	// константы бывают нетипизированные и типизированные

	// для нетипизированных констант работает неявное приведение типов
	const untypedInt = 24
	var a int32 = untypedInt
	var b int64 = untypedInt
	var c float64 = untypedInt
	fmt.Println(a, b, c)
	fmt.Println()

	// для типизированных нужно явное приведение
	const TypedInt int = 2424
	var aa int = TypedInt
	var bb float64 = float64(TypedInt)
	fmt.Println(aa, bb)
	fmt.Println()

	// вывод типов нетипизированных констант
	const untypedFloat = 3.14
	const untypedString = "Go"
	const untypedBool = true
	fmt.Printf("%T %T %T %T\n", untypedInt, untypedFloat, untypedString, untypedBool)
	fmt.Println()

	// групповое объявление констант (можно смешивать типы)
	const (
		host        = "localhost"
		port        = 8080
		timeout int = 30
	)

	// iota - специальный идентификатор для создания последовательностей целых чисел
	// (0, 1, 2, 3)
	const (
		zero   = iota
		first  = iota
		second = iota
		third  = iota
	)

	// есть сокращенная версия
	const (
		ze = iota
		fi
		se
		th
	)

	// выражения тоже можно записывать кратко
	const (
		aaa = iota * 10
		bbb
		ccc
	)

	// отсчет сбрасывается в новом блоке
	// пропустить значение можно, назвав константу "_"

	// преимущество констант
	const bufferSize = 1024
	const multiplier = 10

	// выражение вычисляется компилятором, не в runtime
	const compiledValue = bufferSize * multiplier
	// быстрее переменных
	// встраиваются в код во время компиляции, а не хранятся в памяти

	// лучшие практики
	// использовать константы, если значение никогда не меняется
	// использовать нетипизированные константы, если нет необходимости в обратном
	// группировать связанные константы
	// использовать iota для перечислений
	// использовать константы вместо магических чисел
}
