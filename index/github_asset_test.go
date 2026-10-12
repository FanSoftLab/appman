package index

import "testing"

func TestIsAppImageAsset(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"photocraft-0.7.0-linux-x86_64.AppImage", true},
		{"photocraft-0.7.0-linux-x86_64.AppImage.zsync", false},
		{"app.appimage", true},
		{"app.tar.gz", false},
		{"something.appimage.zsync", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isAppImageAsset(tc.name); got != tc.want {
			t.Errorf("isAppImageAsset(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestAssetSameAppVersionedNames(t *testing.T) {
	// preferred bare name vs versioned release asset
	if !assetSameApp("photocraft-0.7.0-linux-x86_64.AppImage", "photocraft.AppImage") {
		t.Error("expected same app for versioned photocraft asset")
	}
	if !assetSameApp("vectorcraft-0.7.0-linux-x86_64.AppImage", "vectorcraft.AppImage") {
		t.Error("expected same app for vectorcraft")
	}
	if assetSameApp("other-1.0-linux-x86_64.AppImage", "photocraft.AppImage") {
		t.Error("different apps must not match")
	}
}
