package domain

import (
	"time"
)

type PurchaseInformation struct {
	Price          string     `json:"price"`
	Currency       string     `json:"currency"`
	DateOfPurchase *time.Time `json:"dateOfPurchase"`
	Seller         string     `json:"seller"`
	Owner          string     `json:"owner"`
	Storefront     string     `json:"storefront"`
	Copyright      string     `json:"copyright"`
}
