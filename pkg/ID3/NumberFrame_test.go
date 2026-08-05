package id3

import "testing"

func TestNewNumberFrameTrimsTrailingNUL(t *testing.T) {
	tag := NewNumberFrame(
		ID3Header{Version: V3},
		TagFrame{FrameID: "TYER"},
		[]byte{0x00, '2', '0', '1', '8', 0x00},
	)

	numberTag, ok := tag.(*NumberFrame)
	if !ok {
		t.Fatalf("expected NumberTag, got %T", tag)
	}
	if numberTag.Data != 2018 {
		t.Errorf("expected 2018, got %d", numberTag.Data)
	}
}
