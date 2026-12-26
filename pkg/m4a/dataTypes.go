// Package m4a contains functionality for parsing m4a-files and its metadata
package m4a

type WellKnownType int

const (
	Reserved        WellKnownType = 0
	Utf8            WellKnownType = 1
	Utf16           WellKnownType = 2
	Utf8Sort        WellKnownType = 4
	Utf16Sort       WellKnownType = 5
	Jpeg            WellKnownType = 13
	Png             WellKnownType = 14
	SignedIntBE     WellKnownType = 21
	UnsignedIntBE   WellKnownType = 22
	Bmp             WellKnownType = 27
	QuicktimeFormat WellKnownType = 28
)

func (t WellKnownType) String() string {
	switch t {
	case Reserved:
		return "Reserved"
	case Utf8:
		return "UTF-8"
	case Utf16:
		return "UTF-16"
	case Utf8Sort:
		return "UTF-8 sort"
	case Utf16Sort:
		return "UTF-16 sort"
	case Jpeg:
		return "JPEG"
	case Png:
		return "PNG"
	case SignedIntBE:
		return "BE Signed Integer"
	case UnsignedIntBE:
		return "BE Unsigned Integer"
	case Bmp:
		return "BMP"
	case QuicktimeFormat:
		return "QuickTime Metadata atom"
	default:
		return ""
	}
}
