package domain

import (
	id3 "github.com/nesdivad/mp3_parser/pkg/id3"
	"time"
)

type PurchaseInformation struct {
	Price          string     `json:"price"`
	Currency       string     `json:"currency"`
	DateOfPurchase *time.Time `json:"dateOfPurchase"`
	Seller         string     `json:"seller"`
	Owner          string     `json:"owner"`
}

func NewPurchaseInformation(frame *id3.OWNEFrame) *PurchaseInformation {
	return &PurchaseInformation{
		Price:          frame.PurchaseInformation.PricePaid,
		Currency:       frame.PurchaseInformation.Currency,
		DateOfPurchase: frame.DateOfPurchase,
		Seller:         frame.Seller,
		Owner:          "",
	}
}
