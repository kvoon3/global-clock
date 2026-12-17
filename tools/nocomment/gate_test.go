package main

import (
	"strings"
	"testing"
)

func TestCommentPolicyEnforced(t *testing.T) {
	root := repoRoot(".")
	if root == "" {
		t.Skip("not run inside the repo (no go.mod above)")
	}
	files := goFiles(root)
	fails := make([]string, 0, len(files))
	for _, p := range files {
		fails = append(fails, fileFails(p)...)
	}
	if len(fails) == 0 {
		return
	}
	var b strings.Builder
	b.WriteString("comments are not allowed; only //go: directives pass:\n")
	for _, f := range fails {
		b.WriteString("  ")
		b.WriteString(f)
		b.WriteString("\n")
	}
	t.Fatal(b.String())
}
