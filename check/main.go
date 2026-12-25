// check reads every theme in the folders it is given and fails on one kith would not
// draw: a key it does not know, a base other than light or dark, a color not #rrggbb,
// or a file name other than lowercase letters, digits and dashes. light and dark are
// kith's own and are not taken.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// roles are kith's [gui.theme] roles (config.GUIThemeRoles), every one optional.
var roles = []string{"accent", "background", "surface", "text", "muted", "link", "selection", "unread", "mention",
	"bar", "raised", "border", "unread_text", "mention_text", "badge", "focus", "focus_text"}

var (
	name = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*\.toml$`)
	hex  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func main() {
	bad := 0
	for _, dir := range os.Args[1:] {
		files, err := filepath.Glob(filepath.Join(dir, "*"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, f := range files {
			for _, p := range problems(f) {
				fmt.Printf("%s: %s\n", f, p)
				bad++
			}
		}
	}
	if bad > 0 {
		os.Exit(1)
	}
}

// problems is what is wrong with the theme in file, none when kith draws it.
func problems(file string) []string {
	base := filepath.Base(file)
	var out []string
	if !name.MatchString(base) {
		out = append(out, "the name is not lowercase letters, digits and dashes, ending .toml")
	}
	if n := strings.TrimSuffix(base, ".toml"); n == "light" || n == "dark" {
		out = append(out, "light and dark are kith's own themes")
	}
	var t map[string]any
	if _, err := toml.DecodeFile(file, &t); err != nil {
		return append(out, err.Error())
	}
	if b, _ := t["base"].(string); b != "light" && b != "dark" {
		out = append(out, `base is not "light" or "dark"`)
	}
	known := map[string]bool{"base": true}
	for _, r := range roles {
		known[r] = true
		if v, ok := t[r]; ok {
			if s, _ := v.(string); !hex.MatchString(s) {
				out = append(out, fmt.Sprintf("%s is not a #rrggbb color", r))
			}
		}
	}
	for k := range t {
		if !known[k] {
			out = append(out, "no key "+k)
		}
	}
	return out
}
