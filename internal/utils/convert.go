package utils

import (
	"regexp"
	"strings"
)

var (
	matchFirstCap = regexp.MustCompile(`(.)([A-Z][a-z]+)`)
	matchAllCap   = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

func CamelToSnake(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "$1_$2") // ProductImage[0].ImageName -> Product_Image[0].ImageName
	snake = matchAllCap.ReplaceAllString(snake, "$1_$2")  // Product_Image[0].ImageName -> Product_Image_0.Image_Name
	return strings.ToLower(snake)
}

// normalize dung de chuan hoa du lieu dua vao vi du:
// "   ABc@gmail.cOm   " -> "abc@gmail.com"
// chuyen ve chu thuong va loai bo khoang trang thua
func NormalizeEmail(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}
