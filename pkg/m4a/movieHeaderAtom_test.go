package m4a

import (
	"encoding/binary"
	"testing"
)

func TestNewMovieHeaderAtom_Version0(t *testing.T) {
	data := []byte{0x00, 0x00, 0x00, 0x00}        // version 0 + flags
	data = binary.BigEndian.AppendUint32(data, 1) // creation time
	data = binary.BigEndian.AppendUint32(data, 2) // modification time
	data = binary.BigEndian.AppendUint32(data, 44100)
	data = binary.BigEndian.AppendUint32(data, 7960050) // 180.5 s at 44100 Hz

	mvhd, err := NewMovieHeaderAtom(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mvhd.TimeScale != 44100 {
		t.Errorf("expected timescale 44100, got %d", mvhd.TimeScale)
	}
	if mvhd.Duration != 7960050 {
		t.Errorf("expected duration 7960050, got %d", mvhd.Duration)
	}
	if ms := mvhd.DurationMilliseconds(); ms != 180500 {
		t.Errorf("expected 180500 ms, got %d", ms)
	}
}

func TestNewMovieHeaderAtom_Version1(t *testing.T) {
	data := []byte{0x01, 0x00, 0x00, 0x00}        // version 1 + flags
	data = binary.BigEndian.AppendUint64(data, 1) // creation time
	data = binary.BigEndian.AppendUint64(data, 2) // modification time
	data = binary.BigEndian.AppendUint32(data, 44100)
	data = binary.BigEndian.AppendUint64(data, 4410000000) // does not fit in 32 bits

	mvhd, err := NewMovieHeaderAtom(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mvhd.TimeScale != 44100 {
		t.Errorf("expected timescale 44100, got %d", mvhd.TimeScale)
	}
	if mvhd.Duration != 4410000000 {
		t.Errorf("expected duration 4410000000, got %d", mvhd.Duration)
	}
	if ms := mvhd.DurationMilliseconds(); ms != 100000000 {
		t.Errorf("expected 100000000 ms, got %d", ms)
	}
}

func TestNewMovieHeaderAtom_TruncatedDataReturnsError(t *testing.T) {
	data := []byte{0x00, 0x00, 0x00, 0x00}        // version 0 + flags
	data = binary.BigEndian.AppendUint32(data, 1) // creation time
	data = binary.BigEndian.AppendUint32(data, 2) // modification time, timescale and duration missing

	if _, err := NewMovieHeaderAtom(data); err == nil {
		t.Fatal("expected error for truncated data, got nil")
	}
}
