package main

import (
	"github.com/wilso663/pokedex-cli/repl"
	// "net/http"
	// "log"
	//"fmt"
	// "io"
	//"math/rand"
)

func main() {
	var repl = repl.NewRepl();
	repl.Run();

	// res, err := http.Get("https://pokeapi.co/api/v2/location-area/canalave-city-area")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// body, err := io.ReadAll(res.Body)
	// res.Body.Close()
	// if res.StatusCode > 299 {
	// 	log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
	// }
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("%s", body)
}


