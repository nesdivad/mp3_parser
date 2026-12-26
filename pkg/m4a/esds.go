package m4a

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Descriptor tags from ISO/IEC 14496-1.
const (
	esDescriptorTag          = 0x03
	decoderConfigTag         = 0x04
	decoderSpecificInfoTag   = 0x05
	esFlagStreamDependence   = 0x80
	esFlagURL                = 0x40
	esFlagOCRStream          = 0x20
	samplingFrequencyEscaped = 0x0F
	audioObjectTypeEscaped   = 31
)

// samplingFrequencies maps samplingFrequencyIndex to Hz (ISO/IEC 14496-3).
var samplingFrequencies = []uint32{
	96000, 88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350,
}

var errNotEnoughBits = errors.New("not enough bits")

type ESDescriptor struct {
	// ESID identifies the elementary stream within the file; usually 0 in m4a.
	ESID uint16
	// DecoderConfig describes the codec and bitrates, nil if the descriptor is missing.
	DecoderConfig *DecoderConfig
}

type DecoderConfig struct {
	// ObjectTypeIndication is the codec family, e.g. 0x40 for MPEG-4 audio (AAC)
	// and 0x6B for MPEG-1 audio (mp3).
	ObjectTypeIndication uint8
	// StreamType is the kind of stream, 5 for audio.
	StreamType uint8
	// BufferSizeDB is the size of the decoder buffer in bytes.
	BufferSizeDB uint32
	// MaxBitrate is the highest bitrate in bits per second over any one-second window.
	MaxBitrate uint32
	// AvgBitrate is the average bitrate in bits per second; 0 for variable bitrate.
	AvgBitrate uint32
	// AudioSpecificConfig holds the AAC settings, nil if the descriptor is missing.
	AudioSpecificConfig *AudioSpecificConfig
}

type AudioSpecificConfig struct {
	// AudioObjectType is the AAC profile, e.g. 2 for AAC-LC and 5 for HE-AAC.
	AudioObjectType uint8
	// SamplingFrequency is the sample rate in Hz. For HE-AAC this is the core
	// rate, half of the rate the decoder outputs.
	SamplingFrequency uint32
	// ChannelConfiguration is the channel layout, e.g. 1 for mono and 2 for stereo;
	// 0 means the layout is defined elsewhere in the stream.
	ChannelConfiguration uint8
}

func (d ESDescriptor) String() string {
	return fmt.Sprintf("ES_ID=%d, DecoderConfig={%v}", d.ESID, d.DecoderConfig)
}

func (d DecoderConfig) String() string {
	return fmt.Sprintf("ObjectTypeIndication=0x%02x, StreamType=%d, BufferSizeDB=%d, MaxBitrate=%d, AvgBitrate=%d, AudioSpecificConfig={%v}",
		d.ObjectTypeIndication, d.StreamType, d.BufferSizeDB, d.MaxBitrate, d.AvgBitrate, d.AudioSpecificConfig)
}

func (c AudioSpecificConfig) String() string {
	return fmt.Sprintf("AudioObjectType=%d (%s), SamplingFrequency=%d, ChannelConfiguration=%d",
		c.AudioObjectType, c.ObjectTypeName(), c.SamplingFrequency, c.ChannelConfiguration)
}

// ObjectTypeName returns a readable name for the MPEG-4 audio object type.
func (c AudioSpecificConfig) ObjectTypeName() string {
	switch c.AudioObjectType {
	case 1:
		return "AAC Main"
	case 2:
		return "AAC-LC"
	case 3:
		return "AAC SSR"
	case 4:
		return "AAC LTP"
	case 5:
		return "HE-AAC"
	case 29:
		return "HE-AACv2"
	default:
		name := fmt.Sprintf("Audio object type %d", c.AudioObjectType)
		return name
	}
}

// parseESDS parses the content of an 'esds' atom (version/flags followed by an ES_Descriptor).
func parseESDS(data []byte) (*ESDescriptor, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("esds: invalid length: %d", len(data))
	}

	body, found, err := findDescriptor(data[4:], esDescriptorTag)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("esds: missing ES_Descriptor")
	}

	return parseESDescriptor(body)
}

func parseESDescriptor(b []byte) (*ESDescriptor, error) {
	if len(b) < 3 {
		return nil, fmt.Errorf("ES_Descriptor: invalid length: %d", len(b))
	}

	descriptor := &ESDescriptor{ESID: binary.BigEndian.Uint16(b[0:2])}
	flags := b[2]
	offset := 3

	if flags&esFlagStreamDependence != 0 {
		offset += 2 // dependsOn_ES_ID
	}
	if flags&esFlagURL != 0 {
		if offset >= len(b) {
			return nil, errors.New("ES_Descriptor: missing URL length")
		}
		offset += 1 + int(b[offset]) // URLlength + URLstring
	}
	if flags&esFlagOCRStream != 0 {
		offset += 2 // OCR_ES_Id
	}
	if offset > len(b) {
		return nil, fmt.Errorf("ES_Descriptor: optional fields exceed length %d", len(b))
	}

	body, found, err := findDescriptor(b[offset:], decoderConfigTag)
	if err != nil {
		return nil, err
	}
	if found {
		if descriptor.DecoderConfig, err = parseDecoderConfig(body); err != nil {
			return nil, err
		}
	}

	return descriptor, nil
}

func parseDecoderConfig(b []byte) (*DecoderConfig, error) {
	if len(b) < 13 {
		return nil, fmt.Errorf("DecoderConfigDescriptor: invalid length: %d", len(b))
	}

	config := &DecoderConfig{
		ObjectTypeIndication: b[0],
		StreamType:           b[1] >> 2,
		BufferSizeDB:         uint32(b[2])<<16 | uint32(b[3])<<8 | uint32(b[4]),
		MaxBitrate:           binary.BigEndian.Uint32(b[5:9]),
		AvgBitrate:           binary.BigEndian.Uint32(b[9:13]),
	}

	body, found, err := findDescriptor(b[13:], decoderSpecificInfoTag)
	if err != nil {
		return nil, err
	}
	if found {
		if config.AudioSpecificConfig, err = parseAudioSpecificConfig(body); err != nil {
			return nil, err
		}
	}

	return config, nil
}

func parseAudioSpecificConfig(b []byte) (*AudioSpecificConfig, error) {
	r := bitReader{data: b}

	objectType, err := r.read(5)
	if err != nil {
		return nil, fmt.Errorf("AudioSpecificConfig: audioObjectType: %w", err)
	}
	if objectType == audioObjectTypeEscaped {
		ext, err := r.read(6)
		if err != nil {
			return nil, fmt.Errorf("AudioSpecificConfig: audioObjectTypeExt: %w", err)
		}
		objectType = 32 + ext
	}

	frequencyIndex, err := r.read(4)
	if err != nil {
		return nil, fmt.Errorf("AudioSpecificConfig: samplingFrequencyIndex: %w", err)
	}

	var frequency uint32
	switch {
	case frequencyIndex == samplingFrequencyEscaped:
		frequency, err = r.read(24)
		if err != nil {
			return nil, fmt.Errorf("AudioSpecificConfig: samplingFrequency: %w", err)
		}
	case int(frequencyIndex) < len(samplingFrequencies):
		frequency = samplingFrequencies[frequencyIndex]
	default:
		return nil, fmt.Errorf("AudioSpecificConfig: reserved samplingFrequencyIndex %d", frequencyIndex)
	}

	channels, err := r.read(4)
	if err != nil {
		return nil, fmt.Errorf("AudioSpecificConfig: channelConfiguration: %w", err)
	}

	config := &AudioSpecificConfig{
		AudioObjectType:      uint8(objectType),
		SamplingFrequency:    frequency,
		ChannelConfiguration: uint8(channels),
	}

	return config, nil
}

// findDescriptor returns the body of the first descriptor in b with the given tag.
func findDescriptor(b []byte, want uint8) (body []byte, found bool, err error) {
	for len(b) > 0 {
		tag, length, headerSize, err := readDescriptorHeader(b)
		if err != nil {
			return nil, false, err
		}

		end := headerSize + length
		if end > len(b) {
			return nil, false, fmt.Errorf("descriptor 0x%02x: length %d exceeds remaining %d bytes", tag, length, len(b)-headerSize)
		}

		if tag == want {
			return b[headerSize:end], true, nil
		}

		b = b[end:]
	}

	return nil, false, nil
}

// readDescriptorHeader reads a tag and its expandable length: up to 4 bytes,
// 7 bits each, where the high bit means another byte follows.
func readDescriptorHeader(b []byte) (tag uint8, length int, headerSize int, err error) {
	if len(b) < 2 {
		return 0, 0, 0, fmt.Errorf("descriptor header: invalid length: %d", len(b))
	}

	tag = b[0]
	for i := 1; i <= 4; i++ {
		if i >= len(b) {
			return 0, 0, 0, fmt.Errorf("descriptor 0x%02x: truncated length", tag)
		}

		length = length<<7 | int(b[i]&0x7F)
		if b[i]&0x80 == 0 {
			headerSize = i + 1
			return tag, length, headerSize, nil
		}
	}

	return 0, 0, 0, fmt.Errorf("descriptor 0x%02x: length uses more than 4 bytes", tag)
}

type bitReader struct {
	data []byte
	pos  int // in bits
}

func (r *bitReader) read(n int) (uint32, error) {
	if r.pos+n > len(r.data)*8 {
		return 0, errNotEnoughBits
	}

	var value uint32
	for range n {
		bit := r.data[r.pos/8] >> (7 - r.pos%8) & 1
		value = value<<1 | uint32(bit)
		r.pos++
	}

	return value, nil
}
