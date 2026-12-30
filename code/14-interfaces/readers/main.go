// Small interfaces compose: wrap any io.Reader to add behavior.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// CountingReader wraps another Reader and counts the bytes passing through.
type CountingReader struct {
	r     io.Reader
	Bytes int
}

func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.Bytes += n
	return n, err
}

func main() {
	body := strings.NewReader("id,email\n1,asha@x.io\n2,ravi@x.io\n")
	cr := &CountingReader{r: body}

	// io.Copy only knows about Reader and Writer; it works with any of them
	_, _ = io.Copy(os.Stdout, cr)
	fmt.Println("bytes read:", cr.Bytes)

	var w io.Writer = os.Stdout
	_, isReader := w.(io.Reader) // does the value also implement io.Reader?
	fmt.Println("os.Stdout is also an io.Reader:", isReader)
}
