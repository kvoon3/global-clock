package main

import (
	"strings"
	"testing"
)

// TestCommentPolicyEnforced runs the default-deny policy over the whole repo
// from the module root. A failing comment fails go test ./... locally and in
// CI, so the no-comment discipline is structural, not social.
func TestCommentPolicyEnforced(t *testing.T) {
	root := repoRoot(".")
	if root == "." {
		t.Skip("not run inside the repo (no go.mod above)")
	}
	fails := checkRoot(root)
	if len(fails) == 0 {
		return
	}
	var b strings.Builder
	b.WriteString("comments outside the policy allowlist:\n")
	for _, f := range fails {
		b.WriteString("  ")
		b.WriteString(f)
		b.WriteString("\n")
	}
	b.WriteString("\nAdd the comment to tools/nocomment/main.go's allowed map with a real")
	b.WriteString(" reason, or argue the policy.\n")
	t.Fatal(b.String())
}
