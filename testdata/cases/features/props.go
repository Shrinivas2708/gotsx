package features

// Kind is a named string, which JSON encodes as a plain one.
type Kind string

// Props is what the page receives.
type Props struct {
	Title  Kind      `json:"title"`
	Sub    *string   `json:"sub"`
	Score  float64   `json:"score"`
	Count  int32     `json:"count"`
	On     bool      `json:"on"`
	Admin  bool      `json:"admin"`
	Limit  *int      `json:"limit"`
	Tags   []string  `json:"tags"`
	Nums   []float64 `json:"nums"`
	Groups []*Group  `json:"-"`
	Lists  []Group   `json:"groups"`
}

// Group is a list with a name.
type Group struct {
	Name  string `json:"name"`
	Open  bool   `json:"open"`
	Items []Item `json:"items"`
}

// Item is one entry of a Group.
type Item struct {
	Label string `json:"label"`
	N     int    `json:"n"`
}
