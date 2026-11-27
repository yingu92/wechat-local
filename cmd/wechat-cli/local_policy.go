package main

import (
	"fmt"
	"os"
)

// The local build pins this with -ldflags. Environment cannot disable it.
// TestMain explicitly selects upstream behavior for inherited regression fixtures.
var securityProfile = "local"
var localMaintenance bool

func localPolicyEnabled() bool { return securityProfile == "local" }

func localMaintenanceTool(name string) bool {
	return name == "keychain_migrate" || name == "keychain_authorize" || name == "keychain_status"
}

func localPolicyToolError(name string) error {
	if localPolicyEnabled() && name == "keychain_handoff" {
		return fmt.Errorf("local_policy: plaintext key handoff is disabled; explicitly authorize the new binary after rebuilding")
	}
	return nil
}

func applyLocalProcessPolicy() error {
	if localPolicyEnabled() && os.Geteuid() == 0 {
		return fmt.Errorf("local_policy: run wechat-local as the desktop user; only wxkey-local bootstrap needs manual administrator authorization")
	}
	return nil
}
