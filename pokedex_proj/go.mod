module github.com/evok02/pokedex

replace github.com/evok02/pokedex/input v0.0.0 => ./input

require github.com/evok02/pokedex/input v0.0.0

replace github.com/evok02/pokedex/commands v0.0.0 => ./commands

require github.com/evok02/pokedex/commands v0.0.0

replace github.com/evok02/pokedex/internal/pokecache v0.0.0 => ./internal/pokecache

require github.com/evok02/pokedex/internal/pokecache v0.0.0

require github.com/Klathmon/StructToMap v0.0.0-20140724123129-3d0229e2dce7 // indirect

go 1.25.3
