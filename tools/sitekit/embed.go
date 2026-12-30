package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reCodeBlock   = regexp.MustCompile(`(?s)(<code\b[^>]*class="language-[a-z]+"[^>]*>).*?(</code>)`)
	reOutputBlock = regexp.MustCompile(`(?s)(<pre\b[^>]*\bclass="output"[^>]*>).*?(</pre>)`)
)

// figurePages lists the pages whose code figures come from files under code/:
// every topic page, plus practice.html when it exists.
func figurePages(root string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(root, "topics", "*.html"))
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(root, "practice.html")); err == nil {
		files = append(files, filepath.Join(root, "practice.html"))
	}
	return files, nil
}

// Embed copies each figure's code file and real program output into every topic page
// and the practice page.
// It returns how many figures it filled. Pages are only rewritten when something changed.
func Embed(root string) (int, error) {
	files, err := figurePages(root)
	if err != nil {
		return 0, err
	}
	c := &checker{root: root}
	total := 0
	for _, f := range files {
		if strings.HasPrefix(filepath.Base(f), "_") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return total, err
		}
		var firstErr error
		out := reFigure.ReplaceAllStringFunc(string(b), func(fig string) string {
			m := reFigure.FindStringSubmatch(fig)
			ds := attr(m[1], "data-src")
			if ds == "" || firstErr != nil {
				return fig
			}
			src, err := os.ReadFile(filepath.Join(root, "code", ds))
			if err != nil {
				firstErr = fmt.Errorf("%s: %w", filepath.Base(f), err)
				return fig
			}
			code := html.EscapeString(strings.TrimRight(string(src), "\n")) + "\n"
			fig = reCodeBlock.ReplaceAllString(fig, "${1}"+strings.ReplaceAll(code, "$", "$$")+"${2}")
			fig = reOutputBlock.ReplaceAllStringFunc(fig, func(pre string) string {
				pm := reOutputBlock.FindStringSubmatch(pre)
				run, got, ok, err := c.programOutput(pm[1])
				if !ok {
					return pre
				}
				if err != nil {
					firstErr = fmt.Errorf("%s: %s: %w", filepath.Base(f), run, err)
					return pre
				}
				return pm[1] + html.EscapeString(strings.TrimRight(got, " \t\n")) + pm[2]
			})
			total++
			return fig
		})
		if firstErr != nil {
			return total, firstErr
		}
		if out != string(b) {
			if err := os.WriteFile(f, []byte(out), 0o644); err != nil {
				return total, err
			}
		}
	}
	return total, nil
}
