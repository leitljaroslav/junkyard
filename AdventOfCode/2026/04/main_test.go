package main

import "testing"

const exampleBarcodes = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

func TestMinInstructionCount(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "fully legible repeating barcode", input: "rgbrgbrgbr", want: 3},
		{name: "illegible first color", input: "?rv", want: 2},
		{name: "known colors conflict up to five instructions", input: "o??v???y", want: 5},
		{name: "known colors conflict up to four instructions", input: "??bg?v??", want: 4},
		{name: "single known color", input: "??b?????", want: 1},
		{name: "fully illegible barcode", input: "???", want: 1},
		{
			name:  "long barcode, e.g. rrovbrgogryybvro",
			input: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r",
			want:  16,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minInstructionCount(tt.input)
			if got != tt.want {
				t.Errorf("minInstructionCount() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCanPrint(t *testing.T) {
	tests := []struct {
		name    string
		barcode string
		count   int
		want    bool
	}{
		{name: "repeating barcode fits its own period", barcode: "rgbrgbrgbr", count: 3, want: true},
		{name: "repeating barcode does not fit a shorter count", barcode: "rgbrgbrgbr", count: 2, want: false},
		{name: "v and y share instruction 3", barcode: "o??v???y", count: 4, want: false},
		{name: "known colors land on different instructions", barcode: "o??v???y", count: 5, want: true},
		{name: "b and v share instruction 2", barcode: "??bg?v??", count: 3, want: false},
		{name: "illegible colors fill the gaps", barcode: "??bg?v??", count: 4, want: true},
		{name: "same color repeats on one instruction", barcode: "rr?r", count: 1, want: true},
		{name: "conflict only at the last position", barcode: "roo", count: 2, want: false},
		{name: "count equal to barcode length always fits", barcode: "roygbv", count: 6, want: true},
		{name: "fully illegible barcode", barcode: "???", count: 1, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canPrint(tt.barcode, tt.count)
			if got != tt.want {
				t.Errorf("canPrint() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestTotalInstructionCount(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example list", input: exampleBarcodes, want: 16},
		{name: "example list with trailing newline", input: exampleBarcodes + "\n", want: 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := totalInstructionCount(tt.input)
			if got != tt.want {
				t.Errorf("totalInstructionCount() = %d, want %d", got, tt.want)
			}
		})
	}
}
