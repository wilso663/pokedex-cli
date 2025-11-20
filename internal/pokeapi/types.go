package pokeapi 

type LocationAreasResponse struct {
	Count int						`json:"count"`
	Next	string				`json:"next"`
	Previous string			`json:"previous,omitempty"`
	Results []NamedAPIResponse `json:"results"`
}

type NamedAPIResponse struct {
	Name	string `json:"name"`
	URL		string `json:"url"`
}

type EncounterMethodRate struct {
	EncouterMethod NamedAPIResponse	`json:"encounter_method"`
	VersionDetails []VersionDetails `json:"version_details"`
}

type VersionDetails struct {
	Rate int `json:"rate"`
	Version NamedAPIResponse `json:"version"`
}

type EncounterDetails struct {
	Chance					int								`json:"chance"`
	ConditionValues	[]any							`json:"condition_values"`	
	MaxLevel				int								`json:"max_level"`
	Method					NamedAPIResponse	`json:"method"`
	MinLevel				int								`json:"min_level"`	
}

type PokemonEncounter struct {
	Pokemon 				NamedAPIResponse `json:"pokemon"`
	VersionDetails	[]EncounterVersion `json:"version_details"`
}

type EncounterVersion struct {
	EncounterDetails	[]EncounterDetails `json:"encounter_details"`
	MaxChance					int								 `json:"max_chance"`
	Version 					NamedAPIResponse	 `json:"version"`
}

type LocalizedName struct {
	Language NamedAPIResponse `json:"language"`
	Name		 string						`json:"name"`
}

type SpecificLocationAreaResponse struct {
	EncounterMethodRates []EncounterMethodRate	`json:"encounter_method"`
	GameIndex 					 int 										`json:"game_index"`
	ID        					 int 										`json:"id"`
	Location						 NamedAPIResponse			  `json:"location"`
	Name  							 string								  `json:"name"`
	Names 							 []LocalizedName 				`json:"names"`
	PokemonEncounters 	 []PokemonEncounter			`json:"pokemon_encounters"`
}

// type SpecificLocationAreaResponse struct {
// 	EncounterMethodRates []EncounterMethodRate	`json:"encounter_method"`
// 	GameIndex 					 int 										`json:"game_index"`
// 	ID        					 int 										`json:"id"`
// 	Location						 NamedAPIResponse			  `json:"location"`
// 	Name  							 string								  `json:"name"`
// 	Names 							 []LocalizedName 				`json:"names"`
// 	PokemonEncounters []struct {
// 		Pokemon struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"pokemon"`
// 		VersionDetails []struct {
// 			EncounterDetails []struct {
// 				Chance          int   `json:"chance"`
// 				ConditionValues []any `json:"condition_values,omitempty"`
// 				MaxLevel        int   `json:"max_level"`
// 				Method          struct {
// 					Name string `json:"name"`
// 					URL  string `json:"url"`
// 				} `json:"method"`
// 				MinLevel int `json:"min_level"`
// 			} `json:"encounter_details"`
// 			MaxChance int `json:"max_chance"`
// 			Version   struct {
// 				Name string `json:"name"`
// 				URL  string `json:"url"`
// 			} `json:"version"`
// 		} `json:"version_details"`
// 	} `json:"pokemon_encounters"`
// }