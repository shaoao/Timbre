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

// The service wraps the upstream body, which nests profile-like payloads
// under another `data` field.
func TestUnwrapData(t *testing.T) {
	body := json.RawMessage(`{"data":{"uid":"u1","nickname":"n"}}`)
	var u User
	if err := json.Unmarshal(unwrapData(body), &u); err != nil {
		t.Fatalf("unwrap: %v", err)
	}
	if u.UID != "u1" || u.Nickname != "n" {
		t.Fatalf("unwrapped user = %+v", u)
	}

	flat := json.RawMessage(`{"url":"https://example.com"}`)
	if got := string(unwrapData(flat)); got != string(flat) {
		t.Fatalf("flat body changed: %s", got)
	}

	var list List
	nested := json.RawMessage(`{"data":[1,2],"loadMoreKey":"k"}`)
	if err := json.Unmarshal(nested, &list); err != nil || len(list.Data) == 0 {
		t.Fatalf("List should keep its own data field: %+v %v", list, err)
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
