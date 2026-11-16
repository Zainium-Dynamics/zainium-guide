package openurl

import (
	"reflect"
	"testing"
)

func TestExpandExec(t *testing.T) {
	for _, c := range []struct {
		exec string
		want []string
	}{
		{`/overlayer/syshub/bin/flatpak run --branch=stable --arch=x86_64 --command=firefox --file-forwarding org.mozilla.firefox @@u %u @@`,
			[]string{"/overlayer/syshub/bin/flatpak", "run", "--branch=stable", "--arch=x86_64", "--command=firefox", "--file-forwarding", "org.mozilla.firefox", "@@u", "https://x.org", "@@"}},
		{`firefox %U`, []string{"firefox", "https://x.org"}},
		{`"/opt/my browser/run" --new-window`, []string{"/opt/my browser/run", "--new-window", "https://x.org"}},
		{`app %i %c %u`, []string{"app", "https://x.org"}},
	} {
		got, err := expandExec(c.exec, "https://x.org")
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.exec, got, c.want)
		}
	}
}
