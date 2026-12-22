package github

import (
	"strings"
	"testing"
)

func TestNormalizeIssueBodyImg(t *testing.T) {
	const raw = "Because I like Miis.\n\n" +
		`<img width="3120" height="4160" alt="shot" src="https://github.com/user-attachments/assets/a5cfe542-301e-4576-af3e-96d8fe5788d5" />` +
		"\n\nPlatform"
	got := NormalizeIssueBody(raw)
	want := "![shot](https://github.com/user-attachments/assets/a5cfe542-301e-4576-af3e-96d8fe5788d5)"
	if !strings.Contains(got, want) {
		t.Fatalf("got:\n%s", got)
	}
	if strings.Contains(strings.ToLower(got), "<img") {
		t.Fatalf("still has HTML: %s", got)
	}
}

func TestNormalizeIssueBodyNoImg(t *testing.T) {
	in := "plain text"
	if got := NormalizeIssueBody(in); got != in {
		t.Fatalf("got %q", got)
	}
}