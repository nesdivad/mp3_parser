package id3

import (
	"testing"
	"time"
)

func TestNewOWNEFrame(t *testing.T) {
	// encoding byte: 0 = ISO-8859-1
	// price: EUR19.99
	// date: 20260805
	// seller: Test Store
	data := []byte{
		0x00,
		'E', 'U', 'R', '1', '9', '.', '9', '9',
		0x00, // string terminator if decoder expects it
		'2', '0', '2', '6', '0', '8', '0', '5',
		'T', 'e', 's', 't', ' ', 'S', 't', 'o', 'r', 'e',
	}

	header := ID3Header{
		Version: V4,
	}

	frame := TagFrame{
		FrameID: "OWNE",
		Size:    uint32(len(data)),
	}

	tag := NewOWNEFrame(header, frame, data)

	owne, ok := tag.(*OWNEFrame)
	if !ok {
		t.Fatalf("expected *OWNEFrame, got %T", tag)
	}

	if owne.Type != "OWNE" {
		t.Errorf("expected type OWNE, got %s", owne.Type)
	}

	if owne.PurchaseInformation.Currency != "EUR" {
		t.Errorf("expected currency EUR, got %s", owne.PurchaseInformation.Currency)
	}

	if owne.PurchaseInformation.PricePaid != "19.99" {
		t.Errorf("expected price 19.99, got %s", owne.PurchaseInformation.PricePaid)
	}

	expectedDate := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	if !owne.DateOfPurchase.Equal(expectedDate) {
		t.Errorf("expected date %v, got %v", expectedDate, owne.DateOfPurchase)
	}

	if owne.Seller != "Test Store" {
		t.Errorf("expected seller Test Store, got %s", owne.Seller)
	}
}
