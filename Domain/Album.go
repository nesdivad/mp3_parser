package domain

type Album struct {
	ID     string
	Name   string
	Artist Artist
}

func (album Album) String() string {
	return album.Name
}
