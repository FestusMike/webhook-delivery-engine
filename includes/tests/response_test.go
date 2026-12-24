package tests

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"webhook-delivery-engine/includes"
)

func TestEncodeResponse(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   includes.APIResponseWrapper
		want   string
	}{
		{"success", http.StatusCreated, includes.APIResponseWrapper{
			Success: true, Code: includes.CodeCreated, Message: "Created.",
			Data: map[string]int{"id": 7},
		}, `{"success":true,"code":"CREATED","message":"Created.","data":{"id":7},"errors":null}`},
		{"application error", http.StatusNotFound, includes.APIResponseWrapper{
			Code: includes.CodeNotFound, Message: "Item not found.",
		}, `{"success":false,"code":"NOT_FOUND","message":"Item not found.","data":null,"errors":null}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			if err := includes.EncodeResponse(response, test.status, test.body); err != nil {
				t.Fatal(err)
			}
			checkResponseJSON(t, response, test.status, test.want)
			if !strings.Contains(response.Body.String(), "\n  \"success\"") {
				t.Error("expected indented JSON")
			}
		})
	}
}

func TestInvalidResponseCodeSends500(t *testing.T) {
	for _, code := range []includes.ResponseCode{"", "UNREGISTERED_CODE", "success"} {
		t.Run(string(code), func(t *testing.T) {
			response := httptest.NewRecorder()
			body := includes.APIResponseWrapper{
				Success: true, Code: code, Message: "Created.",
				Data: map[string]string{"private": "must not appear in the response"},
			}
			err := includes.EncodeResponse(response, http.StatusCreated, body)
			if err == nil || !strings.Contains(err.Error(), "unregistered response code") {
				t.Fatalf("expected response code validation error, got %v", err)
			}
			checkResponseJSON(t, response, http.StatusInternalServerError,
				`{"success":false,"code":"INTERNAL_SERVER_ERROR","message":"An unexpected error occurred.","data":null,"errors":null}`)
		})
	}
}

func TestEncodeFailureSends500(t *testing.T) {
	response := httptest.NewRecorder()
	body := includes.APIResponseWrapper{
		Success: true, Code: includes.CodeCreated, Message: "Created.",
		Data: make(chan int),
	}
	err := includes.EncodeResponse(response, http.StatusCreated, body)
	var encodingError *json.UnsupportedTypeError
	if !errors.As(err, &encodingError) {
		t.Fatalf("expected original encoding error, got %v", err)
	}
	checkResponseJSON(t, response, http.StatusInternalServerError,
		`{"success":false,"code":"INTERNAL_SERVER_ERROR","message":"An unexpected error occurred.","data":null,"errors":null}`)
}

type failingResponseWriter struct {
	header   http.Header
	statuses []int
	writes   int
}

func (w *failingResponseWriter) Header() http.Header    { return w.header }
func (w *failingResponseWriter) WriteHeader(status int) { w.statuses = append(w.statuses, status) }
func (w *failingResponseWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, io.ErrClosedPipe
}

func TestWriteFailureDoesNotSendAnotherResponse(t *testing.T) {
	response := &failingResponseWriter{header: http.Header{}}
	body := includes.APIResponseWrapper{Success: true, Code: includes.CodeSuccess, Message: "Done."}
	err := includes.EncodeResponse(response, http.StatusOK, body)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("expected write error, got %v", err)
	}
	if response.writes != 1 || !reflect.DeepEqual(response.statuses, []int{http.StatusOK}) {
		t.Fatalf("attempted another response: statuses=%v writes=%d", response.statuses, response.writes)
	}
}

func checkResponseJSON(t *testing.T, response *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	if response.Code != status {
		t.Errorf("status=%d, want %d", response.Code, status)
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Error("expected JSON Content-Type")
	}
	var gotJSON, wantJSON any
	if err := json.Unmarshal(response.Body.Bytes(), &gotJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Errorf("response=%s, want %s", response.Body.String(), want)
	}
}
