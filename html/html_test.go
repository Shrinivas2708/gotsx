package html

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

// The golden files come from React and Node. Run `make golden` to rebuild them.
func golden(t *testing.T, name string) [][2]string {
	t.Helper()
	data, err := os.ReadFile("../testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var pairs [][2]string
	if err := json.Unmarshal(data, &pairs); err != nil {
		t.Fatal(err)
	}
	if len(pairs) == 0 {
		t.Fatal("no golden cases")
	}
	return pairs
}

func TestAppendTextMatchesReact(t *testing.T) {
	for _, p := range golden(t, "text.json") {
		if got := string(AppendText(nil, p[0])); got != p[1] {
			t.Errorf("%q: got %q, React gives %q", p[0], got, p[1])
		}
	}
}

func TestAppendNumberMatchesJavaScript(t *testing.T) {
	for _, p := range golden(t, "numbers.json") {
		f, err := strconv.ParseFloat(p[0], 64)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(AppendNumber([]byte("x"), f)); got != "x"+p[1] {
			t.Errorf("%s: got %q, JavaScript gives %q", p[0], got[1:], p[1])
		}
	}
}

func TestFixedMatchesJavaScript(t *testing.T) {
	data, err := os.ReadFile("../testdata/fixed.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases [][3]any
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		f, err := strconv.ParseFloat(c[0].(string), 64)
		if err != nil {
			t.Fatal(err)
		}
		if got := Fixed(f, int(c[1].(float64))); got != c[2] {
			t.Errorf("%v.toFixed(%v): got %s, JavaScript gives %v", c[0], c[1], got, c[2])
		}
	}
}

func TestAppendURLMatchesReact(t *testing.T) {
	for _, p := range golden(t, "urls.json") {
		if got := string(AppendURL(nil, p[0])); got != p[1] {
			t.Errorf("%q: got %q, React gives %q", p[0], got, p[1])
		}
	}
}
