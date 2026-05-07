package handler

import (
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
	tmpl, err = template.ParseGlob("template/*.html")
	if err != nil { log.Fatal("template:", err) }
	tmpl = template.Must(tmpl.ParseGlob("template/pages/*.html"))
	tmpl = template.Must(tmpl.ParseGlob("template/partials/*.html"))
	log.SetFlags(0)
}

func render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.ExecuteTemplate(w, name, data)
}

func errorResult(w http.ResponseWriter, msg string) {
	render(w, "result-error.html", map[string]string{"Error": msg})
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
	files := r.MultipartForm.File["files"]
	var readers []io.ReadSeeker
	var names []string
	for _, fh := range files {
		f, _ := fh.Open()
		data, _ := io.ReadAll(f)
		f.Close()
		readers = append(readers, strings.NewReader(string(data)))
		names = append(names, fh.Filename)
	}
	return readers, names, nil
}

var categories = []struct{ID,Name,Icon string}{
	{"convert","Document Conversion","bi-arrow-left-right"},
	{"pdf","PDF Tools","bi-file-pdf-fill"},
	{"image","Image Tools","bi-image-fill"},
	{"text","Text & Data","bi-braces"},
	{"calc","Calculators","bi-calculator-fill"},
	{"qr","QR Code","bi-qr-code"},
	{"security","Security","bi-shield-lock-fill"},
}

func toolPage(w http.ResponseWriter, data map[string]any) {
	if data == nil { data = map[string]any{} }
	data["Categories"] = categories
	render(w, "tool.html", data)
}

func Home(w http.ResponseWriter, r *http.Request) {
	render(w, "home.html", map[string]any{"Categories": categories})
}

func MakeToolPage(cat, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl.ExecuteTemplate(w, name+".html", map[string]any{"Categories": categories, "Category": cat})
	}
}

// Convert handlers
func FilesToPDFPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Files to PDF","Description":"Convert images, DOCX, TXT to PDF","Endpoint":"/convert/to-pdf","Accept":".jpg,.jpeg,.png,.webp,.txt,.docx","Multiple":true,"Category":"convert"}) }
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
func PDFToWordPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"PDF to Word","Description":"Convert PDF to DOCX","Endpoint":"/convert/pdf-to-word","Accept":".pdf","Category":"convert"}) }
func PDFToWord(w http.ResponseWriter, r *http.Request) {
	data, fname, _ := readFile(r)
	result, err := service.PDFToDOCX(data)
	if err != nil { errorResult(w, err.Error()); return }
	name := strings.TrimSuffix(fname, filepath.Ext(fname)) + ".docx"
	sendFile(w, result, name, "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
}
func PDFToImagesPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"PDF to Images","Description":"Convert PDF pages","Endpoint":"/convert/pdf-to-images","Accept":".pdf","Category":"convert"}) }
func PDFToImages(w http.ResponseWriter, r *http.Request) { errorResult(w, "PDF to Images requires MuPDF (coming soon)") }
func PDFToTextPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"PDF to Text","Description":"Extract text","Endpoint":"/convert/pdf-to-text","Accept":".pdf","Category":"convert"}) }
func PDFToText(w http.ResponseWriter, r *http.Request) {
	data, _, _ := readFile(r)
	text, err := service.PDFToText(data)
	if err != nil { errorResult(w, err.Error()); return }
	render(w, "result-text.html", map[string]string{"Text": text})
}
func HTMLToPDFPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"HTML to PDF","Description":"Convert HTML content","Endpoint":"/convert/html-to-pdf","TextInput":true,"TextLabel":"HTML Content","Placeholder":"<h1>Hello</h1>","Category":"convert"}) }
func HTMLToPDF(w http.ResponseWriter, r *http.Request) {
	r.ParseForm(); html := r.FormValue("text")
	result, err := service.HTMLToPDF(html)
	if err != nil { errorResult(w, err.Error()); return }
	sendFile(w, result, "converted.pdf", "application/pdf")
}

// PDF handlers
func MergePage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Merge PDFs","Description":"Combine PDFs","Endpoint":"/pdf/merge","Accept":".pdf","Multiple":true,"Category":"pdf"}) }
func Merge(w http.ResponseWriter, r *http.Request) { readers, _, err := readFiles(r); if err != nil || len(readers) < 2 { errorResult(w, "Upload 2+ PDFs"); return }; result, err := service.MergePDFs(readers); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, "merged.pdf", "application/pdf") }
func SplitPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Split PDF","Description":"Split into pages","Endpoint":"/pdf/split","Accept":".pdf","Category":"pdf"}) }
func Split(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.SplitPDF(data); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_split.zip", "application/zip") }
func PDFCompressPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Compress PDF","Description":"Reduce size","Endpoint":"/pdf/compress","Accept":".pdf","Category":"pdf"}) }
func PDFCompress(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.CompressPDF(data); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_compressed.pdf", "application/pdf") }
func PDFRotatePage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Rotate PDF","Description":"Rotate pages","Endpoint":"/pdf/rotate","Accept":".pdf","Category":"pdf"}) }
func PDFRotate(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); rotation := 90; if r.FormValue("rotation") == "180" { rotation = 180 } else if r.FormValue("rotation") == "270" { rotation = 270 }; result, err := service.RotatePDF(data, rotation); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_rotated.pdf", "application/pdf") }
func ProtectPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Protect PDF","Description":"Add password","Endpoint":"/pdf/protect","Accept":".pdf","Category":"pdf"}) }
func Protect(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); pw := r.FormValue("password"); if pw == "" { errorResult(w, "Enter password"); return }; result, err := service.ProtectPDF(data, pw); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_protected.pdf", "application/pdf") }
func UnlockPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Unlock PDF","Description":"Remove password","Endpoint":"/pdf/unlock","Accept":".pdf","Category":"pdf"}) }
func Unlock(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); pw := r.FormValue("password"); result, err := service.UnlockPDF(data, pw); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"_unlocked.pdf", "application/pdf") }

// Image handlers
func ResizePage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Resize Image","Description":"Resize dimensions","Endpoint":"/image/resize","Accept":".jpg,.jpeg,.png,.webp","Category":"image"}) }
func Resize(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); width, height := 800, 0; fmt.Sscanf(r.FormValue("width"), "%d", &width); fmt.Sscanf(r.FormValue("height"), "%d", &height); result, err := service.ResizeImage(data, width, height); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_resized"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func ImgCompressPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Compress Image","Description":"Reduce file size","Endpoint":"/image/compress","Accept":".jpg,.jpeg,.png,.webp","Category":"image"}) }
func ImgCompress(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.CompressImage(data, 70); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_compressed.jpg", "image/jpeg") }
func ConvertPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Convert Format","Description":"Convert format","Endpoint":"/image/convert","Accept":".jpg,.jpeg,.png,.webp,.bmp","Category":"image"}) }
func Convert(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); format := r.FormValue("format"); if format == "" { format = "png" }; result, mime, err := service.ConvertImage(data, format); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, strings.TrimSuffix(fname, filepath.Ext(fname))+"."+format, mime) }
func CropPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Crop Image","Description":"Crop images","Endpoint":"/image/crop","Accept":".jpg,.jpeg,.png,.webp","Category":"image"}) }
func Crop(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.CropImage(data, 0, 0, 1, 1); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_cropped"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func ImgRotatePage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Rotate / Flip","Description":"Rotate images","Endpoint":"/image/rotate","Accept":".jpg,.jpeg,.png,.webp","Category":"image"}) }
func ImgRotate(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.RotateImage(data, 90); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_rotated"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func WatermarkPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Add Watermark","Description":"Text watermark","Endpoint":"/image/watermark","Accept":".jpg,.jpeg,.png,.webp","Category":"image"}) }
func Watermark(w http.ResponseWriter, r *http.Request) { data, fname, _ := readFile(r); result, err := service.WatermarkImage(data, "Watermark"); if err != nil { errorResult(w, err.Error()); return }; ext := filepath.Ext(fname); sendFile(w, result, strings.TrimSuffix(fname, ext)+"_watermarked"+ext, "image/"+strings.TrimPrefix(ext, ".")) }
func FaviconPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Favicon Generator","Description":"Create .ico","Endpoint":"/image/favicon","Accept":".jpg,.jpeg,.png,.webp","Category":"image"}) }
func Favicon(w http.ResponseWriter, r *http.Request) { data, _, _ := readFile(r); result, err := service.FaviconGen(data); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, result, "favicon.ico", "image/x-icon") }
func EXIFPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"EXIF Viewer","Description":"View metadata","Endpoint":"/image/exif","Accept":".jpg,.jpeg,.tiff","Category":"image"}) }
func EXIF(w http.ResponseWriter, r *http.Request) { data, _, _ := readFile(r); text, err := service.ReadEXIF(data); if err != nil { errorResult(w, err.Error()); return }; render(w, "result-text.html", map[string]string{"Text": text}) }

// QR handlers
func QRGeneratePage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Generate QR","Description":"Create QR code","Category":"qr","QRGenerate":true}) }
func QRGenerate(w http.ResponseWriter, r *http.Request) { r.ParseForm(); text := r.FormValue("text"); if text == "" { errorResult(w, "Enter text"); return }; png, err := service.GenerateQR(text); if err != nil { errorResult(w, err.Error()); return }; sendFile(w, png, "qr.png", "image/png") }
func QRReadPage(w http.ResponseWriter, r *http.Request) { toolPage(w, map[string]any{"Title":"Read QR","Description":"Decode QR","Accept":".jpg,.jpeg,.png","Category":"qr"}) }
