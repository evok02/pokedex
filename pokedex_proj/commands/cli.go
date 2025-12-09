package commands

import ("os"
	"fmt"
)
type CLICommand struct {
    Name        string
    Description string
    Callback    func() error
}

type Commands map[string]CLICommand

func GetRegistry() Commands {
	 return Commands{
	    "help": {
		Name:        "help",
		Description: "Display help",
		Callback:    commandHelp,
	    },
	    "exit": {
		Name:        "exit",
		Description: "Exit the program",
		Callback:    commandExit,
	    },
	}
}

func commandHelp() error {
	println("Welcome to the Pokedex!")
	println("Usage: \n\n")
	for _, value := range GetRegistry(){
		fmt.Printf("%s: %s\n", value.Name, value.Description)
	}
	return nil
}

func commandExit() error {
	println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}


