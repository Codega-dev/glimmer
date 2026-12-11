// genfieldcodec writes a reflection-free field codec for one struct type:
//
//	func lineSetField(item *line, field, text string) error
//
// The function writes text into the item's field named field — the name a
// TreeColumn.Field carries — parsing it to the field's type, and is meant to
// be installed as SliceSource.SetField so a source-backed Tree writes its own
// items. Run it from a //go:generate line in the package that declares the
// type:
//
//	//go:generate go run github.com/ricochet2200/glimmer/cmd/genfieldcodec -type line -out line_fields_gen.go
//
// A field's name is its `glimmer:"name"` struct tag (`glimmer:"-"` skips the
// field), otherwise the Go field name with its first rune lowered. Settable
// kinds, read from go/types underlying types so a named type such as
// `type Cents int` works through a conversion: string, bool, every int and
// uint size, float32 and float64. Any other field is skipped and listed in a
// comment at the top of the generated function. The function is named
// <lowerType>SetField for an unexported type and <Type>SetField for an
// exported one; -func overrides it. The tool fails when the type is not a
// struct, when no field is settable, or when two fields map to one name.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/packages"
)

func main() {
	typ := flag.String("type", "", "struct type to generate the codec for")
	out := flag.String("out", "", "output file, relative to -dir")
	fn := flag.String("func", "", "generated function name (default <type>SetField)")
	dir := flag.String("dir", ".", "package directory")
	flag.Parse()
	if *typ == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "genfieldcodec: -type and -out are required")
		os.Exit(2)
	}
	src, err := generate(*dir, *typ, *fn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "genfieldcodec:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*dir, *out), src, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "genfieldcodec:", err)
		os.Exit(1)
	}
}

// setter is one settable field: its codec name, Go field name, the type
// expression for conversions ("" when the type is the plain builtin) and the
// parse kind.
type setter struct {
	name, goName, conv string
	kind               types.BasicKind
}

// generate loads the package in dir and returns the formatted codec source
// for the struct type typeName. A stale generated file in the package does not
// matter: only the type's declaration is read.
func generate(dir, typeName, funcName string) ([]byte, error) {
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedFiles | packages.NeedImports | packages.NeedDeps, Dir: dir}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, err
	}
	if len(pkgs) != 1 || pkgs[0].Types == nil {
		return nil, fmt.Errorf("type %s: package in %s did not load", typeName, dir)
	}
	pkg := pkgs[0]
	obj := pkg.Types.Scope().Lookup(typeName)
	tn, ok := obj.(*types.TypeName)
	if !ok {
		return nil, fmt.Errorf("type %s: not found in package %s", typeName, pkg.Name)
	}
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return nil, fmt.Errorf("type %s: not a struct", typeName)
	}

	var sets []setter
	var skipped []string
	seen := map[string]string{}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		name := f.Name()
		if tag, has := reflect.StructTag(st.Tag(i)).Lookup("glimmer"); has {
			if tag == "-" {
				continue
			}
			name = tag
		} else {
			r, n := utf8.DecodeRuneInString(name)
			name = string(unicode.ToLower(r)) + name[n:]
		}
		desc := f.Name() + " " + types.TypeString(f.Type(), func(p *types.Package) string { return p.Name() })
		b, isBasic := f.Type().Underlying().(*types.Basic)
		if f.Embedded() || !isBasic || !settableKind(b.Kind()) || (f.Pkg() != nil && !localNamed(f.Type(), pkg.Types)) {
			skipped = append(skipped, desc)
			continue
		}
		if prev, dup := seen[name]; dup {
			return nil, fmt.Errorf("type %s: fields %s and %s both map to %q", typeName, prev, f.Name(), name)
		}
		seen[name] = f.Name()
		conv := ""
		if _, named := f.Type().(*types.Named); named {
			conv = types.TypeString(f.Type(), func(*types.Package) string { return "" })
		}
		sets = append(sets, setter{name: name, goName: f.Name(), conv: conv, kind: b.Kind()})
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("type %s: no settable field", typeName)
	}
	if funcName == "" {
		r, _ := utf8.DecodeRuneInString(typeName)
		if token.IsExported(typeName) {
			funcName = typeName + "SetField"
		} else {
			funcName = string(unicode.ToLower(r)) + typeName[1:] + "SetField"
		}
	}
	return render(pkg.Name, typeName, funcName, sets, skipped)
}

// localNamed reports whether t is a builtin or a named type of pkg, so the
// generated code needs no import beyond fmt, strconv and strings.
func localNamed(t types.Type, pkg *types.Package) bool {
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Pkg() == pkg
	}
	return true
}

func settableKind(k types.BasicKind) bool {
	switch k {
	case types.String, types.Bool,
		types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Float32, types.Float64:
		return true
	}
	return false
}

func bitSize(k types.BasicKind) int {
	switch k {
	case types.Int8, types.Uint8:
		return 8
	case types.Int16, types.Uint16:
		return 16
	case types.Int32, types.Uint32, types.Float32:
		return 32
	case types.Int64, types.Uint64, types.Float64:
		return 64
	}
	return 0
}

var kindNames = map[types.BasicKind]string{
	types.Int: "int", types.Int8: "int8", types.Int16: "int16", types.Int32: "int32", types.Int64: "int64",
	types.Uint: "uint", types.Uint8: "uint8", types.Uint16: "uint16", types.Uint32: "uint32", types.Uint64: "uint64",
	types.Float32: "float32", types.Float64: "float64",
}

func render(pkgName, typeName, funcName string, sets []setter, skipped []string) ([]byte, error) {
	var body bytes.Buffer
	usesStrconv, usesStrings := false, false
	for _, s := range sets {
		fmt.Fprintf(&body, "\tcase %q:\n", s.name)
		target := "it." + s.goName
		wrap := func(expr string) string {
			if s.conv != "" {
				return s.conv + "(" + expr + ")"
			}
			return expr
		}
		switch s.kind {
		case types.String:
			fmt.Fprintf(&body, "\t\t%s = %s\n\t\treturn nil\n", target, wrap("text"))
			continue
		case types.Bool:
			usesStrconv, usesStrings = true, true
			fmt.Fprintf(&body, "\t\tv, err := strconv.ParseBool(strings.TrimSpace(text))\n")
			fmt.Fprintf(&body, "\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t\t}\n", s.name)
			fmt.Fprintf(&body, "\t\t%s = %s\n\t\treturn nil\n", target, wrap("v"))
			continue
		case types.Float32, types.Float64:
			usesStrconv, usesStrings = true, true
			fmt.Fprintf(&body, "\t\tv, err := strconv.ParseFloat(strings.TrimSpace(text), %d)\n", bitSize(s.kind))
			fmt.Fprintf(&body, "\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t\t}\n", s.name)
		case types.Int, types.Int8, types.Int16, types.Int32, types.Int64:
			usesStrconv, usesStrings = true, true
			fmt.Fprintf(&body, "\t\tv, err := strconv.ParseInt(strings.TrimSpace(text), 10, %d)\n", bitSize(s.kind))
			fmt.Fprintf(&body, "\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t\t}\n", s.name)
		default:
			usesStrconv, usesStrings = true, true
			fmt.Fprintf(&body, "\t\tv, err := strconv.ParseUint(strings.TrimSpace(text), 10, %d)\n", bitSize(s.kind))
			fmt.Fprintf(&body, "\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"%s: %%w\", err)\n\t\t}\n", s.name)
		}
		conv := kindNames[s.kind]
		if s.conv != "" {
			conv = s.conv
		}
		fmt.Fprintf(&body, "\t\t%s = %s(v)\n\t\treturn nil\n", target, conv)
	}

	var b bytes.Buffer
	b.WriteString("// Code generated by genfieldcodec; DO NOT EDIT.\n\n")
	fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"fmt\"\n", pkgName)
	if usesStrconv {
		b.WriteString("\t\"strconv\"\n")
	}
	if usesStrings {
		b.WriteString("\t\"strings\"\n")
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "// %s writes text into the field of it named field.\n", funcName)
	fmt.Fprintf(&b, "func %s(it *%s, field, text string) error {\n", funcName, typeName)
	if len(skipped) > 0 {
		fmt.Fprintf(&b, "\t// Skipped (not settable): %s.\n", strings.Join(skipped, "; "))
	}
	b.WriteString("\tswitch field {\n")
	b.Write(body.Bytes())
	b.WriteString("\t}\n")
	fmt.Fprintf(&b, "\treturn fmt.Errorf(\"%s: no settable field %%q\", field)\n}\n", typeName)
	return format.Source(b.Bytes())
}
