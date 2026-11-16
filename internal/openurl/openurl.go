// Package openurl opens web addresses in the default browser without xdg-open.
package openurl

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// openURL opens a web address in the user's default browser. It reads the default handler for
// https from mimeapps.list and starts it from its desktop file, which is what xdg-open does;
// xdg-open itself is a shell script that needs tools Zainium does not ship, and GIO needs gvfs
// for web addresses. Firefox, which comes with Zainium OS, is the last resort.
func Open(url string) error {
	for _, id := range append(defaultHandlers("x-scheme-handler/https"), handlersFor("x-scheme-handler/https")...) {
		if argv := desktopExec(id, url); argv != nil {
			if err := launch(argv); err == nil {
				return nil
			}
		}
	}
	return launch([]string{"flatpak", "run", "org.mozilla.firefox", url})
}

func configDir() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config")
}

func dataDirs() []string {
	home, _ := os.UserHomeDir()
	dirs := []string{os.Getenv("XDG_DATA_HOME")}
	if dirs[0] == "" {
		dirs[0] = filepath.Join(home, ".local/share")
	}
	sys := os.Getenv("XDG_DATA_DIRS")
	if sys == "" {
		sys = "/overlayer/syshub/share:/overlayer/zexlib/union/var/lib/flatpak/exports/share:/usr/local/share:/usr/share"
	}
	return append(dirs, filepath.SplitList(sys)...)
}

// defaultHandlers lists the desktop file ids set as default for a MIME type, in the order the
// XDG mime-apps specification gives; the first one that is installed is used.
func defaultHandlers(mime string) []string {
	// $desktop-mimeapps.list before mimeapps.list in every directory (COSMIC: cosmic-mimeapps.list)
	var names []string
	for _, d := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if d = strings.ToLower(strings.TrimSpace(d)); d != "" {
			names = append(names, d+"-mimeapps.list")
		}
	}
	names = append(names, "mimeapps.list")
	var dirs []string
	dirs = append(dirs, configDir())
	cfg := os.Getenv("XDG_CONFIG_DIRS")
	if cfg == "" {
		cfg = "/overlayer/syshub/etc/xdg:/etc/xdg"
	}
	dirs = append(dirs, filepath.SplitList(cfg)...)
	for _, d := range dataDirs() {
		dirs = append(dirs, filepath.Join(d, "applications"))
	}
	var ids []string
	for _, d := range dirs {
		for _, n := range names {
			ids = append(ids, readDefaults(filepath.Join(d, n), mime)...)
		}
	}
	return ids
}

// handlersFor lists the installed apps whose desktop file says they open a MIME type.
func handlersFor(mime string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, d := range dataDirs() {
		entries, _ := os.ReadDir(filepath.Join(d, "applications"))
		for _, e := range entries {
			id := e.Name()
			if !strings.HasSuffix(id, ".desktop") || seen[id] {
				continue
			}
			seen[id] = true
			b, err := os.ReadFile(filepath.Join(d, "applications", id))
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				if v, ok := strings.CutPrefix(strings.TrimSpace(line), "MimeType="); ok {
					for _, m := range strings.Split(v, ";") {
						if m == mime {
							ids = append(ids, id)
						}
					}
				}
			}
		}
	}
	return ids
}

func readDefaults(path, mime string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var ids []string
	section := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		if section != "[Default Applications]" {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && strings.TrimSpace(k) == mime {
			for _, id := range strings.Split(v, ";") {
				if id = strings.TrimSpace(id); id != "" {
					ids = append(ids, id)
				}
			}
		}
	}
	return ids
}

// desktopExec reads a desktop file's Exec line and puts the address in it.
func desktopExec(id, url string) []string {
	for _, d := range dataDirs() {
		b, err := os.ReadFile(filepath.Join(d, "applications", id))
		if err != nil {
			continue
		}
		section := ""
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "[") {
				section = line
				continue
			}
			if section == "[Desktop Entry]" && strings.HasPrefix(line, "Exec=") {
				argv, err := expandExec(strings.TrimPrefix(line, "Exec="), url)
				if err == nil {
					return argv
				}
			}
		}
	}
	return nil
}

// expandExec splits an Exec value and replaces its field codes, as the desktop entry
// specification describes: %u %U %f %F become the address, other codes are dropped.
func expandExec(exec, url string) ([]string, error) {
	var args []string
	var cur strings.Builder
	inQuote, have, used := false, false, false
	flush := func() {
		if have {
			args = append(args, cur.String())
		}
		cur.Reset()
		have = false
	}
	for i := 0; i < len(exec); i++ {
		c := exec[i]
		switch {
		case c == '"':
			inQuote = !inQuote
			have = true
		case c == '\\' && inQuote && i+1 < len(exec):
			i++
			cur.WriteByte(exec[i])
		case c == ' ' && !inQuote:
			flush()
		case c == '%' && i+1 < len(exec):
			i++
			switch exec[i] {
			case 'u', 'U', 'f', 'F':
				cur.WriteString(url)
				have, used = true, true
			case '%':
				cur.WriteByte('%')
				have = true
			}
		default:
			cur.WriteByte(c)
			have = true
		}
	}
	flush()
	if len(args) == 0 {
		return nil, errors.New("empty Exec")
	}
	if !used {
		args = append(args, url)
	}
	return args, nil
}

// launch starts a program detached.
func launch(argv []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
