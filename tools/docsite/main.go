// Command docsite generates the website in docs, which GitHub Pages serves at
// https://jespino.github.io/digisparkusb/.
//
// The home page and the guide are written by hand, in home.html and guide.html. The examples and the reference
// are extracted from the source code. Run it from the root of the repository
// after changing any of those:
//
//	go run ./tools/docsite
package main

import (
	"bytes"
	"embed"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	module = "github.com/jespino/digisparkusb"
	pkgURL = "https://pkg.go.dev/" + module
	srcURL = "https://github.com/jespino/digisparkusb/blob/main/"
)

//go:embed layout.html
var layout string

//go:embed home.html
var home string

//go:embed guide.html
var guide string

//go:embed examples.html
var examplesPage string

//go:embed reference.html
var referencePage string

//go:embed assets
var assets embed.FS

// The packages and examples, in the order in which they appear on the website.
var (
	packageNames = []string{"digiusb", "cdc", "keyboard", "mouse", "joystick", "vusb"}
	exampleNames = []string{"keyboard", "mouse", "joystick", "echo", "cdc", "pwm"}
)

type example struct {
	Name, URL string
	Doc, Code template.HTML
}

type symbol struct {
	Name, ID  string
	Decl, Doc template.HTML
	URL       string
}

type group struct {
	Title   string
	Symbols []symbol
}

type pkg struct {
	Name, URL string
	Doc       template.HTML
	Groups    []group
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal("docsite: ", err)
	}
}

func run() error {
	data := struct {
		Examples []example
		Packages []pkg
		Signal   signal
	}{Signal: drawSignal()}
	for _, name := range exampleNames {
		e, err := loadExample(name)
		if err != nil {
			return err
		}
		data.Examples = append(data.Examples, e)
	}
	for _, name := range packageNames {
		p, err := loadPackage(name)
		if err != nil {
			return err
		}
		data.Packages = append(data.Packages, p)
	}

	pages := []struct{ file, title, content string }{
		{"index.html", "Home", home},
		{"guide.html", "Guide", guide},
		{"examples.html", "Examples", examplesPage},
		{"reference.html", "Reference", referencePage},
	}
	for _, page := range pages {
		funcs := template.FuncMap{
			"title": func() string { return page.title },
			"pkg":   func(name string) string { return pkgURL + "/" + name },
			"go":    func(code string) template.HTML { return highlight(strings.TrimSpace(code)) },
		}
		t, err := template.New(page.file).Funcs(funcs).Parse(layout)
		if err != nil {
			return err
		}
		if _, err := t.New("content").Parse(page.content); err != nil {
			return err
		}
		var out bytes.Buffer
		if err := t.Execute(&out, data); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join("docs", page.file), out.Bytes(), 0o666); err != nil {
			return err
		}
	}
	// Serve the files as they are, without running Jekyll.
	if err := os.WriteFile("docs/.nojekyll", nil, 0o666); err != nil {
		return err
	}
	return copyAssets()
}

func copyAssets() error {
	return fs.WalkDir(assets, "assets", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join("docs", strings.TrimPrefix(path, "assets"))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o777)
		}
		data, err := assets.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o666)
	})
}

// loadExample splits an example in the package comment and the code.
func loadExample(name string) (example, error) {
	path := "examples/" + name + "/main.go"
	src, err := os.ReadFile(path)
	if err != nil {
		return example{}, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return example{}, err
	}
	code := src[fset.Position(file.Package).Offset:]
	return example{
		Name: name,
		URL:  srcURL + path,
		Doc:  template.HTML(new(doc.Package).HTML(file.Doc.Text())),
		Code: highlight(strings.TrimSpace(string(code))),
	}, nil
}

func loadPackage(name string) (pkg, error) {
	fset := token.NewFileSet()
	paths, err := filepath.Glob(name + "/*.go")
	if err != nil {
		return pkg{}, err
	}
	var files []*ast.File
	for _, path := range paths {
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return pkg{}, err
		}
		files = append(files, file)
	}
	d, err := doc.NewFromFiles(fset, files, module+"/"+name)
	if err != nil {
		return pkg{}, err
	}

	printer := d.Printer()
	printer.HeadingLevel = 3
	printer.HeadingID = func(h *comment.Heading) string { return name + "-" + h.DefaultID() }
	printer.DocLinkURL = func(link *comment.DocLink) string {
		if link.ImportPath == "" {
			return "#" + name + "." + link.Name
		}
		return link.DefaultURL("https://pkg.go.dev")
	}
	html := func(text string) template.HTML {
		return template.HTML(printer.HTML(d.Parser().Parse(text)))
	}
	newSymbol := func(title string, node ast.Node, text string, names ...string) (symbol, error) {
		var decl bytes.Buffer
		if err := format.Node(&decl, fset, node); err != nil {
			return symbol{}, err
		}
		pos := fset.Position(node.Pos())
		return symbol{
			Name: title,
			ID:   name + "." + names[0],
			Decl: highlight(decl.String()),
			Doc:  html(text),
			URL:  fmt.Sprintf("%s%s#L%d", srcURL, filepath.ToSlash(pos.Filename), pos.Line),
		}, nil
	}

	p := pkg{Name: name, URL: pkgURL + "/" + name, Doc: html(d.Doc)}
	var failed error
	add := func(g *group, title string, node ast.Node, text string, names ...string) {
		s, err := newSymbol(title, node, text, names...)
		if err != nil {
			failed = err
		}
		g.Symbols = append(g.Symbols, s)
	}
	values := func(g *group, list []*doc.Value) {
		for _, v := range list {
			title := v.Names[0]
			if len(v.Names) > 1 {
				title += " …"
			}
			add(g, title, v.Decl, v.Doc, v.Names...)
		}
	}
	functions, types, constants := group{Title: "Functions"}, group{Title: "Types"}, group{Title: "Constants"}
	for _, f := range d.Funcs {
		f.Decl.Body, f.Decl.Doc = nil, nil
		add(&functions, f.Name, f.Decl, f.Doc, f.Name)
	}
	values(&constants, d.Consts)
	for _, t := range d.Types {
		t.Decl.Doc = nil
		add(&types, t.Name, t.Decl, t.Doc, t.Name)
		values(&types, t.Consts)
	}
	for _, g := range []group{functions, types, constants} {
		if len(g.Symbols) != 0 {
			p.Groups = append(p.Groups, g)
		}
	}
	return p, failed
}

// highlight converts Go code to HTML with elements for keywords, strings,
// numbers and comments.
func highlight(code string) template.HTML {
	var out strings.Builder
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(code))
	var s scanner.Scanner
	s.Init(file, []byte(code), nil, scanner.ScanComments)
	end := 0
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON && lit != ";" {
			continue // inserted by the scanner
		}
		start := file.Offset(pos)
		if lit == "" {
			lit = tok.String()
		}
		out.WriteString(template.HTMLEscapeString(code[end:start]))
		end = start + len(lit)
		class := ""
		switch {
		case tok == token.COMMENT:
			class = "c"
		case tok == token.STRING || tok == token.CHAR:
			class = "s"
		case tok == token.INT:
			class = "n"
		case tok.IsKeyword():
			class = "k"
		}
		text := template.HTMLEscapeString(lit)
		if class != "" {
			text = `<span class="` + class + `">` + text + `</span>`
		}
		out.WriteString(text)
	}
	out.WriteString(template.HTMLEscapeString(code[end:]))
	return template.HTML(out.String())
}
