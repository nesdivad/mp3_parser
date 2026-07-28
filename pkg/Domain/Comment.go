package domain

type Comment struct {
	Description string `json:"description"`
	Language    string `json:"language"`
	Data        string `json:"data"`
}

func NewComment(data string, language string, description string) Comment {
	return Comment{Description: description, Language: language, Data: data}
}
