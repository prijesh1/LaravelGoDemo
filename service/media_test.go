package service

import "testing"

func TestPublicURL(t *testing.T) {
	const base = "https://cdn.example.com"

	tests := []struct {
		stored string
		want   string
	}{
		{stored: "", want: ""},
		{stored: "avatars/a.jpg", want: "https://cdn.example.com/avatars/a.jpg"},
		{stored: "/avatars/a.jpg", want: "https://cdn.example.com/avatars/a.jpg"},
		{stored: "https://youtu.be/abc", want: "https://youtu.be/abc"},
		{stored: "data:image/png;base64,aaa", want: "data:image/png;base64,aaa"},
		{stored: "/storage/app/a.jpg", want: "/storage/app/a.jpg"},
		{stored: "storage/app/a.jpg", want: "/storage/app/a.jpg"},
	}

	for _, test := range tests {
		if got := PublicURL(base, test.stored); got != test.want {
			t.Errorf("PublicURL(%q) = %q, want %q", test.stored, got, test.want)
		}
	}

	if got := PublicURL("", "avatars/a.jpg"); got != "avatars/a.jpg" {
		t.Errorf("empty base = %q", got)
	}
}

func TestStoredPath(t *testing.T) {
	const base = "https://cdn.example.com"

	tests := []struct {
		value string
		want  string
	}{
		{value: "", want: ""},
		{value: "  avatars/a.jpg ", want: "avatars/a.jpg"},
		{value: "https://cdn.example.com/avatars/a.jpg", want: "avatars/a.jpg"},
		{value: "https://youtu.be/abc", want: "https://youtu.be/abc"},
		{value: "/avatars/a.jpg", want: "avatars/a.jpg"},
	}

	for _, test := range tests {
		if got := StoredPath(base, test.value); got != test.want {
			t.Errorf("StoredPath(%q) = %q, want %q", test.value, got, test.want)
		}
	}
}
