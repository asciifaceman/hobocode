package hobocode

import (
	"os"
	"strings"
	"testing"
)

func TestHeadersWithRedirectedStdout(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stdout := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = stdout }()

	Header("Info")
	HeaderLeft("Error")

	got, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if want := "[ Info ]\n[ Error ]\n"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFormatHeader(t *testing.T) {
	for _, tc := range []struct {
		title       string
		width       int
		leftAligned bool
		left, right int
	}{
		{"Info", 80, false, 35, 36},
		{"Error", 80, false, 35, 35},
		{"Info", 81, false, 36, 36},
		{"Error", 81, false, 35, 36},
		{"Info", 80, true, 3, 68},
		{"Error", 81, true, 3, 68},
		{"界", 10, false, 1, 2},
		{"e\u0301", 10, false, 2, 2},
		{"\x1b[31m界\x1b[0m", 10, true, 0, 3},
		{"", 8, true, 0, 3},
		{"A", 6, false, 0, 0},
		{"too long", 5, false, 0, 0},
		{"too long", 5, true, 0, 0},
	} {
		want := strings.Repeat("=", tc.left) + "[ " + tc.title + " ]" + strings.Repeat("=", tc.right)
		if got := formatHeader(tc.title, tc.width, tc.leftAligned); got != want {
			t.Errorf("formatHeader(%q, %d, %t) = %q, want %q", tc.title, tc.width, tc.leftAligned, got, want)
		}
	}
}
