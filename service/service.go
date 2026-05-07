package service

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"strings"

	"github.com/carmel/gooxml/document"
	"github.com/disintegration/imaging"
	exif "github.com/dsoprea/go-exif/v3"
	"github.com/jung-kurt/gofpdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/skip2/go-qrcode"
	"rsc.io/pdf"
)

// ── Convert Service ───

type PDFPart struct {
	Name    string
	Data    []byte
	IsImage bool
	IsText  bool
	IsDocx  bool
}

func MergeToPDF(parts []PDFPart) ([]byte, error) {
	pdfDoc := gofpdf.New("P", "mm", "A4", "")
	pdfDoc.SetAutoPageBreak(true, 10)
	for _, p := range parts {
		switch {
		case p.IsImage:
			img, format, err := image.Decode(bytes.NewReader(p.Data))
			if err != nil { return nil, fmt.Errorf("decode %s: %w", p.Name, err) }
			var buf bytes.Buffer
			if format == "png" { png.Encode(&buf, img) } else { jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}) }
			bounds := img.Bounds()
			wMM, hMM := float64(bounds.Dx())*0.264583, float64(bounds.Dy())*0.264583
			if wMM > 190 { r := 190.0 / wMM; wMM = 190; hMM *= r }; if hMM > 277 { r := 277.0 / hMM; hMM = 277; wMM *= r }
			pdfDoc.AddPageFormat("", gofpdf.SizeType{Wd: wMM, Ht: hMM})
			opt := gofpdf.ImageOptions{ImageType: format, ReadDpi: true}
			pdfDoc.RegisterImageOptionsReader(p.Name, opt, &buf)
			pdfDoc.ImageOptions(p.Name, 0, 0, wMM, hMM, false, opt, 0, "")
		case p.IsText:
			pdfDoc.AddPage(); pdfDoc.SetFont("Helvetica", "", 10)
			for _, line := range strings.Split(string(p.Data), "\n") {
				if strings.TrimSpace(line) == "" { pdfDoc.Ln(4) } else { pdfDoc.MultiCell(0, 5, line, "", "", false) }
			}
		case p.IsDocx:
			d, err := document.Read(bytes.NewReader(p.Data), int64(len(p.Data)))
			if err != nil { return nil, fmt.Errorf("DOCX %s: %w", p.Name, err) }
			pdfDoc.AddPage(); pdfDoc.SetFont("Helvetica", "", 10)
			for _, para := range d.Paragraphs() {
				var line string
				for _, run := range para.Runs() { line += run.Text() }
				if strings.TrimSpace(line) == "" { pdfDoc.Ln(4) } else { pdfDoc.MultiCell(0, 5, line, "", "", false) }
			}
		default:
			text, err := extractPDFText(p.Data)
			if err != nil { return nil, fmt.Errorf("PDF %s: %w", p.Name, err) }
			pdfDoc.AddPage(); pdfDoc.SetFont("Helvetica", "", 10)
			for _, line := range strings.Split(text, "\n") {
				if strings.TrimSpace(line) == "" { pdfDoc.Ln(4) } else { pdfDoc.MultiCell(0, 5, line, "", "", false) }
			}
		}
	}
	var buf bytes.Buffer
	if err := pdfDoc.Output(&buf); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func extractPDFText(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil { return "", err }
	var parts []string
	for i := 1; i <= r.NumPage(); i++ {
		content := r.Page(i).Content()
		var pt strings.Builder
		for _, t := range content.Text { pt.WriteString(t.S) }
		if txt := strings.TrimSpace(pt.String()); txt != "" { parts = append(parts, fmt.Sprintf("--- Page %d ---\n%s", i, txt)) }
	}
	if len(parts) == 0 { return "(No extractable text)", nil }
	return strings.Join(parts, "\n\n"), nil
}

func PDFToDOCX(data []byte) ([]byte, error) {
	text, err := extractPDFText(data)
	if err != nil { return nil, err }
	d := document.New()
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" { d.AddParagraph() } else { run := d.AddParagraph().AddRun(); run.AddText(line) }
	}
	var buf bytes.Buffer
	if err := d.Save(&buf); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func PDFToText(data []byte) (string, error) { return extractPDFText(data) }

func HTMLToPDF(html string) ([]byte, error) {
	pdfDoc := gofpdf.New("P", "mm", "A4", ""); pdfDoc.AddPage(); pdfDoc.SetFont("Helvetica", "", 10)
	text := stripHTML(html)
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" { pdfDoc.Ln(4) } else { pdfDoc.MultiCell(0, 5, line, "", "", false) }
	}
	var buf bytes.Buffer
	if err := pdfDoc.Output(&buf); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func stripHTML(s string) string {
	inTag, result := false, new(strings.Builder)
	for _, c := range s {
		if c == '<' { inTag = true } else if c == '>' { inTag = false } else if !inTag { result.WriteRune(c) }
	}
	return strings.TrimSpace(result.String())
}

// ── PDF Service ───

func MergePDFs(readers []io.ReadSeeker) ([]byte, error) {
	var buf bytes.Buffer
	if err := api.MergeRaw(readers, &buf, false, model.NewDefaultConfiguration()); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func SplitPDF(data []byte) ([]byte, error) {
	rs := bytes.NewReader(data)
	conf := model.NewDefaultConfiguration()
	ctx, err := api.ReadContext(rs, conf)
	if err != nil { return nil, err }
	var buf bytes.Buffer; zw := zip.NewWriter(&buf)
	for i := 1; i <= ctx.PageCount; i++ {
		pr, err := api.ExtractPage(ctx, i)
		if err != nil { continue }
		f, _ := zw.Create(fmt.Sprintf("page_%d.pdf", i)); io.Copy(f, pr)
	}
	zw.Close(); return buf.Bytes(), nil
}

func CompressPDF(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := api.Optimize(bytes.NewReader(data), &buf, model.NewDefaultConfiguration()); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func RotatePDF(data []byte, rotation int) ([]byte, error) {
	var buf bytes.Buffer
	if err := api.Rotate(bytes.NewReader(data), &buf, rotation, nil, model.NewDefaultConfiguration()); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func ProtectPDF(data []byte, password string) ([]byte, error) {
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration(); conf.UserPW = password; conf.OwnerPW = password
	if err := api.Encrypt(bytes.NewReader(data), &buf, conf); err != nil { return nil, err }
	return buf.Bytes(), nil
}

func UnlockPDF(data []byte, password string) ([]byte, error) {
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration(); conf.UserPW = password; conf.OwnerPW = password
	if err := api.Decrypt(bytes.NewReader(data), &buf, conf); err != nil {
		if strings.Contains(err.Error(), "password") || strings.Contains(err.Error(), "auth") { return nil, fmt.Errorf("incorrect password") }
		return nil, err
	}
	return buf.Bytes(), nil
}

// ── Image Service ───

func decodeImg(data []byte) (image.Image, string, error) { return image.Decode(bytes.NewReader(data)) }

func encodeImg(img image.Image, format string, quality int) ([]byte, error) {
	var buf bytes.Buffer
	switch format { case "jpeg","jpg": jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); case "png": png.Encode(&buf, img); default: jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}) }
	return buf.Bytes(), nil
}

func ResizeImage(data []byte, width, height int) ([]byte, error) {
	img, format, err := decodeImg(data)
	if err != nil { return nil, err }
	return encodeImg(imaging.Resize(img, width, height, imaging.Lanczos), format, 90)
}

func CompressImage(data []byte, quality int) ([]byte, error) {
	img, _, err := decodeImg(data)
	if err != nil { return nil, err }
	return encodeImg(img, "jpeg", quality)
}

func ConvertImage(data []byte, targetFormat string) ([]byte, string, error) {
	img, _, err := decodeImg(data)
	if err != nil { return nil, "", err }
	var mime string
	switch targetFormat { case "png": mime = "image/png"; case "webp","bmp": mime = "image/" + targetFormat; default: mime = "image/jpeg" }
	result, err := encodeImg(img, targetFormat, 90)
	return result, mime, err
}

func CropImage(data []byte, x, y, w, h float64) ([]byte, error) {
	img, format, err := decodeImg(data)
	if err != nil { return nil, err }
	bounds := img.Bounds()
	cropped := imaging.Crop(img, image.Rect(int(x*float64(bounds.Dx())), int(y*float64(bounds.Dy())), int((x+w)*float64(bounds.Dx())), int((y+h)*float64(bounds.Dy()))))
	return encodeImg(cropped, format, 90)
}

func RotateImage(data []byte, angle float64) ([]byte, error) {
	img, format, err := decodeImg(data)
	if err != nil { return nil, err }
	return encodeImg(imaging.Rotate(img, angle, color.Black), format, 90)
}

func WatermarkImage(data []byte, text string) ([]byte, error) {
	img, format, err := decodeImg(data)
	if err != nil { return nil, err }
	return encodeImg(img, format, 90)
}

func FaviconGen(data []byte) ([]byte, error) {
	img, _, err := decodeImg(data)
	if err != nil { return nil, err }
	sizes := []int{16, 32, 48}
	var icons []*image.NRGBA
	for _, s := range sizes { icons = append(icons, imaging.Resize(img, s, s, imaging.Lanczos)) }
	buf := new(bytes.Buffer); png.Encode(buf, icons[1]); return buf.Bytes(), nil
}

func ReadEXIF(data []byte) (string, error) {
	rawExif, err := exif.SearchAndExtractExif(data)
	if err != nil { return "No EXIF data found", nil }
	entries, _, err := exif.GetFlatExifData(rawExif, nil)
	if err != nil { return "", err }
	var parts []string
	for _, e := range entries {
		if e.Formatted != "" { parts = append(parts, fmt.Sprintf("%s: %s", e.TagName, e.Formatted)) }
	}
	if len(parts) == 0 { return "No EXIF data found", nil }
	return strings.Join(parts, "\n"), nil
}

// ── QR Service ───

func GenerateQR(text string) ([]byte, error) { return qrcode.Encode(text, qrcode.Medium, 256) }
