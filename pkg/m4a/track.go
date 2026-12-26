package m4a

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nesdivad/mp3_parser/pkg/domain"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

func addAtomToTrack(parent string, header atomHeader, content atomContent, t *domain.Track) error {
	switch parent {
	case "\xa9nam":
		t.Title = getUtf8String(content.Value)
	case "\xa9ART":
		t.Artist.LeadPerformer = getUtf8String(content.Value)
	case "aART":
		t.Album.Artist.LeadPerformer = getUtf8String(content.Value)
	case "\xa9alb":
		t.Album.Name = getUtf8String(content.Value)
	case "\xa9cmt":
		t.Comment = getUtf8String(content.Value)
	case "\xa9gen":
		t.Genre = getUtf8String(content.Value)
	case "\xa9day":
		date := getUtf8String(content.Value)
		t.Date = date
		if len(date) >= 4 {
			if year, err := strconv.Atoi(date[:4]); err == nil {
				t.Year = year
			}
		}
	case "trkn":
		if len(content.Value) < 6 {
			break
		}
		t.TrackPosition = int(binary.BigEndian.Uint16(content.Value[2:4]))
		t.TrackTotal = int(binary.BigEndian.Uint16(content.Value[4:6]))
	case "disk":
		if len(content.Value) < 6 {
			break
		}

		t.AlbumSet.Position = int(binary.BigEndian.Uint16(content.Value[2:4]))
		t.AlbumSet.Total = int(binary.BigEndian.Uint16(content.Value[4:6]))
	case "tmpo":
		if len(content.Value) < 2 {
			break
		}
		t.BeatsPerMinute = int(binary.BigEndian.Uint16(content.Value))
	case "\xa9lyr":
		t.Lyrics.Data = getUtf8String(content.Value)
	case "covr":
		if len(t.AlbumCover.Data) > 0 {
			break
		}
		cover, err := getAlbumCover(content)
		if err != nil {
			// A broken cover should not make the whole track fail.
			mp3log.LogWarning.Printf("skipping album cover: %v", err)
			break
		}
		t.AlbumCover = cover
	case "cprt":
		t.PurchaseInformation.Copyright = getUtf8String(content.Value)
	case "cpil":
		partOfCompilation := len(content.Value) == 1 && content.Value[0] != 0
		mp3log.LogInfo.Printf("part of compilation: %v", partOfCompilation)
	case "pgap":
		gaplessPlayback := len(content.Value) == 1 && content.Value[0] != 0
		mp3log.LogInfo.Printf("gapless playback: %v", gaplessPlayback)
	case "purd":
		purchased, err := time.Parse("2006-01-02 15:04:05", string(content.Value))
		if err == nil {
			t.PurchaseInformation.DateOfPurchase = &purchased
		}
	case "stik":
		// TODO: media type
		break
	case "ownr":
		t.PurchaseInformation.Owner = getUtf8String(content.Value)
	case "sfID":
		if len(content.Value) < 4 {
			break
		}
		storefront := StorefrontID(binary.BigEndian.Uint32(content.Value))
		t.PurchaseInformation.Storefront = storefront.String()
	case "xid ":
		if _, isrc, found := strings.Cut(string(content.Value), ":isrc:"); found {
			t.ISRC = isrc
		}
	default:
		mp3log.LogWarning.Printf("unhandled parent %q, type %q: %d bytes", parent, header.Type, len(content.Value))
	}

	return nil
}

func addAudioPropertiesToTrack(stsd SampleDescriptionAtom, t *domain.Track) {
	t.AudioProperties.DataFormat = stsd.AudioSampleEntry.DataFormat
	t.AudioProperties.NumberOfChannels = stsd.AudioSampleEntry.NumberOfChannels
	t.AudioProperties.SampleRate = stsd.AudioSampleEntry.SampleRate
	t.AudioProperties.SampleSize = stsd.AudioSampleEntry.SampleSize

	esds := stsd.AudioSampleEntry.ESDescriptor
	if esds == nil || esds.DecoderConfig == nil {
		return
	}

	t.AudioProperties.Bitrate = esds.DecoderConfig.AvgBitrate
	t.AudioProperties.MaxBitrate = esds.DecoderConfig.MaxBitrate
	if esds.DecoderConfig.AudioSpecificConfig != nil {
		t.AudioProperties.Codec = esds.DecoderConfig.AudioSpecificConfig.ObjectTypeName()
	}
}

func getUtf8String(data []byte) string {
	return strings.Trim(string(data), " ")
}

func getAlbumCover(content atomContent) (domain.AlbumCover, error) {
	var mimeType string
	switch content.DataType {
	case Jpeg:
		mimeType = "image/jpeg"
	case Bmp:
		mimeType = "image/bmp"
	case Png:
		mimeType = "image/png"
	default:
		return domain.AlbumCover{}, fmt.Errorf("illegal header type: %q", content.DataType)
	}

	return domain.AlbumCover{
		MimeType:    mimeType,
		Description: "",
		Data:        content.Value,
	}, nil
}
