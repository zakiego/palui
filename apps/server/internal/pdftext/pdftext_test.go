package pdftext_test

import (
	"strings"
	"testing"
	"time"

	"github.com/zakiego/palui/apps/server/internal/pdftext"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

func TestExtract(t *testing.T) {
	lim := pdftext.Limits{MaxPages: 100, MaxLen: 80_000, Timeout: 10 * time.Second}
	t.Run("reads every page with its number", func(t *testing.T) {
		r, err := pdftext.Extract(testutil.PDF("Pengumuman CPNS 2026.\nFormasi: 1013 jabatan.", "Pendaftaran di sscasn.bkn.go.id."), lim)
		testutil.Must(t, err)
		if r.Pages != 2 || r.PagesRead != 2 || r.CutByLen || r.CutByPages {
			t.Fatalf("%+v", r)
		}
		for _, want := range []string{"[halaman 1]", "Pengumuman CPNS 2026.", "1013 jabatan.", "[halaman 2]", "sscasn.bkn.go.id."} {
			if !strings.Contains(r.Text, want) {
				t.Fatalf("missing %q in %q", want, r.Text)
			}
		}
	})
	t.Run("stops at the page cap", func(t *testing.T) {
		r, err := pdftext.Extract(testutil.PDF("satu.", "dua.", "tiga."), pdftext.Limits{MaxPages: 2, MaxLen: 1000})
		testutil.Must(t, err)
		if !r.CutByPages || r.PagesRead != 2 || strings.Contains(r.Text, "tiga") {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("stops at the length cap", func(t *testing.T) {
		long := strings.Repeat("kata ", 100)
		r, err := pdftext.Extract(testutil.PDF(long, long, long), pdftext.Limits{MaxPages: 10, MaxLen: 300})
		testutil.Must(t, err)
		if !r.CutByLen || len(r.Text) > 300 || r.PagesRead > 2 {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("finds no text in a scan", func(t *testing.T) {
		r, err := pdftext.Extract(testutil.PDF("", ""), lim)
		testutil.Must(t, err)
		if r.Pages != 2 || r.Visible != 0 || r.Text != "" {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("fails cleanly on bytes that aren't a PDF", func(t *testing.T) {
		if _, err := pdftext.Extract([]byte("%PDF-1.4 not really"), lim); err == nil {
			t.Fatal("want an error")
		}
	})
}

func TestTidy(t *testing.T) {
	got := pdftext.Tidy("UNIVERSITAS\n \nPGRI\n \nKALIMANTAN.\nNo\n \n:\n 019")
	if got != "UNIVERSITAS PGRI KALIMANTAN.\nNo :\n019" {
		t.Fatalf("%q", got)
	}
}
