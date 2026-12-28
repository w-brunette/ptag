package tags

import (
	"bytes"
	"context"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"

	"github.com/disintegration/imaging"
	"github.com/w-brunette/ptag/src/tags/api"
)

// Only one full camera image is decoded at a time on the small server.
var photoSlot = make(chan struct{}, 1)

const photoBudget = 150 * 1024

// The caller has checked the encoded size and pixel count with Revision.Validate.
func preparePhoto(ctx context.Context, raw []byte) ([]byte, []byte, error) {
	select {
	case photoSlot <- struct{}{}:
		defer func() { <-photoSlot }()
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || max(cfg.Width, cfg.Height) > 16384 {
		return nil, nil, api.ErrPhoto
	}
	src, err := imaging.Decode(bytes.NewReader(raw), imaging.AutoOrientation(true))
	if err != nil {
		return nil, nil, api.ErrPhoto
	}
	// Keep transparency on small graphics and strip metadata on re-encoding.
	var buf bytes.Buffer
	fit := imaging.Fit(src, 1280, 1280, imaging.Box)
	if !fit.Opaque() {
		if err := png.Encode(&buf, fit); err != nil {
			return nil, nil, err
		}
	}
	if buf.Len() == 0 || buf.Len() > photoBudget {
		if !fit.Opaque() {
			background := image.NewRGBA(fit.Bounds())
			draw.Draw(background, background.Bounds(), image.White, image.Point{}, draw.Src)
			draw.Draw(background, background.Bounds(), fit, image.Point{}, draw.Over)
			fit = imaging.Clone(background)
		}
		for _, quality := range []int{84, 72, 60, 48, 40, 35} {
			buf.Reset()
			if err := jpeg.Encode(&buf, fit, &jpeg.Options{Quality: quality}); err != nil {
				return nil, nil, err
			}
			if buf.Len() <= photoBudget {
				break
			}
			fit = imaging.Fit(fit, fit.Bounds().Dx()*3/4+1, fit.Bounds().Dy()*3/4+1, imaging.Box)
		}
	}
	if buf.Len() > photoBudget {
		return nil, nil, api.ErrPhoto
	}
	thumb := imaging.Thumbnail(fit, 128, 128, imaging.Box)
	var small bytes.Buffer
	if thumb.Opaque() {
		err = jpeg.Encode(&small, thumb, &jpeg.Options{Quality: 78})
	} else {
		err = png.Encode(&small, thumb)
	}
	return buf.Bytes(), small.Bytes(), err
}
