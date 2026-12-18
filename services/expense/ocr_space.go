package expense

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"
)

const (
	ocrSpaceEndpoint          = "https://api.ocr.space/parse/image"
	maxOCRSpaceImageSize      = 900 * 1024
	maxOCRSpaceResponse       = 4 * 1024 * 1024
	ocrSpaceAPIKeyEnvironment = "OCR_SPACE_API_KEY"
)

type ocrSpaceResponse struct {
	ParsedResults []struct {
		ParsedText    string          `json:"ParsedText"`
		ParseExitCode int             `json:"ParseExitCode"`
		ErrorMessage  json.RawMessage `json:"ErrorMessage"`
	} `json:"ParsedResults"`
	IsErroredOnProcessing bool            `json:"IsErroredOnProcessing"`
	ErrorMessage          json.RawMessage `json:"ErrorMessage"`
	ErrorDetails          json.RawMessage `json:"ErrorDetails"`
}

func extractReceiptText(ctx context.Context, imageData []byte, mimeType string) (string, *ReceiptScanError) {
	apiKey := strings.TrimSpace(os.Getenv(ocrSpaceAPIKeyEnvironment))
	if apiKey == "" {
		log.Printf("OCR.space receipt request skipped: %s is not configured", ocrSpaceAPIKeyEnvironment)
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}

	optimizedImage, err := optimizeOCRSpaceImage(imageData, mimeType)
	if err != nil {
		log.Printf("OCR.space receipt image optimization failed: image_bytes=%d error=%v", len(imageData), err)
		return "", &ReceiptScanError{
			HTTPStatus: http.StatusUnprocessableEntity,
			Message:    "Gambar terlalu besar untuk diproses oleh layanan OCR. Silakan unggah gambar beresolusi lebih rendah.",
		}
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("language", "eng"); err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	if err := writer.WriteField("isOverlayRequired", "false"); err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	if err := writer.WriteField("OCREngine", "2"); err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	part, err := writer.CreateFormFile("file", "receipt.jpg")
	if err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	if _, err := part.Write(optimizedImage); err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	if err := writer.Close(); err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, ocrSpaceEndpoint, &body)
	if err != nil {
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("apikey", apiKey)

	log.Printf("OCR.space receipt request: method=%s image_mime=%q original_image_bytes=%d request_image_bytes=%d",
		http.MethodPost, mimeType, len(imageData), len(optimizedImage))
	startedAt := time.Now()
	response, err := receiptHTTPClient.Do(request)
	duration := time.Since(startedAt)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			status = http.StatusGatewayTimeout
		}
		log.Printf("OCR.space receipt request failed: status=none duration=%s error_type=%T", duration, err)
		return "", &ReceiptScanError{HTTPStatus: status, Message: "Layanan OCR struk sedang tidak tersedia. Silakan coba lagi."}
	}
	defer response.Body.Close()

	responseData, readErr := io.ReadAll(io.LimitReader(response.Body, maxOCRSpaceResponse+1))
	if readErr != nil || len(responseData) > maxOCRSpaceResponse {
		log.Printf("OCR.space receipt response unreadable: status=%s duration=%s response_bytes=%d error_type=%T",
			response.Status, duration, len(responseData), readErr)
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		providerError := ocrSpaceProviderError(responseData, apiKey)
		log.Printf("OCR.space receipt response error: status=%s duration=%s provider_error=%q",
			response.Status, duration, providerError)
		switch {
		case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError:
			return "", &ReceiptScanError{
				HTTPStatus: http.StatusServiceUnavailable,
				Message:    "Layanan OCR sedang sibuk. Silakan coba lagi nanti.",
			}
		case response.StatusCode == http.StatusRequestEntityTooLarge:
			return "", &ReceiptScanError{
				HTTPStatus: http.StatusUnprocessableEntity,
				Message:    "Gambar terlalu besar untuk diproses oleh layanan OCR. Silakan unggah gambar beresolusi lebih rendah.",
			}
		default:
			return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
		}
	}

	var result ocrSpaceResponse
	if err := json.Unmarshal(responseData, &result); err != nil {
		log.Printf("OCR.space receipt response malformed: status=%s duration=%s response_bytes=%d",
			response.Status, duration, len(responseData))
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Layanan OCR struk sedang tidak tersedia."}
	}
	if result.IsErroredOnProcessing {
		providerError := ocrSpaceProviderError(responseData, apiKey)
		log.Printf("OCR.space receipt processing error: status=%s duration=%s provider_error=%q",
			response.Status, duration, providerError)
		return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Gagal memproses gambar struk. Silakan unggah gambar yang valid."}
	}

	for _, parsed := range result.ParsedResults {
		if parsed.ParseExitCode != 1 {
			log.Printf("OCR.space receipt parse failed: status=%s duration=%s parse_exit_code=%d provider_error=%q",
				response.Status, duration, parsed.ParseExitCode,
				ocrSpaceProviderError(parsed.ErrorMessage, apiKey))
			continue
		}
		text := strings.TrimSpace(parsed.ParsedText)
		if text == "" {
			log.Printf("OCR.space receipt response empty: status=%s duration=%s error=empty_text",
				response.Status, duration)
			return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Struk tidak terbaca. Silakan unggah gambar yang lebih jelas."}
		}
		log.Printf("OCR.space receipt response: status=%s duration=%s ocr_text_length=%d",
			response.Status, duration, len(text))
		return text, nil
	}

	if len(result.ParsedResults) == 0 {
		log.Printf("OCR.space receipt response empty: status=%s duration=%s error=missing_parsed_results",
			response.Status, duration)
	} else {
		log.Printf("OCR.space receipt response empty: status=%s duration=%s parsed_results=%d error=empty_or_failed_text",
			response.Status, duration, len(result.ParsedResults))
	}
	return "", &ReceiptScanError{HTTPStatus: http.StatusBadGateway, Message: "Struk tidak terbaca. Silakan unggah gambar yang lebih jelas."}
}

func optimizeOCRSpaceImage(imageData []byte, mimeType string) ([]byte, error) {
	if len(imageData) <= maxOCRSpaceImageSize && mimeType == "image/jpeg" {
		return imageData, nil
	}

	src, _, err := image.Decode(bytes.NewReader(imageData))
	if err != nil {
		return nil, fmt.Errorf("decode image for OCR optimization: %w", err)
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	for width > 1 && height > 1 {
		scaled := image.NewRGBA(image.Rect(0, 0, width, height))
		xdraw.Draw(scaled, scaled.Bounds(), image.NewUniform(color.White), image.Point{}, xdraw.Src)
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, src.Bounds(), xdraw.Over, nil)

		for _, quality := range []int{85, 75, 65, 55, 45} {
			var encoded bytes.Buffer
			if err := jpeg.Encode(&encoded, scaled, &jpeg.Options{Quality: quality}); err != nil {
				return nil, fmt.Errorf("encode image for OCR optimization: %w", err)
			}
			if encoded.Len() <= maxOCRSpaceImageSize {
				return encoded.Bytes(), nil
			}
		}

		if width <= 320 || height <= 320 {
			break
		}
		width = width * 4 / 5
		height = height * 4 / 5
	}
	return nil, errors.New("image cannot be reduced below the OCR provider's file size limit")
}

func ocrSpaceProviderError(data []byte, apiKey string) string {
	var response struct {
		ErrorMessage json.RawMessage `json:"ErrorMessage"`
		ErrorDetails json.RawMessage `json:"ErrorDetails"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		var message string
		if json.Unmarshal(data, &message) == nil {
			return sanitizeOCRSpaceError(message, apiKey)
		}
		return ""
	}
	message := rawOCRSpaceError(response.ErrorMessage)
	if message == "" {
		message = rawOCRSpaceError(response.ErrorDetails)
	}
	return sanitizeOCRSpaceError(message, apiKey)
}

func rawOCRSpaceError(value json.RawMessage) string {
	if len(value) == 0 || string(value) == "null" {
		return ""
	}
	var message string
	if json.Unmarshal(value, &message) == nil {
		return message
	}
	var messages []string
	if json.Unmarshal(value, &messages) == nil {
		return strings.Join(messages, "; ")
	}
	return ""
}

func sanitizeOCRSpaceError(message, apiKey string) string {
	message = strings.TrimSpace(strings.ReplaceAll(message, apiKey, "[redacted]"))
	if len(message) > 256 {
		message = message[:256]
	}
	return message
}
