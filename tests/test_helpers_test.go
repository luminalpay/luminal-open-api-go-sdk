package openapisdk_test

import (
	"bytes"
	"fmt"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type endpointExpectation struct {
	path            string
	authorization   string
	signature       string
	body            []byte
	responseData    string
	responseCode    int
	responseMessage string
}

func newEndpointClient(t *testing.T, expectation endpointExpectation) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", request.Method)
		}
		if request.URL.Path != expectation.path {
			t.Errorf("path = %s, want %s", request.URL.Path, expectation.path)
		}
		if got := request.Header.Get("Authorization"); got != expectation.authorization {
			t.Errorf("Authorization = %q, want %q", got, expectation.authorization)
		}
		if got := request.Header.Get("sign"); got != expectation.signature {
			t.Errorf("sign = %q, want %q", got, expectation.signature)
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if !bytes.Equal(body, expectation.body) {
			t.Errorf("body = %s, want %s", body, expectation.body)
		}

		code := expectation.responseCode
		if code == 0 {
			code = 0
		}
		message := expectation.responseMessage
		if message == "" {
			message = "ok"
		}
		data := expectation.responseData
		if data == "" {
			data = "null"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"code":%d,"msg":%q,"data":%s}`, code, message, data)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func canonicalTestBody(t *testing.T, value any) []byte {
	t.Helper()
	body, err := CanonicalJSON(value)
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}
	return body
}

func newZapSlogLogger(t *testing.T) (*slog.Logger, *observer.ObservedLogs) {
	t.Helper()
	core, observed := observer.New(zapcore.DebugLevel)
	logger := zap.New(core)
	t.Cleanup(func() { _ = logger.Sync() })
	return slog.New(zapslog.NewHandler(logger.Core())), observed
}

func observedLogText(logs *observer.ObservedLogs) string {
	var text strings.Builder
	for _, entry := range logs.All() {
		_, _ = fmt.Fprintf(&text, "%s %v\n", entry.Message, entry.ContextMap())
	}
	return text.String()
}
