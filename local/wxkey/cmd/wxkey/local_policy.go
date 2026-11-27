package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func enforceLocalHelperPolicy(args []string) error {
	if len(args) == 0 {
		return nil
	}
	for _, name := range []string{"WXKEY_BOOTSTRAP_ORIGINAL_WECHAT", "WXKEY_KEEP_SHADOW_HOME", "WXKEY_KEEP_SHADOW_WECHAT"} {
		if envTrue(name) {
			return fmt.Errorf("local_policy: %s is disabled", name)
		}
	}
	switch args[0] {
	case "resign-wechat":
		return fmt.Errorf("local_policy: modifying the installed WeChat signature is disabled")
	case "bootstrap":
		if os.Geteuid() != 0 {
			return ensureStoredSudoPassword()
		}
	case "setup", "scan", "image-key":
		if os.Geteuid() != 0 || os.Getenv("WXKEY_LOCAL_INTERNAL") != "1" {
			return fmt.Errorf("local_policy: use manual wxkey-local bootstrap; raw key commands are internal only")
		}
	case "doctor":
		for _, arg := range args[1:] {
			if arg == "--scan" {
				return fmt.Errorf("local_policy: live doctor scan disabled; use manual bootstrap")
			}
		}
	}
	return nil
}

// Private bootstrap pipes require key material; public JSON must never print it.
func marshalLocalOutput(v any, internal bool) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	if internal {
		return json.MarshalIndent(v, "", "  ")
	}
	var obj any
	if err := json.Unmarshal(b, &obj); err != nil {
		return nil, err
	}
	redactLocalSecrets(obj)
	return json.MarshalIndent(obj, "", "  ")
}

func redactLocalSecrets(v any) {
	switch x := v.(type) {
	case map[string]any:
		for name, child := range x {
			switch strings.ToLower(name) {
			case "key", "key_hex", "keys", "image_key", "image_xor_key", "password":
				x[name] = "[REDACTED]"
			default:
				redactLocalSecrets(child)
			}
		}
	case []any:
		for _, child := range x {
			redactLocalSecrets(child)
		}
	}
}
