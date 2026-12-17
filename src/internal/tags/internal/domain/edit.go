package domain

import (
	"bytes"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var ErrInvalid = errors.New("Confira a descrição, os campos e os tipos de dados.")
var phone = regexp.MustCompile(`^\+[0-9][0-9 ()-]{6,24}$`)

func (r Revision) Validate() error {
	if strings.TrimSpace(r.Description) == "" || utf8.RuneCountInString(r.Description) > 1000 || len(r.Fields) > 50 {
		return ErrInvalid
	}
	for _, f := range r.Fields {
		if strings.TrimSpace(f.Label) == "" || strings.TrimSpace(f.Value) == "" || utf8.RuneCountInString(f.Label) > 80 {
			return ErrInvalid
		}
		switch f.Kind {
		case "text":
			if utf8.RuneCountInString(f.Value) > 200 {
				return ErrInvalid
			}
		case "phone":
			if !phone.MatchString(f.Value) {
				return ErrInvalid
			}
		case "url":
			u, err := url.Parse(f.Value)
			if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
				return ErrInvalid
			}
		default:
			return ErrInvalid
		}
	}
	return nil
}
func (r Revision) Equal(other Revision) bool {
	return r.Description == other.Description && slices.Equal(r.Fields, other.Fields) && bytes.Equal(r.Photo, other.Photo)
}
