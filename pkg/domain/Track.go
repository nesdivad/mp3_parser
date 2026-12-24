// Package domain contains structs for representing musical data
package domain

import (
	"strconv"
	"strings"

	id3 "github.com/nesdivad/mp3_parser/pkg/id3"
	log "github.com/nesdivad/mp3_parser/pkg/mp3log"
)

type Track struct {
	ISRC                string               `json:"isrc"`
	Title               string               `json:"title"`
	Artist              Artist               `json:"artist"`
	Album               Album                `json:"album"`
	AlbumCover          AlbumCover           `json:"albumCover"`
	AlbumSet            AlbumSet             `json:"albumSet"`
	Length              int                  `json:"length"`
	Comment             string               `json:"comment"`
	Lyrics              Lyrics               `json:"lyrics"`
	SynchronizedLyrics  *SynchronizedLyrics  `json:"synchronizedLyrics"`
	PlayCounter         int                  `json:"playCounter"`
	Year                int                  `json:"year"`
	TrackPosition       int                  `json:"trackPosition"`
	TrackTotal          int                  `json:"trackTotal"`
	Genre               string               `json:"genre"`
	Date                string               `json:"date"`
	Label               string               `json:"label"`
	PurchaseInformation *PurchaseInformation `json:"purchaseInformation"`
	Licensee            string               `json:"licensee"`
	AdditionalTags      []id3.BaseTag        `json:"additionalTags"`
	Mood                string               `json:"mood"`
	FileLocation        string               `json:"fileLocation"`
	Encoding            string               `json:"encoding"`
}

func (track *Track) enrichFromAdditionalTags() {
	for _, tag := range track.AdditionalTags {
		switch val := tag.(type) {
		case *id3.UserDefinedFrame:
			if track.ISRC == "" && val.Key == "ISRC" {
				track.ISRC = val.Data
			} else if track.Label == "" && val.Key == "LABEL" {
				track.Label = val.Data
			}
		default:
			log.LogWarning.Printf("Frame not handled: %s", val.Tag())
		}
	}
}

func NewTrack(tags []id3.BaseTag) Track {
	track := Track{
		AdditionalTags: make([]id3.BaseTag, 0),
	}
	artist := Artist{}
	for _, tag := range tags {
		switch val := tag.(type) {
		case *id3.CommentsFrame:
			track.Comment = val.Data
		case *id3.OWNEFrame:
			track.PurchaseInformation = NewPurchaseInformation(val)
		case *id3.LyricsFrame:
			track.Lyrics = NewLyrics(val.Data, val.Language, val.Description)
		case *id3.SYLTFrame:
			track.SynchronizedLyrics = NewSynchronizedLyrics(val)
		case *id3.TextSliceFrame:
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
			case "TOWN":
				track.Licensee = strings.Join(val.Data, "/")
			case "TMOO":
				track.Mood = strings.Join(val.Data, "/")
			case "TSSE":
				track.Encoding = strings.Join(val.Data, "/")
			case "TPOS":
				track.AlbumSet = NewAlbumSet(val)
			case "TLEN":
				len, err := strconv.Atoi(strings.Join(val.Data, "/"))
				if err != nil {
					log.LogError.Print(err)
					len = 0
				}
				track.Length = len
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.APICFrame:
			track.AlbumCover.Data = val.PictureData
			track.AlbumCover.MimeType = val.MimeType
			track.AlbumCover.Description = val.Description
		case *id3.PlayCounterFrame:
			track.PlayCounter = val.Data
		case *id3.NumberFrame:
			switch val.Tag() {
			case "TYER":
				track.Year = val.Data
			default:
				track.AdditionalTags = append(track.AdditionalTags, val)
			}
		case *id3.UserDefinedFrame:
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
