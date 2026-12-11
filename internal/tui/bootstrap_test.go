package tui

import (
	"strings"
	"testing"
)

func TestBootstrapScreenIsFullScreenAndCredentialIndependent(t *testing.T) {
	view := NewBootstrapModel().(bootstrapModel).View()
	if !view.AltScreen {
		t.Fatal("bootstrap view must use the full-screen alternate buffer")
	}
	if !strings.Contains(view.Content, "Bootstrap is ready") {
		t.Fatalf("unexpected bootstrap content: %q", view.Content)
	}
}
