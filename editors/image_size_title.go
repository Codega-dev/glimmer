package editors

import "strings"

// parseImageSizeTitle reports whether title is exactly an image size title:
// "width=N", "height=M", or "width=N height=M", with N and M integers from 1
// to 10000 written without a leading zero. A side that is not given is 0.
func parseImageSizeTitle(title string) (w, h int, ok bool) {
	parts := strings.Split(title, " ")
	switch len(parts) {
	case 1:
		// one side only
	case 2:
		if parts[0] == "" || parts[1] == "" {
			return 0, 0, false
		}
	default:
		return 0, 0, false
	}

	parseSide := func(s, key string) (int, bool) {
		prefix := key + "="
		if !strings.HasPrefix(s, prefix) {
			return 0, false
		}
		num := s[len(prefix):]
		if num == "" {
			return 0, false
		}
		for _, c := range num {
			if c < '0' || c > '9' {
				return 0, false
			}
		}
		if len(num) > 1 && num[0] == '0' {
			return 0, false
		}
		n := 0
		for _, c := range num {
			n = n*10 + int(c-'0')
			if n > 10000 {
				return 0, false
			}
		}
		if n < 1 || n > 10000 {
			return 0, false
		}
		return n, true
	}

	switch len(parts) {
	case 1:
		if n, good := parseSide(parts[0], "width"); good {
			return n, 0, true
		}
		if n, good := parseSide(parts[0], "height"); good {
			return 0, n, true
		}
		return 0, 0, false
	case 2:
		wn, wok := parseSide(parts[0], "width")
		hn, hok := parseSide(parts[1], "height")
		if !wok || !hok {
			return 0, 0, false
		}
		return wn, hn, true
	}
	return 0, 0, false
}

// formatImageSizeTitle is the inverse of parseImageSizeTitle. A side outside
// 1..10000 is treated as not given; (0, 0) gives "".
func formatImageSizeTitle(w, h int) string {
	var parts []string
	if w >= 1 && w <= 10000 {
		parts = append(parts, "width="+itoa(w))
	}
	if h >= 1 && h <= 10000 {
		parts = append(parts, "height="+itoa(h))
	}
	return strings.Join(parts, " ")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [5]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
