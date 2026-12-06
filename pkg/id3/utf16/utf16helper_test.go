package utf16

import "testing"

func TestDecodeUTF16(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		encoding byte
		want     string
		wantErr  bool
	}{
		{
			name:     "little endian with BOM",
			data:     []byte{0xFF, 0xFE, 'H', 0x00, 0xE5, 0x00},
			encoding: 0x01,
			want:     "Hå",
		},
		{
			name:     "big endian with BOM",
			data:     []byte{0xFE, 0xFF, 0x00, 'H', 0x00, 0xE5},
			encoding: 0x01,
			want:     "Hå",
		},
		{
			name:     "big endian without BOM",
			data:     []byte{0x00, 'H', 0x00, 0xE5},
			encoding: 0x02,
			want:     "Hå",
		},
		{
			name:     "unsupported encoding",
			data:     []byte{'H', 0x00},
			encoding: 0x00,
			want:     "",
			wantErr:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := DecodeUTF16(test.data, test.encoding)
			if test.wantErr {
				if err == nil {
					t.Fatal("DecodeUTF16() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeUTF16() error = %v", err)
			}
			if got != test.want {
				t.Errorf("DecodeUTF16() = %q, want %q", got, test.want)
			}
		})
	}
}
