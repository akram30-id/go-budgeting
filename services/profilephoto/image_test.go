package profilephoto

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateImage(t *testing.T) {
	webpData, err := base64.StdEncoding.DecodeString("UklGRrIBAABXRUJQVlA4TKUBAAAvSsAYAA8w//M///MfeJAkbXvaSG7m8Q3GfYSBJekwQztm/IcZlgwn" +
		"mWImn2BK7aFmBtnVir6q//8VOkFE/xm4baTIu8c48ArEo6+B3zFKYln3pqClSCKX0begFTAXFOLXHSyF" +
		"8cCNcZEG4OywuA4KVVfJCiArU7GAgJI8+lJP/OKMT/fBAjevg1cYB7YVkFuWga2lyPi5I0HFy5YTpWIH" +
		"g0RZpkniRVW9odHAKOwosWuOGdxIyn2OvaCDvhg/we6TwadPBPbqBV58MsLmMJ8yZnOWk8SRz4N+QoyP" +
		"L+MnamzMvcE1rHNEr91F9GKZPVUcS9w7PhhH36suB9qPeYb/oLk6cuTiJ0wOK3m5h1cKjW6EVZCYMK7d" +
		"xcKCBdgP9HkKr9gkAO2P8GKZGWVdIAatQa+1IDpt6qyorVwdy01xdW8Jkfk6xjEXmVQQ+HQdFr6OKhIN" +
		"34dXWq0+0qr6EJSCeeVLH9+gvGTLyqM65PQ44ihzlTXxQKjKbAvshXgir7Lil9w4L2bvMycmjQcqXaMC" +
		"O6BlY28i+FOLzbfI1vEqxAhotocAAA==")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		data      []byte
		extension string
		wantErr   bool
	}{
		{name: "jpeg", data: encodeImage(t, "jpeg"), extension: ".jpg"},
		{name: "png", data: encodeImage(t, "png"), extension: ".png"},
		{name: "webp", data: webpData, extension: ".webp"},
		{name: "not image", data: []byte("plain text"), wantErr: true},
		{name: "truncated png", data: []byte("\x89PNG\r\n\x1a\n"), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			extension, err := validateImage(test.data)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateImage() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && extension != test.extension {
				t.Fatalf("validateImage() extension = %q, want %q", extension, test.extension)
			}
		})
	}
}

func TestRemoveManagedPhoto(t *testing.T) {
	storageDir := t.TempDir()
	t.Setenv("PROFILE_PHOTO_DIR", storageDir)

	photoPath := filepath.Join(storageDir, "photo.jpg")
	if err := os.WriteFile(photoPath, []byte("photo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := removeManagedPhoto("photo.jpg"); err != nil {
		t.Fatalf("removeManagedPhoto() error = %v", err)
	}
	if _, err := os.Stat(photoPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("photo still exists or stat failed: %v", err)
	}
	if err := removeManagedPhoto("photo.jpg"); err != nil {
		t.Fatalf("removeManagedPhoto() for missing file error = %v", err)
	}

	blockedPath := filepath.Join(storageDir, "blocked.jpg")
	if err := os.Mkdir(blockedPath, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blockedPath, "child"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := removeManagedPhoto("blocked.jpg"); err == nil {
		t.Fatal("removeManagedPhoto() error = nil, want storage error")
	}
	if err := removeManagedPhoto(".."); err == nil {
		t.Fatal("removeManagedPhoto() error = nil, want invalid-reference error")
	}
}

func encodeImage(t *testing.T, format string) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.White)
	var buffer bytes.Buffer
	var err error
	if format == "jpeg" {
		err = jpeg.Encode(&buffer, img, nil)
	} else {
		err = png.Encode(&buffer, img)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
