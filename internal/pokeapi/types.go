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
type Abilities struct {
	IsHidden bool `json:"is_hidden"`
	Slot     int  `json:"slot"`
	Ability	 NamedAPIResponse `json:"ability"`
}
type GameIndices struct {
	GameIndex int	`json:"game_index"`
	Version   NamedAPIResponse `json:"version"`
}
type HeldItem struct {
	Item					 NamedAPIResponse 	`json:"item"`
	VersionDetails []PokemonVersionDetails `json:"version_details"`
}
type PokemonVersionDetails struct {
	Rarity				 int				`json:"rarity"`
	Version				 NamedAPIResponse `json:"version"`
}

type Moves struct {
	Move					 NamedAPIResponse `json:"move"`
	VersionGroupDetails []VersionGroupDetails `json:"version_group_details"`
	
}
type VersionGroupDetails struct {
	LevelLearnedAt		int		`json:"level_learned_at"`
	VersionGroup			NamedAPIResponse `json:"version_group"`
	MoveLearnMethod 	NamedAPIResponse `json:"move_learn_method"`
	Order							int		`json:"order"`
}



type Sprites struct {
	BackDefault      string `json:"back_default"`
	BackFemale       string `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  string `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      string `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale string `json:"front_shiny_female"`
	Other						 OtherSprite	`json:"other"`
	Versions				 GenerationVersions `json:"versions"`
}

type DefaultSprite struct {
	BackDefault      string `json:"back_default"`
	BackFemale       string `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  string `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      string `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale string `json:"front_shiny_female"`
}

type OfficialArtworkSprite struct {
	FrontDefault string `json:"front_default"`
	FrontShiny  string    `json:"front_shiny"`
} 

type HomeSprite struct {
	FrontDefault     string `json:"front_default"`
	FrontFemale      string `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale string `json:"front_shiny_female"`
}

type OtherSprite struct {
	DreamWorld struct {
				FrontDefault string `json:"front_default"`
				FrontFemale  any    `json:"front_female"`
	} `json:"dream_world"`
	Home  					HomeSprite `json:"home"`
	OfficialArtwork 	OfficialArtworkSprite `json:"official-artwork"`
	Showdown 				DefaultSprite`json:"showdown"`
}

type GenerationDefaultSprite struct {
	BackDefault  string `json:"back_default"`
	BackGray     string `json:"back_gray"`
	FrontDefault string `json:"front_default"`
	FrontGray    string `json:"front_gray"`
}
type GenerationVersions struct {
	GenerationI struct {
		RedBlue GenerationDefaultSprite `json:"red-blue"`
		Yellow GenerationDefaultSprite	`json:"yellow"`
	} `json:"generation-i"`
	GenerationIi struct {
		Crystal		GenerationDefaultSprite `json:"crystal"`
		Gold 			GenerationDefaultSprite `json:"gold"`
		Silver		GenerationDefaultSprite `json:"silver"`
	} `json:"generation-ii"`
	GenerationIii struct {
		Emerald struct {
			FrontDefault string `json:"front_default"`
			FrontShiny   string `json:"front_shiny"`
		} `json:"emerald"`
		FireredLeafgreen GenerationDefaultSprite `json:"firered-leafgreen"`
		RubySapphire		 GenerationDefaultSprite `json:"ruby-sapphire"`
	} `json:"generation-iii"`
	GenerationIv struct {
		DiamondPearl DefaultSprite `json:"diamond-pearl"`
		HeartgoldSoulsilver DefaultSprite `json:"heartgold-soulsilver"`
		Platinum 						DefaultSprite `json:"platinum"`
	} `json:"generation-iv"`
	GenerationV struct {
		BlackWhite struct {
			Animated DefaultSprite `json:"animated"`
			BackDefault      string `json:"back_default"`
			BackFemale       string `json:"back_female"`
			BackShiny        string `json:"back_shiny"`
			BackShinyFemale  string `json:"back_shiny_female"`
			FrontDefault     string `json:"front_default"`
			FrontFemale      string `json:"front_female"`
			FrontShiny       string `json:"front_shiny"`
			FrontShinyFemale string `json:"front_shiny_female"`
		}	`json:"black-white"`
	} `json:"generation-v"`
	GenerationVi struct {
		OmegarubyAlphasapphire HomeSprite `json:"omegaruby-sapphire"`
		XY HomeSprite		`json:"x-y"`
	}	`json:"generation-vi"`
	GenerationVii struct {
		Icons struct {
			FrontDefault string `json:"front_default"`
			FrontFemale  string `json:"front_female"`
		} `json:"icons"`
		UltraSunUltraMoon HomeSprite `json:"ultra-sun-ultra-moon"`
	} `json:"generation-vii"`
	GenerationViii struct {
		Icons struct {
			FrontDefault string `json:"front_default"`
			FrontFemale  string `json:"front_female"`
		} `json:"icons"`
	}	`json:"generation-viii"`
}

type Stats struct {
	BaseStat 					int 	`json:"base_stat"`
	Effort						int		`json:"effort"`
	Stat							NamedAPIResponse `json:"stat"`
}

type Types struct {
	Slot							int 	`json:"slot"`
	Type							NamedAPIResponse `json:"type"`
}

type PastTypes struct {
	Generation				NamedAPIResponse `json:"generation"`
	Types							[]Types					 `json:"types"`
}

type PastAbilities struct {
	Generation				NamedAPIResponse `json:"generation"`
	Abilities					[]Abilities			 `json:"abilities"`
}

type PokemonInfo struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities			 []Abilities `json:"abilities"`
	Forms					 []NamedAPIResponse `json:"forms"`
	GameIndices		 []GameIndices			`json:"game_indices"`
	HeldItems			 []HeldItem	`json:"held_items"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves					 []Moves			`json:"moves"`
	Species 			 NamedAPIResponse `json:"species"`
	Sprites				 []Sprites `json:"sprites"`
	Stats					 []Stats `json:"stats"`
	Types					 []Types		 `json:"types"`
	PastTypes			 []PastTypes	`json:"past_types"`
	PastAbilities  []PastAbilities `json:"past_abilities"`
}


// type AutoGenerated struct {
// 	ID             int    `json:"id"`
// 	Name           string `json:"name"`
// 	BaseExperience int    `json:"base_experience"`
// 	Height         int    `json:"height"`
// 	IsDefault      bool   `json:"is_default"`
// 	Order          int    `json:"order"`
// 	Weight         int    `json:"weight"`
// 	Abilities      []struct {
// 		IsHidden bool `json:"is_hidden"`
// 		Slot     int  `json:"slot"`
// 		Ability  struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"ability"`
// 	} `json:"abilities"`
// 	Forms []struct {
// 		Name string `json:"name"`
// 		URL  string `json:"url"`
// 	} `json:"forms"`
// 	GameIndices []struct {
// 		GameIndex int `json:"game_index"`
// 		Version   struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"version"`
// 	} `json:"game_indices"`
// 	HeldItems []struct {
// 		Item struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"item"`
// 		VersionDetails []struct {
// 			Rarity  int `json:"rarity"`
// 			Version struct {
// 				Name string `json:"name"`
// 				URL  string `json:"url"`
// 			} `json:"version"`
// 		} `json:"version_details"`
// 	} `json:"held_items"`
// 	LocationAreaEncounters string `json:"location_area_encounters"`
// 	Moves                  []struct {
// 		Move struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"move"`
// 		VersionGroupDetails []struct {
// 			LevelLearnedAt int `json:"level_learned_at"`
// 			VersionGroup   struct {
// 				Name string `json:"name"`
// 				URL  string `json:"url"`
// 			} `json:"version_group"`
// 			MoveLearnMethod struct {
// 				Name string `json:"name"`
// 				URL  string `json:"url"`
// 			} `json:"move_learn_method"`
// 			Order int `json:"order"`
// 		} `json:"version_group_details"`
// 	} `json:"moves"`
// 	Species struct {
// 		Name string `json:"name"`
// 		URL  string `json:"url"`
// 	} `json:"species"`
// 	Sprites struct {
// 		BackDefault      string `json:"back_default"`
// 		BackFemale       any    `json:"back_female"`
// 		BackShiny        string `json:"back_shiny"`
// 		BackShinyFemale  any    `json:"back_shiny_female"`
// 		FrontDefault     string `json:"front_default"`
// 		FrontFemale      any    `json:"front_female"`
// 		FrontShiny       string `json:"front_shiny"`
// 		FrontShinyFemale any    `json:"front_shiny_female"`
// 		Other            struct {
// 			DreamWorld struct {
// 				FrontDefault string `json:"front_default"`
// 				FrontFemale  any    `json:"front_female"`
// 			} `json:"dream_world"`
// 			Home struct {
// 				FrontDefault     string `json:"front_default"`
// 				FrontFemale      any    `json:"front_female"`
// 				FrontShiny       string `json:"front_shiny"`
// 				FrontShinyFemale any    `json:"front_shiny_female"`
// 			} `json:"home"`
// 			OfficialArtwork struct {
// 				FrontDefault string `json:"front_default"`
// 				FrontShiny   string `json:"front_shiny"`
// 			} `json:"official-artwork"`
// 			Showdown struct {
// 				BackDefault      string `json:"back_default"`
// 				BackFemale       any    `json:"back_female"`
// 				BackShiny        string `json:"back_shiny"`
// 				BackShinyFemale  any    `json:"back_shiny_female"`
// 				FrontDefault     string `json:"front_default"`
// 				FrontFemale      any    `json:"front_female"`
// 				FrontShiny       string `json:"front_shiny"`
// 				FrontShinyFemale any    `json:"front_shiny_female"`
// 			} `json:"showdown"`
// 		} `json:"other"`
// 		Versions struct {
// 			GenerationI struct {
// 				RedBlue struct {
// 					BackDefault  string `json:"back_default"`
// 					BackGray     string `json:"back_gray"`
// 					FrontDefault string `json:"front_default"`
// 					FrontGray    string `json:"front_gray"`
// 				} `json:"red-blue"`
// 				Yellow struct {
// 					BackDefault  string `json:"back_default"`
// 					BackGray     string `json:"back_gray"`
// 					FrontDefault string `json:"front_default"`
// 					FrontGray    string `json:"front_gray"`
// 				} `json:"yellow"`
// 			} `json:"generation-i"`
// 			GenerationIi struct {
// 				Crystal struct {
// 					BackDefault  string `json:"back_default"`
// 					BackShiny    string `json:"back_shiny"`
// 					FrontDefault string `json:"front_default"`
// 					FrontShiny   string `json:"front_shiny"`
// 				} `json:"crystal"`
// 				Gold struct {
// 					BackDefault  string `json:"back_default"`
// 					BackShiny    string `json:"back_shiny"`
// 					FrontDefault string `json:"front_default"`
// 					FrontShiny   string `json:"front_shiny"`
// 				} `json:"gold"`
// 				Silver struct {
// 					BackDefault  string `json:"back_default"`
// 					BackShiny    string `json:"back_shiny"`
// 					FrontDefault string `json:"front_default"`
// 					FrontShiny   string `json:"front_shiny"`
// 				} `json:"silver"`
// 			} `json:"generation-ii"`
// 			GenerationIii struct {
// 				Emerald struct {
// 					FrontDefault string `json:"front_default"`
// 					FrontShiny   string `json:"front_shiny"`
// 				} `json:"emerald"`
// 				FireredLeafgreen struct {
// 					BackDefault  string `json:"back_default"`
// 					BackShiny    string `json:"back_shiny"`
// 					FrontDefault string `json:"front_default"`
// 					FrontShiny   string `json:"front_shiny"`
// 				} `json:"firered-leafgreen"`
// 				RubySapphire struct {
// 					BackDefault  string `json:"back_default"`
// 					BackShiny    string `json:"back_shiny"`
// 					FrontDefault string `json:"front_default"`
// 					FrontShiny   string `json:"front_shiny"`
// 				} `json:"ruby-sapphire"`
// 			} `json:"generation-iii"`
// 			GenerationIv struct {
// 				DiamondPearl struct {
// 					BackDefault      string `json:"back_default"`
// 					BackFemale       any    `json:"back_female"`
// 					BackShiny        string `json:"back_shiny"`
// 					BackShinyFemale  any    `json:"back_shiny_female"`
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"diamond-pearl"`
// 				HeartgoldSoulsilver struct {
// 					BackDefault      string `json:"back_default"`
// 					BackFemale       any    `json:"back_female"`
// 					BackShiny        string `json:"back_shiny"`
// 					BackShinyFemale  any    `json:"back_shiny_female"`
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"heartgold-soulsilver"`
// 				Platinum struct {
// 					BackDefault      string `json:"back_default"`
// 					BackFemale       any    `json:"back_female"`
// 					BackShiny        string `json:"back_shiny"`
// 					BackShinyFemale  any    `json:"back_shiny_female"`
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"platinum"`
// 			} `json:"generation-iv"`
// 			GenerationV struct {
// 				BlackWhite struct {
// 					Animated struct {
// 						BackDefault      string `json:"back_default"`
// 						BackFemale       any    `json:"back_female"`
// 						BackShiny        string `json:"back_shiny"`
// 						BackShinyFemale  any    `json:"back_shiny_female"`
// 						FrontDefault     string `json:"front_default"`
// 						FrontFemale      any    `json:"front_female"`
// 						FrontShiny       string `json:"front_shiny"`
// 						FrontShinyFemale any    `json:"front_shiny_female"`
// 					} `json:"animated"`
// 					BackDefault      string `json:"back_default"`
// 					BackFemale       any    `json:"back_female"`
// 					BackShiny        string `json:"back_shiny"`
// 					BackShinyFemale  any    `json:"back_shiny_female"`
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"black-white"`
// 			} `json:"generation-v"`
// 			GenerationVi struct {
// 				OmegarubyAlphasapphire struct {
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"omegaruby-alphasapphire"`
// 				XY struct {
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"x-y"`
// 			} `json:"generation-vi"`
// 			GenerationVii struct {
// 				Icons struct {
// 					FrontDefault string `json:"front_default"`
// 					FrontFemale  any    `json:"front_female"`
// 				} `json:"icons"`
// 				UltraSunUltraMoon struct {
// 					FrontDefault     string `json:"front_default"`
// 					FrontFemale      any    `json:"front_female"`
// 					FrontShiny       string `json:"front_shiny"`
// 					FrontShinyFemale any    `json:"front_shiny_female"`
// 				} `json:"ultra-sun-ultra-moon"`
// 			} `json:"generation-vii"`
// 			GenerationViii struct {
// 				Icons struct {
// 					FrontDefault string `json:"front_default"`
// 					FrontFemale  any    `json:"front_female"`
// 				} `json:"icons"`
// 			} `json:"generation-viii"`
// 		} `json:"versions"`
// 	} `json:"sprites"`

// 	Stats []struct {
// 		BaseStat int `json:"base_stat"`
// 		Effort   int `json:"effort"`
// 		Stat     struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"stat"`
// 	} `json:"stats"`
// 	Types []struct {
// 		Slot int `json:"slot"`
// 		Type struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"type"`
// 	} `json:"types"`
// 	PastTypes []struct {
// 		Generation struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"generation"`
// 		Types []struct {
// 			Slot int `json:"slot"`
// 			Type struct {
// 				Name string `json:"name"`
// 				URL  string `json:"url"`
// 			} `json:"type"`
// 		} `json:"types"`
// 	} `json:"past_types"`
// 	PastAbilities []struct {
// 		Generation struct {
// 			Name string `json:"name"`
// 			URL  string `json:"url"`
// 		} `json:"generation"`
// 		Abilities []struct {
// 			Ability  NamedAPIResponse  `json:"ability"`
// 			IsHidden bool `json:"is_hidden"`
// 			Slot     int  `json:"slot"`
// 		} `json:"abilities"`
// 	} `json:"past_abilities"`
// }