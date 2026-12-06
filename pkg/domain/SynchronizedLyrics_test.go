package domain

import (
	"testing"

	id3 "github.com/nesdivad/mp3_parser/pkg/id3"
)

func TestNewSynchronizedLyricsMapsSYLTTag(t *testing.T) {
	lyrics := NewSynchronizedLyrics(&id3.SYLTFrame{
		TimestampFormat: byte(Milliseconds),
		ContentType:     byte(Lyric),
		Language:        "eng",
		Description:     "verse",
		Lyrics: []id3.SYLTFragment{
			{Text: "Hello", Timestamp: 1000},
			{Text: "world", Timestamp: 2000},
		},
	})

	if lyrics.TimestampFormat != "milliseconds" || lyrics.ContentType != "lyric" {
		t.Errorf("unexpected mapped format: %#v", lyrics)
	}
	if lyrics.Language != "eng" || lyrics.Description != "verse" {
		t.Errorf("unexpected mapped metadata: %#v", lyrics)
	}
	if len(lyrics.Lyrics) != 2 {
		t.Fatalf("expected 2 lyrics, got %d", len(lyrics.Lyrics))
	}
	if lyrics.Lyrics[0] != (SynchronizedLyric{Text: "Hello", Timestamp: 1000}) {
		t.Errorf("unexpected first lyric: %#v", lyrics.Lyrics[0])
	}
}

func TestNewSynchronizedLyricsRejectsInvalidFormats(t *testing.T) {
	lyrics := NewSynchronizedLyrics(&id3.SYLTFrame{
		TimestampFormat: 0x03,
		ContentType:     byte(Lyric),
	})

	if lyrics != nil {
		t.Errorf("expected nil lyrics for invalid format, got %#v", lyrics)
	}
}
