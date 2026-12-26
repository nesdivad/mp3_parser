package m4a

import (
	"encoding/binary"
	"testing"
)

// atom wraps content in an atom header with a 32-bit size.
func atom(atomType string, content []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, uint32(8+len(content)))
	b = append(b, atomType...)
	b = append(b, content...)
	return b
}

// esdsContent is an 'esds' atom body as iTunes writes it (4-byte descriptor
// lengths): AAC-LC, 44100 Hz, stereo, 128 kbit/s.
func esdsContent() []byte {
	content := []byte{
		0x00, 0x00, 0x00, 0x00, // version + flags
		0x03, 0x80, 0x80, 0x80, 0x22, // ES_Descriptor, length 34
		0x00, 0x00, // ES_ID
		0x00,                         // flags
		0x04, 0x80, 0x80, 0x80, 0x14, // DecoderConfigDescriptor, length 20
		0x40,             // objectTypeIndication: MPEG-4 audio
		0x15,             // streamType 5 (audio), upStream 0, reserved 1
		0x00, 0x00, 0x00, // bufferSizeDB
		0x00, 0x01, 0xF4, 0x00, // maxBitrate 128000
		0x00, 0x01, 0xF4, 0x00, // avgBitrate 128000
		0x05, 0x80, 0x80, 0x80, 0x02, // DecoderSpecificInfo, length 2
		0x12, 0x10, // AudioSpecificConfig: AAC-LC, 44100 Hz, 2 channels
		0x06, 0x80, 0x80, 0x80, 0x01, // SLConfigDescriptor, length 1
		0x02,
	}
	return content
}

// sampleEntry builds an 'mp4a' sound sample description with the given
// version and child atoms: 2 channels, 16-bit, 44100 Hz.
func sampleEntry(version uint16, children ...[]byte) []byte {
	b := make([]byte, 36)
	copy(b[4:8], "mp4a")
	binary.BigEndian.PutUint16(b[14:16], 1) // data reference index
	binary.BigEndian.PutUint16(b[16:18], version)
	binary.BigEndian.PutUint16(b[24:26], 2)  // channels
	binary.BigEndian.PutUint16(b[26:28], 16) // sample size
	binary.BigEndian.PutUint32(b[32:36], 44100<<16)
	for _, child := range children {
		b = append(b, child...)
	}
	binary.BigEndian.PutUint32(b[0:4], uint32(len(b)))
	return b
}

func TestNewAudioSampleEntry_ParsesESDS(t *testing.T) {
	data := sampleEntry(0, atom("esds", esdsContent()))

	entry, err := NewAudioSampleEntry(uint32(len(data)), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if entry.ESDescriptor == nil {
		t.Fatal("expected ESDescriptor, got nil")
	}
	config := entry.ESDescriptor.DecoderConfig
	if config == nil {
		t.Fatal("expected DecoderConfig, got nil")
	}
	if config.ObjectTypeIndication != 0x40 {
		t.Errorf("expected objectTypeIndication 0x40, got 0x%02x", config.ObjectTypeIndication)
	}
	if config.MaxBitrate != 128000 {
		t.Errorf("expected maxBitrate 128000, got %d", config.MaxBitrate)
	}
	if config.AvgBitrate != 128000 {
		t.Errorf("expected avgBitrate 128000, got %d", config.AvgBitrate)
	}

	asc := config.AudioSpecificConfig
	if asc == nil {
		t.Fatal("expected AudioSpecificConfig, got nil")
	}
	if asc.AudioObjectType != 2 {
		t.Errorf("expected audio object type 2, got %d", asc.AudioObjectType)
	}
	if asc.SamplingFrequency != 44100 {
		t.Errorf("expected sampling frequency 44100, got %d", asc.SamplingFrequency)
	}
	if asc.ChannelConfiguration != 2 {
		t.Errorf("expected channel configuration 2, got %d", asc.ChannelConfiguration)
	}
}

func TestParseAudioSpecificConfig_AACLC(t *testing.T) {
	asc, err := parseAudioSpecificConfig([]byte{0x12, 0x10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if asc.AudioObjectType != 2 {
		t.Errorf("expected audio object type 2, got %d", asc.AudioObjectType)
	}
	if asc.SamplingFrequency != 44100 {
		t.Errorf("expected sampling frequency 44100, got %d", asc.SamplingFrequency)
	}
	if asc.ChannelConfiguration != 2 {
		t.Errorf("expected channel configuration 2, got %d", asc.ChannelConfiguration)
	}
}

func TestNewAudioSampleEntry_SkipsChildAtomsWhenVersionNotZero(t *testing.T) {
	data := sampleEntry(1, atom("esds", esdsContent()))

	entry, err := NewAudioSampleEntry(uint32(len(data)), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if entry.ESDescriptor != nil {
		t.Errorf("expected ESDescriptor to be nil for version 1, got %v", entry.ESDescriptor)
	}
	if entry.NumberOfChannels != 2 {
		t.Errorf("expected 2 channels, got %d", entry.NumberOfChannels)
	}
	if entry.SampleRate != 44100 {
		t.Errorf("expected sample rate 44100, got %d", entry.SampleRate)
	}
}

func TestNewAudioSampleEntry_SkipsUnknownChildAtoms(t *testing.T) {
	data := sampleEntry(0, atom("free", make([]byte, 8)), atom("esds", esdsContent()))

	entry, err := NewAudioSampleEntry(uint32(len(data)), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if entry.ESDescriptor == nil {
		t.Fatal("expected ESDescriptor after unknown atom, got nil")
	}
}

func TestNewAudioSampleEntry_DataShorterThanSizeReturnsError(t *testing.T) {
	data := sampleEntry(0, atom("esds", esdsContent()))

	_, err := NewAudioSampleEntry(uint32(len(data)), data[:len(data)-4])
	if err == nil {
		t.Fatal("expected error for truncated data, got nil")
	}
}

func TestNewAudioSampleEntry_SizeZeroESDSExtendsToEnd(t *testing.T) {
	esds := append([]byte{0x00, 0x00, 0x00, 0x00, 'e', 's', 'd', 's'}, esdsContent()...)
	data := sampleEntry(0, esds)

	entry, err := NewAudioSampleEntry(uint32(len(data)), data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if entry.ESDescriptor == nil {
		t.Fatal("expected ESDescriptor from size-zero esds, got nil")
	}
	if config := entry.ESDescriptor.DecoderConfig; config == nil || config.AvgBitrate != 128000 {
		t.Errorf("expected DecoderConfig with avgBitrate 128000, got %v", config)
	}
}
