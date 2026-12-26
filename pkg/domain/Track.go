// Package domain contains structs for representing musical data
package domain

import (
	"fmt"
	"strconv"
	"strings"

	id3 "github.com/nesdivad/mp3_parser/pkg/id3"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

type Track struct {
	ISRC                string               `json:"isrc"`
	Title               string               `json:"title"`
	Artist              Artist               `json:"artist"`
	Album               Album                `json:"album"`
	AlbumCover          AlbumCover           `json:"albumCover"`
	AlbumSet            AlbumSet             `json:"albumSet"`
	Comment             string               `json:"comment"`
	Lyrics              Lyrics               `json:"lyrics"`
	SynchronizedLyrics  *SynchronizedLyrics  `json:"synchronizedLyrics"`
	PlayCounter         int                  `json:"playCounter"`
	Year                int                  `json:"year"`
	TrackPosition       int                  `json:"trackPosition"`
	TrackTotal          int                  `json:"trackTotal"`
	BeatsPerMinute      int                  `json:"bpm"`
	Genre               string               `json:"genre"`
	Date                string               `json:"date"`
	Label               string               `json:"label"`
	PurchaseInformation *PurchaseInformation `json:"purchaseInformation"`
	Mood                string               `json:"mood"`
	AudioProperties     AudioProperties      `json:"audioProperties"`
}

func NewTrack(tags []id3.BaseTag) Track {
	track := Track{PurchaseInformation: &PurchaseInformation{}}
	artist := Artist{}
	for _, tag := range tags {
		switch val := tag.(type) {
		case *id3.CommentsFrame:
			track.Comment = val.Data
		case *id3.OWNEFrame:
			track.PurchaseInformation.Currency = val.PurchaseInformation.Currency
			track.PurchaseInformation.Price = val.PurchaseInformation.PricePaid
			track.PurchaseInformation.DateOfPurchase = val.DateOfPurchase
			track.PurchaseInformation.Seller = val.Seller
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
				track.Album.Artist.LeadPerformer = strings.Join(val.Data, "/")
			case "TCON":
				track.Genre = strings.Join(val.Data, "/")
			case "TRCK":
				position, total, _ := strings.Cut(strings.Join(val.Data, "/"), "/")
				track.TrackPosition, _ = strconv.Atoi(strings.Trim(position, " \t\r\n\x00"))
				track.TrackTotal, _ = strconv.Atoi(strings.Trim(total, " \t\r\n\x00"))
			case "TDAT":
				track.Date = strings.Join(val.Data, "/")
			case "TOWN":
				track.PurchaseInformation.Owner = strings.Join(val.Data, "/")
			case "TMOO":
				track.Mood = strings.Join(val.Data, "/")
			case "TSSE":
				track.AudioProperties.Encoding = strings.Join(val.Data, "/")
			case "TPOS":
				track.AlbumSet = NewAlbumSet(val)
			case "TLEN":
				len, err := strconv.Atoi(strings.Join(val.Data, "/"))
				if err != nil {
					mp3log.LogError.Print(err)
					len = 0
				}
				track.AudioProperties.Length = len
			default:
				mp3log.LogWarning.Printf("%q: frame not handled", val.Type)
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
				mp3log.LogWarning.Printf("%q: frame not handled", val.Type)
			}
		case *id3.UserDefinedFrame:
			switch val.Key {
			case "ISRC":
				// TSRC takes precedence over TXXX:ISRC
				if track.ISRC == "" {
					track.ISRC = val.Data
				}
			case "LABEL":
				track.Label = val.Data
			default:
				mp3log.LogWarning.Printf("%q: frame not handled", val.Type)
			}

		default:
			mp3log.LogWarning.Printf("%q: frame not handled", tag.Tag())
		}
	}

	track.Artist = artist
	track.Album.Artist = artist

	return track
}

func (track Track) String() string {
	var sb strings.Builder

	add := func(name string, value any) {
		text := fmt.Sprint(value)
		if text == "" || text == "0" {
			return // hopp over tomme felter
		}
		fmt.Fprintf(&sb, "%-13s %s\n", name+":", text)
	}

	add("Title", track.Title)
	add("Artist", track.Artist)
	add("Album", track.Album)
	add("Album set", track.AlbumSet)
	add("Album cover mimeType", track.AlbumCover.MimeType)
	add("Album cover datalength", len(track.AlbumCover.Data))
	if track.TrackPosition != 0 {
		add("Track", fmt.Sprintf("%d/%d", track.TrackPosition, track.TrackTotal))
	}
	add("Year", track.Year)
	add("Date", track.Date)
	add("Genre", track.Genre)
	add("Mood", track.Mood)
	add("BPM", track.BeatsPerMinute)
	add("Label", track.Label)
	add("ISRC", track.ISRC)
	add("AudioProperties", track.AudioProperties)
	add("Play count", track.PlayCounter)
	add("Comment", track.Comment)
	if track.PurchaseInformation != nil {
		add("Purchase", fmt.Sprintf("%+v", *track.PurchaseInformation))
	}

	result := sb.String()
	return result
}
