// Package pdftext pulls the text layer out of a PDF so a model that can't
// take PDFs (or shouldn't pay for every page as an image) can still read it.
// Pure Go, no cgo. A scanned PDF has no text layer; Extract then reports how
// little it found and the caller decides what to do (send the PDF itself).
package pdftext

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/ledongthuc/pdf"

	"github.com/zakiego/palui/apps/server/internal/strx"
)

// Limits caps one extraction.
type Limits struct {
	// MaxPages: pages read at most; the rest is left out.
	MaxPages int
	// MaxLen: UTF-16 units of text kept at most; reading stops there.
	MaxLen int
	// Timeout: wall time for the whole extraction. A hostile PDF can make
	// the parser spin, so it runs in a goroutine that is abandoned on timeout.
	Timeout time.Duration
}

// Result is what Extract read.
type Result struct {
	Text string
	// Pages in the document.
	Pages int
	// PagesRead: pages whose text is (at least partly) in Text.
	PagesRead int
	// CutByPages: MaxPages stopped the reading before the last page.
	CutByPages bool
	// CutByLen: MaxLen stopped the reading; the last page read is cut short.
	CutByLen bool
	// Visible: non-space characters found, to tell a scan from a text PDF.
	Visible int
}

// ErrTimeout: the extraction took longer than Limits.Timeout.
var ErrTimeout = errors.New("pdf text extraction timed out")

// Extract reads the text of data, page by page, within lim.
func Extract(data []byte, lim Limits) (Result, error) {
	type out struct {
		r   Result
		err error
	}
	ch := make(chan out, 1)
	go func() {
		r, err := extract(data, lim)
		ch <- out{r, err}
	}()
	timeout := lim.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case o := <-ch:
		return o.r, o.err
	case <-t.C:
		return Result{}, ErrTimeout
	}
}

func extract(data []byte, lim Limits) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = Result{}, fmt.Errorf("pdf parser failed: %v", r)
		}
	}()
	rd, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return Result{}, err
	}
	res.Pages = rd.NumPage()
	fonts := map[string]*pdf.Font{}
	var b strings.Builder
	used := 0
	for i := 1; i <= res.Pages; i++ {
		if lim.MaxPages > 0 && i > lim.MaxPages {
			res.CutByPages = true
			break
		}
		p := rd.Page(i)
		if p.V.IsNull() {
			continue
		}
		for name, f := range pageFonts(p) {
			if _, ok := fonts[name]; !ok {
				fonts[name] = f
			}
		}
		raw, perr := p.GetPlainText(fonts)
		if perr != nil {
			// One broken page doesn't spoil the rest.
			continue
		}
		text := Tidy(raw)
		if text == "" {
			continue
		}
		res.PagesRead = i
		res.Visible += visible(text)
		block := fmt.Sprintf("[halaman %d]\n%s\n", i, text)
		n := strx.Len16(block)
		if lim.MaxLen > 0 && used+n > lim.MaxLen {
			room := lim.MaxLen - used
			if room > 0 {
				b.WriteString(strx.Slice16(block, room))
			}
			res.CutByLen = true
			break
		}
		b.WriteString(block)
		used += n
	}
	res.Text = strings.TrimRight(b.String(), "\n")
	return res, nil
}

func visible(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			n++
		}
	}
	return n
}

// pageFonts reads a page's fonts, ignoring a page whose resources are broken.
func pageFonts(p pdf.Page) (out map[string]*pdf.Font) {
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	out = map[string]*pdf.Font{}
	for _, name := range p.Fonts() {
		f := p.Font(name)
		out[name] = &f
	}
	return out
}

// Tidy collapses the parser's whitespace. Words often come out one per line
// with blank lines between, so every run of whitespace becomes one space and
// a line ends only after a sentence or a label (. : ; ! ?).
func Tidy(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var out, cur []string
	for _, w := range strings.FieldsFunc(s, unicode.IsSpace) {
		cur = append(cur, w)
		if endsSentence(w) {
			out = append(out, strings.Join(cur, " "))
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, strings.Join(cur, " "))
	}
	return strings.Join(out, "\n")
}

func endsSentence(l string) bool {
	r := []rune(l)
	switch r[len(r)-1] {
	case '.', ':', ';', '!', '?':
		return true
	}
	return false
}
