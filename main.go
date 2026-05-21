package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	var programNum int

	fmt.Println("Игра 'Угадай число' от 1 до 100 началась!")
	fmt.Println("Угадайте число за 10 попыток!")

	programNum = rand.Intn(100) + 1

	engineGame(programNum)
}

func engineGame(programNum int) {
	for i := 1; i <= 10; i++ {
		fmt.Printf("Попытка #%d - Введите число: ", i)
		userNum := readInt()

		if userNum == programNum {
			fmt.Println("Вы угадали!\nИгра окончена!")
			break
		} else if userNum < programNum {
			heatingTips(programNum, userNum)
			fmt.Println("Секретное число больше 👆")
		} else if userNum > programNum {
			heatingTips(programNum, userNum)
			fmt.Println("Секретное число меньше 👇")
		}

		if i == 10 {
			fmt.Println("Вы проиграли!\nСекретное число было:", programNum)
		}
	}
}

func readInt() int {
	var userNum int
	_, err := fmt.Scan(&userNum)
	if err != nil {
		var trash string
		fmt.Scan(&trash)
		fmt.Print("Ошибка: введите целое число: ")
		return readInt()
	}
	return userNum
}

func heatingTips(program, user int) {
	var distance float64
	distance = math.Abs(float64(program - user))

	if distance <= 5 {
		fmt.Println("🔥 Горячо! 🔥")
	} else if distance <= 15 {
		fmt.Println("🙂 Тепло! 🙂")
	} else {
		fmt.Println("❄️ Холодно! ❄️")
	}
}
