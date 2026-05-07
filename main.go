package main

import (
	"log"
	"net/http"
	"os"

	"github.com/dxroot-x/daily-tools-go/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }

	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/", serveStatic)
	mux.HandleFunc("GET /", handler.Home)

	// Convert
	mux.HandleFunc("GET /convert/to-pdf", handler.FilesToPDFPage)
	mux.HandleFunc("POST /convert/to-pdf", handler.FilesToPDF)
	mux.HandleFunc("GET /convert/pdf-to-word", handler.PDFToWordPage)
	mux.HandleFunc("POST /convert/pdf-to-word", handler.PDFToWord)
	mux.HandleFunc("GET /convert/pdf-to-images", handler.PDFToImagesPage)
	mux.HandleFunc("POST /convert/pdf-to-images", handler.PDFToImages)
	mux.HandleFunc("GET /convert/pdf-to-text", handler.PDFToTextPage)
	mux.HandleFunc("POST /convert/pdf-to-text", handler.PDFToText)
	mux.HandleFunc("GET /convert/html-to-pdf", handler.HTMLToPDFPage)
	mux.HandleFunc("POST /convert/html-to-pdf", handler.HTMLToPDF)

	// PDF
	mux.HandleFunc("GET /pdf/merge", handler.MergePage)
	mux.HandleFunc("POST /pdf/merge", handler.Merge)
	mux.HandleFunc("GET /pdf/split", handler.SplitPage)
	mux.HandleFunc("POST /pdf/split", handler.Split)
	mux.HandleFunc("GET /pdf/compress", handler.PDFCompressPage)
	mux.HandleFunc("POST /pdf/compress", handler.PDFCompress)
	mux.HandleFunc("GET /pdf/rotate", handler.PDFRotatePage)
	mux.HandleFunc("POST /pdf/rotate", handler.PDFRotate)
	mux.HandleFunc("GET /pdf/protect", handler.ProtectPage)
	mux.HandleFunc("POST /pdf/protect", handler.Protect)
	mux.HandleFunc("GET /pdf/unlock", handler.UnlockPage)
	mux.HandleFunc("POST /pdf/unlock", handler.Unlock)

	// Image
	mux.HandleFunc("GET /image/resize", handler.ResizePage)
	mux.HandleFunc("POST /image/resize", handler.Resize)
	mux.HandleFunc("GET /image/compress", handler.ImgCompressPage)
	mux.HandleFunc("POST /image/compress", handler.ImgCompress)
	mux.HandleFunc("GET /image/convert", handler.ConvertPage)
	mux.HandleFunc("POST /image/convert", handler.Convert)
	mux.HandleFunc("GET /image/crop", handler.CropPage)
	mux.HandleFunc("POST /image/crop", handler.Crop)
	mux.HandleFunc("GET /image/rotate", handler.ImgRotatePage)
	mux.HandleFunc("POST /image/rotate", handler.ImgRotate)
	mux.HandleFunc("GET /image/watermark", handler.WatermarkPage)
	mux.HandleFunc("POST /image/watermark", handler.Watermark)
	mux.HandleFunc("GET /image/favicon", handler.FaviconPage)
	mux.HandleFunc("POST /image/favicon", handler.Favicon)
	mux.HandleFunc("GET /image/exif", handler.EXIFPage)
	mux.HandleFunc("POST /image/exif", handler.EXIF)

	// Text (client-side pages)
	for _, t := range []string{"json-formatter","csv-json","base64","url-encode","word-counter","markdown","case-converter","text-diff","regex-tester","slug-generator","json-yaml","lorem-ipsum"} {
		mux.HandleFunc("GET /text/"+t, handler.MakeToolPage("text", t))
	}

	// Calc (client-side pages)
	for _, t := range []string{"calculator","unit-converter","color-converter","percentage","date","timestamp","number-base","pomodoro"} {
		mux.HandleFunc("GET /calc/"+t, handler.MakeToolPage("calc", t))
	}

	// QR
	mux.HandleFunc("GET /qr/generate", handler.QRGeneratePage)
	mux.HandleFunc("POST /qr/generate", handler.QRGenerate)
	mux.HandleFunc("GET /qr/read", handler.QRReadPage)

	// Security (client-side pages)
	mux.HandleFunc("GET /security/password-generator", handler.MakeToolPage("security", "password-generator"))
	mux.HandleFunc("GET /security/hash-generator", handler.MakeToolPage("security", "hash-generator"))

	log.Printf("daily-tools-go running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.StripPrefix("/static/", http.FileServer(http.Dir("static"))).ServeHTTP(w, r)
}
