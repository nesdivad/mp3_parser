package domain

type Album struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Artist Artist `json:"artist"`
}

func (album Album) String() string {
	return album.Name
}
