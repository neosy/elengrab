package icons

import (
	"strings"
	"testing"
)

func TestKeyToId(t *testing.T) {
	tests := []struct {
		name           string
		key            string
		want           string
		wantRandomPart bool
	}{
		{
			name: "Single word",
			key:  "CopyIcon",
			want: "icon-copy",
		},
		{
			name: "Multiple words",
			key:  "UploadMenuPlusIcon",
			want: "icon-upload-menu-plus",
		},
		{
			name: "Without Icon suffix",
			key:  "UploadMenuPlus",
			want: "icon-upload-menu-plus",
		},
		{
			name: "Without Icon suffix and multiple words",
			key:  "DownloadFile",
			want: "icon-download-file",
		},
		{
			name: "Acronym",
			key:  "HTTPServerIcon",
			want: "icon-http-server",
		},
		{
			name: "Multiple acronyms",
			key:  "XMLHTTPRequestIcon",
			want: "icon-xmlhttp-request",
		},
		{
			name:           "Empty key",
			key:            "",
			want:           "icon-",
			wantRandomPart: true,
		},
		{
			name:           "Icon suffix only",
			key:            "Icon",
			want:           "icon-",
			wantRandomPart: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := keyToId(test.key)

			if test.wantRandomPart {
				if !strings.HasPrefix(got, test.want) {
					t.Errorf("keyToId(%q) = %q, want prefix %q", test.key, got, test.want)
					return
				}

				randomPart := strings.TrimPrefix(got, test.want)
				if len(randomPart) != iconIDRandomLength {
					t.Errorf("random part length = %d, want %d", len(randomPart), iconIDRandomLength)
				}

				return
			}

			if got != test.want {
				t.Errorf("keyToId(%q) = %q, want %q", test.key, got, test.want)
			}
		})
	}
}
