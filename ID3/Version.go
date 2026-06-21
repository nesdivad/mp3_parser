package id3

type ID3Version int

const (
	V3        ID3Version = 3
	V4        ID3Version = 4
	Undefined ID3Version = -1
)

func parseVersion(b byte) ID3Version {
	if version := int(b); version == 3 {
		return V3
	} else if version == 4 {
		return V4
	}

	return Undefined
}
