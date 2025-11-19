package repl

import (
	"strings"
)

type Repl struct {
	commands map[string]cliCommand
}

func NewRepl()*Repl {
	r := &Repl {
		commands: make(map[string]cliCommand),
	}
	r.commands["map"] = MapForwardCommand{}
	r.commands["mapb"] = MapBackCommand{}
	r.commands["help"] = HelpCommand {}
	r.commands["exit"] = ExitCommand {}
	return r
}

func CleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text));
}

// func commandExit(r *Repl) error {
// 	println("Closing the Pokedex... Goodbye!");
// 	os.Exit(0)
// 	return nil
// }

// func commandHelp(r *Repl) error {
// 	println("Welcome to the Pokedex!")
// 	println("Usage: ")
// 	println("")
// 	for _,cmd := range r.commands {
// 		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
// 	}
// 	return nil
// }

func HandleCommand(r *Repl, cleaned_input string) (string, error) {
	cmd, ok := r.commands[cleaned_input]
	if !ok {
		println("Unknown command", cleaned_input)
	} 
	return cmd.Execute(r)
}
