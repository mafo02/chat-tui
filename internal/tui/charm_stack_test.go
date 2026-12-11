package tui

import (
	"testing"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	"charm.land/glamour/v2"
)

func TestCharmV2ComponentsConstructTogether(t *testing.T) {
	input := textarea.New()
	input.SetWidth(80)
	input.SetHeight(3)

	transcript := viewport.New(viewport.WithWidth(80), viewport.WithHeight(20))
	transcript.SetContent("Bootstrap dependency check")

	if _, err := glamour.NewTermRenderer(); err != nil {
		t.Fatalf("create Markdown renderer: %v", err)
	}
}
