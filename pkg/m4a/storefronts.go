package m4a

import "fmt"

type StorefrontID int32

const (
	StorefrontUSA StorefrontID = 143441
	StorefrontFRA StorefrontID = 143442
	StorefrontDEU StorefrontID = 143443
	StorefrontGBR StorefrontID = 143444
	StorefrontAUT StorefrontID = 143445
	StorefrontBEL StorefrontID = 143446
	StorefrontFIN StorefrontID = 143447
	StorefrontGRC StorefrontID = 143448
	StorefrontIRL StorefrontID = 143449
	StorefrontITA StorefrontID = 143450
	StorefrontLUX StorefrontID = 143451
	StorefrontNLD StorefrontID = 143452
	StorefrontPRT StorefrontID = 143453
	StorefrontESP StorefrontID = 143454
	StorefrontCAN StorefrontID = 143455
	StorefrontSWE StorefrontID = 143456
	StorefrontNOR StorefrontID = 143457
	StorefrontDNK StorefrontID = 143458
	StorefrontCHE StorefrontID = 143459
	StorefrontAUS StorefrontID = 143460
	StorefrontNZL StorefrontID = 143461
	StorefrontJPN StorefrontID = 143462
)

var storefrontNames = map[StorefrontID]string{
	StorefrontUSA: "United States",
	StorefrontFRA: "France",
	StorefrontDEU: "Germany",
	StorefrontGBR: "United Kingdom",
	StorefrontAUT: "Austria",
	StorefrontBEL: "Belgium",
	StorefrontFIN: "Finland",
	StorefrontGRC: "Greece",
	StorefrontIRL: "Ireland",
	StorefrontITA: "Italy",
	StorefrontLUX: "Luxembourg",
	StorefrontNLD: "Netherlands",
	StorefrontPRT: "Portugal",
	StorefrontESP: "Spain",
	StorefrontCAN: "Canada",
	StorefrontSWE: "Sweden",
	StorefrontNOR: "Norway",
	StorefrontDNK: "Denmark",
	StorefrontCHE: "Switzerland",
	StorefrontAUS: "Australia",
	StorefrontNZL: "New Zealand",
	StorefrontJPN: "Japan",
}

func (s StorefrontID) String() string {
	name, ok := storefrontNames[s]
	if !ok {
		name = fmt.Sprintf("StorefrontID(%d)", int32(s))
	}

	return name
}
