package ascii

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// TestMain runs once before all tests in the package.
// It sets up the global state that the functions depend on.
func TestMain(m *testing.M) {
	// Banners and templates are relative to the project root,
	// but tests run from the package directory (functions/).
	// So we change to the project root first.
	if err := os.Chdir(".."); err != nil {
		panic("could not chdir to project root: " + err.Error())
	}

	if err := PreloadBanner(); err != nil {
		panic("could not preload banners: " + err.Error())
	}

	Tmpl = template.Must(template.ParseFiles("templates/index.html", "templates/about.html"))

	os.Exit(m.Run())
}

// -----------------------------------------------------------------------
// validInput
// -----------------------------------------------------------------------

func Test_validInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"printable ascii", "Hello, World!", true},
		{"numbers and symbols", "123 !@#$%", true},
		{"space character", " ", true},
		{"tilde (126)", "~", true},
		{"newline stripped before check", "Hello\nWorld", true},
		{"carriage return stripped", "Hello\rWorld", true},
		{"non-ascii character", "héllo", false},
		{"unicode emoji", "hello 🌍", false},
		{"DEL character (127)", "hello\x7f", false},
		{"below range (31)", "hello\x1f", false},
		{"empty string", "", true}, // empty is valid here; emptiness is checked separately
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validInput(tt.input)
			if got != tt.want {
				t.Errorf("validInput(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// -----------------------------------------------------------------------
// ValidateInput (HTTP-level wrapper)
// -----------------------------------------------------------------------

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantOk     bool
		wantStatus int
	}{
		{"valid input", "Hello", true, 0},
		{"empty input", "", false, http.StatusBadRequest},
		{"over 1000 chars", strings.Repeat("a", 1001), false, http.StatusRequestEntityTooLarge},
		{"exactly 1000 chars", strings.Repeat("a", 1000), true, 0},
		{"non-ascii char", "héllo", false, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			got := ValidateInput(rr, tt.input)

			if got != tt.wantOk {
				t.Errorf("ValidateInput(%q) = %v, want %v", tt.input, got, tt.wantOk)
			}

			if !tt.wantOk && rr.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rr.Code)
			}
		})
	}
}

// -----------------------------------------------------------------------
// ProcesAscii / drawASCII
// -----------------------------------------------------------------------

func TestProcesAscii(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		banner      string
		wantErr     bool
		wantContain string // a substring we expect in the output
	}{
		{"single char standard", "A", "standard", false, ""},
		{"single char shadow", "A", "shadow", false, ""},
		{"single char thinkertoy", "A", "thinkertoy", false, ""},
		{"space character", " ", "standard", false, ""},
		{"multi-char word", "Hi", "standard", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ProcesAscii(tt.input, tt.banner)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ProcesAscii() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got == "" {
				t.Errorf("ProcesAscii(%q, %q) returned empty string", tt.input, tt.banner)
			}
		})
	}
}

func TestProcesAscii_OutputLines(t *testing.T) {
	// Each character in a banner is 8 lines tall.
	// A single-line input of one character should produce exactly 8 lines
	// (each ending with \n, so Split on \n gives 9 elements with a trailing empty).
	result, err := ProcesAscii("A", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(result, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines for single char, got %d", len(lines))
	}
}

func TestProcesAscii_NewlineHandling(t *testing.T) {
	// Input with a newline should produce two 8-line blocks separated by a blank line.
	result, err := ProcesAscii("A\nB", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expect: 8 lines for A + 1 blank line + 8 lines for B = 17 lines
	lines := strings.Split(result, "\n")
	if len(lines) != 17 {
		t.Errorf("expected 17 lines for 'A\\nB', got %d\noutput:\n%s", len(lines), result)
	}
}

// -----------------------------------------------------------------------
// Handler — routing
// -----------------------------------------------------------------------

func TestHandler_GET_Root(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	Handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET / expected 200, got %d", rr.Code)
	}
}

func TestHandler_POST_Root_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rr := httptest.NewRecorder()
	Handler(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST / expected 405, got %d", rr.Code)
	}
}

func TestHandler_GET_About(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/about", nil)
	rr := httptest.NewRecorder()
	Handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("GET /about expected 200, got %d", rr.Code)
	}
}

func TestHandler_POST_About_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/about", nil)
	rr := httptest.NewRecorder()
	Handler(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /about expected 405, got %d", rr.Code)
	}
}

func TestHandler_UnknownPath_NotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rr := httptest.NewRecorder()
	Handler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("GET /unknown expected 404, got %d", rr.Code)
	}
}

func TestHandler_GET_AsciiArt_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ascii-art", nil)
	rr := httptest.NewRecorder()
	Handler(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /ascii-art expected 405, got %d", rr.Code)
	}
}

// -----------------------------------------------------------------------
// HandleAscii — POST /ascii-art
// -----------------------------------------------------------------------

func postAsciiForm(t *testing.T, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{}
	for k, v := range fields {
		form.Set(k, v)
	}
	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	HandleAscii(rr, req)
	return rr
}

func TestHandleAscii_ValidInput_RendersPage(t *testing.T) {
	rr := postAsciiForm(t, map[string]string{
		"userinput": "Hello",
		"banner":    "standard",
	})
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d\nbody: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleAscii_EmptyInput_BadRequest(t *testing.T) {
	rr := postAsciiForm(t, map[string]string{
		"userinput": "",
		"banner":    "standard",
	})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestHandleAscii_InvalidInput_BadRequest(t *testing.T) {
	rr := postAsciiForm(t, map[string]string{
		"userinput": "héllo",
		"banner":    "standard",
	})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestHandleAscii_InputTooLong_EntityTooLarge(t *testing.T) {
	rr := postAsciiForm(t, map[string]string{
		"userinput": strings.Repeat("a", 1001),
		"banner":    "standard",
	})
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("expected 413, got %d", rr.Code)
	}
}

func TestHandleAscii_Download_SetsHeaders(t *testing.T) {
	rr := postAsciiForm(t, map[string]string{
		"userinput":  "Hello",
		"banner":     "standard",
		"download":   "true",
		"fileformat": ".txt",
	})
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
	ct := rr.Header().Get("Content-Type")
	if ct != "text/plain" {
		t.Errorf("expected Content-Type text/plain, got %q", ct)
	}
	cd := rr.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "attachment") {
		t.Errorf("expected Content-Disposition to contain 'attachment', got %q", cd)
	}
	if !strings.Contains(cd, ".txt") {
		t.Errorf("expected Content-Disposition to contain '.txt', got %q", cd)
	}
	if rr.Body.Len() == 0 {
		t.Error("expected non-empty body for download")
	}
}

func TestHandleAscii_Download_BodyIsASCIIArt(t *testing.T) {
	rr := postAsciiForm(t, map[string]string{
		"userinput":  "Hi",
		"banner":     "standard",
		"download":   "true",
		"fileformat": ".txt",
	})
	body := rr.Body.String()
	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	// "Hi" is a single-line two-character input → 8 lines of ASCII art
	if len(lines) != 8 {
		t.Errorf("download body: expected 8 lines, got %d\nbody:\n%s", len(lines), body)
	}
}
