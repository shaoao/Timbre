package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Xiaoyuzhou protects SMS login with an Aliyun captcha that must be solved in
// a real browser. The native window cannot host that widget, so the app opens
// a tiny local page that runs the official captcha and hands the verified
// token back to us. Sending the code only after that keeps the login flow on
// the same, human-verified path as the official client.
const (
	// Xiaoyuzhou's production desktop web login uses this Aliyun scene;
	// "hdb4s8qu" is the beta one, and a token from it is always rejected by
	// the production send-code endpoint ("captcha verify not passed").
	captchaSceneID = "80c00qbb"
	captchaPrefix  = "kn7vz1"
	captchaTTL     = 5 * time.Minute
)

type captchaFlow struct {
	phone   string
	area    string
	verify  func(param string) error
	expires time.Time
}

var captchaBridge struct {
	once  sync.Once
	mu    sync.Mutex
	base  string
	err   error
	flows map[string]*captchaFlow
}

// StartCaptchaFlow registers a one-shot captcha page for phone and returns the
// URL to open in the default browser.
func StartCaptchaFlow(phone, area string, verify func(param string) error) (string, error) {
	base, err := captchaBaseURL()
	if err != nil {
		return "", err
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	captchaBridge.mu.Lock()
	captchaBridge.flows[token] = &captchaFlow{phone: phone, area: area, verify: verify, expires: time.Now().Add(captchaTTL)}
	captchaBridge.mu.Unlock()
	return base + "/captcha/" + token, nil
}

func captchaBaseURL() (string, error) {
	captchaBridge.once.Do(func() {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			captchaBridge.err = err
			return
		}
		captchaBridge.flows = map[string]*captchaFlow{}
		captchaBridge.base = "http://" + ln.Addr().String()
		mux := http.NewServeMux()
		mux.HandleFunc("/captcha/", handleCaptcha)
		go func() { _ = http.Serve(ln, mux) }()
	})
	if captchaBridge.err != nil {
		return "", captchaBridge.err
	}
	return captchaBridge.base, nil
}

func handleCaptcha(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/captcha/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	token := parts[0]
	flow := lookupFlow(token)
	if flow == nil {
		http.Error(w, "验证页面已失效，请回到 Timbre 重新获取验证码", http.StatusNotFound)
		return
	}
	if len(parts) == 2 && parts[1] == "verify" {
		handleCaptchaVerify(w, r, token, flow)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = captchaPage.Execute(w, map[string]string{
		"Phone":  maskPhone(flow.phone),
		"Token":  token,
		"Scene":  captchaSceneID,
		"Prefix": captchaPrefix,
	})
}

func handleCaptchaVerify(w http.ResponseWriter, r *http.Request, token string, flow *captchaFlow) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Param string `json:"param"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Param) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "msg": "缺少人机验证结果"})
		return
	}
	if err := flow.verify(body.Param); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "msg": err.Error()})
		return
	}
	captchaBridge.mu.Lock()
	delete(captchaBridge.flows, token)
	captchaBridge.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "msg": "验证码已发送，请回到 Timbre 输入"})
}

func lookupFlow(token string) *captchaFlow {
	captchaBridge.mu.Lock()
	defer captchaBridge.mu.Unlock()
	flow := captchaBridge.flows[token]
	if flow == nil || time.Now().After(flow.expires) {
		return nil
	}
	return flow
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func maskPhone(phone string) string {
	if len(phone) >= 7 {
		return phone[:3] + "****" + phone[len(phone)-4:]
	}
	return phone
}

var captchaPage = template.Must(template.New("captcha").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>小宇宙登录验证 · Timbre</title>
<style>
  :root { color-scheme: dark; }
  * { box-sizing: border-box; }
  body { margin: 0; min-height: 100vh; display: flex; align-items: center; justify-content: center;
    background: #0e0e11; color: #f5f5f7; font-family: -apple-system, "PingFang SC", "Microsoft YaHei", sans-serif; }
  .card { width: 420px; padding: 32px; border-radius: 18px; background: #17171c; border: 1px solid #2a2a31;
    box-shadow: 0 24px 70px rgba(0,0,0,.55); }
  .badge { width: 42px; height: 42px; border-radius: 12px; background: #f5f5f7; color: #111;
    display: flex; align-items: center; justify-content: center; font-weight: 700; margin-bottom: 18px; }
  h1 { font-size: 19px; margin: 0 0 8px; }
  p { margin: 0 0 22px; color: #9b9ba3; font-size: 13px; line-height: 1.7; }
  #captcha-element { margin-bottom: 16px; width: 100%; min-height: 44px; }
  button { width: 100%; height: 44px; border: 0; border-radius: 10px; background: #f5f5f7; color: #111;
    font-size: 14px; font-weight: 600; cursor: pointer; }
  button:disabled { opacity: .5; cursor: default; }
  .status { margin-top: 16px; font-size: 13px; line-height: 1.7; color: #9b9ba3; }
  .ok { color: #4ade80; }
  .err { color: #f87171; }
  .done { text-align: center; padding: 6px 0 2px; }
  .success-mark { position: relative; width: 132px; height: 132px; margin: 0 auto 2px; }
  .success-mark .ring { position: absolute; inset: 0; border-radius: 50%;
    border: 2px solid rgba(94, 234, 160, .38); animation: ripple 2.4s cubic-bezier(.2,.6,.3,1) infinite; }
  .success-mark .ring:nth-child(2) { animation-delay: .8s; }
  .success-mark .ring:nth-child(3) { animation-delay: 1.6s; }
  .success-mark .halo { position: absolute; inset: 24px; border-radius: 50%;
    background: radial-gradient(circle at 50% 42%, rgba(110, 231, 183, .5), rgba(74, 222, 128, .08) 68%);
    box-shadow: 0 0 46px rgba(74, 222, 128, .45); animation: breathe 2.8s ease-in-out infinite; }
  .success-mark svg { position: absolute; inset: 24px; width: 84px; height: 84px; overflow: visible; }
  .success-mark .disk { fill: rgba(16, 24, 21, .85); stroke: rgba(94, 234, 160, .65); stroke-width: 2;
    stroke-dasharray: 264; stroke-dashoffset: 264; animation: draw 1s cubic-bezier(.65,0,.35,1) .05s forwards; }
  .success-mark .tick { fill: none; stroke: #5eeaa0; stroke-width: 6; stroke-linecap: round; stroke-linejoin: round;
    stroke-dasharray: 60; stroke-dashoffset: 60; animation: draw .5s cubic-bezier(.65,0,.35,1) .55s forwards;
    filter: drop-shadow(0 0 6px rgba(94, 234, 160, .9)); }
  .spark { position: absolute; top: 50%; left: 50%; width: 5px; height: 5px; border-radius: 50%;
    background: #86efac; opacity: 0; animation: burst 1.5s ease-out 1.25s forwards;
    transform: rotate(var(--a)) translateY(0); box-shadow: 0 0 8px rgba(134, 239, 172, .9); }
  .done h2 { font-size: 19px; margin: 10px 0 6px; opacity: 0; animation: rise .55s ease-out 1.15s forwards; }
  .done p { opacity: 0; animation: rise .55s ease-out 1.3s forwards; margin-bottom: 16px; }
  .done .pill { display: inline-flex; align-items: center; gap: 7px; padding: 7px 14px; border-radius: 999px;
    background: rgba(74, 222, 128, .12); border: 1px solid rgba(74, 222, 128, .3); color: #86efac;
    font-size: 12px; opacity: 0; animation: rise .55s ease-out 1.45s forwards; }
  .done .pill i { width: 6px; height: 6px; border-radius: 50%; background: #4ade80;
    box-shadow: 0 0 8px #4ade80; animation: blink 1.4s ease-in-out infinite; }
  @keyframes ripple { 0% { transform: scale(.62); opacity: .9; } 70% { opacity: 0; } 100% { transform: scale(1.25); opacity: 0; } }
  @keyframes breathe { 0%, 100% { transform: scale(.92); opacity: .85; } 50% { transform: scale(1.06); opacity: 1; } }
  @keyframes draw { to { stroke-dashoffset: 0; } }
  @keyframes burst { 0% { opacity: 0; transform: rotate(var(--a)) translateY(0) scale(.4); }
    18% { opacity: 1; } 100% { opacity: 0; transform: rotate(var(--a)) translateY(var(--d)) scale(1); } }
  @keyframes rise { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }
  @keyframes blink { 0%, 100% { opacity: 1; } 50% { opacity: .3; } }
  @media (prefers-reduced-motion: reduce) {
    .success-mark .ring, .success-mark .halo, .spark, .done .pill i { animation: none; }
  }
</style>
</head>
<body>
<div class="card">
  <div class="badge">T</div>
  <h1>人机验证</h1>
  <p>请完成下方验证，验证码将发送至 <strong>{{.Phone}}</strong>。完成后回到 Timbre 输入验证码即可登录。</p>
  <div id="verify-view">
    <div id="captcha-element"></div>
    <button id="send">发送验证码</button>
    <div class="status" id="status"></div>
  </div>
  <div id="done-view" class="done" style="display:none">
    <div class="success-mark">
      <span class="ring"></span><span class="ring"></span><span class="ring"></span>
      <span class="halo"></span>
      <svg viewBox="0 0 88 88" aria-hidden="true">
        <circle class="disk" cx="44" cy="44" r="42"></circle>
        <path class="tick" d="M28 45.5 L39 56.5 L61 33.5"></path>
      </svg>
      <span class="spark" style="--a:0deg;--d:-58px"></span>
      <span class="spark" style="--a:45deg;--d:-62px"></span>
      <span class="spark" style="--a:90deg;--d:-54px"></span>
      <span class="spark" style="--a:135deg;--d:-60px"></span>
      <span class="spark" style="--a:180deg;--d:-56px"></span>
      <span class="spark" style="--a:225deg;--d:-62px"></span>
      <span class="spark" style="--a:270deg;--d:-54px"></span>
      <span class="spark" style="--a:315deg;--d:-60px"></span>
    </div>
    <h2>验证码已发送</h2>
    <p>短信正在路上，请回到 Timbre 输入验证码完成登录。<br>本页面可以安全关闭。</p>
    <span class="pill"><i></i>已通过人机验证 · {{.Phone}}</span>
  </div>
</div>
<script>
  // The config must exist before the captcha script loads, otherwise the
  // widget registers against the wrong region and every verify is rejected.
  window.AliyunCaptchaConfig = { region: 'cn', prefix: '{{.Prefix}}' };
</script>
<script src="https://o.alicdn.com/captcha-frontend/aliyunCaptcha/AliyunCaptcha.js"></script>
<script>
  const statusEl = document.getElementById('status');
  function setStatus(text, cls) { statusEl.textContent = text; statusEl.className = 'status ' + (cls || ''); }
  function success(msg) {
    document.getElementById('verify-view').style.display = 'none';
    document.getElementById('done-view').style.display = 'block';
    setStatus(msg || '', 'ok');
  }
  if (!window.initAliyunCaptcha) {
    setStatus('验证组件加载失败，请检查网络后刷新页面，或回到 Timbre 使用扫码登录。', 'err');
  } else {
    initAliyunCaptcha({
      SceneId: '{{.Scene}}',
      mode: 'embed',
      element: '#captcha-element',
      button: '#send',
      language: 'cn',
      captchaVerifyCallback: async function (param) {
        try {
          const res = await fetch('/captcha/{{.Token}}/verify', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ param: param })
          });
          const data = await res.json();
          if (data.ok) { success(data.msg); return { captchaResult: true, bizResult: true }; }
          setStatus(data.msg || '验证失败，请重试', 'err');
          return { captchaResult: true, bizResult: false };
        } catch (e) {
          setStatus('与 Timbre 通讯失败：' + e, 'err');
          return { captchaResult: true, bizResult: false };
        }
      },
      onBizResultCallback: function () {}
    });
  }
</script>
</body>
</html>`))

// Direct app-API helpers live below: the in-process service only exposes the
// legacy podcaster endpoint, which Xiaoyuzhou has retired.
const appAPIBase = "https://api.xiaoyuzhoufm.com"

var appHTTP = &http.Client{Timeout: 20 * time.Second}

func appRequest(path string, payload any) (int, []byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(http.MethodPost, appAPIBase+path, strings.NewReader(string(body)))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("User-Agent", "Xiaoyuzhou/2.57.1 (build:1576; iOS 17.4.1)")
	req.Header.Set("Market", "AppStore")
	req.Header.Set("App-BuildNo", "1576")
	req.Header.Set("OS", "ios")
	req.Header.Set("Manufacturer", "Apple")
	req.Header.Set("BundleID", "app.podcast.cosmos")
	req.Header.Set("App-Version", "2.57.1")
	req.Header.Set("Model", "iPhone14,2")
	resp, err := appHTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, err
}

// SendCodeWithCaptcha asks Xiaoyuzhou to send an SMS code using the token from
// the verified captcha page. It uses the same web endpoint and payload as the
// official account site — {"captcha":{"scene":"web","verifyParam":...}} — since
// that is the only form the production captcha accepts. The legacy app
// endpoint is kept as a fallback for the rare server that still allows it.
func (c *Client) SendCodeWithCaptcha(phone, area, captchaVerifyParam string) error {
	if area == "" {
		area = "+86"
	}
	if msg := sendCodeWeb(phone, area, captchaVerifyParam); msg == "" {
		return nil
	} else if captchaVerifyParam != "" {
		// A rejected captcha must surface as-is; retrying the app endpoint
		// would only bury the real reason.
		return fmt.Errorf("%s", msg)
	}
	return sendCodeApp(phone, area, captchaVerifyParam)
}

const webAPIBase = "https://web-api.xiaoyuzhoufm.com"

func sendCodeWeb(phone, area, verifyParam string) string {
	payload := map[string]any{
		"mobilePhoneNumber": phone,
		"areaCode":          area,
		// The account form posts every field it holds, verifyCode included.
		"verifyCode": "",
		"isAgreed":   true,
		"captcha": map[string]string{
			"scene":       "web",
			"verifyParam": verifyParam,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err.Error()
	}
	req, err := http.NewRequest(http.MethodPost, webAPIBase+"/v1/auth/send-code", strings.NewReader(string(body)))
	if err != nil {
		return err.Error()
	}
	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Origin", accountsURL)
	req.Header.Set("Referer", accountsURL)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("x-jike-allow-app-token-in-cookie", "true")
	resp, err := appHTTP.Do(req)
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return sendCodeResult(resp.StatusCode, raw)
}

func sendCodeApp(phone, area, captchaVerifyParam string) error {
	payload := map[string]any{"mobilePhoneNumber": phone, "areaCode": area}
	if captchaVerifyParam != "" {
		payload["captchaVerifyParam"] = captchaVerifyParam
	}
	status, raw, err := appRequest("/v1/auth/sendCode", payload)
	if err != nil {
		return err
	}
	if msg := sendCodeResult(status, raw); msg != "" {
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// sendCodeResult returns "" on success, or the message Xiaoyuzhou gave.
func sendCodeResult(status int, raw []byte) string {
	var out struct {
		Code    int    `json:"code"`
		Toast   string `json:"toast"`
		Message string `json:"message"`
		Msg     string `json:"msg"`
	}
	_ = json.Unmarshal(raw, &out)
	if status < 400 && out.Code == 0 {
		return ""
	}
	msg := out.Toast
	if msg == "" {
		msg = out.Message
	}
	if msg == "" {
		msg = out.Msg
	}
	if msg == "" {
		msg = fmt.Sprintf("验证码发送失败（HTTP %d）", status)
	}
	return msg
}
