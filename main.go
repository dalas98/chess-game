package main

import (
	"bufio"
	"dalas98/chess-game/game"
	"fmt"
	"os"
	"strings"
)

func main() {
	board := game.NewBoard()
	scanner := bufio.NewScanner(os.Stdin)
	turn := game.White

	fmt.Println("CHESS ON COMMANDLINE")
	fmt.Println("Input Format: destination (example: e2 e4)")
	fmt.Println("Type 'exit' for close the program")
	

	for {
		board.Display()
		fmt.Printf("\n Turn %s. Input your move: ", turn)

		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "exit" {
			fmt.Println("Game closed")
			break
		}

		parts := strings.Split(input, " ")
		if len(parts) != 2 {
			fmt.Println("Error: invalid format, Use: [origin] [destination] (example: e2 e4)")
			continue
		}

		won, err := board.MovePiece(parts[0], parts[1], turn)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		if won {
			board.Display()
			fmt.Printf("\n Congratulation! %s Won the game!", turn)
			break
		}

		if turn == game.White {
			turn = game.Black
		} else {
			turn = game.White
		}
	}
}
