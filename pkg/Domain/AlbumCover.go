package domain

import "fmt"

type AlbumCover struct {
	MimeType    string `json:"mimeType"`
	Description string `json:"description"`
	Data        []byte `json:"data"`
}

func (cover AlbumCover) String() string {
	return fmt.Sprintf("MimeType=%s,Description=%s", cover.MimeType, cover.Description)
}
