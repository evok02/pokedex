package main

import (
	"fmt"
	"bufio"
	"os"
	"github.com/evok02/pokedex/input"
	"github.com/evok02/pokedex/commands"
)


func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nPokedex > ")
		scanner.Scan()
		if err := scanner.Err(); err != nil {
			fmt.Errorf("Error occured: %w", err)
		}else{
			userInput := scanner.Text()
			words := input.CleanInput(userInput)
			commandName := words[0]
			registry := commands.GetRegistry()
			if data, ok := registry[commandName]; ok{
				execute := data.Callback
				execute()
			} else {
				fmt.Errorf("Unknown command")
			}


		}
		
	}

}

