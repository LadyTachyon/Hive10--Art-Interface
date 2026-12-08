package tests

import (
	"testing"

	"interface/internals"
)

func TestEncode(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "Control (Len of 6, strictly shorter)",
			input: "aaaaaa",
			want:  "[6 a]",
		},
		{
			name:  "Len of 5 (not strictly shorter)",
			input: "aaaaa",
			want:  "aaaaa",
		},
		{
			name:  "Plain text",
			input: "Hello World!",
			want:  "Hello World!",
		},
		{
			name:  "Multiple runs",
			input: "aaaaaabbbbbbaaaaaabbbbbb",
			want:  "[2 aaaaaabbbbbb]",
		},
		{
			name:  "Repeating patterns",
			input: "|^|^|^|^|^|^",
			want:  "[6 |^]",
		},
		{
			name:  "Reject brackets",
			input: "Hello [World]",

			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := internals.Encode(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("Encode(%q) err = %v, wantErr = %v", tc.input, err, tc.wantErr)
				return
			}
			if got != tc.want {
				t.Errorf("Encode(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestRecursiveEncode(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "Control",
			input: "aaaaaabbbbbbaaaaaabbbbbb",
			want:  "[2 [6 a][6 b]]",
		},
		{
			name:  "No further compression posssible",
			input: "aaaaaa",
			want:  "[6 a]",
		},
		{
			name:  "Deep recursive compression",
			input: "aaaaaabbbbbbaaaaaabbbbbbaaaaaabbbbbbaaaaaabbbbbb",
			want:  "[4 [6 a][6 b]]",
		},
		{
			name:  "Reject brackets",
			input: "[6 a]",

			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := internals.RecursiveEncode(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("RecursiveEncode(%q) err = %v, wantErr = %v", tc.input, err, tc.wantErr)
				return
			}
			if got != tc.want {
				t.Errorf("RecursiveEncode(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
