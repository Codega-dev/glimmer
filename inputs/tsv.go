package inputs

import "strings"

// quoteTSVField quotes s only when it holds a character that would otherwise
// break a tab-separated block: newline, carriage return, tab or quote. Inner
// quotes are doubled so parseTSV reads the value back unchanged.
func quoteTSVField(s string) string {
	if !strings.ContainsAny(s, "\n\r\t\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// parseTSV reads the clipboard's tab-separated rows. A field beginning with a
// quote may contain newlines and tabs, with "" standing for one quote; text
// after the closing quote is kept as part of the field, and an unclosed quote
// runs to the end of the text. An empty line still occupies a row while a
// trailing newline does not add one.
func parseTSV(text string) [][]string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if text == "" {
		return [][]string{}
	}
	var rows [][]string
	i, n := 0, len(text)
	for i < n {
		if text[i] == '\n' {
			rows = append(rows, []string{})
			i++
			continue
		}
		var row []string
		for {
			var b strings.Builder
			if i < n && text[i] == '"' {
				i++ // opening quote
				closed := false
				for i < n {
					if text[i] == '"' {
						if i+1 < n && text[i+1] == '"' {
							b.WriteByte('"')
							i += 2
							continue
						}
						i++
						closed = true
						break
					}
					b.WriteByte(text[i])
					i++
				}
				if closed {
					for i < n && text[i] != '\t' && text[i] != '\n' {
						b.WriteByte(text[i])
						i++
					}
				}
			} else {
				for i < n && text[i] != '\t' && text[i] != '\n' {
					b.WriteByte(text[i])
					i++
				}
			}
			row = append(row, b.String())
			if i < n && text[i] == '\t' {
				i++
				if i == n {
					row = append(row, "")
					break
				}
				continue
			}
			break
		}
		rows = append(rows, row)
		if i < n && text[i] == '\n' {
			i++
		}
	}
	return rows
}
