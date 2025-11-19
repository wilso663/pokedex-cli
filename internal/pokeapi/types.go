package pokeapi 

type LocationAreaResponse struct {
	Count int						`json:"count"`
	Next	string				`json:"next"`
	Previous string			`json:"previous,omitempty"`
	Results []NamedAPIResponse `json:"results"`
}

type NamedAPIResponse struct {
	Name	string `json:"name"`
	URL		string `json:"url"`
}