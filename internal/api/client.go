package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/spf13/viper"
)

const (
	serviceBase     = "http://127.0.0.1:23020"
	qrcodeBase      = "https://web-api.xiaoyuzhoufm.com/v1/auth/qrcode"
	midwayAppID     = "v6worU4NnWyL"
	accountsURL     = "https://accounts.xiaoyuzhoufm.com/"
	userAgent       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
	accessTokenKey  = "user.access_token"
	refreshTokenKey = "user.refresh_token"
	profileKey      = "user.profile_json"
)

// Client talks to the local xyz business service and keeps the login session.
type Client struct {
	http *http.Client
	mu   sync.Mutex
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 20 * time.Second}}
}

// Ready reports whether the in-process business service is listening. The
// service starts in a goroutine, so the first launch of a session has to wait
// for it instead of treating a cold port as an invalid login.
func (c *Client) Ready() bool {
	client := &http.Client{Timeout: 400 * time.Millisecond}
	resp, err := client.Get(serviceBase + "/ping")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 500
}

func Token() string { return viper.GetString(accessTokenKey) }

func SetTokens(access, refresh string) error {
	viper.Set(accessTokenKey, access)
	// A legacy endpoint may rotate only the access token; never erase a good
	// refresh token in that case, or the session cannot survive the next day.
	if refresh != "" || viper.GetString(refreshTokenKey) == "" {
		viper.Set(refreshTokenKey, refresh)
	}
	return viper.WriteConfig()
}

func HasLogin() bool { return Token() != "" }

// CacheProfile stores the signed-in user so a temporary API failure does not
// throw the user back to the login screen during testing.
func CacheProfile(u User) error {
	b, err := json.Marshal(u)
	if err != nil {
		return err
	}
	viper.Set(profileKey, string(b))
	return viper.WriteConfig()
}

func CachedProfile() (User, bool) {
	var u User
	raw := strings.TrimSpace(viper.GetString(profileKey))
	if raw == "" {
		return u, false
	}
	if err := json.Unmarshal([]byte(raw), &u); err != nil || u.UID == "" {
		return u, false
	}
	return u, true
}

// Call POSTs to a business endpoint and decodes the `data` field into out.
func (c *Client) Call(path string, payload any, out any) error {
	body, err := c.Raw(path, payload)
	if err != nil {
		return err
	}
	if out == nil || len(body) == 0 || string(body) == "null" {
		return nil
	}
	if e, ok := out.(*json.RawMessage); ok {
		*e = append((*e)[:0], body...)
		return nil
	}
	// The in-process service wraps the upstream body in `data`, and most
	// upstream payloads carry another `data` field (profile, podcast detail,
	// episode detail, user stats…). List keeps that field in its own struct,
	// so only other shapes need the extra unwrap.
	if _, ok := out.(*List); !ok {
		body = unwrapData(body)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return err
	}
	if list, ok := out.(*List); ok {
		list.normalize()
	}
	return nil
}

// unwrapData returns the `data` field of a JSON object when it has one, as
// the upstream API nests nearly every payload under it.
func unwrapData(body json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return body
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(trimmed, &fields) != nil {
		return body
	}
	inner, ok := fields["data"]
	if !ok || len(bytes.TrimSpace(inner)) == 0 {
		return body
	}
	return inner
}

// Raw returns the `data` field of a business endpoint response.
func (c *Client) Raw(path string, payload any) (json.RawMessage, error) {
	var result json.RawMessage
	err := c.callOnce(path, payload, false, &result)
	return result, err
}

func (c *Client) callOnce(path string, payload any, refreshed bool, out *json.RawMessage) error {
	var reader io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}

	url := strings.TrimSpace(path)
	if !strings.HasPrefix(url, "http") {
		url = serviceBase + "/" + strings.TrimLeft(url, "/")
	}
	req, err := http.NewRequest(http.MethodPost, url, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token := Token(); token != "" {
		req.Header.Set("x-jike-access-token", token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("请求 %s 失败: %w", path, err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode == http.StatusUnauthorized && !refreshed && path != "refresh_token" {
		if err := c.Refresh(); err == nil {
			return c.callOnce(path, payload, true, out)
		}
	}

	var env Envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("解析 %s 响应失败: %w", path, err)
	}
	if env.Code != 0 && env.Code != 200 {
		return fmt.Errorf("%s: %s", path, env.Msg)
	}
	if out != nil {
		*out = env.Data
	}
	return nil
}

// Refresh rotates the access token using the refresh token in config.
func (c *Client) Refresh() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var data struct {
		AccessToken  string `json:"x-jike-access-token"`
		RefreshToken string `json:"x-jike-refresh-token"`
	}
	env, err := c.postEnvelope("refresh_token", map[string]string{
		"x-jike-access-token":  Token(),
		"x-jike-refresh-token": viper.GetString(refreshTokenKey),
	})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return err
	}
	if data.AccessToken == "" || data.RefreshToken == "" {
		return errors.New("刷新 token 响应缺少 token 字段")
	}
	return SetTokens(data.AccessToken, data.RefreshToken)
}

func (c *Client) postEnvelope(path string, payload any) (qrEnvelope, error) {
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, serviceBase+"/"+strings.TrimLeft(path, "/"), bytes.NewReader(b))
	if err != nil {
		return qrEnvelope{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token := Token(); token != "" {
		req.Header.Set("x-jike-access-token", token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return qrEnvelope{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return qrEnvelope{}, err
	}
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return qrEnvelope{}, err
	}
	if env.Code != 0 && env.Code != 200 {
		return qrEnvelope{Envelope: env}, fmt.Errorf("%s: %s", path, env.Msg)
	}
	return qrEnvelope{Envelope: env, Header: resp.Header}, nil
}

// QRCodeCreate creates a login QR code; the tokens of a successful login are
// returned in response headers, so this endpoint bypasses the envelope.
func (c *Client) QRCodeCreate() (url, id string, err error) {
	env, err := c.qrcode("create", map[string]string{"clientId": "xyz-web"})
	if err != nil {
		return "", "", err
	}
	var data struct {
		URL string `json:"url"`
		ID  string `json:"id"`
	}
	if err := decodeQRData(env.Raw, &data); err != nil {
		return "", "", err
	}
	if data.URL == "" || data.ID == "" {
		return "", "", errors.New("扫码服务返回的二维码为空")
	}
	return data.URL, data.ID, nil
}

// QRCodeLogin polls the login state. Status is USED when it succeeds.
func (c *Client) QRCodeLogin(id string) (status, access, refresh string, err error) {
	env, err := c.qrcode("login", map[string]string{"id": id})
	if err != nil {
		return "", "", "", err
	}
	var data struct {
		Status string `json:"status"`
	}
	if err := decodeQRData(env.Raw, &data); err != nil {
		return "", "", "", err
	}
	return data.Status, env.Header.Get("x-jike-access-token"), env.Header.Get("x-jike-refresh-token"), nil
}

// decodeQRData accepts both the flat JSON returned by Xiaoyuzhou's web API
// ({"url":...,"id":...} / {"status":...}) and the enveloped form used by the
// business service. The web API is flat, which is why parsing only `data`
// always produced an empty QR code.
func decodeQRData(raw json.RawMessage, out any) error {
	if len(raw) == 0 {
		return errors.New("扫码服务响应为空")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("解析扫码响应失败: %w", err)
	}
	if _, ok := fields["url"]; ok {
		return json.Unmarshal(raw, out)
	}
	if _, ok := fields["status"]; ok {
		return json.Unmarshal(raw, out)
	}
	var env Envelope
	if err := json.Unmarshal(raw, &env); err == nil && len(env.Data) > 0 {
		return json.Unmarshal(env.Data, out)
	}
	return errors.New("扫码响应缺少 url/status/data 字段")
}

type qrEnvelope struct {
	Envelope
	Header http.Header
	Raw    json.RawMessage
}

func (c *Client) qrcode(action string, payload any) (qrEnvelope, error) {
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, qrcodeBase+"/"+action, bytes.NewReader(b))
	if err != nil {
		return qrEnvelope{}, err
	}
	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	req.Header.Set("x-midway-app-id", midwayAppID)
	req.Header.Set("Origin", accountsURL)
	req.Header.Set("Referer", accountsURL)
	req.Header.Set("User-Agent", userAgent)

	// QR endpoints talk to xiaoyuzhou directly, so they need the same user
	// proxy that the update checker uses.
	client := c.http
	if viper.GetBool("proxy.enabled") {
		ip, port := viper.GetString("proxy.ip"), viper.GetString("proxy.port")
		if ip != "" && port != "" {
			if proxy, perr := url.Parse("http://" + net.JoinHostPort(ip, port)); perr == nil {
				transport := http.DefaultTransport.(*http.Transport).Clone()
				transport.Proxy = http.ProxyURL(proxy)
				client = &http.Client{Timeout: 20 * time.Second, Transport: transport}
			}
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return qrEnvelope{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return qrEnvelope{}, err
	}
	var env Envelope
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &env)
	}
	if resp.StatusCode >= 400 {
		return qrEnvelope{}, &HTTPStatusError{Code: resp.StatusCode}
	}
	return qrEnvelope{Envelope: env, Header: resp.Header, Raw: append(json.RawMessage(nil), raw...)}, nil
}

// HTTPStatusError reports a non-2xx response from a direct upstream call.
// The QR endpoints answer 400 once a code expired or was already used, which
// callers must tell apart from a transient network failure.
type HTTPStatusError struct{ Code int }

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("扫码接口返回 %d", e.Code)
}

// SendCode sends an SMS verification code.
func (c *Client) SendCode(phone, areaCode string) error {
	payload := map[string]string{"mobilePhoneNumber": phone}
	if areaCode != "" {
		payload["areaCode"] = areaCode
	}
	_, err := c.Raw("sendCode", payload)
	return err
}

// LoginWithCode exchanges a verification code for tokens and the user profile.
func (c *Client) LoginWithCode(phone, code, areaCode string) (User, error) {
	if areaCode == "" {
		areaCode = "+86"
	}
	// The code is requested from the web endpoint, so exchange it there too.
	// A business rejection is final; only transport trouble falls back to the
	// app endpoint, so a one-time code is never submitted twice.
	if user, err, final := loginWebSMS(phone, code, areaCode); err == nil && user.UID != "" {
		return user, nil
	} else if final {
		return User{}, err
	}

	env, err := c.postEnvelope("login", map[string]string{
		"mobilePhoneNumber": phone, "verifyCode": code, "areaCode": areaCode,
	})
	if err != nil {
		return User{}, err
	}
	access := env.Header.Get("x-jike-access-token")
	refresh := env.Header.Get("x-jike-refresh-token")
	var data LoginResult
	_ = json.Unmarshal(env.Data, &data)
	if data.AccessToken != "" {
		access = data.AccessToken
	}
	if data.RefreshToken != "" {
		refresh = data.RefreshToken
	}
	if access == "" || refresh == "" {
		return User{}, errors.New("登录响应缺少 token")
	}
	if err := SetTokens(access, refresh); err != nil {
		return User{}, err
	}
	return data.Data, nil
}

// loginWebSMS completes the same flow as the account website. The web client
// receives its tokens as cookies, which is also what the embedded login reads.
func loginWebSMS(phone, code, area string) (User, error, bool) {
	body, _ := json.Marshal(map[string]string{
		"mobilePhoneNumber": phone,
		"areaCode":          area,
		"verifyCode":        code,
	})
	req, err := http.NewRequest(http.MethodPost, webAPIBase+"/v1/auth/login-with-sms", bytes.NewReader(body))
	if err != nil {
		return User{}, err, false
	}
	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Origin", accountsURL)
	req.Header.Set("Referer", accountsURL)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("x-jike-allow-app-token-in-cookie", "true")
	resp, err := appHTTP.Do(req)
	if err != nil {
		return User{}, err, false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	access := resp.Header.Get("x-jike-access-token")
	refresh := resp.Header.Get("x-jike-refresh-token")
	for _, ck := range resp.Cookies() {
		switch strings.ToLower(ck.Name) {
		case "x-jike-access-token":
			access = ck.Value
		case "x-jike-refresh-token":
			refresh = ck.Value
		}
	}
	var payload struct {
		Code  int    `json:"code"`
		Toast string `json:"toast"`
		Msg   string `json:"message"`
		Data  struct {
			User         User   `json:"user"`
			AccessToken  string `json:"x-jike-access-token"`
			RefreshToken string `json:"x-jike-refresh-token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &payload)
	if payload.Data.AccessToken != "" {
		access = payload.Data.AccessToken
	}
	if payload.Data.RefreshToken != "" {
		refresh = payload.Data.RefreshToken
	}
	if resp.StatusCode >= 400 || payload.Code != 0 {
		msg := payload.Toast
		if msg == "" {
			msg = payload.Msg
		}
		if msg == "" {
			msg = fmt.Sprintf("登录失败（HTTP %d）", resp.StatusCode)
		}
		// 5xx is worth retrying through the app endpoint; 4xx is final.
		return User{}, errors.New(msg), resp.StatusCode < 500
	}
	if access == "" {
		return User{}, errors.New("网页登录响应缺少 token"), false
	}
	if err := SetTokens(access, refresh); err != nil {
		return User{}, err, true
	}
	return payload.Data.User, nil, true
}

// Logout clears the saved session and cached profile.
func Logout() error {
	viper.Set(accessTokenKey, "")
	viper.Set(refreshTokenKey, "")
	viper.Set(profileKey, "")
	return viper.WriteConfig()
}
