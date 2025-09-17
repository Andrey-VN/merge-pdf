package pdf

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

const (
	memoryLimit    = 50 << 20  // 50 MB — лимит для памяти
	maxRequestSize = 200 << 20 // 200 MB — общий лимит запроса
	keyFiles       = "files"
)

type PdfHandlerDeps struct {
}

type PdfHandler struct {
}

func NewPdfHandler(router *http.ServeMux) {
	handler := PdfHandler{}

	router.HandleFunc("POST /pdf_merge", handler.PdfMerge())
	router.HandleFunc("POST /pdf_convert_zip", handler.PdfFilesConvertZip())
	router.HandleFunc("POST /pdf_view_one", handler.PdfViewOne())
}

func (handler *PdfHandler) PdfMerge() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(100 << 20); err != nil {
			http.Error(w, "Метод не поддерживается", http.StatusBadRequest)
			return
		}
		defer r.MultipartForm.RemoveAll() // очистка временных файлов

		files := r.MultipartForm.File[keyFiles]

		var pdfReaders []io.ReadSeeker
		// var inFiles []string
		for _, header := range files {
			file, isErr := validPdfFile(w, header)
			if isErr {
				return
			}
			buf := new(bytes.Buffer)
			if _, err := io.Copy(buf, file); err != nil {
				file.Close()
				http.Error(w, "Ошибка чтения файла: "+err.Error(), http.StatusInternalServerError)
				return
			}

			pdfReaders = append(pdfReaders, bytes.NewReader(buf.Bytes()))
			// inFiles = append(inFiles, header.Filename)
		}

		var outBuf bytes.Buffer
		// Создайте конфигурацию (при необходимости)
		if err := api.MergeRaw(pdfReaders, &outBuf, false, nil); err != nil {
			http.Error(w, "Ошибка объединения PDF: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Отправляем объединённый PDF
		w.Header().Set("Content-Disposition", "attachment; filename=merged.pdf")
		w.Header().Set("Content-Type", "application/pdf")
		w.Write(outBuf.Bytes())
	}
}

func (handler *PdfHandler) PdfFilesConvertZip() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		// Разбор multipart-формы
		if err := r.ParseMultipartForm(100 << 20); err != nil {
			http.Error(w, "Ошибка разбора формы: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer r.MultipartForm.RemoveAll() // очистка временных файлов

		files := r.MultipartForm.File["files"]
		if len(files) == 0 {
			http.Error(w, "Нет файлов для загрузки", http.StatusBadRequest)
			return
		}

		var totalSize int64
		for _, header := range files {
			totalSize += header.Size
		}

		var buf *bytes.Buffer

		var zipWriter *zip.Writer
		var zipFile *os.File
		var zipFilePath string

		if totalSize <= memoryLimit {
			buf = new(bytes.Buffer)
			zipWriter = zip.NewWriter(buf)
		} else {
			var err error
			// temp := os.TempDir()
			// zipFilePath = filepath.Join(temp, "returned_files.zip")
			// zipFile, err = os.Create(zipFilePath)
			// 		if err != nil {
			// 	http.Error(w, "Не удалось создать временный ZIP: "+err.Error(), http.StatusInternalServerError)
			// 	return
			// }

			zipFile, err = os.CreateTemp("", "returned-*.zip") // уникальное имя
			if err != nil {
				http.Error(w, "Не удалось создать временный ZIP: "+err.Error(), http.StatusInternalServerError)
				return
			}
			zipFilePath = zipFile.Name()
			defer os.Remove(zipFilePath) // удаляем после завершения
			// defer zipFile.Close()

			zipWriter = zip.NewWriter(zipFile)
		}

		for _, header := range files {
			// if filepath.Ext(header.Filename) != ".pdf" {
			// 	http.Error(w, "Только PDF файлы разрешены: "+header.Filename, http.StatusBadRequest)
			// 	return
			// }
			// Безопасное имя файла
			file, isErr := validPdfFile(w, header)
			if isErr {
				return
			}

			fw, err := zipWriter.Create(header.Filename)
			if err != nil {
				file.Close()
				http.Error(w, "Ошибка при создании ZIP записи: "+err.Error(), http.StatusInternalServerError)
				return
			}

			_, err = io.Copy(fw, file)
			file.Close()
			if err != nil {
				http.Error(w, "Ошибка при записи файла в ZIP: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		// if err := zipWriter.Close(); err != nil {
		// 	http.Error(w, "Ошибка при завершении ZIP: "+err.Error(), http.StatusInternalServerError)
		// 	return
		// }

		// if zipFile != nil {
		// 	zipFile.Close()
		// }

		// Отправляем архив клиенту
		w.Header().Set("Content-Disposition", "attachment; filename=returned_files.zip")
		w.Header().Set("Content-Type", "application/zip")

		if buf != nil {
			w.Write(buf.Bytes())
		} else {
			zipWriter.Close()
			http.ServeFile(w, r, zipFilePath)
			// os.Remove(zipFilePath)
		}
	}

}

// Проверяем, что файл начинается с "%PDF"
func isPDF(file io.ReadSeeker) bool {
	buf := make([]byte, 4)
	if _, err := file.Read(buf); err != nil {
		return false
	}
	file.Seek(0, 0)
	return string(buf) == "%PDF"
}

func validPdfFile(w http.ResponseWriter, header *multipart.FileHeader) (multipart.File, bool) {
	safeName := filepath.Base(header.Filename)
	if !strings.HasSuffix(strings.ToLower(safeName), ".pdf") {
		http.Error(w, "Только PDF файлы разрешены: "+safeName, http.StatusBadRequest)
		return nil, true
	}

	file, err := header.Open()
	if err != nil {
		http.Error(w, "Не удалось открыть файл: "+err.Error(), http.StatusInternalServerError)
		return nil, true
	}

	// Проверка на PDF
	// if seeker, ok := file.(io.ReadSeeker); ok {
	if !isPDF(file) {
		file.Close()
		http.Error(w, "Файл не является PDF: "+safeName, http.StatusBadRequest)
		return nil, true
	}
	// }
	return file, false
}

func (handler *PdfHandler) PdfViewOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Не удалось прочитать файл: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Проверка расширения файла
		if filepath.Ext(header.Filename) != ".pdf" {
			http.Error(w, "Только PDF файлы разрешены", http.StatusBadRequest)
			return
		}
		fmt.Println(header.Filename)

		// Сохраняем файл во временную директорию
		tempDir := "uploads"
		os.MkdirAll(tempDir, os.ModePerm)
		filePath := filepath.Join(tempDir, header.Filename)

		out, err := os.Create(filePath)
		if err != nil {
			http.Error(w, "Не удалось создать файл: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer out.Close()

		_, err = io.Copy(out, file)
		if err != nil {
			http.Error(w, "Ошибка при сохранении: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Отправляем обратно тот же файл
		w.Header().Set("Content-Disposition", "attachment; filename="+header.Filename)
		w.Header().Set("Content-Type", "application/pdf")

		http.ServeFile(w, r, filePath)
	}

}
