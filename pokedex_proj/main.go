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
	config := commands.ConfigInit()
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
				if commandName == "explore"{
					execute(config, words[1])
				} else {
					err := execute(config)

					if err != nil {
					fmt.Errorf("Error occured: %w", err)
				}
				}
				
			} else {
				fmt.Errorf("Unknown command")
			}
		}
	}
}

