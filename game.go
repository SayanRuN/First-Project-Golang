package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Let's start the game")
	number := rand.Intn(100) + 1
	fmt.Println("Угадай число загаданное от 1 до 100")
	reader := bufio.NewReader(os.Stdin)
	success := false

	for x := 0; x <= 10; x++ {
		fmt.Println("Введи число:")
		userNumber, err := reader.ReadString('\n')
		userNumber = strings.TrimSpace(userNumber)
		if err != nil {
			log.Fatal(err)
		}
		guessNumber, err2 := strconv.Atoi(userNumber)
		if err2 != nil {
			log.Fatal(err2)
		}
		if number > guessNumber {
			fmt.Println("Загаданное число выше")
		} else if number < guessNumber {
			fmt.Println("Загаданное число меньше")
		} else {
			success = true
			fmt.Print("Поздравляем ты угадал число: ", number)
			break
		}
		fmt.Printf("У тебя осталось %d шансов \n", 10-x)
		if x == 9 {
			fmt.Println("Последняя попытка отгадать число")
		}
	}
	if !success {
		fmt.Println("Закончились жизни :(\nЭто число: ", number)
	}
}
