package fonts

import "embed"

// fontFS embeds every .ttf in this directory. The glob means dropping a new
// cut in (or swapping one) needs no code change here.
//
//go:embed *.ttf
var fontFS embed.FS

// Optional returns the embedded bytes of name (e.g. "Geist-Variable.ttf"),
// or nil when no such file is bundled.
func Optional(name string) []byte {
	b, err := fontFS.ReadFile(name)
	if err != nil {
		return nil
	}
	return b
}
