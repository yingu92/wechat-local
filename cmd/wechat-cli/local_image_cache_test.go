package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/r266-tech/wx-cli/v2/internal/config"
)

func localImageFixture(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestLocalImageDecodeWritesOnlyPrivateCache(t *testing.T) {
	old := securityProfile
	securityProfile = "local"
	defer func() { securityProfile = old }()
	home := t.TempDir()
	t.Setenv("HOME", home)
	outside := t.TempDir()
	t.Setenv("WECHAT_CLI_STATE_DIR", outside)
	plain := localImageFixture(t)
	encrypted := append([]byte(nil), plain...)
	for i := range encrypted {
		encrypted[i] ^= 0x77
	}
	src := filepath.Join(t.TempDir(), "synthetic.dat")
	if err := os.WriteFile(src, encrypted, 0o600); err != nil {
		t.Fatal(err)
	}
	s := &server{cfg: &config.Config{Wxid: "wxid_fixture", DBRoot: t.TempDir()}}
	out := s.decodeLocalImageForAgent(src, nil)
	if out["decode_status"] != "decoded" {
		t.Fatalf("decode failed: %#v", out)
	}
	dst, _ := out["decoded_path"].(string)
	if !strings.HasPrefix(dst, filepath.Join(home, ".wechat-local", "media-cache")+string(os.PathSeparator)) {
		t.Fatalf("escaped fixed cache: %s", dst)
	}
	got, err := os.ReadFile(dst)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal("image content mismatch", err)
	}
	info, err := os.Stat(dst)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("image must be private", err)
	}
	got, _ = os.ReadFile(src)
	if !bytes.Equal(got, encrypted) {
		t.Fatal("source image modified")
	}
	if !strictReadOnlyMode() || stickerFetchEnabled() {
		t.Fatal("image exception widened runtime policy")
	}
	if _, err := writeMediaCacheFile(filepath.Join(outside, "arbitrary.png"), plain); err == nil {
		t.Fatal("generic cache writer was enabled")
	}
	if _, err := s.writeDecodedMediaCache(src, []byte("voice"), "silk"); err == nil {
		t.Fatal("voice cache was enabled")
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) != 0 {
		t.Fatal("state-directory override received writes")
	}
}

func TestLocalImageCacheRejectsSymlinkAndNonImage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(home, ".wechat-local")); err != nil {
		t.Fatal(err)
	}
	if _, err := (&server{}).writeLocalDecodedImage(localImageFixture(t)); err == nil {
		t.Fatal("followed symlink cache root")
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) != 0 {
		t.Fatal("wrote outside managed root")
	}
	if _, err := (&server{}).writeLocalDecodedImage([]byte("non-image payload")); err == nil {
		t.Fatal("accepted non-image payload")
	}
}
