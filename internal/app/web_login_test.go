package app

import "testing"

func TestWebLoginPageDetection(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"", false},
		{"mygo://localhost/", false},
		{"about:blank", false},
		{"https://accounts.xiaoyuzhoufm.com/", false},
		{"https://accounts.xiaoyuzhoufm.com/login?redirectURL=x", true},
		{"https://www.xiaoyuzhoufm.com/", true},
		{"https://example.com/login", false},
	}
	for _, c := range cases {
		if got := webLoginPageOK(c.url); got != c.want {
			t.Errorf("webLoginPageOK(%q) = %v, want %v", c.url, got, c.want)
		}
	}
}
