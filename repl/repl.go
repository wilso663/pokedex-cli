package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/wilso663/pokedex-cli/internal/pokeapi"
)

type Repl struct {
	commands map[string]cliCommand
	client *pokeapi.Client
}

func NewRepl()*Repl {

	r := &Repl {
		commands: make(map[string]cliCommand),
		client: pokeapi.NewClient(),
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

func (r *Repl) Run() {
	//fmt.Println("Enter text (press Ctrl+C to finish):")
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
		input := CleanInput(line)
		//print
	  if val, err := HandleCommand(r, input[0]); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command: ", err)
		} else {
			fmt.Printf("%s", val);
		}
		//fmt.Println("Your command was:", input[0])
	}
}