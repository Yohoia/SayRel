package providers

import (
	"strings"
	"testing"
)

// Typeless sends browser_context.page_url with the page title and domain;
// the local reference context carries it as web_url.
func TestReferenceContextIncludesPageURL(t *testing.T) {
	ctx := &ContextSnapshot{FocusedApp: &FocusedApp{
		AppName: "Safari", WebTitle: "Docs", WebDomain: "docs.example.com", WebURL: "https://docs.example.com/p",
	}}
	ref := referenceContext(ctx)
	if ref["web_url"] != "https://docs.example.com/p" || ref["web_domain"] != "docs.example.com" {
		t.Fatalf("reference = %v", ref)
	}
	prompt := buildRefinementUserPrompt(RefineRequest{Transcript: "t", Context: ctx})
	if !strings.Contains(prompt, `"web_url":"https://docs.example.com/p"`) {
		t.Fatalf("prompt = %s", prompt)
	}
	if _, ok := referenceContext(&ContextSnapshot{FocusedApp: &FocusedApp{AppName: "Notes"}})["web_url"]; ok {
		t.Fatal("empty web_url must be omitted")
	}
}
