package tests

import (
	"testing"

	"interface/internals"
)

func TestDecode(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "Control",
			input: "[5 a]",
			want:  "aaaaa",
		},
		{
			name:  "Plain text",
			input: "Hello World!",
			want:  "Hello World!",
		},
		{
			name:  "Adjacent groups",
			input: "[5 a][5 b]",
			want:  "aaaaabbbbb",
		},
		{
			name:  "Spaces in string",
			input: "[5   a]",
			want:  "  a  a  a  a  a",
		},
		{
			name:  "Zero count",
			input: "[0 a]",
			want:  "",
		},
		{
			name:  "Newlines",
			input: "A\n[5 B]\nC",
			want:  "A\nBBBBB\nC",
		},
		{
			name:  "Unbalanced brackets",
			input: "[5 a",

			wantErr: true,
		},
		{
			name:  "Nested brackets",
			input: "[5 [a]]",

			wantErr: true,
		},
		{
			name:  "Missing space",
			input: "[5a]",

			wantErr: true,
		},
		{
			name:  "Empty string",
			input: "[5 ]",

			wantErr: true,
		},
		{
			name:  "Negative count",
			input: "[-5 a]",

			wantErr: true,
		},
		{
			name:  "Invalid count",
			input: "[abc a]",

			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := internals.Decode(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("Decode(%q) err = %v, wantErr = %v", tc.input, err, tc.wantErr)
				return
			}
			if got != tc.want {
				t.Errorf("Decode(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestRecursiveDecode(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "Control",
			input: "[2 [2 a]]",
			want:  "aaaa",
		},
		{
			name:  "No nesting",
			input: "[5 a]",
			want:  "aaaaa",
		},
		{
			name:  "Complex nesting",
			input: "[2 [2 [2 a][2 b]]]",
			want:  "aabbaabbaabbaabb",
		},
		{
			name:  "Unbalanced after expansion",
			input: "[2 [2 a]",

			wantErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := internals.RecursiveDecode(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("RecursiveDecode(%q) err = %v, wantErr = %v", tc.input, err, tc.wantErr)
				return
			}
			if got != tc.want {
				t.Errorf("RecursiveDecode(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
