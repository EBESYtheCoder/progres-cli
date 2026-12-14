package ui

import (
	"os"
	"path/filepath"

	"github.com/ebesythecoder/progres-cli/internal/pdf"
)

// exportPDF writes the current snapshot as a PDF in the working directory
// and returns the absolute path of the file.
func (m Model) exportPDF() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, pdf.Filename(m.snap.Enrollment))
	if err := pdf.WriteFile(path, m.snap, m.nowTime()); err != nil {
		return "", err
	}
	return path, nil
}
