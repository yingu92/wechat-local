package main

import (
	"strings"
	"testing"
)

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
