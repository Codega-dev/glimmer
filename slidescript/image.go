package slidescript

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	genericImage  = regexp.MustCompile(`(?i)^image\.\w+$`)
	notSlug       = regexp.MustCompile(`[^a-z0-9]+`)
	nameSeparator = regexp.MustCompile(`[-_]+`)
	markdownDest  = regexp.MustCompile(`\]\(([^)]+)\)`)
)

// ImageName makes a file name into a lower-case slug keeping its extension
// (".png" when it has none), numbered past the names in taken.
func ImageName(fileName string, taken map[string]bool) string {
	base, ext := fileName, ".png"
	if dot := strings.LastIndexByte(fileName, '.'); dot > 0 {
		base, ext = fileName[:dot], strings.ToLower(fileName[dot:])
	}
	slug := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(strings.TrimSpace(base)), "-"), "-")
	if slug == "" {
		slug = "image"
	}
	name := slug + ext
	for i := 1; taken[name]; i++ {
		name = slug + "-" + strconv.Itoa(i) + ext
	}
	return name
}

// ImageMarkdown names a picture to be stored under images/ beside the deck and
// gives the markdown that shows it. A pasted picture, with no name or the
// generic "image.png", is named "screenshot" with the extension of mimeType.
func ImageMarkdown(fileName, mimeType string, taken map[string]bool) (name, markdown string) {
	if fileName == "" || genericImage.MatchString(fileName) {
		_, sub, _ := strings.Cut(mimeType, "/")
		if sub = strings.Replace(sub, "jpeg", "jpg", 1); sub == "" {
			sub = "png"
		}
		fileName = "screenshot." + sub
	}
	name = ImageName(fileName, taken)
	stem := name[:strings.LastIndexByte(name, '.')]
	return name, "![" + nameSeparator.ReplaceAllString(stem, " ") + "](images/" + name + ")"
}

// ImagePath is the path of the first image or link in markdown, which is what a
// background wants.
func ImagePath(markdown string) (string, bool) {
	m := markdownDest.FindStringSubmatch(markdown)
	if m == nil {
		return "", false
	}
	return m[1], true
}
