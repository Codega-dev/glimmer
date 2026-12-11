package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/cmd/genfieldcodec/testdata/sample"
)

var update = flag.Bool("update", false, "rewrite the checked-in generated files")

const sampleDir = "testdata/sample"

// TestGenerateCodec compares the output for the fixture with the checked-in
// generated files.
func TestGenerateCodec(t *testing.T) {
	for typ, file := range map[string]string{"Line": "line_fields_gen.go", "item": "item_fields_gen.go"} {
		got, err := generate(sampleDir, typ, "")
		if err != nil {
			t.Fatalf("%s: %v", typ, err)
		}
		path := filepath.Join(sampleDir, file)
		if *update {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s: generated code differs from %s (run with -update)", typ, file)
		}
	}
}

// TestGeneratedCodecCompilesAndParses exercises the checked-in generated
// code, which compiles as part of the sample package.
func TestGeneratedCodecCompilesAndParses(t *testing.T) {
	var l sample.Line
	for _, c := range []struct{ field, text string }{
		{"product", " Pen "}, {"qty", " 3 "}, {"small", "-8"}, {"big", "18446744073709551615"},
		{"price", "250"}, {"ratio", " 1.5 "}, {"settled", " true "},
	} {
		if err := sample.LineSetField(&l, c.field, c.text); err != nil {
			t.Fatalf("%s: %v", c.field, err)
		}
	}
	if l.Product != " Pen " || l.Qty != 3 || l.Small != -8 || l.Big != 18446744073709551615 ||
		l.Price != 250 || l.Ratio != 1.5 || !l.Paid {
		t.Fatalf("parsed = %+v", l)
	}
	for _, c := range []struct{ field, text string }{
		{"qty", "x"}, {"small", "300"}, {"big", "-1"}, {"price", "1.5"}, {"ratio", "a"}, {"settled", "maybe"},
	} {
		err := sample.LineSetField(&l, c.field, c.text)
		if err == nil || !strings.HasPrefix(err.Error(), c.field+":") {
			t.Errorf("%s %q: err = %v, want one naming the field", c.field, c.text, err)
		}
	}
	for _, f := range []string{"Tags", "Secret", "secret", "Paid", "nope"} {
		if err := sample.LineSetField(&l, f, "x"); err == nil || !strings.Contains(err.Error(), "no settable field") {
			t.Errorf("field %q: err = %v", f, err)
		}
	}
	name, count, err := sample.SetItem("a", 0, "count", "7")
	if err != nil || name != "a" || count != 7 {
		t.Fatalf("item = %q %d %v", name, count, err)
	}
}

func TestGenerateRejectsDuplicateNames(t *testing.T) {
	if _, err := generate(sampleDir, "dup", ""); err == nil || !strings.Contains(err.Error(), "dup") {
		t.Fatalf("err = %v", err)
	}
}

func TestGenerateRejectsNonStruct(t *testing.T) {
	for _, typ := range []string{"notStruct", "none", "missing"} {
		if _, err := generate(sampleDir, typ, ""); err == nil || !strings.Contains(err.Error(), typ) {
			t.Fatalf("%s: err = %v", typ, err)
		}
	}
}
