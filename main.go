package main

import (
	"fmt"
	"math"
	"math/rand"
)

type Level struct {
	name     string
	maxNum   int
	attempts int
}

func main() {
	fmt.Println("Игра 'Угадай число'")

	for {
		level := setLevelGame()

		programNum := rand.Intn(level.maxNum) + 1
		engineGame(programNum, level.attempts)

		fmt.Print("Хотите сыграть ещё?\nНажмите Enter (или введите любой символ) для повторной игры или введите 'q' для выхода: ")
		var retryGame string
		fmt.Scanln(&retryGame)

		if retryGame == "q" {
			break
		}
	}
}

func setLevelGame() Level {
	var levelNumStr string

	levels := map[string]Level{
		"1": {"Easy", 50, 15},
		"2": {"Medium", 100, 10},
		"3": {"Hard", 200, 5},
	}

	fmt.Println("Выберите уровень сложности (1-3):\n1. Easy: 1–50, 15 попыток\n2. Medium: 1–100, 10 попыток\n3. Hard: 1–200, 5 попыток")
	fmt.Scanln(&levelNumStr)

	level, ok := levels[levelNumStr]

	if !ok {
		fmt.Println("Неверный выбор, установлен Medium")
		level = levels["2"]
	}

	fmt.Println("Выбран уровень", level.name)

	return level
}

func engineGame(programNum int, attempts int) {
	var history []int

	for i := 1; i <= attempts; i++ {

		if len(history) > 0 {
			fmt.Println("Ваши предыдущие попытки:", history)
		}
		fmt.Printf("Попытка #%d - Введите число: ", i)
		userNum := readInt()
		history = append(history, userNum)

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

		if i == attempts {
			fmt.Println("Вы проиграли!\nСекретное число было:", programNum)
		}
	}
}

func readInt() int {
	var userNum int
	_, err := fmt.Scanln(&userNum)
	if err != nil {
		var trash string
		fmt.Scanln(&trash)
		fmt.Print("Ошибка! Введите целое число: ")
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
