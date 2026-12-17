package inputs

import (
	"reflect"
	"strings"
	"testing"
)

func TestQuoteTSVField(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "plain", in: "hello", want: "hello"},
		{name: "newline", in: "a\nb", want: "\"a\nb\""},
		{name: "carriage return", in: "a\rb", want: "\"a\rb\""},
		{name: "tab", in: "a\tb", want: "\"a\tb\""},
		{name: "quote", in: `say "hi"`, want: `"say ""hi"""`},
		{name: "quote only", in: `"`, want: `""""`},
		{name: "mixed", in: "a\tb\nc\"d", want: "\"a\tb\nc\"\"d\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := quoteTSVField(tc.in); got != tc.want {
				t.Errorf("quoteTSVField(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseTSV(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		want [][]string
	}{
		{name: "empty text", in: "", want: [][]string{}},
		{name: "single field", in: "a", want: [][]string{{"a"}}},
		{name: "one row tabs", in: "a\tb", want: [][]string{{"a", "b"}}},
		{name: "two rows", in: "a\tb\nc\td", want: [][]string{{"a", "b"}, {"c", "d"}}},
		{name: "crlf rows", in: "a\tb\r\nc\td", want: [][]string{{"a", "b"}, {"c", "d"}}},
		{name: "crlf inside quotes", in: "\"a\r\nb\"\tc", want: [][]string{{"a\nb", "c"}}},
		{name: "quoted newline", in: "\"a\nb\"\tc", want: [][]string{{"a\nb", "c"}}},
		{name: "quoted tab", in: "\"a\tb\"\tc", want: [][]string{{"a\tb", "c"}}},
		{name: "doubled quote", in: "\"say \"\"hi\"\"\"", want: [][]string{{`say "hi"`}}},
		{name: "text after closing quote", in: "\"a\"xy\tc", want: [][]string{{"axy", "c"}}},
		{name: "text after quote ends at newline", in: "\"a\"x\ny", want: [][]string{{"ax"}, {"y"}}},
		{name: "unclosed quote runs to end", in: "\"a\tb\nc", want: [][]string{{"a\tb\nc"}}},
		{name: "quote not at field start is literal", in: "a\"b\tc", want: [][]string{{`a"b`, "c"}}},
		{name: "empty line holds a zero-field row", in: "a\n\nb", want: [][]string{{"a"}, {}, {"b"}}},
		{name: "leading empty line", in: "\na", want: [][]string{{}, {"a"}}},
		{name: "trailing newline adds no row", in: "a\tb\n", want: [][]string{{"a", "b"}}},
		{name: "empty middle field", in: "a\t\tb", want: [][]string{{"a", "", "b"}}},
		{name: "trailing tab adds empty field", in: "a\t", want: [][]string{{"a", ""}}},
		{name: "quoted empty field", in: "\"\"", want: [][]string{{""}}},
		{name: "row after quoted field", in: "\"a\"\tb\nc", want: [][]string{{"a", "b"}, {"c"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseTSV(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseTSV(%q) = %#v, want %#v", tc.in, got, tc.want)
			}
		})
	}
}

func tsvRoundTripFixture() ([][]string, string) {
	values := [][]string{
		{"a\nb", `say "hi"`},
		{"plain", "tab\there"},
	}
	block := quoteTSVField(values[0][0]) + "\t" + quoteTSVField(values[0][1]) + "\n" +
		quoteTSVField(values[1][0]) + "\t" + quoteTSVField(values[1][1])
	return values, block
}

func TestTSVBlockRoundTrips(t *testing.T) {
	values, block := tsvRoundTripFixture()
	if !strings.Contains(block, "\"a\nb\"") || !strings.Contains(block, `"say ""hi"""`) {
		t.Fatalf("block %q should quote the multiline and quoted values", block)
	}
	if got := parseTSV(block); !reflect.DeepEqual(got, values) {
		t.Errorf("parseTSV(%q) = %#v, want %#v", block, got, values)
	}
}
