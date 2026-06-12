package validation

import (
	"fmt"
	"strings"
	"user-management-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitializeValidator() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("validator is not a validator.Validate")
	}
	RegisterCustomValidations(v)
	return nil
}

func HandleValidationErrors(err error) gin.H {
	if validatorError, ok := err.(validator.ValidationErrors); ok {
		errs := make(map[string]string)

		for _, e := range validatorError {

			root := strings.Split(e.Namespace(), ".")[0]
			rawPath := strings.TrimPrefix(e.Namespace(), root+".") // loại bỏ phần root
			parts := strings.Split(rawPath, ".")
			for i, part := range parts {
				if strings.Contains("part", "[") {
					idx := strings.Index(part, "[")        // tìm vị trí của ký tự "["
					base := utils.CamelToSnake(part[:idx]) // chuyển đổi sang snake case
					index := part[idx:]                    // lấy chuỗi từ ký tự "[" đến ký tự "]" vd: ProductImage[0].ImageName -> 0
					parts[i] = base + index

				} else {
					parts[i] = utils.CamelToSnake(part) // chuyển đổi sang snake case
				}
			}
			fiedPath := strings.Join(parts, ".") // nối các phần lại với nhau bằng dấu "."
			switch e.Tag() {
			case "required":
				errs[fiedPath] = fmt.Sprintf("%s is required", fiedPath)
			case "min":
				errs[fiedPath] = fmt.Sprintf("%s must be at least %s characters", fiedPath, e.Param())
			case "max":
				errs[fiedPath] = fmt.Sprintf("%s must be at most %s characters", fiedPath, e.Param())
			case "min_int":
				errs[fiedPath] = fmt.Sprintf("%s must be greater than %s characters", fiedPath, e.Param())
			case "max_int":
				errs[fiedPath] = fmt.Sprintf("%s must be less than %s characters", fiedPath, e.Param())
			case "email":
				errs[fiedPath] = fmt.Sprintf("%s must be a valid email", fiedPath)
			case "url":
				errs[fiedPath] = fmt.Sprintf("%s must be a valid URL", fiedPath)
			case "uuid":
				errs[fiedPath] = fmt.Sprintf("%s must be a valid UUID", fiedPath)
			case "numeric":
				errs[fiedPath] = fmt.Sprintf("%s must be a number", fiedPath)
			case "alpha":
				errs[fiedPath] = fmt.Sprintf("%s must be a letter", fiedPath)
			case "alphanum":
				errs[fiedPath] = fmt.Sprintf("%s must be a letter or number", fiedPath)
			case "gt":
				errs[fiedPath] = fmt.Sprintf("%s must be greater than %s", fiedPath, e.Param())
			case "gte":
				errs[fiedPath] = fmt.Sprintf("%s must be greater than or equal to %s", fiedPath, e.Param())
			case "lt":
				errs[fiedPath] = fmt.Sprintf("%s must be less than %s", fiedPath, e.Param())
			case "lte":
				errs[fiedPath] = fmt.Sprintf("%s must be less than or equal to %s", fiedPath, e.Param())
			case "slug":
				errs[fiedPath] = fmt.Sprintf("%s must be a valid slug", fiedPath)
			case "valid_category":
				errs[fiedPath] = fmt.Sprintf("%s must be a valid category", fiedPath)
			case "oneof":
				errs[fiedPath] = fmt.Sprintf("%s must be one of: %s", fiedPath, strings.ReplaceAll(e.Param(), " ", ", "))
			case "search":
				errs[fiedPath] = fmt.Sprintf("%s wrong format", fiedPath)
			case "file_ext":
				alloweValues := strings.Join(strings.Split(e.Param(), " "), ", ")
				errs[fiedPath] = fmt.Sprintf("%s must be one of: %s", fiedPath, alloweValues)
			case "email_advanced":
				errs[fiedPath] = fmt.Sprintf("%s domain not allowed", fiedPath)
			case "password_advanced":
				errs[fiedPath] = fmt.Sprintf("%s password atleast (min 8, one uppercase, one lowercase, one number, one special character)", fiedPath)
			default:
				errs[fiedPath] = fmt.Sprintf("%s invalid value", fiedPath)
			}
		}
		return gin.H{
			"error": errs,
		}
	}
	return gin.H{
		"error": err.Error(),
	}
}
