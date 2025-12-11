package commands

import ("os"
	"time"
	"fmt"
	"net/http"
	"math/rand/v2"
	"encoding/json"
	"io"
	"github.com/evok02/pokedex/internal/pokecache"
)

type Config struct {
	previous 	int 
	next 		int 
	pokedex 	*Pokedex
	cache 		*pokecache.Cache
}

type CLICommand struct {
    Name        string
    Description string
    Callback    func(*Config, ...string) error
}

type Commands map[string]CLICommand

type location map[string]any

type Pokemon struct {
	Name 		string `json:"name"` 
	Id 		int `json:"id"`
	BaseExp		int `json:"base_experience"`
	Height  	int `json:"height"`
	IsDefault 	bool `json:"is_default"`
	Order 		int `json:"order"`
	Weight 		int `json:"weight"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}


type Pokedex map[string]Pokemon

func (p Pokedex) add(key string, pokemon Pokemon) error {
	if _, ok := p[key]; ok {
		return fmt.Errorf("%s was already caught", pokemon.Name)
	} 
	p[key] = pokemon
	return nil
}

func (p Pokedex) get(key string) (Pokemon, error) {
	if pokemon, ok := p[key]; ok {
		return pokemon, nil
	} else {
		return Pokemon{}, fmt.Errorf("couldnt find this pokemon")
	}
}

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
		}, "catch":{
			Name: "catch",
			Description: "Trying to catch the pokemon which name was passed",
			Callback: commandCatch,
		}, "inspect":{
			Name: "inspect",
			Description: "Provides stats of the catched pokemon",
			Callback: commandInspect,
		}, "pokedex": {
			Name: "pokedex",
			Description: "Provides list of catched pokemons",
			Callback: commandPokedex,
		},
	}
}

func pokedexInit() *Pokedex {
	pokedex := Pokedex{}
	return &pokedex
}

func ConfigInit() *Config{
	newConfig := Config{
		previous: 0,
		next: 1,
		cache: pokecache.NewCache(5*time.Second),
		pokedex: pokedexInit()}
		
	return &newConfig
}

func commandPokedex(c *Config, args ...string) error {
	if len(*c.pokedex) == 0 {
		fmt.Printf("You have 0 pokemons")
		return nil
	}
	for key := range *c.pokedex {
		fmt.Printf("- %s\n", key)
	}
	return nil

} 

func commandInspect(c *Config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("inspect command requires one argument name")
	}
	pokemonName := args[0]
	if pokemon, err := c.pokedex.get(pokemonName); err == nil {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %s\n", pokemon.Height)
		fmt.Printf("Weight: %s\n", pokemon.Weight)
		fmt.Println("Stats: ")
		for _, stat := range pokemon.Stats {
			fmt.Printf("-%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types: ")
		for _, t := range pokemon.Types {
			fmt.Printf("- %s", t.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
	return nil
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
	if len(args) == 0 {
		return fmt.Errorf("inspect command requires one argument name")
	}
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

func commandCatch(c *Config, args ...string) error{
	if len(args) == 0 {
		return fmt.Errorf("inspect command requires one argument name")
	}
	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokemonName)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var pokemon Pokemon
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return err
	}

	chanceRate := 70/float64(pokemon.BaseExp)

	if chanceRate > 1 {
		chanceRate = 1
	}

	num := rand.IntN(pokemon.BaseExp)

	if float64(num)/float64(pokemon.BaseExp) < float64(chanceRate) {
		if err := c.pokedex.add(pokemon.Name, pokemon); err != nil {
			return err
		}
		fmt.Printf("%s was caught\n", pokemon.Name)
	} else {
		fmt.Printf("%s escaped\n", pokemon.Name)
	}

	for key, value := range *c.pokedex {
		fmt.Printf("%s - %v\n", key, value)
	}

	return nil
}
