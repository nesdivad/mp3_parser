package domain

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nesdivad/mp3_parser/pkg/id3"
)

type AlbumSet struct {
	Position int `json:"position"`
	Total    int `json:"total"`
}

func NewAlbumSet(t *id3.TextSliceFrame) AlbumSet {
	a := AlbumSet{}
	position, total, _ := strings.Cut(strings.Join(t.Data, "/"), "/")
	a.Position, _ = strconv.Atoi(strings.Trim(position, " \t\r\n\x00"))
	a.Total, _ = strconv.Atoi(strings.Trim(total, " \t\r\n\x00"))

	return a
}

func (albumSet AlbumSet) String() string {
	return fmt.Sprintf("set %d of %d", albumSet.Position, albumSet.Total)
}
