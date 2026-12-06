package id3

import "testing"

func TestNewSYLTFrameParsesSynchronizedLyrics(t *testing.T) {
	tag := NewSYLTFrame(
		ID3Header{Version: V3},
		TagFrame{FrameID: "SYLT"},
		[]byte{
			0x00,
			'e', 'n', 'g',
			0x01,
			0x01,
			'v', 'e', 'r', 's', 'e', 0x00,
			'H', 'e', 'l', 'l', 'o', 0x00, 0x00, 0x00, 0x03, 0xE8,
			'w', 'o', 'r', 'l', 'd', 0x00, 0x00, 0x00, 0x07, 0xD0,
		},
	)

	sylt, ok := tag.(*SYLTFrame)
	if !ok {
		t.Fatalf("expected SYLTTag, got %T", tag)
	}

	if sylt.Type != "SYLT" || sylt.Language != "eng" || sylt.Description != "verse" {
		t.Errorf("unexpected tag metadata: %#v", sylt)
	}
	if sylt.TimestampFormat != 0x01 || sylt.ContentType != 0x01 {
		t.Errorf("unexpected format metadata: %#v", sylt)
	}
	if len(sylt.Lyrics) != 2 {
		t.Fatalf("expected 2 lyrics, got %d", len(sylt.Lyrics))
	}
	if sylt.Lyrics[0] != (SYLTFragment{Text: "Hello", Timestamp: 1000}) {
		t.Errorf("unexpected first lyric: %#v", sylt.Lyrics[0])
	}
	if sylt.Lyrics[1] != (SYLTFragment{Text: "world", Timestamp: 2000}) {
		t.Errorf("unexpected second lyric: %#v", sylt.Lyrics[1])
	}
}

func TestNewSYLTTagIgnoresLyricWithoutTimestamp(t *testing.T) {
	tag := NewSYLTFrame(
		ID3Header{Version: V3},
		TagFrame{FrameID: "SYLT"},
		[]byte{0x00, 'e', 'n', 'g', 0x01, 0x01, 0x00, 'H', 'e', 'l', 'l', 'o', 0x00},
	).(*SYLTFrame)

	if len(tag.Lyrics) != 0 {
		t.Errorf("expected lyric without timestamp to be ignored, got %#v", tag.Lyrics)
	}
}
