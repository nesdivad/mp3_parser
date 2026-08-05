package id3

import "time"

type OWNEFrame struct {
	Type                string             `json:"type"`
	PurchaseInformation OWNEFramePricePaid `json:"purchaseInfo"`
	DateOfPurchase      *time.Time         `json:"dateOfPurchase"`
	Seller              string             `json:"seller"`
}

type OWNEFramePricePaid struct {
	Currency  string `json:"currency"`
	PricePaid string `json:"pricePaid"`
}

func (o OWNEFrame) Tag() string {
	return o.Type
}

func NewOWNEFrame(header ID3Header, frame TagFrame, data []byte) BaseTag {
	if len(data) < 1 {
		return &OWNEFrame{Type: frame.FrameID}
	}

	decoder := getDecoder(header)

	pos := 0
	encoding := data[pos]
	pos++

	pricePaid, n, err := decoder.DecodeString(data[pos:], encoding)
	if err != nil {
		return &OWNEFrame{Type: frame.FrameID}
	}

	// add n bytes
	pos += n
	if pos+8 >= len(data) {
		return &OWNEFrame{Type: frame.FrameID}
	}

	dateOfPurchase := string(data[pos : pos+8])
	parsedDate, err := time.Parse("20060102", dateOfPurchase)
	if err != nil {
		panic(err)
	}
	pos += 8

	seller := ""
	if pos < len(data) {
		seller, _, err = decoder.DecodeString(data[pos:], encoding)
		if err != nil {
			return &OWNEFrame{Type: frame.FrameID}
		}
	}

	if len(pricePaid) < 3 {
		return &OWNEFrame{Type: frame.FrameID}
	}

	currency := pricePaid[:3]
	price := pricePaid[3:]

	return &OWNEFrame{
		Type:           frame.FrameID,
		Seller:         seller,
		DateOfPurchase: &parsedDate,
		PurchaseInformation: OWNEFramePricePaid{
			Currency:  currency,
			PricePaid: price,
		},
	}
}
