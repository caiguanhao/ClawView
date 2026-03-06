package export

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/clawview/backend/internal/parser"
	"github.com/jung-kurt/gofpdf"
)

func GeneratePDF(w io.Writer, info *parser.SessionInfo) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	// Title
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, fmt.Sprintf("Session: %s", info.SessionID), "", 1, "L", false, 0, "")
	pdf.Ln(2)

	// Metadata
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(100, 100, 100)
	pdf.CellFormat(0, 5, fmt.Sprintf("File: %s | Size: %d bytes | Lines: %d",
		info.FilePath, info.FileSize, info.TotalLines), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Generated: %s", time.Now().UTC().Format(time.RFC3339)), "", 1, "L", false, 0, "")
	pdf.Ln(4)

	pdf.SetDrawColor(200, 200, 200)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(4)

	for _, evt := range info.Events {
		writeEvent(pdf, &evt)
	}

	return pdf.Output(w)
}

func writeEvent(pdf *gofpdf.Fpdf, evt *parser.Event) {
	y := pdf.GetY()
	if y > 270 {
		pdf.AddPage()
	}

	// Line number and type badge
	pdf.SetFont("Courier", "", 7)
	pdf.SetTextColor(150, 150, 150)
	pdf.CellFormat(15, 5, fmt.Sprintf("L%d", evt.Line), "", 0, "R", false, 0, "")

	// Event type with color coding
	setEventTypeStyle(pdf, evt.Type)
	pdf.CellFormat(25, 5, evt.Type, "", 0, "L", false, 0, "")

	// Timestamp
	pdf.SetFont("Courier", "", 7)
	pdf.SetTextColor(100, 100, 100)
	if evt.Timestamp != "" {
		ts := evt.Timestamp
		if t, err := time.Parse(time.RFC3339, ts); err == nil {
			ts = t.Format("15:04:05.000")
		}
		pdf.CellFormat(25, 5, ts, "", 0, "L", false, 0, "")
	}
	pdf.Ln(5)

	// Raw JSON content (truncated for readability)
	raw := string(evt.Raw)
	if len(raw) > 500 {
		raw = raw[:500] + "..."
	}

	// Word-wrap the JSON content
	pdf.SetFont("Courier", "", 7)
	pdf.SetTextColor(50, 50, 50)
	lines := wrapText(raw, 120)
	for _, line := range lines {
		pdf.SetX(15)
		pdf.CellFormat(0, 4, sanitize(line), "", 1, "L", false, 0, "")
	}

	pdf.Ln(2)

	// Separator
	pdf.SetDrawColor(230, 230, 230)
	pdf.Line(15, pdf.GetY(), 195, pdf.GetY())
	pdf.Ln(2)
}

func setEventTypeStyle(pdf *gofpdf.Fpdf, eventType string) {
	pdf.SetFont("Helvetica", "B", 8)
	switch eventType {
	case "session":
		pdf.SetTextColor(0, 128, 0) // green
	case "message":
		pdf.SetTextColor(0, 0, 200) // blue
	case "custom":
		pdf.SetTextColor(180, 100, 0) // orange
	case "thinking_level_change":
		pdf.SetTextColor(128, 0, 128) // purple
	default:
		pdf.SetTextColor(80, 80, 80) // gray
	}
}

func wrapText(text string, maxChars int) []string {
	var lines []string
	for len(text) > 0 {
		if len(text) <= maxChars {
			lines = append(lines, text)
			break
		}
		lines = append(lines, text[:maxChars])
		text = text[maxChars:]
	}
	return lines
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\t", "  ")
	return s
}
