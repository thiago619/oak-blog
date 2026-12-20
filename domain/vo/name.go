package vo

import (
	"golang.org/x/text/unicode/norm"
)

type Name struct {
	value string
}

func (n Name) String() string {
	return n.value
}

func NewName(name string) {
	norm.NFC.String(name)
}
