package config

import (
	"net"
	"net/url"
	"os"
	"strings"
)

const ProfilePhotoURLPath = "/storage/profile"

func ProfilePhotoStorageDir() string {
	if dir := os.Getenv("PROFILE_PHOTO_DIR"); dir != "" {
		return dir
	}
	return "storage/profile"
}

func ProfilePhotoURL(fileName string) string {
	appHost := strings.TrimSpace(os.Getenv("APP_HOST"))
	parsedURL, err := url.Parse(appHost)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Hostname() == "" {
		return ProfilePhotoURLPath + "/" + url.PathEscape(fileName)
	}

	if port := strings.TrimSpace(os.Getenv("APP_PORT")); port != "" && parsedURL.Port() == "" {
		parsedURL.Host = net.JoinHostPort(parsedURL.Hostname(), port)
	}

	baseURL := strings.TrimRight(parsedURL.String(), "/")
	return baseURL + ProfilePhotoURLPath + "/" + url.PathEscape(fileName)
}
