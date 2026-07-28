// Package domain contains structs for representing musical data
package domain

import (
	"fmt"
	id3 "mp3id3/pkg/ID3"
	"strconv"
	"strings"
)

type Track struct {
	ISRC           string        `json:"isrc"`
	Title          string        `json:"title"`
	Artist         Artist        `json:"artist"`
	Album          Album         `json:"album"`
	AlbumCover     AlbumCover    `json:"albumCover"`
	Length         int           `json:"length"`
	Comment        Comment       `json:"comment"`
	Lyrics         Lyrics        `json:"lyrics"`
	PlayCounter    int           `json:"playCounter"`
	Year           int           `json:"year"`
	TrackPosition  int           `json:"trackPosition"`
	TrackTotal     int           `json:"trackTotal"`
	Genre          string        `json:"genre"`
	Date           string        `json:"date"`
	Label          string        `json:"label"`
	AdditionalTags []id3.BaseTag `json:"additionalTags"`
}

func (track Track) String() string {
	return fmt.Sprintf(
		"🎵 TRACK DETAILS\n"+
			"  ├─ ISRC:        %s\n"+
			"  ├─ Title:       %s\n"+
			"  ├─ Artist:      %s\n"+
			"  ├─ Album:       %s\n"+
			"  ├─ Play Count:  %d\n"+
			"  ├─ Year/Date:   %d (%s)\n"+
			"  └─ Album Cover: %s",
		track.ISRC,
		track.Title,
		track.Artist.String(),
		track.Album.String(),
		track.PlayCounter,
		track.Year,
		track.Date,
		track.AlbumCover.String(),
	)
}

func (track *Track) enrichFromAdditionalTags() {
	for _, tag := range track.AdditionalTags {
		switch val := tag.(type) {
		case *id3.UserDefinedTag:
			if track.ISRC == "" && val.Key == "ISRC" {
				track.ISRC = val.Data
			} else if track.Label == "" && val.Key == "LABEL" {
				track.Label = val.Data
			}
		}
	}
}

func NewTrack(tags []id3.BaseTag) Track {
	track := Track{}
	artist := Artist{}
	for _, tag := range tags {
		switch val := tag.(type) {
		case *id3.CommentsTag:
			switch val.Tag() {
			case "COMM":
				track.Comment = NewComment(val.Data, val.Language, val.Description)
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.LyricsTag:
			switch val.Tag() {
			case "USLT":
				track.Lyrics = NewLyrics(val.Data, val.Language, val.Description)
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.TextSliceTag:
			switch val.Tag() {
			case "TSRC":
				track.ISRC = strings.Join(val.Data, "/")
			case "TIT2":
				track.Title = strings.Join(val.Data, "/")
			case "TALB":
				track.Album.Name = strings.Join(val.Data, "/")
			case "TPE1":
				artist.LeadPerformer = strings.Join(val.Data, "/")
			case "TPE2":
				artist.Band = strings.Join(val.Data, "/")
			case "TCON":
				track.Genre = strings.Join(val.Data, "/")
			case "TRCK":
				position, total, _ := strings.Cut(strings.Join(val.Data, "/"), "/")
				track.TrackPosition, _ = strconv.Atoi(strings.Trim(position, " \t\r\n\x00"))
				track.TrackTotal, _ = strconv.Atoi(strings.Trim(total, " \t\r\n\x00"))
			case "TDAT":
				track.Date = strings.Join(val.Data, "/")
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.APICTag:
			track.AlbumCover.Data = val.PictureData
			track.AlbumCover.MimeType = val.MimeType
			track.AlbumCover.Description = val.Description
		case *id3.PlayCounterTag:
			switch val.Tag() {
			case "PCNT":
				track.PlayCounter = val.Data
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.NumberTag:
			switch val.Tag() {
			case "TYER":
				track.Year = val.Data
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.UserDefinedTag:
			track.AdditionalTags = append(track.AdditionalTags, val)

		default:
			track.AdditionalTags = append(track.AdditionalTags, val)
		}
	}

	track.Artist = artist
	track.Album.Artist = artist

	track.enrichFromAdditionalTags()

	return track
}
