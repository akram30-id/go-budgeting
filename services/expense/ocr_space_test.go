package expense

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"testing"
)

func TestExtractReceiptTextRequiresAPIKey(t *testing.T) {
	t.Setenv("OCR_SPACE_API_KEY", "")
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		t.Fatal("made an OCR.space request without an API key")
		return nil, nil
	})}
	t.Cleanup(func() { receiptHTTPClient = previousClient })

	text, scanErr := extractReceiptText(t.Context(), []byte("image"), "image/jpeg")
	if text != "" || scanErr == nil || scanErr.HTTPStatus != http.StatusBadGateway {
		t.Fatalf("extractReceiptText() = (%q, %+v), want missing-key error", text, scanErr)
	}
}

func TestExtractReceiptTextMapsOCRSpaceHTTPFailures(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		wantStatus int
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, wantStatus: http.StatusBadGateway},
		{name: "forbidden", status: http.StatusForbidden, wantStatus: http.StatusBadGateway},
		{name: "rate limited", status: http.StatusTooManyRequests, wantStatus: http.StatusServiceUnavailable},
		{name: "provider unavailable", status: http.StatusServiceUnavailable, wantStatus: http.StatusServiceUnavailable},
		{name: "provider upload limit", status: http.StatusRequestEntityTooLarge, wantStatus: http.StatusUnprocessableEntity},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")
			previousClient := receiptHTTPClient
			receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				if got := request.Header.Get("apikey"); got != "ocr-space-test-key" {
					t.Errorf("apikey header = %q, want configured key", got)
				}
				return &http.Response{
					StatusCode: test.status,
					Status:     http.StatusText(test.status),
					Body:       io.NopCloser(strings.NewReader(`{"ErrorMessage":"provider failure"}`)),
					Header:     make(http.Header),
					Request:    request,
				}, nil
			})}
			t.Cleanup(func() { receiptHTTPClient = previousClient })

			text, scanErr := extractReceiptText(t.Context(), []byte("image"), "image/jpeg")
			if text != "" || scanErr == nil || scanErr.HTTPStatus != test.wantStatus {
				t.Fatalf("extractReceiptText() = (%q, %+v), want status %d", text, scanErr, test.wantStatus)
			}
		})
	}
}

func TestExtractReceiptTextMapsTimeout(t *testing.T) {
	t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	})}
	t.Cleanup(func() { receiptHTTPClient = previousClient })

	text, scanErr := extractReceiptText(t.Context(), []byte("image"), "image/jpeg")
	if text != "" || scanErr == nil || scanErr.HTTPStatus != http.StatusGatewayTimeout {
		t.Fatalf("extractReceiptText() = (%q, %+v), want timeout status", text, scanErr)
	}
}

func TestExtractReceiptReturnsGeminiFailureAfterSuccessfulOCR(t *testing.T) {
	t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")
	t.Setenv("GEMINI_API_KEY", "gemini-test-key")
	t.Setenv("GEMINI_MODEL", "test-model")
	previousClient := receiptHTTPClient
	previousDelays := geminiRetryDelays
	geminiRetryDelays = nil
	ocrRequests, geminiRequests := 0, 0
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "api.ocr.space" {
			ocrRequests++
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Body:       io.NopCloser(strings.NewReader(`{"ParsedResults":[{"ParsedText":"STORE\nTOTAL 10000","ParseExitCode":1}],"IsErroredOnProcessing":false}`)),
				Header:     make(http.Header),
				Request:    request,
			}, nil
		}

		geminiRequests++
		payload, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read Gemini request: %v", err)
		}
		if !strings.Contains(string(payload), "STORE\\nTOTAL 10000") || strings.Contains(string(payload), "ParsedResults") {
			t.Errorf("Gemini request does not contain only OCR text: %s", payload)
		}
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Status:     "503 Service Unavailable",
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() {
		receiptHTTPClient = previousClient
		geminiRetryDelays = previousDelays
	})

	result, scanErr := extractReceipt(t.Context(), []byte("image"), "image/jpeg")
	if result != nil || scanErr == nil || scanErr.HTTPStatus != http.StatusServiceUnavailable {
		t.Fatalf("extractReceipt() = (%+v, %+v), want Gemini service failure", result, scanErr)
	}
	if ocrRequests != 1 || geminiRequests != 1 {
		t.Fatalf("OCR/Gemini requests = %d/%d, want 1/1", ocrRequests, geminiRequests)
	}
}

func TestOptimizeOCRSpaceImageReducesOversizedImageWithoutChangingInput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1400, 1400))
	if _, err := rand.New(rand.NewSource(1)).Read(src.Pix); err != nil {
		t.Fatal(err)
	}
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	var original bytes.Buffer
	if err := png.Encode(&original, src); err != nil {
		t.Fatal(err)
	}
	if original.Len() <= maxOCRSpaceImageSize {
		t.Fatalf("test image size = %d, want greater than OCR limit", original.Len())
	}
	originalData := append([]byte(nil), original.Bytes()...)

	optimized, err := optimizeOCRSpaceImage(originalData, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if len(optimized) > maxOCRSpaceImageSize {
		t.Fatalf("optimized image size = %d, exceeds %d", len(optimized), maxOCRSpaceImageSize)
	}
	if !bytes.Equal(originalData, original.Bytes()) {
		t.Fatal("image optimization changed the original upload")
	}
	if _, err := jpeg.Decode(bytes.NewReader(optimized)); err != nil {
		t.Fatalf("optimized image is not a valid JPEG: %v", err)
	}
}

func TestOptimizeOCRSpaceImageConvertsSmallPNGToJPEG(t *testing.T) {
	var original bytes.Buffer
	if err := png.Encode(&original, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}

	optimized, err := optimizeOCRSpaceImage(original.Bytes(), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(optimized)); err != nil {
		t.Fatalf("optimized image is not a JPEG: %v", err)
	}
}

func TestOptimizeOCRSpaceImageRejectsUnprocessableOversizedData(t *testing.T) {
	if _, err := optimizeOCRSpaceImage(bytes.Repeat([]byte("x"), maxOCRSpaceImageSize+1), "image/png"); err == nil {
		t.Fatalf("optimizeOCRSpaceImage() error = %v, want an image decoding error", err)
	}
}
