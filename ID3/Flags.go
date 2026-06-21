package id3

import "fmt"

type ID3Flags struct {
	Unsynchronisation bool
	ExtendedHeader    bool
	Experimental      bool
}

func (flags ID3Flags) String() string {
	return fmt.Sprintf("Unsynchronisation=%t,ExtendedHeader=%t,Experimental=%t", flags.Unsynchronisation, flags.ExtendedHeader, flags.Experimental)
}

func ParseFlags(b byte) ID3Flags {
	return ID3Flags{
		Unsynchronisation: hasBit(b, 7),
		ExtendedHeader:    hasBit(b, 6),
		Experimental:      hasBit(b, 5),
	}
}

func hasBit(b byte, pos uint) bool {
	return (b & (1 << pos)) != 0
}
