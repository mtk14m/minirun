package main

import "testing"

func TestParseNSLink(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType string
		wantID   string
		wantErr  bool
	}{
		{
			name:     "namespace with valid pid",
			input:    "pid:[4026531836]",
			wantType: "pid",
			wantID:   "4026531836",
			wantErr:  false,
		},
		{
			name:     "namespace with valid net",
			input:    "net:[4026531840]",
			wantType: "net",
			wantID:   "4026531840",
			wantErr:  false,
		},
		{
			name:    "without colons : or brackets []",
			input:   "pid4026531836",
			wantErr: true,
		},
		{
			name:    "without bracket []",
			input:   "pid:4026531836",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "missing opening bracket",
			input:   "pid:4026531836]",
			wantErr: true,
		},
		{
			name:    "missing closing bracket",
			input:   "pid:[4026531836",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotType, gotID, err := parseNSLink(tc.input)

			if (err != nil) != tc.wantErr {
				t.Fatalf("parseNSLink(%q) erreur = %v, attendu wantErr = %v", tc.input, err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			if gotType != tc.wantType {
				t.Errorf("parseNSLink(%q) type = %q, attendu %q", tc.input, gotType, tc.wantType)
			}

			if gotID != tc.wantID {
				t.Errorf("parseNSLink(%q) id = %q, attendu %q", tc.input, gotID, tc.wantID)
			}

		})
	}
}
