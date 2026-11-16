package openurl

import (
	"os"
	"testing"
)

// Opens a real page when OPENURL_LIVE=1; skipped otherwise.
func TestLiveOpen(t *testing.T) {
	if os.Getenv("OPENURL_LIVE") == "" {
		t.Skip("set OPENURL_LIVE=1 to open a real page")
	}
	t.Log("defaults:", defaultHandlers("x-scheme-handler/https"))
	t.Log("declared:", handlersFor("x-scheme-handler/https"))
	for _, id := range handlersFor("x-scheme-handler/https") {
		t.Log(id, desktopExec(id, "https://zainiumdynamics.tech/docs"))
	}
	if err := Open("https://zainiumdynamics.tech/docs"); err != nil {
		t.Fatal(err)
	}
}
