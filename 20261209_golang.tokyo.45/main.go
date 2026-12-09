// Command slides renders the Go snippets of the slides with prettygo and writes
// them into index.html.
//
// Each file in snippets/ is a Go package with the build tag "slides". The tag
// keeps the snippets out of ./... in the normal test and lint runs. A region
// starts with a line "// #region NAME" and ends with a line "// #endregion".
// Inside a region, the lines from "// #skip" to "// #endskip" show as 1 line
// "// ..." on the slide, for example the error checks of a setup. In
// index.html, the region NAME replaces the content of each element
// <pre class="pg" data-snippet="NAME">, also with more classes. Run the
// command in this directory:
//
//	go run .
//
// The snippets use the dokime modules of a local checkout. The replace
// directives in go.mod point to ../../dokime, thus the dokime repository must
// be next to this repository.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/sollniss/prettygo/highlight"
	"github.com/sollniss/prettygo/printer"
	"golang.org/x/tools/go/packages"
)

const (
	buildTag  = "slides"
	htmlFile  = "index.html"
	snippetGl = "snippets/*/*.go"
)

// snippetElem matches a <pre class="pg" data-snippet="NAME"> element and its
// content.
var snippetElem = regexp.MustCompile(`(?s)(<pre class="pg(?: [^"]*)?"[^>]*\sdata-snippet="([^"]+)"[^>]*>).*?(</pre>)`)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "slides:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	// highlight.AnalyzeFile loads the package with the go command, so the
	// build tag must be in GOFLAGS.
	if err := os.Setenv("GOFLAGS", strings.TrimSpace(os.Getenv("GOFLAGS")+" -tags="+buildTag)); err != nil {
		return err
	}
	if err := typeCheck(ctx); err != nil {
		return err
	}

	files, err := filepath.Glob(snippetGl)
	if err != nil {
		return err
	}
	regions := map[string]string{}
	for _, f := range files {
		if err = renderFile(ctx, f, regions); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}

	page, err := os.ReadFile(htmlFile)
	if err != nil {
		return err
	}
	used := map[string]bool{}
	var missing []string
	out := snippetElem.ReplaceAllFunc(page, func(m []byte) []byte {
		sub := snippetElem.FindSubmatch(m)
		name := string(sub[2])
		code, ok := regions[name]
		if !ok {
			missing = append(missing, name)
			return m
		}
		used[name] = true
		return []byte(string(sub[1]) + code + string(sub[3]))
	})
	if len(missing) > 0 {
		return fmt.Errorf("%s uses unknown snippets: %s", htmlFile, strings.Join(missing, ", "))
	}
	var unused []string
	for name := range regions {
		if !used[name] {
			unused = append(unused, name)
		}
	}
	if len(unused) > 0 {
		sort.Strings(unused)
		fmt.Fprintln(os.Stderr, "slides: unused snippets:", strings.Join(unused, ", "))
	}
	return os.WriteFile(htmlFile, out, 0o644) //nolint:gosec // The page is not secret.
}

// typeCheck fails if a snippet does not compile, so the slides show only code
// that works with the current API.
func typeCheck(ctx context.Context) error {
	cfg := &packages.Config{
		Context: ctx,
		Mode: packages.NeedName | packages.NeedImports | packages.NeedDeps |
			packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo,
	}
	pkgs, err := packages.Load(cfg, "./snippets/...")
	if err != nil {
		return err
	}
	if len(pkgs) == 0 {
		return errors.New("no snippet packages found")
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		return fmt.Errorf("%d errors in the snippets", n)
	}
	return nil
}

// renderFile highlights the file and adds each of its regions to regions.
func renderFile(ctx context.Context, file string, regions map[string]string) error {
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	tokens, content, err := highlight.AnalyzeFile(ctx, abs)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	err = printer.New(&buf).Print(content, tokens,
		printer.WithOutputSemTokens(true),
		printer.WithOutputHLJSClasses(false),
	)
	if err != nil {
		return err
	}

	// The printer keeps each newline of the source, so line i of the HTML is
	// line i of the source.
	src := strings.Split(string(content), "\n")
	html := strings.Split(buf.String(), "\n")
	if len(src) != len(html) {
		return fmt.Errorf("source has %d lines, HTML has %d", len(src), len(html))
	}

	name, start := "", 0
	for i, line := range src {
		marker := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(marker, "// #region "):
			if name != "" {
				return fmt.Errorf("line %d: region %q starts inside region %q", i+1, marker, name)
			}
			name, start = strings.TrimPrefix(marker, "// #region "), i+1
		case marker == "// #endregion":
			if name == "" {
				return fmt.Errorf("line %d: #endregion without #region", i+1)
			}
			if _, dup := regions[name]; dup {
				return fmt.Errorf("line %d: region %q exists twice", i+1, name)
			}
			var code string
			code, err = renderRegion(src[start:i], html[start:i])
			if err != nil {
				return fmt.Errorf("region %q: %w", name, err)
			}
			regions[name] = code
			name = ""
		}
	}
	if name != "" {
		return fmt.Errorf("region %q has no #endregion", name)
	}
	return nil
}

// The lines from skipStart to skipEnd show as 1 line "// ..." on the slide.
const (
	skipStart = "// #skip"
	skipEnd   = "// #endskip"
	skipHTML  = "<span class='semtok-comment'>// ...</span>"
)

// skipLines replaces each block from skipStart to skipEnd with 1 line "// ..."
// that has the indentation of the skipStart line.
func skipLines(src, html []string) (outSrc, outHTML []string, err error) {
	skipping := false
	for i, line := range src {
		switch strings.TrimSpace(line) {
		case skipStart:
			if skipping {
				return nil, nil, fmt.Errorf("%s inside %s", skipStart, skipStart)
			}
			skipping = true
			indent := line[:len(line)-len(strings.TrimLeft(line, "\t"))]
			outSrc = append(outSrc, line)
			outHTML = append(outHTML, indent+skipHTML)
		case skipEnd:
			if !skipping {
				return nil, nil, fmt.Errorf("%s without %s", skipEnd, skipStart)
			}
			skipping = false
		default:
			if !skipping {
				outSrc = append(outSrc, line)
				outHTML = append(outHTML, html[i])
			}
		}
	}
	if skipping {
		return nil, nil, fmt.Errorf("%s without %s", skipStart, skipEnd)
	}
	return outSrc, outHTML, nil
}

// renderRegion returns the lines as an <ol> with 1 <li> for each line. It
// replaces the skipped blocks, and removes the indentation that all lines have
// in common, and blank lines at the start and the end.
func renderRegion(src, html []string) (string, error) {
	src, html, err := skipLines(src, html)
	if err != nil {
		return "", err
	}
	for len(src) > 0 && strings.TrimSpace(src[0]) == "" {
		src, html = src[1:], html[1:]
	}
	for len(src) > 0 && strings.TrimSpace(src[len(src)-1]) == "" {
		src, html = src[:len(src)-1], html[:len(html)-1]
	}

	indent := -1
	for _, line := range src {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n := len(line) - len(strings.TrimLeft(line, "\t"))
		if indent < 0 || n < indent {
			indent = n
		}
	}

	var b strings.Builder
	b.WriteString("<code><ol>")
	for _, line := range html {
		// Whitespace is never part of a token, so the indentation is at
		// the start of the HTML line too.
		for range indent {
			line = strings.TrimPrefix(line, "\t")
		}
		b.WriteString("<li>")
		b.WriteString(line)
		b.WriteString("</li>")
	}
	b.WriteString("</ol></code>")
	return b.String(), nil
}
