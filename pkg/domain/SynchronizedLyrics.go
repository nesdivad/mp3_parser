package domain

import (
	"fmt"
	id3 "github.com/nesdivad/mp3_parser/pkg/id3"
)

type LyricsContentType int

func (l LyricsContentType) Valid() bool {
	return l >= Other && l <= Trivia
}

func (l LyricsContentType) String() string {
	if !l.Valid() {
		return ""
	}

	switch l {
	case Other:
		return "other"
	case Lyric:
		return "lyric"
	case TextTranscription:
		return "textTranscription"
	case MovementOrPart:
		return "movementOrPart"
	case Event:
		return "event"
	case Chord:
		return "chord"
	case Trivia:
		return "trivia"
	default:
		return fmt.Sprintf("Unknown(%d)", l)
	}
}

type TimestampFormat int

func (t TimestampFormat) Valid() bool {
	return t >= MpegFrames && t <= Milliseconds
}

func (t TimestampFormat) String() string {
	if !t.Valid() {
		return ""
	}

	switch t {
	case MpegFrames:
		return "mpegFrames"
	case Milliseconds:
		return "milliseconds"
	default:
		return fmt.Sprintf("Unknown(%d)", t)
	}
}

const (
	Other             LyricsContentType = 0x00
	Lyric             LyricsContentType = 0x01
	TextTranscription LyricsContentType = 0x02
	MovementOrPart    LyricsContentType = 0x03 // ??
	Event             LyricsContentType = 0x04
	Chord             LyricsContentType = 0x05
	Trivia            LyricsContentType = 0x06

	MpegFrames   TimestampFormat = 0x01
	Milliseconds TimestampFormat = 0x02
)

type SynchronizedLyric struct {
	Timestamp uint32 `json:"timestamp"`
	Text      string `json:"text"`
}

type SynchronizedLyrics struct {
	TimestampFormat string              `json:"timestampFormat"`
	ContentType     string              `json:"contentType"`
	Language        string              `json:"language"`
	Description     string              `json:"description"`
	Lyrics          []SynchronizedLyric `json:"lyrics"`
}

func NewSynchronizedLyrics(tag *id3.SYLTFrame) *SynchronizedLyrics {
	timestampFormat := TimestampFormat(tag.TimestampFormat)
	contentType := LyricsContentType(tag.ContentType)

	if !timestampFormat.Valid() || !contentType.Valid() {
		return nil
	}

	lyrics := make([]SynchronizedLyric, 0)
	for _, l := range tag.Lyrics {
		lyrics = append(lyrics, SynchronizedLyric{Text: l.Text, Timestamp: l.Timestamp})
	}

	return &SynchronizedLyrics{
		TimestampFormat: timestampFormat.String(),
		ContentType:     contentType.String(),
		Language:        tag.Language,
		Description:     tag.Description,
		Lyrics:          lyrics,
	}
}
