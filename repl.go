package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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

type Repl struct {
	commands map[string]cliCommand
}

func NewRepl()*Repl {
	r := &Repl {
		commands: make(map[string]cliCommand),
	}
	r.commands["help"] = HelpCommand {}
	r.commands["exit"] = ExitCommand {}
	return r
}

func cleanInput(text string) []string {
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

func handleCommand(r *Repl, cleaned_input string) (string, error) {
	cmd, ok := r.commands[cleaned_input]
	if !ok {
		println("Unknown command", cleaned_input)
	} 
	return cmd.Execute(r)
}

func repl_loop(r *Repl) {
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
		input := cleanInput(line)
		//print
	  if val, err := handleCommand(r, input[0]); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command: ", err)
		} else {
			fmt.Printf("%s", val);
		}
		//fmt.Println("Your command was:", input[0])
	}
	
	
}