package config

import "testing"

func TestProfilePhotoURL(t *testing.T) {
	for _, test := range []struct {
		name string
		host string
		port string
		want string
	}{
		{
			name: "host already has application port",
			host: "http://127.0.0.1:3221",
			port: "3221",
			want: "http://127.0.0.1:3221/storage/profile/photo.jpg",
		},
		{
			name: "append application port",
			host: "https://api.example.test",
			port: "8080",
			want: "https://api.example.test:8080/storage/profile/photo.jpg",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("APP_HOST", test.host)
			t.Setenv("APP_PORT", test.port)

			if got := ProfilePhotoURL("photo.jpg"); got != test.want {
				t.Fatalf("ProfilePhotoURL() = %q, want %q", got, test.want)
			}
		})
	}
}
