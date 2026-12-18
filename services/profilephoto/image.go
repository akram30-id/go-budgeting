package profilephoto

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/gabriel-vasile/mimetype"
	_ "golang.org/x/image/webp"
)

var errInvalidImage = errors.New("file must be a valid JPG, JPEG, PNG, or WEBP image")

func validateImage(data []byte) (string, error) {
	mimeType := mimetype.Detect(data).String()
	allowedTypes := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
	extension, ok := allowedTypes[mimeType]
	if !ok {
		return "", errInvalidImage
	}

	_, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errInvalidImage
	}
	if format != "jpeg" && format != "png" && format != "webp" {
		return "", errInvalidImage
	}
	if mimeType == "image/jpeg" && format != "jpeg" ||
		mimeType == "image/png" && format != "png" ||
		mimeType == "image/webp" && format != "webp" {
		return "", errInvalidImage
	}

	return extension, nil
}
