package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name string
	description string
	callback func(*Repl) error
}

type Repl struct {
	commands map[string]cliCommand
}

func NewRepl()*Repl {
	r := &Repl {
		commands: make(map[string]cliCommand),
	}
	r.commands["help"] = cliCommand {
		name: "help",
		description: "Displays a help message",
		callback: commandHelp,
	}
	r.commands["exit"] = cliCommand {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	}
	return r
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text));
}

func commandExit(r *Repl) error {
	println("Closing the Pokedex... Goodbye!");
	os.Exit(0)
	return nil
}

func commandHelp(r *Repl) error {
	println("Welcome to the Pokedex!")
	println("Usage: ")
	println("")
	for _,cmd := range r.commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func handleCommand(r *Repl, c string) {
	cmd, ok := r.commands[c]
	if !ok {
		println("Unknown command", c)
	} 
	if err := cmd.callback(r); err != nil {
		println("Error: ", err)
	}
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
	  handleCommand(r, input[0]);
		//fmt.Println("Your command was:", input[0])
	}
	
	
}