package openapisdk_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCanonicalJSONSortsKeysAndOmitsNulls(t *testing.T) {
	value := map[string]any{
		"z":       3,
		"a":       1,
		"missing": nil,
		"nested":  map[string]any{"b": 2, "a": nil},
	}
	got, err := CanonicalJSON(value)
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}
	if want := `{"a":1,"nested":{"b":2},"z":3}`; string(got) != want {
		t.Fatalf("canonical JSON = %s, want %s", got, want)
	}
}

func TestSignVerifyAndReadPEM(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	content := []byte(`{"amount":"10.00"}`)
	signature, err := Sign(content, privateKey)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if !Verify(content, signature, &privateKey.PublicKey) {
		t.Fatal("Verify = false, want true")
	}
	if Verify([]byte(`{"amount":"10.01"}`), signature, &privateKey.PublicKey) {
		t.Fatal("Verify accepted tampered content")
	}
	if Verify(content, "not-base64", &privateKey.PublicKey) {
		t.Fatal("Verify accepted malformed signature")
	}

	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey: %v", err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})
	decodedPrivate, err := ReadPrivateKey(string(privatePEM))
	if err != nil {
		t.Fatalf("ReadPrivateKey: %v", err)
	}
	decodedPublic, err := ReadPublicKey(string(publicPEM))
	if err != nil {
		t.Fatalf("ReadPublicKey: %v", err)
	}
	decodedSignature, err := SignCanonicalJSON(map[string]string{"b": "2", "a": "1"}, decodedPrivate)
	if err != nil {
		t.Fatalf("SignCanonicalJSON: %v", err)
	}
	canonical, err := CanonicalJSON(map[string]string{"a": "1", "b": "2"})
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}
	if !Verify(canonical, decodedSignature, decodedPublic) {
		t.Fatal("Verify decoded PEM key = false, want true")
	}
}

func TestCardsAPIIssueWithPrivateKey(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	request := IssueCardRequest{
		ApplyCount:            1,
		CardBinID:             22346703,
		CardGroupID:           2079834760988901378,
		MemberSharedAccountID: 2079834737173729280,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		signatureBody, signatureErr := CanonicalSignatureJSON(request)
		if signatureErr != nil {
			t.Errorf("CanonicalSignatureJSON: %v", signatureErr)
		}
		if !Verify(signatureBody, r.Header.Get("sign"), &privateKey.PublicKey) {
			t.Error("request signature is invalid")
		}
		want := `{"applyCount":1,"cardBinId":22346703,"cardGroupId":"2079834760988901378","memberSharedAccountId":"2079834737173729280"}`
		if string(body) != want {
			t.Errorf("request body = %s, want %s", body, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":123}`))
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	result, err := client.WithBearerToken("access").Cards().IssueWithPrivateKey(nil, request, privateKey)
	if err != nil {
		t.Fatalf("IssueWithPrivateKey: %v", err)
	}
	if result != 123 {
		t.Fatalf("result = %d", result)
	}
}
