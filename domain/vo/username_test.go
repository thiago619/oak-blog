package vo

import "testing"

func TestNewUsername(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{
			name:    "A valid username",
			value:   "willy123",
			wantErr: false,
		},
		{"A short username", "ab", true},
		{"A username greater than 20 characters", "asdfghjkloiuytrewqzxcvbnm", true},
		{"A username with uppercase", "Willy123", true},
		{"A username with special characters", "çáõýefg", true},
		{"A username with emojis", "😂 🤣 😊 🥲 🥹 😍 😭 🫡 🫣 🤔 😅", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewUsername(test.value)
			if test.wantErr {
				if err == nil {
					t.Fatalf("Error expected for %q, but got nil (value=%q)", test.value, got.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("Error not expected for %q: %v", test.value, err)
			}
			_, err2 := NewUsername(got.String())
			if err2 != nil {
				t.Fatalf("A string validated before returned an error on double pass. The string %q returnet this: %q", test.value, err2.Error())
			}
		})
	}
}
