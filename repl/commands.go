package repl

import ("fmt"
				"strings"
				"os"
			)

type cliCommand interface {
	Name() string
	Description() string
	Execute(*Repl) (string, error)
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
