package domain

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const MaxPhotoBytes = 5 << 20

var ErrPhoto = errors.New("invalid photo")
var ErrInvalid = errors.New("invalid revision")
var phone = regexp.MustCompile(`^\+[0-9][0-9 ()-]{6,24}$`)

func (r Revision) Validate() error {
	if len(r.Photo) > MaxPhotoBytes {
		return ErrPhoto
	}
	if len(r.Photo) > 0 {
		config, kind, err := image.DecodeConfig(bytes.NewReader(r.Photo))
		if err != nil || (kind != "jpeg" && kind != "png") || config.Height <= 0 || config.Width <= 0 || config.Width > 32000000/config.Height {
			return ErrPhoto
		}
	}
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
