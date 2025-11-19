package main

import (
	"github.com/wilso663/pokedex-cli/repl"
	"bufio"
	"fmt"
	"os"
)

func main() {
	var repl = repl.NewRepl();
	repl_loop(repl)
}

func repl_loop(r *repl.Repl) {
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
		input := repl.CleanInput(line)
		//print
	  if val, err := repl.HandleCommand(r, input[0]); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command: ", err)
		} else {
			fmt.Printf("%s", val);
		}
		//fmt.Println("Your command was:", input[0])
	}
}