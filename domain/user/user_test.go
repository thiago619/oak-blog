package user

import "testing"

func TestShouldCreateAUser(t *testing.T) {
	var valid_user_names = [][]string{
		{"thiago", "thiago"},
		{"jose", "jose"},
	}
	for _, user := range valid_user_names {
		_, e := NewUser(user[0], user[1])
		if e != nil {
			t.Errorf("Should create a user, but received a error: %s", e)
		}
	}
}
