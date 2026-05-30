package entity

type URL struct {
	ShortCode string `json:"short_code"`
	LongURL   string `json:"long_url"`
}

type URLRequest struct {
	LongURL string `json:"long_url"`
}
