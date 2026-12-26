package m4a

import (
	"encoding/binary"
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
	case "\xa9grp":
		t.Label = getUtf8String(content.Value)
	case "\xa9cmt":
		t.Comment = getUtf8String(content.Value)
	case "gnre":
	case "\xa9gen":
		t.Genre = getUtf8String(content.Value)
	case "\xa9day":
		date := getUtf8String(content.Value)
		t.Date = date
		releaseDate, err := time.Parse(time.RFC3339, date)
		if err == nil {
			t.Year = releaseDate.Year()
		}
	case "trkn":
		// TODO: parse binary
		break
	case "disk":
		// TODO: parse binary
		break
	case "tmpo":
		t.BeatsPerMinute = int(binary.BigEndian.Uint16(content.Value))
	case "\xa9lyr":
		t.Lyrics.Data = getUtf8String(content.Value)
	case "covr":
		// TODO: parse album cover
		break
	case "cprt":
		t.PurchaseInformation.Copyright = getUtf8String(content.Value)
	case "cpil":
		partOfCompilation := content.Value[0] != 0
		mp3log.LogInfo.Printf("part of compilation: %v", partOfCompilation)
	case "pgap":
		gaplessPlayback := len(content.Value) == 1 && content.Value[0] != 0
		mp3log.LogInfo.Printf("gapless playback: %v", gaplessPlayback)
	case "purd":
		dateOfPurchase, err := time.Parse(time.RFC3339, getUtf8String(content.Value))
		if err == nil {
			t.PurchaseInformation.DateOfPurchase = &dateOfPurchase
		}
	case "stik":
		// TODO: media type
		break
	case "ownr":
		t.PurchaseInformation.Owner = getUtf8String(content.Value)
	case "sfID":
		storefront := StorefrontID(binary.BigEndian.Uint32(content.Value))
		t.PurchaseInformation.Storefront = storefront.String()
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
