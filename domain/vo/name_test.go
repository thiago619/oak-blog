package vo

import (
	"testing"
	"unicode/utf8"
)

func TestNewName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "Test NFD normalization and trim spaces",
			input: " Aaron Swartz Blaze\u0301 ",
			want:  "Aaron Swartz Blazé",
		},
		{
			name:    "Reject Zero Width spaces",
			input:   "Alan Turing\u200B",
			wantErr: true,
		},
		{
			name:    "Rejects bidirectional RLO",
			input:   "doc\u202Eexe",
			wantErr: true,
		},
		{
			name:    "Rejects invalid UTF-8 characters",
			input:   "abc\xff",
			wantErr: true,
		},
		{
			name:    "Rejects empty string after trim",
			input:   "  \t\n",
			wantErr: true,
		},
		{
			name:    "Rejects strings with more than 50 characters",
			input:   "A really big string that is suppossed to be a name and have a total of fifty characters, obvious is a invalid name and it not be allowed and I keep writing to garantee more than fifty characters, but now I remember of Lorem Ipsum, too late",
			wantErr: true,
		},
		{
			name:    "Rejects control characters",
			input:   "Alan\x00Turing",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewName(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("Error expected for %q, but got nil (value=%q)", test.input, got.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("Error not expected for %q: %v", test.input, err)
			}
			if got.String() != test.want {
				t.Fatalf("Got %q, want %q", got.String(), test.want)
			}
		})
	}
}

func FuzzNewName(f *testing.F) {
	seeds := []string{
		"",
		"  ",
		"  \t",
		"André",
		"Andre\u0301",
		"user\u202Etxt",
		"😂 🤣 😊 🥲 🥹 😍 😭 🫡 🫣 🤔 😅",
		"asdf\xff",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		vo, err := NewName(input)
		if err != nil {
			return
		}
		got := vo.String()
		if !utf8.ValidString(got) {
			t.Fatalf("Validation returns a invalid UTF-8 character: %q", got)
		}
		for _, r := range got {
			if isForbiddenRune(r) {
				t.Fatalf("The output have a invalid rune %U in %q", r, got)
			}
		}
		vo2, err2 := NewName(got)
		if err2 != nil {
			t.Fatalf("A valid value have failed on a second pass (%q): %v", got, err2)
		}

		if vo2.String() != got {
			t.Fatalf("A valid name returns another after a 2 pass validation: %q -> %q", got, vo2.String())
		}
	})

}
