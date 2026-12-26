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
	if err := readAtoms(r, "", 0, &track); err != nil {
		return domain.Track{}, err
	}

	return track, nil
}

func readAtoms(r io.ReadSeeker, parent string, depth int, track *domain.Track) error {
	for {
		header, err := readAtomHeader(r)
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
				content, err := readContent(r, contentSize)
				if err != nil {
					return err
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

				addAtomToTrack(parent, header, data, track)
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

		if err = readAtoms(bytes.NewReader(bContent), header.Type, depth+1, track); err != nil {
			return err
		}
	}
}
