package domain

import "fmt"

type AlbumCover struct {
	MimeType    string
	Description string
	Data        []byte
}

func (cover AlbumCover) String() string {
	return fmt.Sprintf("MimeType=%s,Description=%s", cover.MimeType, cover.Description)
}
