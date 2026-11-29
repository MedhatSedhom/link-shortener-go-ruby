package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MedhatSedhom/link-shortener-go-ruby/shortener/internal/store"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv := httptest.NewServer((&Server{Store: st, BaseURL: "http://sho.rt"}).Routes())
	t.Cleanup(srv.Close)
	return srv
}

func post(t *testing.T, base, body string) *http.Response {
	t.Helper()
	resp, err := http.Post(base+"/api/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func noRedirect() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func TestCreateRedirectAndCount(t *testing.T) {
	srv := newTestServer(t)
	resp := post(t, srv.URL, `{"url":"https://example.com/docs","code":"docs"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", resp.StatusCode)
	}
	var created linkResp
	json.NewDecoder(resp.Body).Decode(&created)
	if created.ShortURL != "http://sho.rt/docs" {
		t.Errorf("short_url = %q", created.ShortURL)
	}

	for i := 0; i < 3; i++ {
		r, err := noRedirect().Get(srv.URL + "/docs")
		if err != nil {
			t.Fatal(err)
		}
		if r.StatusCode != http.StatusFound || r.Header.Get("Location") != "https://example.com/docs" {
			t.Fatalf("redirect = %d %q", r.StatusCode, r.Header.Get("Location"))
		}
	}

	r, _ := http.Get(srv.URL + "/api/links/docs")
	var got linkResp
	json.NewDecoder(r.Body).Decode(&got)
	if got.Clicks != 3 {
		t.Errorf("clicks = %d, want 3", got.Clicks)
	}
}

func TestGeneratedCode(t *testing.T) {
	srv := newTestServer(t)
	resp := post(t, srv.URL, `{"url":"http://example.org"}`)
	var l linkResp
	json.NewDecoder(resp.Body).Decode(&l)
	if resp.StatusCode != http.StatusCreated || len(l.Code) != 6 {
		t.Fatalf("status %d code %q", resp.StatusCode, l.Code)
	}
}

func TestValidation(t *testing.T) {
	srv := newTestServer(t)
	cases := map[string]int{
		`not json`:                             http.StatusBadRequest,
		`{"url":"ftp://x.com"}`:                http.StatusUnprocessableEntity,
		`{"url":"example.com"}`:                http.StatusUnprocessableEntity,
		`{"url":"https://x.com","code":"a b"}`: http.StatusUnprocessableEntity,
	}
	for body, want := range cases {
		if got := post(t, srv.URL, body).StatusCode; got != want {
			t.Errorf("%s: status %d, want %d", body, got, want)
		}
	}
}

func TestDuplicateCode(t *testing.T) {
	srv := newTestServer(t)
	post(t, srv.URL, `{"url":"https://a.com","code":"same"}`)
	if got := post(t, srv.URL, `{"url":"https://b.com","code":"same"}`).StatusCode; got != http.StatusConflict {
		t.Errorf("status %d, want 409", got)
	}
}

func TestListAndDelete(t *testing.T) {
	srv := newTestServer(t)
	post(t, srv.URL, `{"url":"https://a.com","code":"aaa"}`)
	post(t, srv.URL, `{"url":"https://b.com","code":"bbb"}`)
	noRedirect().Get(srv.URL + "/bbb")

	r, _ := http.Get(srv.URL + "/api/links")
	var links []linkResp
	json.NewDecoder(r.Body).Decode(&links)
	if len(links) != 2 || links[0].Code != "bbb" {
		t.Fatalf("list = %+v", links)
	}

	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/links/aaa", nil)
	dr, _ := http.DefaultClient.Do(req)
	if dr.StatusCode != http.StatusNoContent {
		t.Errorf("delete status %d", dr.StatusCode)
	}
	if r, _ := noRedirect().Get(srv.URL + "/aaa"); r.StatusCode != http.StatusNotFound {
		t.Errorf("deleted link status %d", r.StatusCode)
	}
}
