package domain

type Lyrics struct {
	Description string `json:"description"`
	Language    string `json:"language"`
	Data        string `json:"data"`
}

func NewLyrics(data string, language string, description string) Lyrics {
	return Lyrics{Description: description, Language: language, Data: data}
}
