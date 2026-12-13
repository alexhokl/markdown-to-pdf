package cmd

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// findTestTTFFont returns the path of a TrueType font shipped with the
// go-pdf/fpdf module, copied into a temporary directory, or skips the test
// if it cannot be located
func findTestTTFFont(t *testing.T) string {
	t.Helper()

	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/go-pdf/fpdf").Output()
	if err != nil {
		t.Skipf("Unable to locate fpdf module: %v", err)
	}
	src := filepath.Join(strings.TrimSpace(string(out)), "font", "DejaVuSansCondensed.ttf")
	if !fileExists(src) {
		t.Skipf("Test font not found: %s", src)
	}

	dst := filepath.Join(t.TempDir(), "DejaVuSansCondensed.ttf")
	copyFile(t, src, dst)
	return dst
}

// copyFile copies src to dst, failing the test on error
func copyFile(t *testing.T, src, dst string) {
	t.Helper()

	in, err := os.Open(filepath.Clean(src))
	if err != nil {
		t.Fatalf("Failed to open %s: %v", src, err)
	}
	defer func() { _ = in.Close() }()

	out, err := os.Create(filepath.Clean(dst))
	if err != nil {
		t.Fatalf("Failed to create %s: %v", dst, err)
	}

	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		t.Fatalf("Failed to copy %s to %s: %v", src, dst, err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("Failed to close %s: %v", dst, err)
	}
}

// TestNormalizeLanguageCode tests normalisation of language code variants
func TestNormalizeLanguageCode(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"en", "en"},
		{"EN", "en"},
		{"zh-CN", "zh"},
		{"zh_cn", "zh"},
		{"zh-Hans", "zh"},
		{"zh-TW", "zh-TW"},
		{"zh_tw", "zh-TW"},
		{"zh-Hant", "zh-TW"},
		{"zh-HK", "zh-HK"},
		{"zh_hk", "zh-HK"},
		{"jp", "ja"},
		{"ja", "ja"},
		{"kr", "ko"},
		{"ko", "ko"},
		{"fr-CA", "fr-ca"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizeLanguageCode(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeLanguageCode(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestIsCJKLanguage tests detection of CJK language codes
func TestIsCJKLanguage(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"ja", true},
		{"jp", true},
		{"ko", true},
		{"kr", true},
		{"zh", true},
		{"zh-CN", true},
		{"zh-TW", true},
		{"zh-HK", true},
		{"en", false},
		{"fr", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := isCJKLanguage(tt.input)
			if result != tt.expected {
				t.Errorf("isCJKLanguage(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestGetFontInstallInstructions tests the recommended font and Homebrew cask per language
func TestGetFontInstallInstructions(t *testing.T) {
	tests := []struct {
		language string
		fontName string
		brewCask string
	}{
		{"ja", "Noto Sans JP", "font-noto-sans-jp"},
		{"zh", "Noto Sans SC", "font-noto-sans-sc"},
		{"zh-CN", "Noto Sans SC", "font-noto-sans-sc"},
		{"zh-TW", "Noto Sans TC", "font-noto-sans-tc"},
		{"zh-HK", "Noto Sans TC", "font-noto-sans-tc"},
		{"ko", "Noto Sans KR", "font-noto-sans-kr"},
		{"en", "Noto Sans CJK", "font-noto-sans-cjk"},
	}

	for _, tt := range tests {
		t.Run(tt.language, func(t *testing.T) {
			result := getFontInstallInstructions(tt.language)
			if !strings.HasPrefix(result, "Recommended font: "+tt.fontName+"\n\n") {
				t.Errorf("Expected instructions to recommend %q, got %q", tt.fontName, result)
			}
			if runtime.GOOS == "darwin" {
				if !strings.Contains(result, "brew install --cask "+tt.brewCask) {
					t.Errorf("Expected instructions to contain cask %q, got %q", tt.brewCask, result)
				}
				if !strings.Contains(result, strings.ReplaceAll(tt.fontName, " ", "+")) {
					t.Errorf("Expected instructions to contain Google Fonts link for %q, got %q", tt.fontName, result)
				}
			}
			if runtime.GOOS == "linux" && !strings.Contains(result, "fonts-noto-cjk") {
				t.Errorf("Expected Linux instructions, got %q", result)
			}
		})
	}
}

// TestGetFontDirectories tests that font directories are returned for the current OS
func TestGetFontDirectories(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dirs := getFontDirectories()

	switch runtime.GOOS {
	case "darwin":
		expected := filepath.Join(home, "Library/Fonts")
		if !containsString(dirs, expected) {
			t.Errorf("Expected %q in font directories %v", expected, dirs)
		}
		if !containsString(dirs, "/System/Library/Fonts") {
			t.Errorf("Expected /System/Library/Fonts in font directories %v", dirs)
		}
	case "linux":
		expected := filepath.Join(home, ".fonts")
		if !containsString(dirs, expected) {
			t.Errorf("Expected %q in font directories %v", expected, dirs)
		}
		if !containsString(dirs, "/usr/share/fonts") {
			t.Errorf("Expected /usr/share/fonts in font directories %v", dirs)
		}
	case "windows":
		if len(dirs) != 2 {
			t.Errorf("Expected 2 font directories, got %v", dirs)
		}
	}
}

func containsString(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// TestFileExists tests file existence checks for files, directories and missing paths
func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	if !fileExists(file) {
		t.Errorf("Expected fileExists(%q) to be true", file)
	}
	if fileExists(tmpDir) {
		t.Errorf("Expected fileExists(%q) to be false for a directory", tmpDir)
	}
	if fileExists(filepath.Join(tmpDir, "missing.txt")) {
		t.Error("Expected fileExists to be false for a missing file")
	}
}

// TestIsTrueTypeFont tests font signature detection
func TestIsTrueTypeFont(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  []byte
		expected bool
	}{
		{"truetype 0x00010000", []byte{0x00, 0x01, 0x00, 0x00, 0x00}, true},
		{"truetype true", []byte("true...."), true},
		{"opentype CFF", []byte("OTTO...."), false},
		{"collection", []byte("ttcf...."), false},
		{"truetype exact 4 bytes", []byte{0x00, 0x01, 0x00, 0x00}, true},
		{"too short", []byte("tr"), false},
		{"short 0x0001", []byte{0x00, 0x01}, false},
		{"three bytes", []byte{0x00, 0x01, 0x00}, false},
		{"empty", []byte{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tmpDir, strings.ReplaceAll(tt.name, " ", "_")+".ttf")
			if err := os.WriteFile(path, tt.content, 0600); err != nil {
				t.Fatalf("Failed to write font file: %v", err)
			}
			result := isTrueTypeFont(path)
			if result != tt.expected {
				t.Errorf("isTrueTypeFont(%q) = %v, expected %v", tt.name, result, tt.expected)
			}
		})
	}

	t.Run("missing file", func(t *testing.T) {
		if isTrueTypeFont(filepath.Join(tmpDir, "missing.ttf")) {
			t.Error("Expected isTrueTypeFont to be false for a missing file")
		}
	})
}

// TestFindFontCaseInsensitive tests case-insensitive font lookup in nested directories
func TestFindFontCaseInsensitive(t *testing.T) {
	tmpDir := t.TempDir()
	nested := filepath.Join(tmpDir, "noto", "sans")
	if err := os.MkdirAll(nested, 0750); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}
	fontPath := filepath.Join(nested, "NotoSansJP-Regular.TTF")
	if err := os.WriteFile(fontPath, []byte("true"), 0600); err != nil {
		t.Fatalf("Failed to write font file: %v", err)
	}

	if result := findFontCaseInsensitive(tmpDir, "notosansjp-regular.ttf"); result != fontPath {
		t.Errorf("Expected %q, got %q", fontPath, result)
	}
	if result := findFontCaseInsensitive(tmpDir, "missing.ttf"); result != "" {
		t.Errorf("Expected empty result for missing font, got %q", result)
	}
	if result := findFontCaseInsensitive(filepath.Join(tmpDir, "missing-dir"), "missing.ttf"); result != "" {
		t.Errorf("Expected empty result for missing directory, got %q", result)
	}
}

// TestFindFontFileNotFound tests that an unknown font pattern yields no path
func TestFindFontFileNotFound(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if result := findFontFile([]string{"definitely-not-a-real-font-7f3a9c.ttf"}); result != "" {
		t.Errorf("Expected empty result, got %q", result)
	}
}

// TestDiscoverFontNonCJK tests that no font is discovered for languages without CJK preferences
func TestDiscoverFontNonCJK(t *testing.T) {
	for _, lang := range []string{"en", "fr-CA", "zhx"} {
		if cfg := discoverFont(lang); cfg != nil {
			t.Errorf("Expected no font for %q, got %+v", lang, cfg)
		}
	}
}

// userFontDir returns the per-user font directory searched under home, or
// skips the test on platforms without one
func userFontDir(t *testing.T, home string) string {
	t.Helper()

	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Fonts")
	case "linux":
		return filepath.Join(home, ".fonts")
	}
	t.Skipf("No per-user font directory under HOME on %s", runtime.GOOS)
	return ""
}

// TestDiscoverFontInUserDirectory tests discovery of a font installed in the user font directory
func TestDiscoverFontInUserDirectory(t *testing.T) {
	ttf := findTestTTFFont(t)

	home := t.TempDir()
	t.Setenv("HOME", home)
	fontDir := userFontDir(t, home)
	if err := os.MkdirAll(fontDir, 0750); err != nil {
		t.Fatalf("Failed to create font directory: %v", err)
	}
	copyFile(t, ttf, filepath.Join(fontDir, "NotoSansHK-Regular.ttf"))
	copyFile(t, ttf, filepath.Join(fontDir, "NotoSansHK-Bold.ttf"))

	// zh_hk is normalised to zh-HK, whose first preference is NotoSansHK
	cfg := discoverFont("zh_hk")
	if cfg == nil {
		t.Fatal("Expected a font to be discovered")
	}
	if cfg.name != "NotoSansHK" {
		t.Errorf("Expected font NotoSansHK, got %q", cfg.name)
	}
	if cfg.regular == "" || cfg.bold == "" {
		t.Errorf("Expected regular and bold paths, got %+v", cfg)
	}

	// A base language lookup falls back to the language without region
	if cfg := discoverFont("ko-KP"); cfg != nil && !containsString(languageFontPreferences["ko"], cfg.name) {
		t.Errorf("Expected a Korean font for ko-KP, got %+v", cfg)
	}
}
