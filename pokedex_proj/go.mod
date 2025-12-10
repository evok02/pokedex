module github.com/evok02/pokedex

replace github.com/evok02/pokedex/input v0.0.0 => ./input
require github.com/evok02/pokedex/input v0.0.0

replace github.com/evok02/pokedex/commands v0.0.0 => ./commands
require github.com/evok02/pokedex/commands v0.0.0

replace github.com/evok02/pokedex/internal/pokecache v0.0.0 => ./internal/pokecache
require github.com/evok02/pokedex/internal/pokecache v0.0.0

go 1.25.3
