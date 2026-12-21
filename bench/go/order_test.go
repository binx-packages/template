// The same work as template_bench.bx: read the template and the data,
// then render the email 100 times, with html/template and text/template.
//
//	cd bench/go && go test -bench .
package templatebench

import (
	"encoding/json"
	htmltemplate "html/template"
	"os"
	"strings"
	"testing"
	texttemplate "text/template"
)

var funcs = map[string]any{
	"upper": strings.ToUpper,
	"even":  func(i int) bool { return i%2 == 0 },
}

func read(b *testing.B) (string, map[string]any) {
	src, err := os.ReadFile("../order.gotmpl")
	if err != nil {
		b.Fatal(err)
	}
	raw, err := os.ReadFile("../order.json")
	if err != nil {
		b.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		b.Fatal(err)
	}
	return string(src), data
}

func BenchmarkReadOnly(b *testing.B) {
	for i := 0; i < b.N; i++ {
		read(b)
	}
}

func BenchmarkCompileHTML(b *testing.B) {
	for i := 0; i < b.N; i++ {
		src, _ := read(b)
		htmltemplate.Must(htmltemplate.New("order").Funcs(funcs).Parse(src))
	}
}

func BenchmarkCompileText(b *testing.B) {
	for i := 0; i < b.N; i++ {
		src, _ := read(b)
		texttemplate.Must(texttemplate.New("order").Funcs(funcs).Parse(src))
	}
}

func BenchmarkRenderHTML100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		src, data := read(b)
		t := htmltemplate.Must(htmltemplate.New("order").Funcs(funcs).Parse(src))
		n := 0
		for k := 0; k < 100; k++ {
			var sb strings.Builder
			if err := t.Execute(&sb, data); err != nil {
				b.Fatal(err)
			}
			n += sb.Len()
		}
	}
}

func BenchmarkRenderText100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		src, data := read(b)
		t := texttemplate.Must(texttemplate.New("order").Funcs(funcs).Parse(src))
		n := 0
		for k := 0; k < 100; k++ {
			var sb strings.Builder
			if err := t.Execute(&sb, data); err != nil {
				b.Fatal(err)
			}
			n += sb.Len()
		}
	}
}
