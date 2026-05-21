package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
)

type Level struct {
	name     string
	maxNum   int
	attempts int
}

type GameResult struct {
	Date     string `json:"date"`
	Won      bool   `json:"won"`
	Attempts int    `json:"attempts"`
}

func main() {
	fmt.Println("Игра 'Угадай число'")

	for {
		level := setLevelGame()

		programNum := rand.Intn(level.maxNum) + 1
		won, usedAttempts := engineGame(programNum, level.attempts)
		saveResult(won, usedAttempts)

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

func engineGame(programNum int, attempts int) (bool, int) {
	var history []int

	for i := 1; i <= attempts; i++ {

		if len(history) > 0 {
			fmt.Println("Ваши предыдущие попытки:", history)
		}
		fmt.Printf("%sПопытка #%d - Введите число:%s ", colorYellow, i, colorReset)
		userNum := readInt()
		history = append(history, userNum)

		if userNum == programNum {
			fmt.Println(colorGreen + "Вы угадали!\nИгра окончена!" + colorReset)
			return true, i
		} else if userNum < programNum {
			heatingTips(programNum, userNum)
			fmt.Println("Секретное число больше 👆")
		} else if userNum > programNum {
			heatingTips(programNum, userNum)
			fmt.Println("Секретное число меньше 👇")
		}

		if i == attempts {
			fmt.Println(colorRed+"Вы проиграли!"+colorReset+"\nСекретное число было:", programNum)
		}
	}
	return false, attempts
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

func loadResults() []GameResult {
	data, err := os.ReadFile("results.json")
	if err != nil {
		return []GameResult{}
	}
	var results []GameResult
	json.Unmarshal(data, &results)
	return results
}

func saveResult(won bool, attempts int) {
	results := loadResults()
	results = append(results, GameResult{
		Date:     time.Now().Format("2006-01-02 15:04:05"),
		Won:      won,
		Attempts: attempts,
	})
	data, _ := json.MarshalIndent(results, "", "  ")
	os.WriteFile("results.json", data, 0644)
}
