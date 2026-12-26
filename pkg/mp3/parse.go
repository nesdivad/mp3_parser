// Package mp3 reads ID3v2 tags from mp3 files and maps them to domain types.
package mp3

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nesdivad/mp3_parser/pkg/domain"
	"github.com/nesdivad/mp3_parser/pkg/id3"
)

var (
	// ErrNotMP3 is returned by ParseFile when the path does not have an .mp3 extension.
	ErrNotMP3 = errors.New("the file is not an mp3 file")
	// ErrExtendedHeaderUnsupported is returned when the ID3 header has the extended header flag set.
	ErrExtendedHeaderUnsupported = errors.New("extended header is not yet implemented")
)

// ParseFile opens the mp3 file at path and parses its ID3v2 tags.
func ParseFile(path string) (domain.Track, error) {
	if !strings.HasSuffix(path, ".mp3") {
		return domain.Track{}, ErrNotMP3
	}

	file, err := os.Open(path)
	if err != nil {
		return domain.Track{}, err
	}
	defer file.Close()

	return Parse(file)
}

// Parse reads an ID3v2 tag from the start of r and maps it to a Track.
//
// AudioProperties.Length is the length of the audio in milliseconds. It is
// taken from the Xing/Info or VBRI header in the first MPEG frame, or
// estimated from the bitrate and the size of the audio (ID3 tags excluded).
// If no MPEG frame is found, the value of the TLEN frame is kept.
func Parse(r io.Reader) (domain.Track, error) {
	header, err := readHeader(r)
	if err != nil {
		return domain.Track{}, err
	}

	tags, err := readFrames(r, header)
	if err != nil {
		return domain.Track{}, err
	}

	track := domain.NewTrack(tags)

	length, err := readLength(r)
	if err != nil {
		return domain.Track{}, fmt.Errorf("read audio length: %w", err)
	}
	if length > 0 {
		track.AudioProperties.Length = length
	}

	return track, nil
}

func readHeader(r io.Reader) (id3.ID3Header, error) {
	bHeader := make([]byte, 10)
	if _, err := io.ReadFull(r, bHeader); err != nil {
		return id3.ID3Header{}, fmt.Errorf("read id3 header: %w", err)
	}

	header, err := id3.ParseHeader(bHeader)
	if err != nil {
		return id3.ID3Header{}, err
	}

	if header.Flags.ExtendedHeader {
		return id3.ID3Header{}, ErrExtendedHeaderUnsupported
	}

	return *header, nil
}

func readFrames(r io.Reader, header id3.ID3Header) ([]id3.BaseTag, error) {
	baseTags := make([]id3.BaseTag, 0)
	bTags := make([]byte, header.Size)
	if _, err := io.ReadFull(r, bTags); err != nil {
		return nil, fmt.Errorf("read id3 frames: %w", err)
	}

	end := len(bTags)

	for pos := 0; pos+10 <= end; {
		frame, err := id3.ParseTagFrame(bTags[pos:pos+10], header.Version)
		if err != nil {
			pos = findNextFrame(bTags, pos+1, end)
			continue
		}

		ctor, supported := id3.SupportedTags[frame.FrameID]

		contentStart := pos + 10
		contentEnd := contentStart + int(frame.Size)
		if contentEnd > end {
			pos = findNextFrame(bTags, pos+1, end)
			continue
		}

		if !supported {
			pos = contentEnd
			continue
		}

		content := bTags[contentStart:contentEnd]
		tag := ctor(header, frame, content)
		baseTags = append(baseTags, tag)
		pos = contentEnd
	}

	return baseTags, nil
}

func findNextFrame(file []byte, start, end int) int {
	end = min(end, len(file)-4)

	for i := start; i <= end; i++ {
		if _, ok := id3.SupportedTags[string(file[i:i+4])]; ok {
			return i
		}
	}
	return end
}
