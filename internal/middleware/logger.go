package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type CustomReponseWriter struct {
	gin.ResponseWriter
	// body []byte
	body *bytes.Buffer
}

func (w *CustomReponseWriter) Write(data []byte) (n int, err error) {
	n, err = w.ResponseWriter.Write(data)
	w.body.Write(data)
	return
}

func LoggerMiddleware(httplogger *zerolog.Logger) gin.HandlerFunc {

	// logPath := "../../internal/logs/http.log"

	// logger := zerolog.New(&lumberjack.Logger{
	// 	Filename:   logPath,
	// 	MaxSize:    1, // megabytes
	// 	MaxBackups: 5,
	// 	MaxAge:     7,    //days
	// 	Compress:   true, // disabled by default
	// }).With().Timestamp().Logger() //tạo logger
	//sử dụng zerolog để
	return func(c *gin.Context) {
		startTime := time.Now()
		contentType := c.GetHeader("Content-Type")
		reqBody := make(map[string]any)
		var formFile []map[string]any

		//application/json
		//application/x-www-form-urlencoded
		if strings.HasPrefix(contentType, "multipart/form-data") {
			if err := c.Request.ParseMultipartForm(32 << 20); err == nil && c.Request.MultipartForm != nil {
				//for value
				for k, v := range c.Request.MultipartForm.Value {
					if len(v) == 1 {
						reqBody[k] = v[0]
					} else {
						reqBody[k] = v
					}
				}
				//file
				for k, fileHeaders := range c.Request.MultipartForm.File {
					for _, f := range fileHeaders {
						formFile = append(formFile, map[string]any{
							"field":        k,
							"filename":     f.Filename,
							"content_type": f.Header.Get("Content-Type"),
							"size":         formatFileSize(f.Size),
						})
					}
				}
				if len(formFile) > 0 {
					reqBody["files"] = formFile
				}
			}
		} else {

			bodyBytes, err := io.ReadAll(c.Request.Body) //đọc body request
			//
			if err != nil {
				httplogger.Error().Err(err).Msg("error reading request body")
			}
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) //trả body request về ban đầu vì body request chỉ đọc được 1 lần

			if strings.HasPrefix(contentType, "application/json") {
				_ = json.Unmarshal(bodyBytes, &reqBody)
			} else {
				values, _ := url.ParseQuery(string(bodyBytes))
				for k, v := range values {
					if len(v) == 1 {
						reqBody[k] = v[0]
					} else {
						reqBody[k] = v
					}
				}
			}

		}

		customWriter := &CustomReponseWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBuffer(nil),
		}
		c.Writer = customWriter

		//xử lý request
		c.Next()

		// ghi log sau khi request được xử lý
		statusCode := c.Writer.Status()
		responseContentType := c.Writer.Header().Get("Content-Type")
		respBodyRaw := customWriter.body.String()
		var responseBodyParse interface{}
		if strings.HasPrefix(responseContentType, "image/") {
			responseBodyParse = "[BINARY_DATA]"
		} else if strings.HasPrefix(responseContentType, "application/json") ||
			strings.HasPrefix(strings.TrimSpace(respBodyRaw), "{") ||
			strings.HasPrefix(strings.TrimSpace(respBodyRaw), "[") {
			if err := json.Unmarshal([]byte(respBodyRaw), &responseBodyParse); err != nil {
				responseBodyParse = respBodyRaw
			}
		} else {
			responseBodyParse = respBodyRaw
		}

		logEvent := httplogger.Info()
		if statusCode >= 500 {
			logEvent = httplogger.Error()
		} else if statusCode >= 400 {
			logEvent = httplogger.Warn()
		}
		logEvent.
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("query", c.Request.URL.RawQuery).
			Str("client_ip", c.ClientIP()).
			Str("user_agent", c.Request.UserAgent()).
			Str("referer", c.Request.Referer()).
			Str("protocol", c.Request.Proto).
			Str("host", c.Request.Host).
			Str("remote_addr", c.Request.RemoteAddr).
			Int64("content_length", c.Request.ContentLength).
			Str("request_uri", c.Request.RequestURI).
			Interface("header", c.Request.Header).
			Interface("request_body", reqBody).
			Interface("response_body", responseBodyParse).
			Int("status_code", statusCode).
			Int("response_bytes", c.Writer.Size()).
			Int64("duration_time", time.Since(startTime).Milliseconds()). //

			Msg("request log")

	}
}
func formatFileSize(size int64) string {
	switch {
	case size == 0:
		return "0B"
	case size >= 1<<20:
		return fmt.Sprintf("%2f MB", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%2f MB", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%d B", size)
	}

}
