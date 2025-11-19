package pokeapi 

type LocationAreaResponse struct {
	Count int						`json:"count"`
	Next	string				`json:"next"`
	Previous string			`json:"previous"`
	Results []NamedAPIResponse `json:"results"`
}

type NamedAPIResponse struct {
	Name	string `json:"name"`
	URL		string `json:"url"`
}