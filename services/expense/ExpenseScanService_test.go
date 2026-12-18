package expense

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPrepareReceiptImagePreservesOriginalPNG(t *testing.T) {
	var encoded bytes.Buffer
	src := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			src.Set(x, y, color.White)
		}
	}
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatal(err)
	}

	fileHeader, err := newMultipartFileHeader(t, "receipt.png", encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	prepared, mimeType, err := prepareReceiptImage(fileHeader)
	if err != nil {
		t.Fatal(err)
	}
	if mimeType != "image/png" {
		t.Fatalf("mime type = %q, want image/png", mimeType)
	}
	if !bytes.Equal(prepared, encoded.Bytes()) {
		t.Fatal("prepared image differs from original PNG bytes")
	}
	if _, format, err := image.Decode(bytes.NewReader(prepared)); err != nil || format != "png" {
		t.Fatalf("prepared image format = %q, err = %v; want png", format, err)
	}
}

func TestExtensionMatchesFormat(t *testing.T) {
	tests := []struct {
		extension string
		format    string
		want      bool
	}{
		{".jpg", "jpeg", true},
		{".jpeg", "jpeg", true},
		{".png", "jpeg", false},
		{".webp", "webp", true},
		{".gif", "gif", false},
	}
	for _, test := range tests {
		if got := extensionMatchesFormat(test.extension, test.format); got != test.want {
			t.Errorf("extensionMatchesFormat(%q, %q) = %t, want %t", test.extension, test.format, got, test.want)
		}
	}
}

func TestExtractReceiptSendsOCRTextOnlyToGeminiAndBuildsResponse(t *testing.T) {
	t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")
	t.Setenv("GEMINI_API_KEY", "test-key")
	t.Setenv("GEMINI_MODEL", "")
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "api.ocr.space" {
			if got, want := request.Header.Get("apikey"), "ocr-space-test-key"; got != want {
				t.Errorf("OCR.space API key header = %q, want %q", got, want)
			}
			if !strings.HasPrefix(request.Header.Get("Content-Type"), "multipart/form-data; boundary=") {
				t.Errorf("Content-Type = %q, want multipart form data", request.Header.Get("Content-Type"))
			}
			if err := request.ParseMultipartForm(2 * 1024 * 1024); err != nil {
				t.Errorf("parse OCR.space multipart request: %v", err)
			} else {
				for key, want := range map[string]string{
					"language": "eng", "isOverlayRequired": "false", "OCREngine": "2",
				} {
					if got := request.FormValue(key); got != want {
						t.Errorf("%s = %q, want %q", key, got, want)
					}
				}
				file, header, err := request.FormFile("file")
				if err != nil {
					t.Errorf("OCR.space request file: %v", err)
				} else {
					defer file.Close()
					data, err := io.ReadAll(file)
					if err != nil || header.Filename != "receipt.jpg" || string(data) != "image" {
						t.Errorf("OCR.space request file = %q, %q, err=%v", header.Filename, data, err)
					}
				}
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     http.StatusText(http.StatusOK),
				Body:       io.NopCloser(strings.NewReader(`{"ParsedResults":[{"ParsedText":"INDOMARET\n05/11/2026\nINDOMIE SOTO x 2 7000\nTOTAL 35000","ParseExitCode":1}],"IsErroredOnProcessing":false}`)),
				Header:     make(http.Header),
				Request:    request,
			}, nil
		}
		if got, want := request.Header.Get("x-goog-api-key"), "test-key"; got != want {
			t.Errorf("API key header = %q, want %q", got, want)
		}
		if got, want := request.URL.Path, "/v1beta/models/gemini-3.8-flash:generateContent"; got != want {
			t.Errorf("request path = %q, want %q", got, want)
		}
		var payload map[string]interface{}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Errorf("decode Gemini request: %v", err)
		}
		serialized, err := json.Marshal(payload)
		if err != nil {
			t.Errorf("marshal decoded Gemini request: %v", err)
		}
		if strings.Contains(string(serialized), "inlineData") || strings.Contains(string(serialized), "aW1hZ2U=") {
			t.Errorf("Gemini request contains image data: %s", serialized)
		}
		if !strings.Contains(string(serialized), "INDOMARET") || !strings.Contains(string(serialized), "TOTAL 35000") {
			t.Errorf("Gemini request does not contain OCR text: %s", serialized)
		}
		var responseConfig struct {
			GenerationConfig struct {
				ResponseMIMEType string `json:"responseMimeType"`
			} `json:"generationConfig"`
		}
		if err := json.Unmarshal(serialized, &responseConfig); err != nil {
			t.Errorf("decode Gemini response config: %v", err)
		} else if responseConfig.GenerationConfig.ResponseMIMEType != "application/json" {
			t.Errorf("response MIME type = %q, want application/json", responseConfig.GenerationConfig.ResponseMIMEType)
		}
		body := `{"candidates":[{"content":{"parts":[{"text":"{\"merchant_name\":\"Indomaret\",\"transaction_date\":\"2026-11-05\",\"transaction_type\":\"purchase\",\"total\":35000,\"items\":[{\"item_name\":\"Indomie Soto x 2\",\"cost\":7000}],\"error\":null}"}]}}]}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	defer func() { receiptHTTPClient = previousClient }()

	result, scanErr := extractReceipt(t.Context(), []byte("image"), "image/jpeg")
	if scanErr != nil {
		t.Fatal(scanErr)
	}
	if result.Description != "Belanja Indomaret 05-11-2026" || result.Total != 35000 ||
		len(result.ListDetail) != 1 || result.ListDetail[0] != (ReceiptScanItem{ItemName: "Indomie Soto x 2", Cost: 7000}) {
		t.Fatalf("unexpected receipt response: %+v", result)
	}
}

func TestExtractReceiptStopsWhenOCRSpaceFails(t *testing.T) {
	t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")
	t.Setenv("GEMINI_API_KEY", "gemini-test-key")
	requestCount := 0
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requestCount++
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Status:     http.StatusText(http.StatusServiceUnavailable),
			Body:       io.NopCloser(strings.NewReader(`{"ErrorMessage":"unavailable"}`)),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() { receiptHTTPClient = previousClient })

	result, scanErr := extractReceipt(t.Context(), []byte("image"), "image/jpeg")
	if result != nil || scanErr == nil {
		t.Fatalf("extractReceipt() = (%+v, %v), want an OCR.space error", result, scanErr)
	}
	if requestCount != 1 {
		t.Fatalf("HTTP request count = %d, want OCR.space only (1)", requestCount)
	}
}

func TestExtractReceiptTextRejectsUnreadableOCRSpaceResponses(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantStatus int
	}{
		{name: "http error", status: http.StatusServiceUnavailable, body: `{}`, wantStatus: http.StatusServiceUnavailable},
		{name: "malformed json", status: http.StatusOK, body: `{`, wantStatus: http.StatusBadGateway},
		{name: "empty results", status: http.StatusOK, body: `{"ParsedResults":[],"IsErroredOnProcessing":false}`, wantStatus: http.StatusBadGateway},
		{name: "empty text", status: http.StatusOK, body: `{"ParsedResults":[{"ParsedText":"  ","ParseExitCode":1}],"IsErroredOnProcessing":false}`, wantStatus: http.StatusBadGateway},
		{name: "first successful result is empty", status: http.StatusOK, body: `{"ParsedResults":[{"ParsedText":"","ParseExitCode":1},{"ParsedText":"later text","ParseExitCode":1}],"IsErroredOnProcessing":false}`, wantStatus: http.StatusBadGateway},
		{name: "parse error", status: http.StatusOK, body: `{"ParsedResults":[{"ParsedText":"","ParseExitCode":-1,"ErrorMessage":"no text"}],"IsErroredOnProcessing":false}`, wantStatus: http.StatusBadGateway},
		{name: "provider processing error", status: http.StatusOK, body: `{"ParsedResults":[],"IsErroredOnProcessing":true,"ErrorMessage":"invalid image"}`, wantStatus: http.StatusBadGateway},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")
			previousClient := receiptHTTPClient
			receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: test.status,
					Status:     http.StatusText(test.status),
					Body:       io.NopCloser(strings.NewReader(test.body)),
					Header:     make(http.Header),
					Request:    request,
				}, nil
			})}
			t.Cleanup(func() { receiptHTTPClient = previousClient })

			text, scanErr := extractReceiptText(t.Context(), []byte("image"), "image/jpeg")
			if text != "" || scanErr == nil || scanErr.HTTPStatus != test.wantStatus {
				t.Fatalf("extractReceiptText() = (%q, %+v), want error status %d", text, scanErr, test.wantStatus)
			}
		})
	}
}

func TestOCRSpaceLogsMetadataWithoutAPIKeyOrReceiptText(t *testing.T) {
	t.Setenv("OCR_SPACE_API_KEY", "ocr-space-test-key")

	var logs bytes.Buffer
	previousLogOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previousLogOutput) })

	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader(`{"ParsedResults":[{"ParsedText":"private receipt text","ParseExitCode":1}],"IsErroredOnProcessing":false}`)),
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() { receiptHTTPClient = previousClient })

	if _, scanErr := extractReceiptText(t.Context(), []byte("image"), "image/jpeg"); scanErr != nil {
		t.Fatalf("extractReceiptText() error = %+v, want no error", scanErr)
	}

	got := logs.String()
	if !strings.Contains(got, "status=200 OK") || !strings.Contains(got, "duration=") {
		t.Errorf("logs do not contain provider status and duration:\n%s", got)
	}
	for _, private := range []string{"ocr-space-test-key", "private receipt text"} {
		if strings.Contains(got, private) {
			t.Errorf("logs contain sensitive value %q:\n%s", private, got)
		}
	}
}

func TestExtractReceiptRejectsInvalidJSONAndNumericValues(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{name: "non-integer total", text: `{"total":35.5,"items":[]}`},
		{name: "trailing JSON", text: `{"total":35,"items":[]} {}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload, err := json.Marshal(map[string]interface{}{
				"candidates": []interface{}{
					map[string]interface{}{
						"content": map[string]interface{}{
							"parts": []interface{}{map[string]string{"text": test.text}},
						},
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			previousClient := receiptHTTPClient
			receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(payload)),
					Header:     make(http.Header),
					Request:    request,
				}, nil
			})}
			t.Cleanup(func() { receiptHTTPClient = previousClient })
			t.Setenv("GEMINI_API_KEY", "test-key")

			if result, scanErr := extractReceiptFromText(t.Context(), "receipt OCR"); result != nil || scanErr == nil {
				t.Fatalf("extractReceipt() = (%+v, %v), want an invalid response error", result, scanErr)
			}
		})
	}
}

func TestDoGeminiRequestRetriesTransientStatusesAndReusesPayload(t *testing.T) {
	payload := []byte(`{"contents":[{"parts":[{"inlineData":{"mimeType":"image/png","data":"encoded-image"}}]}]}`)
	statuses := []int{http.StatusTooManyRequests, http.StatusServiceUnavailable, http.StatusOK}
	attempt := 0
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempt++
		gotPayload, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request payload: %v", err)
		}
		if !bytes.Equal(gotPayload, payload) {
			t.Errorf("request payload changed on attempt %d", attempt)
		}
		if got, want := request.Header.Get("x-goog-api-key"), "test-key"; got != want {
			t.Errorf("API key header = %q, want %q", got, want)
		}
		return &http.Response{
			StatusCode: statuses[attempt-1],
			Status:     http.StatusText(statuses[attempt-1]),
			Body:       io.NopCloser(strings.NewReader("response")),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() { receiptHTTPClient = previousClient })

	response, err := doGeminiRequestWithRetry(
		context.Background(),
		"https://example.test/generateContent",
		payload,
		"test-model",
		"test-key",
		[]time.Duration{0, 0},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if attempt != 3 || response.StatusCode != http.StatusOK {
		t.Fatalf("attempts/status = %d/%d, want 3/%d", attempt, response.StatusCode, http.StatusOK)
	}
}

func TestDoGeminiRequestDoesNotRetryPermanentStatus(t *testing.T) {
	attempt := 0
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempt++
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Status:     http.StatusText(http.StatusBadRequest),
			Body:       io.NopCloser(strings.NewReader("bad request")),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() { receiptHTTPClient = previousClient })

	response, err := doGeminiRequestWithRetry(
		context.Background(),
		"https://example.test/generateContent",
		[]byte("{}"),
		"test-model",
		"test-key",
		[]time.Duration{0, 0, 0},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if attempt != 1 || response.StatusCode != http.StatusBadRequest {
		t.Fatalf("attempts/status = %d/%d, want 1/%d", attempt, response.StatusCode, http.StatusBadRequest)
	}
}

func TestDoGeminiRequestStopsRetryingWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempt := 0
	cancelTimer := time.AfterFunc(10*time.Millisecond, cancel)
	previousClient := receiptHTTPClient
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempt++
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Status:     http.StatusText(http.StatusTooManyRequests),
			Body:       io.NopCloser(strings.NewReader("retry later")),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() {
		cancelTimer.Stop()
		cancel()
		receiptHTTPClient = previousClient
	})

	response, err := doGeminiRequestWithRetry(
		ctx,
		"https://example.test/generateContent",
		[]byte("{}"),
		"test-model",
		"test-key",
		[]time.Duration{time.Hour},
	)
	if response != nil || err != context.Canceled || attempt != 1 {
		t.Fatalf("result = (%v, %v), attempts = %d; want canceled with one attempt", response, err, attempt)
	}
}

func TestExtractReceiptReturnsUnavailableAfterRetryLimit(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "test-key")
	t.Setenv("GEMINI_MODEL", "test-model")

	previousClient := receiptHTTPClient
	previousDelays := geminiRetryDelays
	geminiRetryDelays = []time.Duration{0, 0, 0}
	attempt := 0
	receiptHTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		attempt++
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Status:     http.StatusText(http.StatusServiceUnavailable),
			Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"temporary"}}`)),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}
	t.Cleanup(func() {
		receiptHTTPClient = previousClient
		geminiRetryDelays = previousDelays
	})

	result, scanErr := extractReceiptFromText(context.Background(), "receipt OCR")
	if result != nil || scanErr == nil {
		t.Fatalf("extractReceipt() = (%+v, %v), want an unavailable error", result, scanErr)
	}
	if scanErr.HTTPStatus != http.StatusServiceUnavailable ||
		scanErr.Message != "Layanan scan struk sementara tidak tersedia. Silakan coba lagi." {
		t.Fatalf("error = (%d, %q), want standardized temporary service unavailable", scanErr.HTTPStatus, scanErr.Message)
	}
	if attempt != 4 {
		t.Fatalf("attempts = %d, want initial request plus three retries", attempt)
	}
}

func TestParseReceiptIntegerRejectsFraction(t *testing.T) {
	if _, err := parseReceiptInteger("12.5"); err == nil {
		t.Fatal("parseReceiptInteger accepted a fraction")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func newMultipartFileHeader(t *testing.T, filename string, data []byte) (*multipart.FileHeader, error) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	form, err := multipart.NewReader(&body, writer.Boundary()).ReadForm(int64(len(data)) + 1024)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() {
		if err := form.RemoveAll(); err != nil {
			t.Errorf("remove multipart test files: %v", err)
		}
	})
	files := form.File["file"]
	if len(files) != 1 {
		t.Fatalf("got %d file headers, want 1", len(files))
	}
	return files[0], nil
}
