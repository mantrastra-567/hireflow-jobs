package services

import (
	"bytes"
	"context"
	"mime/multipart"
	"testing"
)

type memMultipartFile struct {
	*bytes.Reader
}

func (memMultipartFile) Close() error { return nil }

func TestBuildCloudinaryTransformation(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		want   string
	}{
		{name: "preserves landscape dimensions", width: 800, height: 450, want: "w_800,h_450,c_fill,q_auto"},
		{name: "preserves portrait dimensions", width: 300, height: 600, want: "w_300,h_600,c_fill,q_auto"},
		{name: "skips zero width", width: 0, height: 450, want: ""},
		{name: "skips zero height", width: 800, height: 0, want: ""},
		{name: "skips negative dimensions", width: -10, height: 100, want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildCloudinaryTransformation(tc.width, tc.height)
			if got != tc.want {
				t.Fatalf("buildCloudinaryTransformation(%d, %d) = %q, want %q", tc.width, tc.height, got, tc.want)
			}
		})
	}
}

func TestCloudinaryMediaAdapter_RequiresConfiguredCredentials(t *testing.T) {
	// Minimal JPEG header so http.DetectContentType identifies image/jpeg
	jpegBytes := append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}, make([]byte, 32)...)
	file := memMultipartFile{Reader: bytes.NewReader(jpegBytes)}
	header := &multipart.FileHeader{Filename: "avatar.jpg", Size: int64(len(jpegBytes))}

	adapter := &CloudinaryMediaAdapter{CloudName: "your_sandbox_cloud_name"}
	_, err := adapter.Upload(context.Background(), file, header, UploadOptions{Width: 800, Height: 450})
	if err == nil {
		t.Fatal("expected ConfigError for placeholder Cloudinary credentials, got nil")
	}
	if _, ok := err.(*ConfigError); !ok {
		t.Fatalf("expected *ConfigError, got %T (%v)", err, err)
	}
}
