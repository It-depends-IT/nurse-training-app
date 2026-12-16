package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
)

const UserAgent = "nta-integration-tests/1.0"

const SessionCookie = "__Host-session"

func sessionCookieHeader(token string) string {
	return SessionCookie + "=" + token
}

type API struct {
	t      testing.TB
	client *http.Client
	base   string
	header http.Header
}

func (e *Env) api(t testing.TB, base, token string) API {
	header := http.Header{}
	header.Set("User-Agent", UserAgent)
	header.Set("Accept", "application/json")
	if token != "" {
		header.Set("Cookie", sessionCookieHeader(token))
	}
	return API{t: t, client: e.HTTP, base: base, header: header}
}

func (e *Env) Auth(t testing.TB, token string) API {
	return e.api(t, e.AuthURL+"/api/auth", token).With("X-Turnstile-Token", TurnstileToken)
}

func (e *Env) CMS(t testing.TB, token string) API {
	return e.api(t, e.CMSURL+"/api/cms", token)
}

func (e *Env) Courses(t testing.TB, token string) API {
	return e.api(t, e.CoursesURL+"/api/courses", token)
}

func (e *Env) Raw(t testing.TB, base string) API {
	return e.api(t, base, "")
}

func (a API) With(name, value string) API {
	a.header = a.header.Clone()
	a.header.Set(name, value)
	return a
}

func (a API) Without(name string) API {
	a.header = a.header.Clone()
	a.header.Del(name)
	return a
}

func (a API) Token(token string) API {
	if token == "" {
		return a.Without("Cookie")
	}
	return a.With("Cookie", sessionCookieHeader(token))
}

func (a API) Get(path string) *Response            { return a.Do(http.MethodGet, path, nil) }
func (a API) Post(path string, body any) *Response { return a.Do(http.MethodPost, path, body) }
func (a API) Put(path string, body any) *Response  { return a.Do(http.MethodPut, path, body) }
func (a API) Delete(path string) *Response         { return a.Do(http.MethodDelete, path, nil) }

type RawBody struct {
	ContentType string
	Data        []byte
}

func (a API) Do(method, path string, body any) *Response {
	a.t.Helper()

	var reader io.Reader
	header := a.header.Clone()
	switch b := body.(type) {
	case nil:
	case RawBody:
		reader = bytes.NewReader(b.Data)
		header.Set("Content-Type", b.ContentType)
	default:
		data, err := json.Marshal(b)
		if err != nil {
			a.t.Fatalf("encode request body: %v", err)
		}
		reader = bytes.NewReader(data)
		header.Set("Content-Type", "application/json")
	}

	req, err := http.NewRequest(method, a.base+path, reader)
	if err != nil {
		a.t.Fatalf("build request %s %s: %v", method, path, err)
	}
	req.Header = header

	res, err := a.client.Do(req)
	if err != nil {
		a.t.Fatalf("%s %s: %v", method, a.base+path, err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		a.t.Fatalf("read response of %s %s: %v", method, path, err)
	}

	return &Response{t: a.t, Method: method, URL: a.base + path, StatusCode: res.StatusCode, Header: res.Header, Body: data}
}

type FilePart struct {
	Field       string
	Filename    string
	ContentType string
	Data        []byte
}

func (a API) Upload(method, path string, fields map[string]string, files ...FilePart) *Response {
	a.t.Helper()

	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			a.t.Fatalf("write form field: %v", err)
		}
	}
	for _, file := range files {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, file.Field, file.Filename))
		header.Set("Content-Type", file.ContentType)
		part, err := form.CreatePart(header)
		if err != nil {
			a.t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write(file.Data); err != nil {
			a.t.Fatalf("write form file: %v", err)
		}
	}
	if err := form.Close(); err != nil {
		a.t.Fatalf("close form: %v", err)
	}

	return a.Do(method, path, RawBody{ContentType: form.FormDataContentType(), Data: buf.Bytes()})
}

type Response struct {
	t          testing.TB
	Method     string
	URL        string
	StatusCode int
	Header     http.Header
	Body       []byte
}

func (r *Response) String() string {
	body := string(r.Body)
	if len(body) > 2000 {
		body = body[:2000] + "…"
	}
	return fmt.Sprintf("%s %s → %d %s", r.Method, r.URL, r.StatusCode, body)
}

func (r *Response) Expect(status int) *Response {
	r.t.Helper()
	if r.StatusCode != status {
		r.t.Fatalf("expected status %d, got: %s", status, r)
	}
	return r
}

func (r *Response) ExpectProblem(status int, detail string) *Response {
	r.t.Helper()
	r.Expect(status)
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		r.t.Fatalf("expected a problem+json response, got content type %q: %s", ct, r)
	}
	if got := r.Detail(); !strings.Contains(got, detail) {
		r.t.Fatalf("expected detail containing %q, got %q: %s", detail, got, r)
	}
	return r
}

func (r *Response) SessionCookie() *http.Cookie {
	for _, line := range r.Header.Values("Set-Cookie") {
		if cookie, err := http.ParseSetCookie(line); err == nil && cookie.Name == SessionCookie {
			return cookie
		}
	}
	return nil
}

func (r *Response) SessionToken() string {
	r.t.Helper()
	cookie := r.SessionCookie()
	if cookie == nil || cookie.Value == "" {
		r.t.Fatalf("expected a %s cookie, got: %s", SessionCookie, r)
	}
	return cookie.Value
}

func (r *Response) Decode(v any) *Response {
	r.t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		r.t.Fatalf("decode response: %v: %s", err, r)
	}
	return r
}

func (r *Response) Object() Object {
	r.t.Helper()
	var v Object
	r.Decode(&v)
	return v
}

func (r *Response) Objects() []Object {
	r.t.Helper()
	var v []Object
	r.Decode(&v)
	if v == nil {
		r.t.Fatalf("expected a JSON array, got: %s", r)
	}
	return v
}

func (r *Response) Detail() string {
	var problem struct {
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal(r.Body, &problem)
	return problem.Detail
}

type Object map[string]any

func (o Object) Str(key string) string {
	v, _ := o[key].(string)
	return v
}

func (o Object) Bool(key string) bool {
	v, _ := o[key].(bool)
	return v
}

func (o Object) Num(key string) float64 {
	v, _ := o[key].(float64)
	return v
}

func (o Object) Obj(key string) Object {
	v, _ := o[key].(map[string]any)
	return v
}

func (o Object) List(key string) []Object {
	raw, _ := o[key].([]any)
	list := make([]Object, 0, len(raw))
	for _, item := range raw {
		obj, _ := item.(map[string]any)
		list = append(list, obj)
	}
	return list
}

func (o Object) Has(key string) bool {
	_, ok := o[key]
	return ok
}

func (o Object) IsNull(key string) bool {
	v, ok := o[key]
	return ok && v == nil
}

func UUIDs(objects []Object) []string {
	ids := make([]string, len(objects))
	for i, o := range objects {
		ids[i] = o.Str("uuid")
	}
	return ids
}

func Find(objects []Object, key, value string) Object {
	for _, o := range objects {
		if o.Str(key) == value {
			return o
		}
	}
	return nil
}
