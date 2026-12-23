package text

// Props is what the page receives.
type Props struct {
	Name  string  `json:"name"`
	Count int     `json:"count"`
	Off   bool    `json:"off"`
	None  *string `json:"none"`
	Empty string  `json:"empty"`
}
