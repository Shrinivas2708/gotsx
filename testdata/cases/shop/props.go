package shop

// Props is what the page receives.
type Props struct {
	Title string `json:"title"`
	Items []Item `json:"items"`
}

// Item is one product.
type Item struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}
