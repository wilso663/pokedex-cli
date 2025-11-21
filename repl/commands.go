package repl

import (
	"fmt"
	"os"
	"strings"
	"time"
	"github.com/wilso663/pokedex-cli/internal/pokeapi"
)

type Command interface {
	Name() string
	Description() string
}

type cliCommand interface {
	Command
	Execute(*Repl) (string, error)
}

type ArgCommand interface {
	Command
	ExecuteArgs(*Repl, []string) (string, error)
}

type HelpCommand struct {}
func (HelpCommand) Name() string { return "help" }
func (HelpCommand) Description() string { return "Displays a help message"}
func (HelpCommand) Execute(r *Repl) (string, error) {
	var b strings.Builder
	b.WriteString("Welcome to the Pokedex!\nUsage: \n")
	for _,cmd := range r.commands {
		fmt.Fprintf(&b, "%s: %s\n", cmd.Name(), cmd.Description())
	}
	return b.String(), nil
}


type ExitCommand struct {}
func (ExitCommand) Name() string { return "exit" }
func (ExitCommand) Description() string { return "Exit the Pokedex" }
func (ExitCommand) Execute(r *Repl) (string, error) {
	println("Closing the Pokedex... Goodbye!");
	os.Exit(0)
	return "", nil
}

type MapForwardCommand struct {}
func (MapForwardCommand) Name() string { return "map" }
func (MapForwardCommand) Description() string { return "Displays the next 20 locations" }
func (MapForwardCommand) Execute(r *Repl) (string, error) {
	resp, err := r.client.FetchLocations(r.client.NextURL)
	if err != nil {
		return "" , err
	}
	var b strings.Builder
	for _, item := range resp.Results {
		fmt.Fprintf(&b, "%s\n", item.Name);
	}
	return b.String(), nil
	
}

type MapBackCommand struct {}
func (MapBackCommand) Name() string { return "mapb" }
func (MapBackCommand) Description() string { return "Displays the previous 20 locations" }
func (MapBackCommand) Execute(r *Repl) (string, error) {
	if r.client.PrevURL == "" {
		return "You're on the first page\n", nil
	}
	resp, err := r.client.FetchLocations(r.client.PrevURL)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, item := range resp.Results {
		fmt.Fprintf(&b, "%s\n", item.Name);
	}

	return b.String(), nil
}

type ExploreArgCommand struct {}
func (ExploreArgCommand) Name() string { return "explore" }
func (ExploreArgCommand) Description() string { return "Shows the pokemon in an area you've mapped. example use: explore pastora-city-area"}
func (ExploreArgCommand) ExecuteArgs(r *Repl, args []string) (string, error) {
	locationURL := r.client.GetBaseLocationURL() + args[0]
	resp, err := r.client.FetchLocation(locationURL)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Exploring %s\n", args[0]);
	fmt.Fprintf(&b, "Found Pokemon:\n");
	for _, encounter := range resp.PokemonEncounters {
			fmt.Fprintf(&b, " - %s\n", encounter.Pokemon.Name);
	}
	return b.String(), nil
}

//Use pokemon endpoint to get info and store it
//make a helper for catch bool based on pokemon base exp
//add it to client and update it to have a pokedex type map[string]pokemon
type CatchArgCommand struct {}
func (CatchArgCommand) Name() string { return "catch" }
func (CatchArgCommand) Description() string { return "Try to catch a pokemon. example use: catch pikachu"}
func (CatchArgCommand) ExecuteArgs(r *Repl, args []string) (string, error) {
	pokemonName := args[0]
	_, inPokedexAlready := r.client.Pokedex[pokemonName]
	if inPokedexAlready {
		return pokemonName + " already caught", nil
	}
	pokemonURL := r.client.GetBasePokemonURL() + pokemonName
	resp, err := r.client.FetchPokemon(pokemonURL)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	var theFuzz = "Throwing a Pokeball at " +pokemonName + "...";
	fmt.Println(theFuzz);
	time.Sleep(time.Second)
	wasCaught := r.client.AttemptCatch(resp.BaseExperience)
	if !wasCaught {
		fmt.Fprintf(&b, "%s escaped!\n", pokemonName)
	} else {
		
	var pokedexEntry = pokeapi.PokedexEntry {
		Name: resp.Name,
		Height: resp.Height,
		Weight: resp.Weight,
		Stats: resp.Stats,
		Types: resp.Types,
	};
	r.client.AddToPokedex(pokedexEntry)
	fmt.Fprintf(&b, "%s was caught!\n", pokemonName)
	}
	return b.String(), nil
}
//example inspect pidgey should show
//you have not caught that pokemon if the key finds no value otherwise show
// Name: pidgey
// Height: 3
// Weight: 18
// Stats:
//   -hp: 40
//   -attack: 45
//   -defense: 40
//   -special-attack: 35
//   -special-defense: 35
//   -speed: 56
// Types:
//   - normal
//   - flying
type InspectArgCommand struct {}
func (InspectArgCommand) Name() string { return "inspect" }
func (InspectArgCommand) Description() string { return "Shows info on a pokemon you've caught. example use: inspect pidgey" }
func (InspectArgCommand) ExecuteArgs(r *Repl, args []string) (string, error) {
	pokemonName := args[0]
	entry, exists := r.client.Pokedex[pokemonName]
	if !exists {
		return "you have not caught that pokemon", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Name: %s\n", entry.Name)
	fmt.Fprintf(&b, "Height: %d\n", entry.Height)
	fmt.Fprintf(&b, "Stats: \n")
	for _, val := range entry.Stats {
		fmt.Fprintf(&b, "   -%s: %d\n", val.Stat.Name, val.BaseStat)
	}
	fmt.Fprintf(&b, "Types: \n")
	for _, val := range entry.Types {
		fmt.Fprintf(&b, "   - %s\n", val.Type.Name)
	}
	return b.String(), nil
}

//List each pokemon the user has caught. Justuse the client map[string]Pokemon
type ShowPokedexCommand struct {}
func (ShowPokedexCommand) Name() string { return "pokedex" }
func (ShowPokedexCommand) Description() string { return "Shows each pokemon you've caught." }
func (ShowPokedexCommand) Execute(r *Repl) (string, error) {
	if len(r.client.Pokedex) == 0 {
		return "You have not caught any pokemon yet", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Your Pokedex:\n")
	for key := range r.client.Pokedex {
		fmt.Fprintf(&b, "  - %s\n", key)
	}
	return b.String(), nil
}