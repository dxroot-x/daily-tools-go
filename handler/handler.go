package handler

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/dxroot-x/daily-tools-go/service"
)

var tmpl *template.Template

func init() {
	var err error
	tmpl = template.New("").Funcs(template.FuncMap{
		"safe": func(s string) template.HTML { return template.HTML(s) },
	})
	_, err = tmpl.ParseGlob("template/*.html")
	if err != nil { log.Fatal("template base:", err) }
	_, err = tmpl.ParseGlob("template/pages/*.html")
	if err != nil { log.Fatal("template pages:", err) }
	_, err = tmpl.ParseGlob("template/partials/*.html")
	if err != nil { log.Fatal("template partials:", err) }
	log.SetFlags(0)
}

func render(w http.ResponseWriter, data map[string]any, contentName string, contentData any) {
	if data == nil { data = map[string]any{} }
	data["Categories"] = categories
	if data["Title"] == nil { data["Title"] = "Everyday Tools" }

	// Render body into a buffer
	var body bytes.Buffer
	if contentName != "" {
		if err := tmpl.ExecuteTemplate(&body, contentName, contentData); err != nil {
			log.Printf("content template %s: %v", contentName, err)
		}
	}
	data["Body"] = template.HTML(body.String())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("render layout: %v", err)
	}
}

func errorResult(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "text/html")
	tmpl.ExecuteTemplate(w, "result-error", map[string]string{"Error": msg})
}

func sendFile(w http.ResponseWriter, data []byte, filename, mime string) {
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Write(data)
}

func readFile(r *http.Request) ([]byte, string, error) {
	if err := r.ParseMultipartForm(100 << 20); err != nil { return nil, "", err }
	files := r.MultipartForm.File["files"]
	if len(files) == 0 { return nil, "", http.ErrMissingFile }
	f, _ := files[0].Open()
	defer f.Close()
	data, _ := io.ReadAll(f)
	return data, files[0].Filename, nil
}

func readFiles(r *http.Request) ([]io.ReadSeeker, []string, error) {
	if err := r.ParseMultipartForm(100 << 20); err != nil { return nil, nil, err }
	var readers []io.ReadSeeker
	var names []string
	for _, fh := range r.MultipartForm.File["files"] {
		f, _ := fh.Open()
		data, _ := io.ReadAll(f)
		f.Close()
		readers = append(readers, strings.NewReader(string(data)))
		names = append(names, fh.Filename)
	}
	return readers, names, nil
}

var categories = []struct{ ID, Name, Icon string }{
	{"convert", "Document Conversion", "bi-arrow-left-right"},
	{"pdf", "PDF Tools", "bi-file-pdf-fill"},
	{"image", "Image Tools", "bi-image-fill"},
	{"text", "Text & Data", "bi-braces"},
	{"calc", "Calculators", "bi-calculator-fill"},
	{"qr", "QR Code", "bi-qr-code"},
	{"security", "Security", "bi-shield-lock-fill"},
}

func Home(w http.ResponseWriter, r *http.Request) {
	render(w, map[string]any{"Title": "Everyday Tools"}, "home-body", nil)
}

func toolPage(title, desc, endpoint, accept string, multiple bool, category string) map[string]any {
	return map[string]any{
		"Title": title, "Description": desc, "Endpoint": endpoint,
		"Accept": accept, "Multiple": multiple, "Category": category,
	}
}

// Convert
func FilesToPDFPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Files to PDF", "Convert images, DOCX, TXT to PDF", "/convert/to-pdf", ".jpg,.jpeg,.png,.webp,.txt,.docx", true, "convert"), "tool-body", nil) }
func FilesToPDF(w http.ResponseWriter, r *http.Request) {
	readers, names, err := readFiles(r)
	if err != nil { errorResult(w, "Upload files"); return }
	var parts []service.PDFPart
	for i, r := range readers {
		data, _ := io.ReadAll(r)
		name := strings.ToLower(names[i])
		switch {
		case strings.HasSuffix(name, ".docx"): parts = append(parts, service.PDFPart{Name: names[i], Data: data, IsDocx: true})
		case strings.HasSuffix(name, ".txt"): parts = append(parts, service.PDFPart{Name: names[i], Data: data, IsText: true})
		default: parts = append(parts, service.PDFPart{Name: names[i], Data: data, IsImage: true})
		}
	}
	result, err := service.MergeToPDF(parts)
	if err != nil { errorResult(w, err.Error()); return }
	sendFile(w, result, "converted.pdf", "application/pdf")
}
func PDFToWordPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("PDF to Word", "Convert PDF to DOCX", "/convert/pdf-to-word", ".pdf", false, "convert"), "tool-body", nil) }
func PDFToWord(w http.ResponseWriter, r *http.Request) {
	data, fname, _ := readFile(r)
	result, err := service.PDFToDOCX(data)
	if err != nil { errorResult(w, err.Error()); return }
	sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+".docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
}
func PDFToImagesPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("PDF to Images", "Convert PDF pages to images", "/convert/pdf-to-images", ".pdf", false, "convert"), "tool-body", nil) }
func PDFToImages(w http.ResponseWriter, r *http.Request) { errorResult(w, "PDF to Images requires MuPDF (coming soon)") }
func PDFToTextPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("PDF to Text", "Extract text from PDF", "/convert/pdf-to-text", ".pdf", false, "convert"), "tool-body", nil) }
func PDFToText(w http.ResponseWriter, r *http.Request) {
	data, _, _ := readFile(r)
	text, err := service.PDFToText(data)
	if err != nil { errorResult(w, err.Error()); return }
	w.Header().Set("Content-Type", "text/html")
	tmpl.ExecuteTemplate(w, "result-text", map[string]string{"Text": text})
}
func HTMLToPDFPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("HTML to PDF", "Convert HTML to PDF", "/convert/html-to-pdf", "", false, "convert"), "html-input-body", nil) }
func HTMLToPDF(w http.ResponseWriter, r *http.Request) {
	r.ParseForm(); html := r.FormValue("text")
	result, err := service.HTMLToPDF(html)
	if err != nil { errorResult(w, err.Error()); return }
	sendFile(w, result, "converted.pdf", "application/pdf")
}

// PDF
func MergePage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Merge PDFs", "Combine PDFs", "/pdf/merge", ".pdf", true, "pdf"), "tool-body", nil) }
func Merge(w http.ResponseWriter, r *http.Request) { readers, _, err := readFiles(r); if err != nil || len(readers) < 2 { errorResult(w, "Upload 2+ PDFs"); return }; result, err := service.MergePDFs(readers); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, "merged.pdf", "application/pdf") }
func SplitPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Split PDF", "Split into pages", "/pdf/split", ".pdf", false, "pdf"), "tool-body", nil) }
func Split(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.SplitPDF(data); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_split.zip", "application/zip") }
func PDFCompressPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Compress PDF", "Reduce size", "/pdf/compress", ".pdf", false, "pdf"), "tool-body", nil) }
func PDFCompress(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.CompressPDF(data); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_compressed.pdf", "application/pdf") }
func PDFRotatePage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Rotate PDF", "Rotate pages", "/pdf/rotate", ".pdf", false, "pdf"), "tool-body", nil) }
func PDFRotate(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); rotation := 90; if r.FormValue("rotation") == "180" { rotation = 180 } else if r.FormValue("rotation") == "270" { rotation = 270 }; result, err := service.RotatePDF(data, rotation); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_rotated.pdf", "application/pdf") }
func ProtectPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Protect PDF", "Add password", "/pdf/protect", ".pdf", false, "pdf"), "tool-body", nil) }
func Protect(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); pw := r.FormValue("password"); if pw == "" { errorResult(w, "Enter password"); return }; result, err := service.ProtectPDF(data, pw); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_protected.pdf", "application/pdf") }
func UnlockPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Unlock PDF", "Remove password", "/pdf/unlock", ".pdf", false, "pdf"), "tool-body", nil) }
func Unlock(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); pw := r.FormValue("password"); result, err := service.UnlockPDF(data, pw); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_unlocked.pdf", "application/pdf") }

// Image
func ResizePage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Resize Image", "Resize dimensions", "/image/resize", ".jpg,.jpeg,.png,.webp", false, "image"), "tool-body", nil) }
func Resize(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); width, height := 800, 0; fmt.Sscanf(r.FormValue("width"), "%d", &width); fmt.Sscanf(r.FormValue("height"), "%d", &height); result, err := service.ResizeImage(data, width, height); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_resized"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func ImgCompressPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Compress Image", "Reduce file size", "/image/compress", ".jpg,.jpeg,.png,.webp", false, "image"), "tool-body", nil) }
func ImgCompress(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.CompressImage(data, 70); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_compressed.jpg", "image/jpeg") }
func ConvertPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Convert Format", "Convert format", "/image/convert", ".jpg,.jpeg,.png,.webp,.bmp", false, "image"), "tool-body", nil) }
func Convert(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); format := r.FormValue("format"); if format == "" { format = "png" }; result, mime, err := service.ConvertImage(data, format); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"."+format, mime) }
func CropPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Crop Image", "Crop images", "/image/crop", ".jpg,.jpeg,.png,.webp", false, "image"), "tool-body", nil) }
func Crop(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.CropImage(data, 0, 0, 1, 1); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_cropped"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func ImgRotatePage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Rotate / Flip", "Rotate images", "/image/rotate", ".jpg,.jpeg,.png,.webp", false, "image"), "tool-body", nil) }
func ImgRotate(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.RotateImage(data, 90); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_rotated"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func WatermarkPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Add Watermark", "Text watermark", "/image/watermark", ".jpg,.jpeg,.png,.webp", false, "image"), "tool-body", nil) }
func Watermark(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.WatermarkImage(data, "Watermark"); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_watermarked"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func FaviconPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Favicon Generator", "Create .ico", "/image/favicon", ".jpg,.jpeg,.png,.webp", false, "image"), "tool-body", nil) }
func Favicon(w http.ResponseWriter, r *http.Request) { data, _, _ := readFile(r); result, err := service.FaviconGen(data); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, "favicon.ico", "image/x-icon") }
func EXIFPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("EXIF Viewer", "View metadata", "/image/exif", ".jpg,.jpeg,.tiff", false, "image"), "tool-body", nil) }
func EXIF(w http.ResponseWriter, r *http.Request) { data, _, _ := readFile(r); text, err := service.ReadEXIF(data); if err != nil { errorResult(w, err.Error()); return }; w.Header().Set("Content-Type", "text/html"); tmpl.ExecuteTemplate(w, "result-text", map[string]string{"Text": text}) }

// QR
func QRGeneratePage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Generate QR", "Create QR code", "/qr/generate", "", false, "qr"), "qr-body", nil) }
func QRGenerate(w http.ResponseWriter, r *http.Request) { r.ParseForm(); text := r.FormValue("text"); if text == "" { errorResult(w, "Enter text or URL"); return }; png, err := service.GenerateQR(text); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, png, "qr.png", "image/png") }
func QRReadPage(w http.ResponseWriter, r *http.Request) { render(w, toolPage("Read QR", "Decode QR from image", "/qr/read", ".jpg,.jpeg,.png", false, "qr"), "tool-body", nil) }

// Client-side tool pages
func MakeToolPage(cat, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		render(w, map[string]any{"Title": strings.Title(strings.ReplaceAll(name, "-", " ")), "Category": cat}, "placeholder-body", nil)
	}
}
