package permission

import (
	"testing"

	"github.com/getxeyronoxz/xcli/internal/config"
)

type bashParams struct {
	Command string `json:"command"`
}

type writeParams struct {
	FilePath string `json:"file_path"`
}

func TestParseRuleAndWildcard(t *testing.T) {
	rule := parseRule("Bash(git push *)")
	if rule.Tool != "bash" || rule.Spec != "git push *" {
		t.Fatalf("unexpected rule: %+v", rule)
	}
	if !wildcardMatch("git push *", "git push origin main") {
		t.Fatal("wildcard should match")
	}
	if wildcardMatch("git push *", "git status") {
		t.Fatal("wildcard should not match")
	}
}

func TestMatchesRules(t *testing.T) {
	rules := []string{"Bash(npm run *)"}
	if !matchesRules(rules, "bash", "npm run build", "/repo", true) {
		t.Fatal("allow rule should match")
	}
	if matchesRules(rules, "bash", "npm install", "/repo", true) {
		t.Fatal("allow rule should not match")
	}
	if !matchesRules([]string{"Read(./.env)"}, "read", ".env", "/repo/.env", false) {
		t.Fatal("path rule should match")
	}
}

func TestDenyWinsOverBypassAndAllow(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "dummy")
	cfg, err := config.Load(t.TempDir(), false)
	if err != nil {
		t.Fatalf("config load: %v", err)
	}
	cfg.Permissions.Deny = []string{"Bash(git push *)"}
	cfg.Permissions.Allow = []string{"Bash(git push origin main)"}

	service := NewPermissionService().(*permissionService)
	service.SetBypass(true)

	if service.Request(CreatePermissionRequest{
		SessionID: "session",
		ToolName:  "bash",
		Path:      "/repo",
		Params:    bashParams{Command: "git push origin main"},
	}) {
		t.Fatal("deny rule must block even with bypass on and an allow rule matching")
	}
}

func TestAllowRuleAndProtectedPath(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "dummy")
	cfg, err := config.Load(t.TempDir(), false)
	if err != nil {
		t.Fatalf("config load: %v", err)
	}
	cfg.Permissions.Allow = []string{"Bash(go test *)"}

	service := NewPermissionService().(*permissionService)
	service.SetBypass(false)

	if !service.Request(CreatePermissionRequest{
		SessionID: "session",
		ToolName:  "bash",
		Path:      "/repo",
		Params:    bashParams{Command: "go test ./..."},
	}) {
		t.Fatal("allow rule should approve without a prompt")
	}

	if service.Request(CreatePermissionRequest{
		SessionID: "session",
		ToolName:  "write",
		Action:    "write",
		Path:      "/repo/.git/config",
		Params:    writeParams{FilePath: "/repo/.git/config"},
	}) {
		t.Fatal("protected .git path must be denied even with an allow rule")
	}
}
