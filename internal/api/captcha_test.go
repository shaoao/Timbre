package api

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCaptchaPageAndVerify(t *testing.T) {
	var got string
	url, err := StartCaptchaFlow("13800138000", "+86", func(param string) error {
		got = param
		return nil
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	body := string(raw)
	for _, want := range []string{"人机验证", "138****8000", captchaSceneID, captchaPrefix} {
		if !strings.Contains(body, want) {
			t.Fatalf("page missing %q", want)
		}
	}

	verify, err := http.Post(url+"/verify", "application/json", strings.NewReader(`{"param":"token-123"}`))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	result, _ := io.ReadAll(verify.Body)
	verify.Body.Close()
	if verify.StatusCode != http.StatusOK || !strings.Contains(string(result), `"ok":true`) {
		t.Fatalf("verify failed: %d %s", verify.StatusCode, result)
	}
	if got != "token-123" {
		t.Fatalf("verify param = %q", got)
	}

	// The flow is one-shot: the page must be gone after a successful send.
	again, err := http.Get(url)
	if err != nil {
		t.Fatalf("second get: %v", err)
	}
	again.Body.Close()
	if again.StatusCode != http.StatusNotFound {
		t.Fatalf("flow should be consumed, got %d", again.StatusCode)
	}
}
