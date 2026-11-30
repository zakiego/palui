package chat

// PDFs (rpt_0mx2sm0aa30p4u9cmle): the text layer is extracted and inlined like
// a small text file, so every model can read it, it stays in the history for
// follow-up questions, and it costs text tokens only. A PDF with (almost) no
// text layer, like a scan, can't be read that way: when it's small enough it
// goes to the model as the PDF itself, on the turn that answers it only.

import (
	"fmt"
	"time"

	"github.com/zakiego/palui/apps/server/internal/pdftext"
)

const (
	// Pages whose text is read at most.
	MaxPDFPages = 100
	// UTF-16 units of PDF text inlined at most, about 20k to 25k tokens.
	MaxPDFTextLen = 80_000
	// Below this many visible characters per page on average, the PDF is
	// taken as having no text layer (a scan, or text drawn as shapes).
	PDFMinTextPerPage = 100
	// A PDF with no text layer is sent as the PDF itself only up to this
	// many pages and bytes: the model reads each page as an image.
	NativePDFMaxPages = 30
	NativePDFMaxBytes = 5 * 1024 * 1024
	// Wall time for one extraction.
	pdfExtractTimeout = 20 * time.Second
	// StoredMedia.Note of a PDF the model gets as the PDF itself.
	pdfNative = "native pdf"
)

// readPDF turns one PDF into what the model sees: the text for the row and
// the note kept on its media entry ("inlined", pdfNative or "not readable").
func readPDF(name string, raw []byte) (string, string) {
	res, err := pdftext.Extract(raw, pdftext.Limits{MaxPages: MaxPDFPages, MaxLen: MaxPDFTextLen, Timeout: pdfExtractTimeout})
	if err != nil {
		why := "PDF-nya rusak atau dikunci password"
		if err == pdftext.ErrTimeout {
			why = "PDF-nya kelamaan dibaca"
		}
		return fmt.Sprintf("[file: %s (PDF), gak bisa dibaca: %s]", name, why), "not readable"
	}
	pages := fmt.Sprintf("%d halaman", res.Pages)
	checked := res.Pages
	if res.CutByPages {
		checked = MaxPDFPages
	}
	if checked == 0 || res.Visible < PDFMinTextPerPage*checked {
		if res.Pages <= NativePDFMaxPages && len(raw) <= NativePDFMaxBytes {
			return fmt.Sprintf("[file: %s (PDF, %s), gak ada teks yang bisa diambil (kemungkinan hasil scan), jadi PDF-nya dilampirkan langsung]", name, pages), pdfNative
		}
		return fmt.Sprintf("[file: %s (PDF, %s), gak ada teks yang bisa diambil (kemungkinan hasil scan), dan kegedean buat dilampirkan langsung (maksimal %d halaman dan %d MB)]", name, pages, NativePDFMaxPages, NativePDFMaxBytes/1024/1024), "not readable"
	}
	text := fmt.Sprintf("[file: %s (PDF, %s)]\n%s", name, pages, res.Text)
	switch {
	case res.CutByLen:
		text += fmt.Sprintf("\n[PDF-nya kepanjangan: teksnya dipotong di halaman %d dari %d (batas %d karakter), sisanya gak kebaca]", res.PagesRead, res.Pages, MaxPDFTextLen)
	case res.CutByPages:
		text += fmt.Sprintf("\n[PDF-nya kepanjangan: cuma %d halaman pertama dari %d yang dibaca]", MaxPDFPages, res.Pages)
	}
	text += fmt.Sprintf("\n[akhir file: %s]", name)
	return text, "inlined"
}
