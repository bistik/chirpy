package main

import "testing"

func TestCleanProfanity(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "has 1 profanity",
			input: "with kerfuffle",
			want:  "with ****",
		},
		{
			name:  "has 2 profanity",
			input: "with sharbert and fornax",
			want:  "with **** and ****",
		},
		{
			name:  "has UPPERCASE profanity",
			input: "with SHARBERT",
			want:  "with ****",
		},
		{
			name:  "lots of whitespace",
			input: "sharbert     and     fornax",
			want:  "**** and ****",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanProfanity(tt.input)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
