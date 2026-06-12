package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

var allowedExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
}
var allowedMimeType = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
}

const maxSize = 1024 * 1024

// 1024 * 1024
func ValidateAndSaveFile(fileHeader *multipart.FileHeader, uploadDir string) (string, error) {
	// check file extension
	extension := strings.ToLower(filepath.Ext(fileHeader.Filename)) // lấy phần mở rộng của file và chuyển sang chữ thường
	if !allowedExt[extension] {
		return "", fmt.Errorf("tới công chiện roi,file extension must be one of: %v", []string{`.jpg`, `.jpeg`, `.png`})
	}
	// check file size
	if fileHeader.Size > maxSize {
		return "", fmt.Errorf("Sai rồi ba ơi,file size must be less than %d bytes", maxSize)
	}
	// check file type
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	buffer := make([]byte, 512) // đọc 512 byte đầu tiên của file
	n, err := file.Read(buffer)

	if err != nil && err != io.EOF { // nếu err khác nil và khác io.EOF thì báo lỗi
		return "", fmt.Errorf("đọc không được ba,error reading file: %v", err)
	}
	buffer = buffer[:n] // cắt buffer

	mimeType := http.DetectContentType(buffer)
	if !allowedMimeType[mimeType] {
		return "", fmt.Errorf("có chắc đúng file ko ông nội,file type must be image/jpeg or image/png")
	}
	//change file name
	// fileName := fmt.Sprintf("%s%s", time.Now().Format("20060102150405"), extension)
	fileName := fmt.Sprintf("%s%s", uuid.New().String(), extension)
	// create directory
	err = os.MkdirAll(uploadDir, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("error creating directory: %v", err)
	}
	saveFile := filepath.Join(uploadDir, fileName) // tạo đường dẫn file
	if err := SaveFile(fileHeader, saveFile); err != nil {
		return "", fmt.Errorf("error saving file: %v", err)
	}
	return fileName, nil
}
func SaveFile(fileHeader *multipart.FileHeader, destination string) error {
	// save file
	src, err := fileHeader.Open() // mở file
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer src.Close()
	out, err := os.Create(destination) // tạo file
	if err != nil {
		return fmt.Errorf("error creating file: %v", err)
	}
	defer out.Close()          // đóng file
	_, err = io.Copy(out, src) // copy file
	if err != nil {
		return fmt.Errorf("error copying file: %v", err)
	}
	return err

}
