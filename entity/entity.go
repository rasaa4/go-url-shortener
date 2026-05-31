package entity

type URLRequest struct {
	LongURL string `json:"long_url"`
}

type ShortURLResponse struct {
	ShortURL string `json:"short_url"`
}
