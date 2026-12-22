package html

import (
	stdhtml "html"
	"math"
	"strconv"
	"strings"
	"testing"
)

func FuzzAppendText(f *testing.F) {
	for _, s := range []string{"", "a & b", "<script>", `"'`, "&amp;", "\xff<"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := string(AppendText(nil, s))
		if strings.ContainsAny(got, `<>"'`) {
			t.Fatalf("%q left unescaped: %q", s, got)
		}
		if back := stdhtml.UnescapeString(got); back != s {
			t.Fatalf("%q came back as %q", s, back)
		}
	})
}

func FuzzAppendNumber(f *testing.F) {
	for _, n := range []float64{0, 1.5, 1e-7, 1e21, -5e-324, math.MaxFloat64} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n float64) {
		got := string(AppendNumber(nil, n))
		back, err := strconv.ParseFloat(got, 64)
		if err != nil {
			t.Fatal(err)
		}
		if back != n && !math.IsNaN(n) {
			t.Fatalf("%v printed as %q, which reads as %v", n, got, back)
		}
	})
}
