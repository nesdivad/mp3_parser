package m4a

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestParse_SizeZeroMoovExtendsToEOF(t *testing.T) {
	mvhd := []byte{0x00, 0x00, 0x00, 0x00}            // version 0 + flags
	mvhd = binary.BigEndian.AppendUint32(mvhd, 0)     // creation time
	mvhd = binary.BigEndian.AppendUint32(mvhd, 0)     // modification time
	mvhd = binary.BigEndian.AppendUint32(mvhd, 44100) // timescale
	mvhd = binary.BigEndian.AppendUint32(mvhd, 441000)

	hdlr := append(make([]byte, 8), "soun"...) // version/flags + pre_defined + handler type

	stsd := []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01} // version/flags + 1 entry
	stsd = append(stsd, sampleEntry(0, atom("esds", esdsContent()))...)

	trak := atom("trak", atom("mdia", append(
		atom("hdlr", hdlr),
		atom("minf", atom("stbl", atom("stsd", stsd)))...,
	)))

	title := append(make([]byte, 8), "Title"...) // data type + locale
	binary.BigEndian.PutUint32(title[0:4], uint32(Utf8))
	meta := append(make([]byte, 4), atom("ilst", atom("\xa9nam", atom("data", title)))...)
	udta := atom("udta", atom("meta", meta))

	moovChildren := append(append(atom("mvhd", mvhd), trak...), udta...)
	moov := append([]byte{0x00, 0x00, 0x00, 0x00, 'm', 'o', 'o', 'v'}, moovChildren...)
	file := append(atom("ftyp", []byte("M4A \x00\x00\x00\x00")), moov...)

	track, err := Parse(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if track.Title != "Title" {
		t.Errorf("expected title %q, got %q", "Title", track.Title)
	}
	if track.AudioProperties.Length != 10000 {
		t.Errorf("expected length 10000 ms, got %d", track.AudioProperties.Length)
	}
	if track.AudioProperties.SampleRate != 44100 {
		t.Errorf("expected sample rate 44100, got %d", track.AudioProperties.SampleRate)
	}
	if track.AudioProperties.Codec != "AAC-LC" {
		t.Errorf("expected codec AAC-LC, got %q", track.AudioProperties.Codec)
	}
}
