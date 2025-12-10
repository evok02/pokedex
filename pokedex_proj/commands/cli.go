package commands

import ("os"
	"time"
	"fmt"
	"net/http"
	"encoding/json"
	"io"
	"github.com/evok02/pokedex/internal/pokecache"
)

type Config struct {
	previous int 
	next 	int 
	cache *pokecache.Cache
}

type CLICommand struct {
    Name        string
    Description string
    Callback    func(*Config, ...string) error
}

type Commands map[string]CLICommand

type location map[string]any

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
		"map": {
			Name: "map",
			Description: "Displaying 20 next locations",
			Callback: commandMap,
		},	
		"mapb": {
			Name: "mapb",
			Description: "Displaying 20 previous locations",
			Callback: commandMapB,
		},	
		"explore": {
			Name: "explore",
			Description: "Displaying possible encounters in passed area",
			Callback: commandExplore,
		},
	}
}

func ConfigInit() *Config{
	newConfig := Config{
		previous: 0,
		next: 1,
		cache: pokecache.NewCache(5*time.Second)}
	return &newConfig
}

func commandHelp(c *Config, args ...string) error {
	println("Welcome to the Pokedex!")
	println("Usage: \n\n")
	for _, value := range GetRegistry(){
		fmt.Printf("%s: %s\n", value.Name, value.Description)
	}
	return nil
}

func commandExit(c *Config, args ...string) error {
	println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(c *Config, args ...string) error {
	for i:=0; i<20; i++ {
		url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%d/", c.next)
		var body []byte

		if b, ok := c.cache.Get(url); ok{
			 body = b
		} else {
			res, err := http.Get(url)
			if err != nil {
				return err
			}
			defer res.Body.Close()
			
			body, err = io.ReadAll(res.Body)
			if err != nil {
				return err
			}
			c.cache.Add(url, body)
		}

		loc := location{}
	
		if err := json.Unmarshal(body, &loc); err != nil {
			return err
		}

		if locName, ok := loc["name"]; ok {
			fmt.Printf("%s\n", locName)
		}

		c.previous = c.next
		c.next ++
	}
	return nil
}

func commandMapB(c *Config, args...string) error {
	for i:=0; i<20; i++ {
		if c.next == 1 {
			return fmt.Errorf("You came to the beginning!")
		}

		c.previous = c.next
		c.next --

		url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%d/", c.next)
		var body []byte

		if b, ok := c.cache.Get(url); ok{
			 body = b
		} else {
			res, err := http.Get(url)
			if err != nil {
				return err
			}
			defer res.Body.Close()
			
			body, err = io.ReadAll(res.Body)
			if err != nil {
				return err
			}
			c.cache.Add(url, body)
		}

		loc := location{}
		
		if err := json.Unmarshal(body, &loc); err != nil {
			return err
		}

		if locName, ok := loc["name"]; ok {
			fmt.Printf("%s\n", locName)
		}

	}
	return nil
}

func commandExplore(c *Config, args ...string) error {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", args[0])
	var body []byte

	if content, ok := c.cache.Get(url); ok {
		body = content
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		c.cache.Add(url, body)
	}

	loc := location{}
	if err := json.Unmarshal(body, &loc); err != nil {
		return err
	}

	if encounter, ok := loc["pokemon_encounters"].([]interface{}); ok {
		for _, enc := range encounter {
			encMap, ok := enc.(map[string]interface{})
			if !ok {
				continue
			}
			pokemon, ok := encMap["pokemon"].(map[string]interface{})
			if !ok {
				continue
			}
			name, ok := pokemon["name"].(string)
			if !ok {
				continue
			}
			fmt.Println(name)
		}
	}

	return nil
}
