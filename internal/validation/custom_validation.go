package validation

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"user-management-api/internal/utils"

	"github.com/go-playground/validator/v10"
)

var AllowedCategories = map[string]bool{

	// Thêm danh mục mới vào đây
}

func RegisterCustomValidations(v *validator.Validate) {
	var blockDomains = map[string]bool{
		"hack.com":    true,
		"yahoo.com":   true,
		"hotmail.com": true,
	}

	v.RegisterValidation("email_advanced", func(fl validator.FieldLevel) bool {
		email := fl.Field().String()
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			return false
		}
		domain := utils.NormalizeEmail(parts[1])
		return !blockDomains[domain]
	})

	v.RegisterValidation("password_advanced", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		if len(password) < 8 {
			return false
		}
		hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
		hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
		hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
		hasSpecial := regexp.MustCompile(`[!@#$%^&*]`).MatchString(password)

		

		return hasLower && hasUpper && hasNumber && hasSpecial
	})

	v.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return regexp.MustCompile(`^[a-zA-Z0-9]+(?:[-.][a-zA-Z0-9]+)*$`).
			MatchString(fl.Field().String())
	})
	v.RegisterValidation("valid_category", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		val = strings.ToLower(strings.ReplaceAll(val, " ", ""))
		return AllowedCategories[val]
	})
	v.RegisterValidation("search", func(fl validator.FieldLevel) bool {
		return regexp.MustCompile(`^[a-zA-Z0-9\s]+$`).
			MatchString(fl.Field().String())
	})
	v.RegisterValidation("min_int", func(fl validator.FieldLevel) bool {
		minStr := fl.Param()
		minVal, err := strconv.ParseInt(minStr, 10, 64)
		if err != nil {
			return false
		}
		return fl.Field().Int() >= minVal
	})
	v.RegisterValidation("max_int", func(fl validator.FieldLevel) bool {
		maxStr := fl.Param()
		maxVal, err := strconv.ParseInt(maxStr, 10, 64)
		if err != nil {
			return false
		}
		return fl.Field().Int() <= maxVal
	})
	v.RegisterValidation("file_ext", func(fl validator.FieldLevel) bool {
		fileHeader := fl.Field().String()
		allowedString := fl.Param()
		if allowedString == "" {
			return false
		}
		allowedExtensions := strings.Fields(allowedString)
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(fileHeader)), ".") // loại bỏ dấu chấm ở đầu

		for _, allowedExt := range allowedExtensions {
			if ext == strings.ToLower(allowedExt) {
				return true
			}
		}
		return false
	})
}
