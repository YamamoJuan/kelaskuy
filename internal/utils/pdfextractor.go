package utils

import (
	"bytes"
	"math"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

type PDFTextItem struct {
	X float64
	Y float64
	S string
}

type PDFTextRow struct {
	Y     float64
	Items []PDFTextItem
}

// ExtractPlainTextFromPDF mengambil teks dari PDF.
// Khusus untuk KSM yang font encoding-nya aneh, fungsi ini juga membuat versi decoded.
// Dari debug kamu, karakter PDF bergeser -27, jadi perlu digeser balik +27.
func ExtractPlainTextFromPDF(path string) (string, error) {
	file, reader, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var parts []string

	plainText := extractPlainText(reader)
	if strings.TrimSpace(plainText) != "" {
		parts = append(parts, "__KSM_EXTRACT_PLAIN__\n"+plainText)
		parts = append(parts, "__KSM_EXTRACT_DECODED_PLAIN__\n"+decodeShiftedPDFText(plainText))
	}

	positionDesc := extractTextByPosition(reader, true, false)
	if strings.TrimSpace(positionDesc) != "" {
		parts = append(parts, "__KSM_EXTRACT_POSITION_DESC__\n"+positionDesc)
	}

	positionDescDecoded := extractTextByPosition(reader, true, true)
	if strings.TrimSpace(positionDescDecoded) != "" {
		parts = append(parts, "__KSM_EXTRACT_POSITION_DESC_DECODED__\n"+positionDescDecoded)
	}

	positionAsc := extractTextByPosition(reader, false, false)
	if strings.TrimSpace(positionAsc) != "" {
		parts = append(parts, "__KSM_EXTRACT_POSITION_ASC__\n"+positionAsc)
	}

	positionAscDecoded := extractTextByPosition(reader, false, true)
	if strings.TrimSpace(positionAscDecoded) != "" {
		parts = append(parts, "__KSM_EXTRACT_POSITION_ASC_DECODED__\n"+positionAscDecoded)
	}

	return strings.Join(parts, "\n"), nil
}

func extractPlainText(reader *pdf.Reader) string {
	plainTextReader, err := reader.GetPlainText()
	if err != nil || plainTextReader == nil {
		return ""
	}

	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(plainTextReader); err != nil {
		return ""
	}

	return buffer.String()
}

func extractTextByPosition(reader *pdf.Reader, descendingY bool, decode bool) string {
	var builder strings.Builder

	for pageIndex := 1; pageIndex <= reader.NumPage(); pageIndex++ {
		page := reader.Page(pageIndex)
		if page.V.IsNull() {
			continue
		}

		content := page.Content()
		if len(content.Text) == 0 {
			continue
		}

		rows := groupTextIntoRows(content.Text, descendingY)

		for _, row := range rows {
			var rowParts []string

			for _, item := range row.Items {
				value := item.S

				if decode {
					value = decodeShiftedPDFText(value)
				}

				value = cleanPDFText(value)

				if value != "" {
					rowParts = append(rowParts, value)
				}
			}

			line := cleanPDFText(strings.Join(rowParts, " "))
			if line != "" {
				builder.WriteString(line)
				builder.WriteString("\n")
			}
		}
	}

	return builder.String()
}

func groupTextIntoRows(texts []pdf.Text, descendingY bool) []PDFTextRow {
	items := make([]PDFTextItem, 0, len(texts))

	for _, text := range texts {
		value := text.S
		if strings.TrimSpace(value) == "" {
			continue
		}

		items = append(items, PDFTextItem{
			X: text.X,
			Y: text.Y,
			S: value,
		})
	}

	sort.SliceStable(items, func(i, j int) bool {
		if math.Abs(items[i].Y-items[j].Y) > 3.5 {
			if descendingY {
				return items[i].Y > items[j].Y
			}

			return items[i].Y < items[j].Y
		}

		return items[i].X < items[j].X
	})

	var rows []PDFTextRow

	const rowTolerance = 3.5

	for _, item := range items {
		if len(rows) == 0 {
			rows = append(rows, PDFTextRow{
				Y:     item.Y,
				Items: []PDFTextItem{item},
			})
			continue
		}

		lastIndex := len(rows) - 1

		if math.Abs(rows[lastIndex].Y-item.Y) <= rowTolerance {
			rows[lastIndex].Items = append(rows[lastIndex].Items, item)
			continue
		}

		rows = append(rows, PDFTextRow{
			Y:     item.Y,
			Items: []PDFTextItem{item},
		})
	}

	for i := range rows {
		sort.SliceStable(rows[i].Items, func(a, b int) bool {
			return rows[i].Items[a].X < rows[i].Items[b].X
		})
	}

	return rows
}

// decodeShiftedPDFText memperbaiki teks hasil ekstraksi PDF KSM kamu.
// Dari debug terbukti:
// 0 -> K
// F -> a
// W -> r
// Y -> t
// Z -> u
// Jadi setiap karakter perlu digeser +27.
// Newline tetap dipertahankan.
func decodeShiftedPDFText(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))

	for _, r := range value {
		if r == '\n' {
			builder.WriteRune('\n')
			continue
		}

		decoded := r + 27

		if decoded >= 32 && decoded <= 126 {
			builder.WriteRune(decoded)
			continue
		}

		builder.WriteRune(r)
	}

	return builder.String()
}

func cleanPDFText(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Join(strings.Fields(value), " ")
	return value
}