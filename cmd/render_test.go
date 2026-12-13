package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestRenderer creates a renderer with the built-in fonts and a first page
func newTestRenderer(t *testing.T) *pdfRenderer {
	t.Helper()

	renderer, err := newPDFRenderer(generateOptions{language: "en"})
	if err != nil {
		t.Fatalf("Failed to create renderer: %v", err)
	}
	renderer.pdf.AddPage()
	return renderer
}

// checkNoPDFError fails the test if fpdf recorded an error
func checkNoPDFError(t *testing.T, renderer *pdfRenderer) {
	t.Helper()

	if renderer.pdf.Err() {
		t.Fatalf("Unexpected PDF error: %v", renderer.pdf.Error())
	}
}

// writeTestMarkdown writes markdown content to a file in a temporary directory
func writeTestMarkdown(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("Failed to write test markdown: %v", err)
	}
	return path
}

// TestExtractTitleFromMarkdown tests extraction of the first H1 heading
func TestExtractTitleFromMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{"first line", "# My Book\n\nText", "My Book"},
		{"after other content", "Intro\n\n## Section\n# Title Here\n# Second", "Title Here"},
		{"indented heading", "   # Indented  \n", "Indented"},
		{"no h1", "## Only H2\n### H3\nText", ""},
		{"hash without space", "#NoSpace\n", ""},
		{"empty", "", ""},
		{"cjk title", "# 日本語のタイトル\n", "日本語のタイトル"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractTitleFromMarkdown(tt.content)
			if result != tt.expected {
				t.Errorf("extractTitleFromMarkdown() = %q, expected %q", result, tt.expected)
			}
		})
	}
}

// TestValidateGenerateOptions tests validation of input and output files
func TestValidateGenerateOptions(t *testing.T) {
	tmpDir := t.TempDir()
	mdFile := writeTestMarkdown(t, tmpDir, "input.md", "# Title\n")
	existingPDF := filepath.Join(tmpDir, "existing.pdf")
	if err := os.WriteFile(existingPDF, []byte("%PDF"), 0600); err != nil {
		t.Fatalf("Failed to write existing PDF: %v", err)
	}
	newPDF := filepath.Join(tmpDir, "new.pdf")

	tests := []struct {
		name        string
		options     generateOptions
		expectedErr string
	}{
		{
			name:        "missing markdown file",
			options:     generateOptions{markdownFilename: filepath.Join(tmpDir, "missing.md"), pdfFilename: newPDF},
			expectedErr: "does not exist",
		},
		{
			name:        "existing PDF without overwrite",
			options:     generateOptions{markdownFilename: mdFile, pdfFilename: existingPDF},
			expectedErr: "already exists",
		},
		{
			name:    "existing PDF with overwrite",
			options: generateOptions{markdownFilename: mdFile, pdfFilename: existingPDF, overwrite: true},
		},
		{
			name:    "new PDF",
			options: generateOptions{markdownFilename: mdFile, pdfFilename: newPDF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGenerateOptions(tt.options)
			if tt.expectedErr == "" {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.expectedErr) {
				t.Errorf("Expected error containing %q, got %v", tt.expectedErr, err)
			}
		})
	}
}

// TestSetMetadata tests that setting metadata does not produce a PDF error
func TestSetMetadata(t *testing.T) {
	renderer := newTestRenderer(t)
	renderer.setMetadata("Title", "Author", "en")
	renderer.setMetadata("Title without author", "", "ja")
	checkNoPDFError(t, renderer)
}

// TestRenderCoverPage tests cover pages with and without author and bold font
func TestRenderCoverPage(t *testing.T) {
	renderer, err := newPDFRenderer(generateOptions{language: "en"})
	if err != nil {
		t.Fatalf("Failed to create renderer: %v", err)
	}

	renderer.renderCoverPage("Title", "Author")
	renderer.hasBoldFont = false
	renderer.renderCoverPage("Title", "")
	checkNoPDFError(t, renderer)

	if pages := renderer.pdf.PageNo(); pages != 2 {
		t.Errorf("Expected 2 pages, got %d", pages)
	}
}

// TestRenderElementAllTags tests rendering of every supported element type
func TestRenderElementAllTags(t *testing.T) {
	elements := []htmlElement{
		{tag: "h1", content: "Heading 1"},
		{tag: "h2", content: "Heading 2"},
		{tag: "h3", content: "Heading 3"},
		{tag: "h4", content: "Heading 4"},
		{tag: "h5", content: "Heading 5"},
		{tag: "h6", content: "Heading 6"},
		{tag: "p", content: "Paragraph with <strong>bold</strong> &amp; entity"},
		{tag: "p", content: "   "},
		{tag: "pre", content: "func main() {\n\tfmt.Println(&quot;hi&quot;)\n}"},
		{tag: "blockquote", content: "<p>Quoted</p>"},
		{tag: "ul", content: "<li>Unordered</li>"},
		{tag: "ol", content: "<li>Ordered</li>"},
		{tag: "table", content: "<tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr>"},
		{tag: "hr"},
		{tag: "br"},
		{tag: "text", content: "Plain text"},
		{tag: "text", content: "  \n "},
		{tag: "unknown", content: "Ignored"},
	}

	renderer := newTestRenderer(t)
	for _, elem := range elements {
		renderer.renderElement(elem)
	}
	checkNoPDFError(t, renderer)
}

// TestRenderHeadingWithoutBold tests headings when no bold font is available
func TestRenderHeadingWithoutBold(t *testing.T) {
	renderer := newTestRenderer(t)
	renderer.hasBoldFont = false
	renderer.renderHeading("<em>Heading</em> &lt;1&gt;", 1)
	checkNoPDFError(t, renderer)
}

// TestRenderBlockquoteWithoutItalic tests blockquotes when no italic font is available
func TestRenderBlockquoteWithoutItalic(t *testing.T) {
	renderer := newTestRenderer(t)
	renderer.hasItalicFont = false
	renderer.renderBlockquote("<p>Quote</p>")
	checkNoPDFError(t, renderer)
}

// TestRenderCodeBlock tests code block rendering and that the cursor advances
func TestRenderCodeBlock(t *testing.T) {
	renderer := newTestRenderer(t)
	startY := renderer.pdf.GetY()

	renderer.renderCodeBlock("line 1\nline 2\n&lt;tag&gt;\n")
	checkNoPDFError(t, renderer)

	if renderer.pdf.GetY() <= startY {
		t.Errorf("Expected Y to advance from %.2f, got %.2f", startY, renderer.pdf.GetY())
	}
	if pages := renderer.pdf.PageNo(); pages != 1 {
		t.Errorf("Expected code block to fit on 1 page, got %d pages", pages)
	}
}

// TestRenderCodeBlockPageBreak tests that a code block near the page bottom starts a new page
func TestRenderCodeBlockPageBreak(t *testing.T) {
	renderer := newTestRenderer(t)
	renderer.pdf.SetY(renderer.pageHeight - renderer.bottomMargin - 10)

	renderer.renderCodeBlock("a\nb\nc\nd\ne")
	checkNoPDFError(t, renderer)

	if pages := renderer.pdf.PageNo(); pages != 2 {
		t.Errorf("Expected a page break to 2 pages, got %d", pages)
	}
}

// TestRenderTable tests table rendering variants
func TestRenderTable(t *testing.T) {
	tests := []struct {
		name    string
		content string
		bold    bool
		moveY   bool
	}{
		{
			name:    "header and data rows",
			content: "<thead><tr><th>Name</th><th align=\"right\">Qty</th></tr></thead><tbody><tr><td><code>a</code></td><td>1 &amp; 2</td></tr></tbody>",
			bold:    true,
			moveY:   true,
		},
		{
			name:    "header without bold font",
			content: "<tr><th>Name</th></tr><tr><td>Value</td></tr>",
			moveY:   true,
		},
		{
			name:    "data rows only",
			content: "<tr><td>1</td><td>2</td><td>3</td></tr><tr><td>4</td><td>5</td><td>6</td></tr>",
			bold:    true,
			moveY:   true,
		},
		{
			name:    "no rows",
			content: "<caption>Empty</caption>",
			bold:    true,
		},
		{
			name:    "row without cells",
			content: "<tr></tr>",
			bold:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			renderer := newTestRenderer(t)
			renderer.hasBoldFont = tt.bold
			startY := renderer.pdf.GetY()

			renderer.renderTable(tt.content)
			checkNoPDFError(t, renderer)

			// Every table adds leading spacing; rendered rows add more than that
			minAdvance := 4.0
			if tt.moveY {
				minAdvance = 4.0 + 8.0
			}
			if advance := renderer.pdf.GetY() - startY; advance < minAdvance {
				t.Errorf("Expected Y to advance by at least %.1f, got %.2f", minAdvance, advance)
			}
		})
	}
}

// TestRenderHorizontalRule tests that a horizontal rule advances the cursor
func TestRenderHorizontalRule(t *testing.T) {
	renderer := newTestRenderer(t)
	startY := renderer.pdf.GetY()

	renderer.renderHorizontalRule()
	checkNoPDFError(t, renderer)

	if advance := renderer.pdf.GetY() - startY; advance < 12 {
		t.Errorf("Expected Y to advance by at least 12, got %.2f", advance)
	}
}

// TestParseHTMLElementsAllTags tests parsing of attributes, tables, rules and unclosed tags
func TestParseHTMLElementsAllTags(t *testing.T) {
	htmlStr := `<h2 id="section">Section</h2>
<table>
<tr><th>A</th></tr>
</table>
<hr />
<br>
<p>Unclosed paragraph`

	elements := parseHTMLElements(htmlStr)

	expectedTags := []string{"h2", "table", "hr", "br"}
	if len(elements) != len(expectedTags) {
		t.Fatalf("Expected %d elements, got %d: %+v", len(expectedTags), len(elements), elements)
	}
	for i, tag := range expectedTags {
		if elements[i].tag != tag {
			t.Errorf("Element %d: expected tag %q, got %q", i, tag, elements[i].tag)
		}
	}
	if elements[0].attributes["id"] != "section" {
		t.Errorf("Expected id attribute 'section', got %q", elements[0].attributes["id"])
	}
}

// TestParseAttributes tests parsing of HTML attributes
func TestParseAttributes(t *testing.T) {
	attrs := parseAttributes(` id="intro" class='lead' data-x="1" disabled`)

	expected := map[string]string{"id": "intro", "class": "lead", "x": "1"}
	if len(attrs) != len(expected) {
		t.Errorf("Expected %d attributes, got %d: %v", len(expected), len(attrs), attrs)
	}
	for key, value := range expected {
		if attrs[key] != value {
			t.Errorf("Expected attribute %q = %q, got %q", key, value, attrs[key])
		}
	}

	if attrs := parseAttributes(""); len(attrs) != 0 {
		t.Errorf("Expected no attributes, got %v", attrs)
	}
}

// TestLoadFontsCustomFontNotFound tests the error for a missing custom font
func TestLoadFontsCustomFontNotFound(t *testing.T) {
	_, err := newPDFRenderer(generateOptions{fontPath: filepath.Join(t.TempDir(), "missing.ttf")})
	if err == nil || !strings.Contains(err.Error(), "font file not found") {
		t.Errorf("Expected font not found error, got %v", err)
	}
}

// TestLoadFontsCustomFontInvalid tests the error for a custom font that is not a valid font
func TestLoadFontsCustomFontInvalid(t *testing.T) {
	fontPath := filepath.Join(t.TempDir(), "invalid.ttf")
	if err := os.WriteFile(fontPath, []byte("not a font"), 0600); err != nil {
		t.Fatalf("Failed to write font file: %v", err)
	}

	_, err := newPDFRenderer(generateOptions{fontPath: fontPath})
	if err == nil || !strings.Contains(err.Error(), "failed to add font") {
		t.Errorf("Expected failed to add font error, got %v", err)
	}
}

// TestLoadFontsCustomFont tests rendering with a valid custom TTF font
func TestLoadFontsCustomFont(t *testing.T) {
	fontPath := findTestTTFFont(t)

	renderer, err := newPDFRenderer(generateOptions{fontPath: fontPath, language: "en"})
	if err != nil {
		t.Fatalf("Failed to create renderer: %v", err)
	}
	if renderer.fontFamily != "CustomFont" {
		t.Errorf("Expected font family CustomFont, got %q", renderer.fontFamily)
	}
	if renderer.hasBoldFont || renderer.hasItalicFont {
		t.Error("Expected custom font without bold and italic variants")
	}

	renderer.renderCoverPage("Custom font", "Author")
	renderer.renderHTML("<h1>Heading</h1><p>Text</p><blockquote>Quote</blockquote><table><tr><th>A</th></tr></table>")
	checkNoPDFError(t, renderer)
}

// TestLoadFontsCJKWithoutFont tests that a CJK language without a known font falls back to Helvetica
func TestLoadFontsCJKWithoutFont(t *testing.T) {
	// "zhx" is treated as a CJK language but has no font preferences
	renderer, err := newPDFRenderer(generateOptions{language: "zhx"})
	if err != nil {
		t.Fatalf("Failed to create renderer: %v", err)
	}
	if renderer.fontFamily != "Helvetica" {
		t.Errorf("Expected fallback font Helvetica, got %q", renderer.fontFamily)
	}
}

// TestLoadFontsCJKDiscovered tests loading a discovered CJK font with a bold variant
func TestLoadFontsCJKDiscovered(t *testing.T) {
	ttf := findTestTTFFont(t)

	home := t.TempDir()
	t.Setenv("HOME", home)
	fontDir := userFontDir(t, home)
	if err := os.MkdirAll(fontDir, 0750); err != nil {
		t.Fatalf("Failed to create font directory: %v", err)
	}
	copyFile(t, ttf, filepath.Join(fontDir, "NotoSansHK-Regular.ttf"))
	copyFile(t, ttf, filepath.Join(fontDir, "NotoSansHK-Bold.ttf"))

	renderer, err := newPDFRenderer(generateOptions{language: "zh-HK"})
	if err != nil {
		t.Fatalf("Failed to create renderer: %v", err)
	}
	if renderer.fontFamily != "NotoSansHK" {
		t.Errorf("Expected font family NotoSansHK, got %q", renderer.fontFamily)
	}
	if renderer.hasItalicFont {
		t.Error("Expected CJK font without italic variant")
	}

	renderer.renderCoverPage("標題", "作者")
	renderer.renderHTML("<p>香港</p>")
	checkNoPDFError(t, renderer)
}

// TestCreatePDF tests PDF creation end to end
func TestCreatePDF(t *testing.T) {
	pdfFile := filepath.Join(t.TempDir(), "out.pdf")
	options := generateOptions{pdfFilename: pdfFile, author: "Author", language: "en"}

	if err := createPDF("Title", "<h1>Title</h1><p>Body</p>", options); err != nil {
		t.Fatalf("Failed to create PDF: %v", err)
	}

	content, err := os.ReadFile(pdfFile)
	if err != nil {
		t.Fatalf("Failed to read PDF: %v", err)
	}
	if !strings.HasPrefix(string(content), "%PDF-") {
		t.Errorf("Expected PDF header, got %q", string(content[:min(len(content), 8)]))
	}
}

// TestCreatePDFInvalidFont tests that a renderer error is returned by createPDF
func TestCreatePDFInvalidFont(t *testing.T) {
	tmpDir := t.TempDir()
	options := generateOptions{
		pdfFilename: filepath.Join(tmpDir, "out.pdf"),
		fontPath:    filepath.Join(tmpDir, "missing.ttf"),
	}

	if err := createPDF("Title", "<p>Body</p>", options); err == nil {
		t.Error("Expected an error for a missing font")
	}
	if fileExists(options.pdfFilename) {
		t.Error("Expected no PDF to be written")
	}
}

// runGenerateCommand runs the root command with the given arguments,
// restoring the global generate options afterwards
func runGenerateCommand(t *testing.T, args ...string) error {
	t.Helper()

	// Keep configuration lookup inside the temporary directory
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	saved := generateOps
	t.Cleanup(func() {
		generateOps = saved
		rootCmd.SetArgs(nil)
	})
	resetGenerateFlags(t)
	t.Cleanup(func() { resetGenerateFlags(t) })

	rootCmd.SetArgs(append([]string{"generate"}, args...))
	return rootCmd.Execute()
}

// resetGenerateFlags restores the generate flags to their defaults so that
// values and required flag state do not leak between command executions
func resetGenerateFlags(t *testing.T) {
	t.Helper()

	for _, name := range []string{"input", "output", "overwrite", "title", "author", "language", "font"} {
		f := generateCmd.Flags().Lookup(name)
		if f == nil {
			t.Fatalf("Flag %s not found", name)
		}
		if err := f.Value.Set(f.DefValue); err != nil {
			t.Fatalf("Failed to reset flag %s: %v", name, err)
		}
		f.Changed = false
	}
}

// TestGenerateCommand tests the generate command with titles from flag, heading and filename
func TestGenerateCommand(t *testing.T) {
	tests := []struct {
		name          string
		content       string
		args          []string
		expectedTitle string
	}{
		{
			name:          "title from flag",
			content:       "# Heading\n\nText",
			args:          []string{"-t", "Flag Title", "-a", "Author"},
			expectedTitle: "Flag Title",
		},
		{
			name:          "title from heading",
			content:       "Intro\n\n# Heading Title\n\n- a\n- b\n\n```\ncode\n```\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n---\n\n> quote\n",
			expectedTitle: "Heading Title",
		},
		{
			name:          "title from filename",
			content:       "## No H1\n\nText",
			expectedTitle: "my_document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			mdFile := writeTestMarkdown(t, tmpDir, "my_document.md", tt.content)
			pdfFile := filepath.Join(tmpDir, "my_document.pdf")

			args := append([]string{"-i", mdFile, "-o", pdfFile, "-l", "en"}, tt.args...)
			if err := runGenerateCommand(t, args...); err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			content, err := os.ReadFile(pdfFile)
			if err != nil {
				t.Fatalf("Failed to read PDF: %v", err)
			}
			if !strings.HasPrefix(string(content), "%PDF-") {
				t.Error("Expected a PDF file")
			}
			// fpdf writes the UTF-16 encoded title into the document information
			if !strings.Contains(string(content), "/Title") {
				t.Error("Expected a title in the PDF metadata")
			}
		})
	}
}

// TestGenerateCommandExistingOutput tests overwrite handling of the generate command
func TestGenerateCommandExistingOutput(t *testing.T) {
	tmpDir := t.TempDir()
	mdFile := writeTestMarkdown(t, tmpDir, "doc.md", "# Doc\n")
	pdfFile := filepath.Join(tmpDir, "doc.pdf")
	if err := os.WriteFile(pdfFile, []byte("old"), 0600); err != nil {
		t.Fatalf("Failed to write existing PDF: %v", err)
	}

	err := runGenerateCommand(t, "-i", mdFile, "-o", pdfFile)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("Expected already exists error, got %v", err)
	}

	if err := runGenerateCommand(t, "-i", mdFile, "-o", pdfFile, "-f"); err != nil {
		t.Fatalf("Expected overwrite to succeed, got %v", err)
	}
	content, err := os.ReadFile(pdfFile)
	if err != nil {
		t.Fatalf("Failed to read PDF: %v", err)
	}
	if !strings.HasPrefix(string(content), "%PDF-") {
		t.Error("Expected the existing file to be overwritten with a PDF")
	}
}

// TestGenerateCommandErrors tests error paths of the generate command
func TestGenerateCommandErrors(t *testing.T) {
	tmpDir := t.TempDir()
	mdFile := writeTestMarkdown(t, tmpDir, "doc.md", "# Doc\n")
	unreadable := writeTestMarkdown(t, tmpDir, "unreadable.md", "# Unreadable\n")
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatalf("Failed to change file mode: %v", err)
	}
	_, readErr := os.ReadFile(unreadable)

	tests := []struct {
		name        string
		args        []string
		expectedErr string
	}{
		{
			name:        "missing required flags",
			args:        []string{},
			expectedErr: "required flag",
		},
		{
			name:        "missing input file",
			args:        []string{"-i", filepath.Join(tmpDir, "missing.md"), "-o", filepath.Join(tmpDir, "a.pdf")},
			expectedErr: "does not exist",
		},
		{
			name:        "unreadable input file",
			args:        []string{"-i", unreadable, "-o", filepath.Join(tmpDir, "b.pdf")},
			expectedErr: "failed to read markdown file",
		},
		{
			name:        "missing custom font",
			args:        []string{"-i", mdFile, "-o", filepath.Join(tmpDir, "c.pdf"), "--font", filepath.Join(tmpDir, "missing.ttf")},
			expectedErr: "failed to create PDF",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "unreadable input file" && readErr == nil {
				t.Skip("File permissions are not enforced for this user")
			}
			err := runGenerateCommand(t, tt.args...)
			if err == nil || !strings.Contains(err.Error(), tt.expectedErr) {
				t.Errorf("Expected error containing %q, got %v", tt.expectedErr, err)
			}
		})
	}
}

// TestExecute tests that Execute runs the root command without exiting
func TestExecute(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	t.Cleanup(func() { rootCmd.SetArgs(nil) })
	rootCmd.SetArgs([]string{"--help"})
	rootCmd.SetOut(&strings.Builder{})
	t.Cleanup(func() { rootCmd.SetOut(nil) })

	Execute()
}

// TestParseHTMLElementsCodeBlock tests that <pre> is parsed as a code block, not as <p>
func TestParseHTMLElementsCodeBlock(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		tags     []string
		contents []string
	}{
		{
			name:     "code block with language",
			input:    "<pre><code class=\"language-go\">x := 1\n</code></pre>",
			tags:     []string{"pre"},
			contents: []string{"x := 1\n"},
		},
		{
			name:     "code block between paragraphs",
			input:    "<p>before</p>\n<pre><code>code</code></pre>\n<p>after</p>",
			tags:     []string{"p", "pre", "p"},
			contents: []string{"before", "code", "after"},
		},
		{
			name:     "paragraph with attribute",
			input:    `<p class="x">text</p>`,
			tags:     []string{"p"},
			contents: []string{"text"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			elements := parseHTMLElements(tt.input)
			if len(elements) != len(tt.tags) {
				t.Fatalf("Expected %d elements, got %d: %+v", len(tt.tags), len(elements), elements)
			}
			for i := range tt.tags {
				if elements[i].tag != tt.tags[i] {
					t.Errorf("Element %d: expected tag %q, got %q", i, tt.tags[i], elements[i].tag)
				}
				if elements[i].content != tt.contents[i] {
					t.Errorf("Element %d: expected content %q, got %q", i, tt.contents[i], elements[i].content)
				}
			}
		})
	}

	t.Run("attribute is kept", func(t *testing.T) {
		elements := parseHTMLElements(`<p class="x">text</p>`)
		if len(elements) != 1 || elements[0].attributes["class"] != "x" {
			t.Errorf("Expected class attribute 'x', got %+v", elements)
		}
	})
}
