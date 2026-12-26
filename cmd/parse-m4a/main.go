package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/nesdivad/mp3_parser/pkg/domain"
	"github.com/nesdivad/mp3_parser/pkg/m4a"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

var pathFlag string
var track domain.Track = domain.Track{PurchaseInformation: &domain.PurchaseInformation{}}

var containers = map[string]bool{
	"moov": true,
	"trak": true,
	"mdia": true,
	"minf": true,
	"stbl": true,
	"udta": true,
	"meta": true,
	"ilst": true,
}

type AtomHeader struct {
	HeaderSize uint64
	Size       uint64
	Type       string
}

type AtomContent struct {
	DataType m4a.WellKnownType
	Locale   uint32
	Value    []byte
}

func (a AtomHeader) String() string {
	return fmt.Sprintf("Size: %d, Type: %s", a.Size, a.Type)
}

func main() {
	flag.StringVar(&pathFlag, "path", "", "path to .m4a-file")
	flag.Parse()

	if !strings.HasSuffix(pathFlag, ".m4a") {
		fmt.Fprintln(os.Stderr, "not .m4a file")
		os.Exit(1)
	}

	file, err := os.Open(pathFlag)

	if err != nil {
		fmt.Fprintln(os.Stderr, "unable to open file")
		os.Exit(1)
	}

	defer file.Close()

	err = readAtoms(file, "", 0)
	if err != nil {
		mp3log.LogError.Fatal(err)
	}

	fmt.Printf("track: %v\n", track)
}

func readAtoms(file io.ReadSeeker, parent string, depth int) error {
	for {
		header, err := readAtomHeader(file)
		if err == io.EOF {
			return nil
		}

		if header.Size == 0 {
			return nil
		}

		contentSize := int64(header.Size - header.HeaderSize)

		_, isContainer := containers[header.Type]
		mp3log.LogInfo.Printf("parent is %q, type is %q", parent, header.String())

		if parent == "ilst" {
			isContainer = true
		}

		if !isContainer {
			switch header.Type {
			case "stsd":
				content, err := readContent(file, contentSize)
				if err != nil {
					return err
				}
				stsd, err := m4a.NewSampleDescriptionAtom(content)
				if err != nil {
					return err
				}
				mp3log.LogInfo.Print(stsd.String())
				for _, a := range stsd.Table {
					mp3log.LogInfo.Print(a.String())
				}
			case "data":
				content, err := readContent(file, contentSize)
				if err != nil {
					return err
				}
				// parse data
				data, err := parseData(content)
				if err != nil {
					return err
				}

				addAtomToTrack(parent, header, data, &track)
			default:
				if _, err = file.Seek(contentSize, io.SeekCurrent); err != nil {
					return err
				}
			}

			continue
		}

		bContent, err := readContent(file, contentSize)
		if err != nil {
			return err
		}

		if header.Type == "meta" {
			if len(bContent) < 4 {
				return fmt.Errorf("meta has invalid number of bytes: %d", len(bContent))
			}

			bContent = bContent[4:]
		}

		if err = readAtoms(bytes.NewReader(bContent), header.Type, depth+1); err != nil {
			return err
		}
	}
}

func readAtomHeader(r io.ReadSeeker) (AtomHeader, error) {
	var buf [8]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return AtomHeader{}, err
	}

	header := AtomHeader{
		Type:       string(buf[4:8]),
		Size:       uint64(binary.BigEndian.Uint32(buf[0:4])),
		HeaderSize: 8,
	}

	if header.Size == 1 {
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return AtomHeader{}, fmt.Errorf("lese utvidet størrelse for %q: %w", header.Type, err)
		}
		header.Size = binary.BigEndian.Uint64(buf[:])
		header.HeaderSize = 16
	}

	if header.Size != 0 && header.Size < header.HeaderSize {
		return AtomHeader{}, fmt.Errorf("ugyldig størrelse %d for atom %q", header.Size, header.Type)
	}

	return header, nil
}

func parseData(data []byte) (AtomContent, error) {
	if len(data) < 8 {
		return AtomContent{}, fmt.Errorf("invalid data, length: %d", len(data))
	}

	atomContent := AtomContent{
		DataType: m4a.WellKnownType(binary.BigEndian.Uint32(data[:4])),
		Locale:   binary.BigEndian.Uint32(data[4:8]),
		Value:    data[8:],
	}

	return atomContent, nil
}

func addAtomToTrack(parent string, header AtomHeader, content AtomContent, t *domain.Track) error {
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
		storefront := m4a.StorefrontID(binary.BigEndian.Uint32(content.Value))
		t.PurchaseInformation.Storefront = storefront.String()
	default:
		mp3log.LogWarning.Printf("unhandled parent %q, type %q: %d bytes", parent, header.Type, len(content.Value))
	}

	return nil
}

func getUtf8String(data []byte) string {
	return strings.Trim(string(data), " ")
}

func readContent(r io.Reader, size int64) ([]byte, error) {
	content := make([]byte, size)
	if _, err := io.ReadFull(r, content); err != nil {
		return nil, err
	}

	return content, nil
}
