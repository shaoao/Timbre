package api

import (
	"encoding/json"
	"testing"
)

func TestDecodeQRDataFlatWebAPI(t *testing.T) {
	var create struct {
		URL string `json:"url"`
		ID  string `json:"id"`
	}
	if err := decodeQRData(json.RawMessage(`{"id":"abc","url":"https://example.com/oauth?qrcode_id=abc"}`), &create); err != nil {
		t.Fatalf("flat create response: %v", err)
	}
	if create.ID != "abc" || create.URL == "" {
		t.Fatalf("flat create decoded as %+v", create)
	}

	var poll struct {
		Status string `json:"status"`
	}
	if err := decodeQRData(json.RawMessage(`{"status":"WAITTING"}`), &poll); err != nil {
		t.Fatalf("flat poll response: %v", err)
	}
	if poll.Status != "WAITTING" {
		t.Fatalf("status = %q", poll.Status)
	}
}

func TestDecodeQRDataEnvelope(t *testing.T) {
	var poll struct {
		Status string `json:"status"`
	}
	if err := decodeQRData(json.RawMessage(`{"code":200,"data":{"status":"SCANNED"}}`), &poll); err != nil {
		t.Fatalf("enveloped poll response: %v", err)
	}
	if poll.Status != "SCANNED" {
		t.Fatalf("status = %q", poll.Status)
	}
	if err := decodeQRData(json.RawMessage(`{}`), &poll); err == nil {
		t.Fatal("empty response should fail")
	}
}
