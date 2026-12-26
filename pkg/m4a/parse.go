package m4a

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nesdivad/mp3_parser/pkg/domain"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

// ErrNotM4A is returned by ParseFile when the path does not have an .m4a extension.
var ErrNotM4A = errors.New("the file is not an m4a file")

// ParseFile opens the m4a file at path and parses its metadata.
func ParseFile(path string) (domain.Track, error) {
	if !strings.HasSuffix(path, ".m4a") {
		return domain.Track{}, ErrNotM4A
	}

	file, err := os.Open(path)
	if err != nil {
		return domain.Track{}, err
	}
	defer file.Close()

	return Parse(file)
}

// Parse reads the atoms in r and maps their metadata to a Track.
func Parse(r io.ReadSeeker) (domain.Track, error) {
	track := domain.Track{PurchaseInformation: &domain.PurchaseInformation{}}
	if err := readAtoms(r, "", 0, &track, nil); err != nil {
		return domain.Track{}, err
	}

	return track, nil
}

// handler is the handler type ('soun', 'text', ...) of the enclosing 'trak',
// or nil outside a 'trak'.
func readAtoms(r io.ReadSeeker, parent string, depth int, track *domain.Track, handler *string) error {
	for {
		header, err := readAtomHeader(r)
		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		contentSize := int64(header.Size - header.HeaderSize)
		if header.Size == 0 {
			// Size 0 means the atom extends to the end of the file.
			if contentSize, err = remainingBytes(r); err != nil {
				return err
			}
		}
		if contentSize < 0 {
			return fmt.Errorf("invalid size %d for atom %q", header.Size, header.Type)
		}

		_, isContainer := containers[header.Type]

		if parent == "ilst" {
			isContainer = true
		}

		if !isContainer {
			switch header.Type {
			case "hdlr":
				content, err := readContent(r, contentSize)
				if err != nil {
					return err
				}
				// 'meta' also has an 'hdlr'; only the one in 'mdia' says what kind of track this is.
				if parent != "mdia" || handler == nil {
					break
				}
				if len(content) < 12 {
					return fmt.Errorf("hdlr has invalid number of bytes: %d", len(content))
				}
				*handler = string(content[8:12])
			case "stsd":
				content, err := readContent(r, contentSize)
				if err != nil {
					return err
				}
				if handler == nil || *handler != "soun" {
					mp3log.LogInfo.Print("skipping stsd outside an audio track")
					break
				}
				stsd, err := NewSampleDescriptionAtom(content)
				if err != nil {
					return err
				}
				mp3log.LogInfo.Print(stsd.String())
				addAudioPropertiesToTrack(stsd, track)
			case "mvhd":
				content, err := readContent(r, contentSize)
				if err != nil {
					return err
				}
				mvhd, err := NewMovieHeaderAtom(content)
				if err != nil {
					return err
				}
				mp3log.LogInfo.Print(mvhd.String())
				track.AudioProperties.Length = int(mvhd.DurationMilliseconds())
			case "data":
				content, err := readContent(r, contentSize)
				if err != nil {
					return err
				}
				data, err := parseData(content)
				if err != nil {
					return err
				}

				if err := addAtomToTrack(parent, header, data, track); err != nil {
					return err
				}
			default:
				if _, err = r.Seek(contentSize, io.SeekCurrent); err != nil {
					return err
				}
			}

			continue
		}

		bContent, err := readContent(r, contentSize)
		if err != nil {
			return err
		}

		if header.Type == "meta" {
			if len(bContent) < 4 {
				return fmt.Errorf("meta has invalid number of bytes: %d", len(bContent))
			}

			bContent = bContent[4:]
		}

		childHandler := handler
		if header.Type == "trak" {
			childHandler = new(string)
		}

		if err = readAtoms(bytes.NewReader(bContent), header.Type, depth+1, track, childHandler); err != nil {
			return err
		}
	}
}
