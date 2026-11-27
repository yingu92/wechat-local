package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Image decoding gets a narrow write exception. This intentionally ignores
// arbitrary output/state-directory overrides and never changes readonly DBs,
// key refresh, network policy, or the generic media/voice cache writers.
func (s *server) writeLocalDecodedImage(data []byte) (string, error) {
	ext := imageExtForData(data)
	if ext != "jpg" && ext != "png" && ext != "gif" && ext != "bmp" {
		return "", fmt.Errorf("local_image_cache: decoded bytes are not a supported image")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	account := "default"
	if s != nil && s.cfg != nil {
		account = safeCacheID(cacheAccountID(s.cfg))
	}
	if account == "" {
		account = "default"
	}
	parts := []string{".wechat-local", "media-cache", account}
	root, err := os.OpenRoot(home)
	if err != nil {
		return "", err
	}
	for _, part := range parts {
		if err := root.Mkdir(part, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			root.Close()
			return "", err
		}
		info, err := root.Lstat(part)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			root.Close()
			return "", fmt.Errorf("local_image_cache: unsafe directory")
		}
		child, err := root.OpenRoot(part)
		if err != nil {
			root.Close()
			return "", err
		}
		opened, err := child.Stat(".")
		current, checkErr := root.Lstat(part)
		root.Close()
		if err != nil || checkErr != nil || current.Mode()&os.ModeSymlink != 0 || !os.SameFile(opened, current) {
			child.Close()
			return "", fmt.Errorf("local_image_cache: directory changed")
		}
		root = child
		if err := root.Chmod(".", 0o700); err != nil {
			root.Close()
			return "", err
		}
	}
	defer root.Close()
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:]) + "." + ext
	if info, err := root.Lstat(name); err == nil {
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("local_image_cache: unsafe file")
		}
		cached, err := root.ReadFile(name)
		if err != nil {
			return "", err
		}
		if bytes.Equal(cached, data) {
			return filepath.Join(home, ".wechat-local", "media-cache", account, name), nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	tmp := ".image-" + hex.EncodeToString(nonce[:])
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer root.Remove(tmp)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := root.Rename(tmp, name); err != nil {
		return "", err
	}
	return filepath.Join(home, ".wechat-local", "media-cache", account, name), nil
}
