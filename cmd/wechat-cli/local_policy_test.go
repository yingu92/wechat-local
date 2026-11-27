package main

import "testing"

func TestLocalPolicyCannotBeDisabledByEnvironment(t *testing.T) {
	old := securityProfile
	securityProfile = "local"
	defer func() { securityProfile = old }()
	t.Setenv("WECHAT_CLI_STRICT_READ_ONLY", "0")
	t.Setenv("WX_MCP_STRICT_READ_ONLY", "0")
	if !strictReadOnlyMode() || stickerFetchEnabled() {
		t.Fatal("local reads must stay readonly and offline")
	}
	if _, err := runReleaseUpdate(updateOptions{DryRun: true}); err == nil {
		t.Fatal("remote updater allowed")
	}
	if err := localPolicyToolError("keychain_handoff"); err == nil {
		t.Fatal("plaintext handoff allowed")
	}
	s := &server{}
	if err := s.refreshKeysFromWxkey("synthetic missing key"); err == nil {
		t.Fatal("automatic extraction allowed")
	}
}

func TestLocalMaintenanceScopeRestored(t *testing.T) {
	old := securityProfile
	securityProfile = "local"
	defer func() { securityProfile = old }()
	if !localMaintenanceTool("keychain_migrate") || localMaintenanceTool("chat_timeline") {
		t.Fatal("incorrect maintenance allowlist")
	}
	_, _, _ = runToolResult("keychain_handoff", nil, "call keychain_handoff")
	if localMaintenance || !strictReadOnlyMode() {
		t.Fatal("maintenance changed subsequent reads")
	}
}

func TestLocalInitializationAdviceUsesManualForkHelper(t *testing.T) {
	old := securityProfile
	securityProfile = "local"
	defer func() { securityProfile = old }()
	a := cliErrorAdvice("tool_error", "local_initialization_required", "resolve_chat", "resolve-chat")
	if len(a.SuggestedCommands) != 2 || a.SuggestedCommands[0] != "sudo ~/.local/share/wechat-local/wxkey-local bootstrap" {
		t.Fatalf("unsafe initialization advice: %#v", a)
	}
}
