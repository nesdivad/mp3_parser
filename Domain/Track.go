// Package domain contains structs for representing musical data
package domain

import (
	"fmt"
	id3 "mp3id3/ID3"
)

type Track struct {
	ID             string
	Title          string
	Artist         Artist
	Album          Album
	AlbumCover     AlbumCover
	Length         string
	Comment        string
	Lyrics         string
	PlayCounter    string
	Year           string
	TrackPosition  string
	Genre          string
	AdditionalTags []id3.BaseTag
}

func (track Track) String() string {
	return fmt.Sprintf(
		"ID=%s,Title=%s,Artist=%s,Album=%s,AlbumCover=%s,PlayCounter=%s,Year=%s",
		track.ID,
		track.Title,
		track.Artist.String(),
		track.Album.String(),
		track.AlbumCover.String(),
		track.PlayCounter,
		track.Year,
	)
}

func NewTrack(tags []id3.BaseTag) Track {
	track := Track{}
	artist := Artist{}
	for _, tag := range tags {
		switch val := tag.(type) {
		case *id3.TextTag:
			switch val.Tag() {
			case "TSRC":
				track.ID = val.Data
			case "TIT2":
				track.Title = val.Data
			case "TALB":
				track.Album.Name = val.Data
			case "TPE1":
				artist.LeadPerformer = val.Data
			case "TPE2":
				artist.Band = val.Data
			case "COMM":
				track.Comment = val.Data
			case "TCON":
				track.Genre = val.Data
			case "USLT":
				track.Lyrics = val.Data
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.NumberTag:
			switch val.Tag() {
			case "PCNT":
				track.PlayCounter = val.Data
			case "TYER":
				track.Year = val.Data
			case "TRCK":
				track.TrackPosition = val.Data
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.APICTag:
			track.AlbumCover.Data = val.PictureData
			track.AlbumCover.MimeType = val.MimeType
			track.AlbumCover.Description = val.Description
		default:
			track.AdditionalTags = append(track.AdditionalTags, val)
		}
	}

	track.Artist = artist
	track.Album.Artist = artist

	return track
}
