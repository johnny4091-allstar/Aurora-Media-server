package meta

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBothKeyFormats(t *testing.T) {
	var gotQuery, gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery, gotAuth = r.URL.Query().Get("api_key"), r.Header.Get("Authorization")
		fmt.Fprint(w, `{"results":[{"overview":"A film.","poster_path":"/p.jpg"}]}`)
	}))
	defer ts.Close()
	key := ""
	tm := New(func() string { return key })
	tm.Base = ts.URL

	key = " abc123\n" // short API key, with stray whitespace from a paste
	if ov, poster := tm.Lookup(context.Background(), "movie", "Film", 2020); ov != "A film." || poster == "" {
		t.Fatalf("lookup with short key: %q %q", ov, poster)
	}
	if gotQuery != "abc123" || gotAuth != "" {
		t.Fatalf("short key sent as query=%q auth=%q", gotQuery, gotAuth)
	}

	key = "eyJhbGciOiJIUzI1NiJ9.payload.sig" // long API Read Access Token
	if ov, _ := tm.Lookup(context.Background(), "movie", "Film", 2020); ov != "A film." {
		t.Fatalf("lookup with token: %q", ov)
	}
	if gotQuery != "" || gotAuth != "Bearer "+key {
		t.Fatalf("token sent as query=%q auth=%q", gotQuery, gotAuth)
	}

	key = ""
	gotAuth = "untouched"
	if ov, poster := tm.Lookup(context.Background(), "movie", "Film", 2020); ov != "" || poster != "" || gotAuth != "untouched" {
		t.Fatal("no key should mean no request")
	}
}
