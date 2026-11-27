package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShadowWorkspaceRemainsWritableByInvokingUser(t *testing.T) {
	path := filepath.Join(t.TempDir(), "managed-workspace")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := setShadowWorkspaceOwner(root, os.Getuid(), os.Getgid()); err != nil {
		t.Fatal(err)
	}
	info, err := root.Stat(".")
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("workspace permissions: %v %v", info, err)
	}
	// Exercise the subsequent operation on a real private directory, rather than
	// merely asserting that the ownership helper was called.
	if err := root.Mkdir("WeChat-shadow-home", 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := root.OpenFile("WeChat-shadow-home/synthetic-db", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("synthetic fixture")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLocalPublicOutputRedactsNestedSecrets(t *testing.T) {
	v := map[string]any{"results": []any{map[string]any{"key_hex": "private-db-key", "db_rel": "contact.db"}}, "image_key": map[string]any{"key": "private-image-key"}}
	b, err := marshalLocalOutput(v, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "private-") || !strings.Contains(string(b), "contact.db") {
		t.Fatalf("unsafe public output: %s", b)
	}
	b, err = marshalLocalOutput(v, true)
	if err != nil || !strings.Contains(string(b), "private-db-key") {
		t.Fatal("private bootstrap transport lost keys")
	}
}

func TestLocalStoredCredentialsAndElevationDisabled(t *testing.T) {
	if _, err := readStoredSudoPassword(); err == nil {
		t.Fatal("credential read allowed")
	}
	if err := storeSudoPassword("synthetic-password"); err == nil {
		t.Fatal("credential storage allowed")
	}
	if err := reExecElevated(); err == nil {
		t.Fatal("automatic elevation allowed")
	}
	if err := enforceLocalHelperPolicy([]string{"resign-wechat"}); err == nil {
		t.Fatal("original WeChat modification allowed")
	}
	if err := enforceLocalHelperPolicy([]string{"scan"}); err == nil {
		t.Fatal("public raw scan allowed")
	}
}
