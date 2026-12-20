package user

type User struct {
	Name     string
	Username string
}

func NewUser(username string, name string) (User, error) {
	if username == "" {
		return User{}, ErrInvalidUserName
	}
	if name == "" {
		return User{}, ErrInvalidName
	}
	return User{Name: name, Username: username}, nil
}
