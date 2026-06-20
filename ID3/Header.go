// Package id3 contains modules for ID3 spec. in MP3-files
package id3

import (
	"fmt"
	v3 "mp3id3/ID3/v3"
)

type ID3Header struct {
	Identifier string
	Version ID3Version
	Flags v3.ID3Flags
	Size uint32
}

func (header *ID3Header) String() string {
	return fmt.Sprintf("Identifier=%s,Version=%d,Flags=%s,Size=%d", header.Identifier, header.Version, header.Flags.String(), header.Size)
}

func ParseHeader(b []byte) (*ID3Header, error) {
	if headerLength := len(b); headerLength != 10 {
		return nil, fmt.Errorf("expected header length: 10, actual length: %d", headerLength)
	}
	
	bIdentifier := b[0:3]
	var identifier string
	if identifier = string(bIdentifier); identifier != "ID3" {
		return nil, fmt.Errorf("expected identifier: 'ID3', actual identifier: '%s'", identifier)
	}

	bMajorVersion := b[3]
	_ = b[4] // Minor version
	version := parseVersion(bMajorVersion)
	switch version {
	case Undefined:
		return nil, fmt.Errorf("version is not supported, expected version '%d' or '%d'", V3, V4)
	case V4:
		return nil, fmt.Errorf("version '%d' is not yet implemented", V4)
	}

	bFlags := b[5]
	flags := v3.ParseFlags(bFlags)

	bSize := b[6:10]
	size, err := ParseSize(bSize)
	if err != nil {
		return nil, err
	}

	return &ID3Header{
		Identifier: identifier,
		Version: version,
		Flags: flags,
		Size: size,
	}, nil
}

func ParseSize(b []byte) (uint32, error) {
	if length := len(b); length != 4 {
		return 0, fmt.Errorf("expected length '4', actual length '%d'", length)
	}

	b0, b1, b2, b3 := b[0], b[1], b[2], b[3]

	return uint32(b0 & 0x7F) << 21 | uint32(b1 & 0x7F) << 14 | uint32(b2 & 0x7F) << 7 | uint32(b3 & 0x7F), nil
}

