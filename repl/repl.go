package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/wilso663/pokedex-cli/internal/pokeapi"
)

type Repl struct {
	commands map[string]Command
	client *pokeapi.Client
}

func NewRepl()*Repl {

	r := &Repl {
		commands: make(map[string]Command),
		client: pokeapi.NewClient(),
	}
	r.commands["map"] = MapForwardCommand{}
	r.commands["mapb"] = MapBackCommand{}
	r.commands["explore"] = ExploreArgCommand{}
	r.commands["catch"] = CatchArgCommand{}
	r.commands["inspect"] = InspectArgCommand{}
	r.commands["pokedex"] = ShowPokedexCommand{}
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

func HandleCommand(r *Repl, cleaned_inputs []string) (string, error) {
	
	if len(cleaned_inputs) == 0 {
		return "", fmt.Errorf("command empty")
	}
	name := cleaned_inputs[0]
	args := cleaned_inputs[1:]

	rawCmd, ok := r.commands[name]
	if !ok {
		return "", fmt.Errorf("unknown command: %s", name)
	}

	if cmd, ok := rawCmd.(ArgCommand); ok {
		return cmd.ExecuteArgs(r, args)
	}
	if cmd, ok := rawCmd.(cliCommand); ok {
		return cmd.Execute(r)
	}
	return "", fmt.Errorf("command %s does not implement a known command interface", name)
}

func (r *Repl) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	
	for  {
		//read
		fmt.Print("Pokedex > ")
		scanner.Scan()
		line := scanner.Text()
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input: ", err)
		}
		//eval
		inputs := CleanInput(line)
		//print
	  if val, err := HandleCommand(r, inputs); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command: ", err)
		} else {
			fmt.Printf("%s", val);
		}
	}
}