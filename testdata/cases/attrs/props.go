package attrs

// Props is what the page receives.
type Props struct {
	URL   string  `json:"url"`
	On    bool    `json:"on"`
	Label *string `json:"label,omitempty"`
}
