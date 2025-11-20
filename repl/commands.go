package repl

import ("fmt"
				"strings"
				"os"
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
	locationURL := r.client.GetBaseURL() + args[0]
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
