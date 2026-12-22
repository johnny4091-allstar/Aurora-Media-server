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
	if ov, poster, _, _ := tm.Lookup(context.Background(), "movie", "Film", 2020); ov != "A film." || poster == "" {
		t.Fatalf("lookup with short key: %q %q", ov, poster)
	}
	if gotQuery != "abc123" || gotAuth != "" {
		t.Fatalf("short key sent as query=%q auth=%q", gotQuery, gotAuth)
	}

	key = "eyJhbGciOiJIUzI1NiJ9.payload.sig" // long API Read Access Token
	if ov, _, _, _ := tm.Lookup(context.Background(), "movie", "Film", 2020); ov != "A film." {
		t.Fatalf("lookup with token: %q", ov)
	}
	if gotQuery != "" || gotAuth != "Bearer "+key {
		t.Fatalf("token sent as query=%q auth=%q", gotQuery, gotAuth)
	}

	key = ""
	gotAuth = "untouched"
	if _, _, _, err := tm.Lookup(context.Background(), "movie", "Film", 2020); err == nil || gotAuth != "untouched" {
		t.Fatal("no key should be an error and make no request")
	}
}

func TestPicksTheRightResult(t *testing.T) {
	var queries []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		q := r.URL.Query()
		switch {
		case q.Get("query") == "Dune" && q.Get("year") == "":
			// Most popular first: the 2021 film, then the 1984 one, then a similarly named film.
			fmt.Fprint(w, `{"results":[{"title":"Dune","release_date":"2021-09-15","overview":"new","poster_path":"/new.jpg"},{"title":"Dune","release_date":"1984-12-14","overview":"old","poster_path":"/old.jpg"}]}`)
		case q.Get("query") == "Dune":
			fmt.Fprint(w, `{"results":[{"title":"Jodorowsky's Dune","release_date":"1984-01-01","overview":"doc","poster_path":"/doc.jpg"},{"title":"Dune","release_date":"1984-12-14","overview":"old","poster_path":"/old.jpg"}]}`)
		case q.Get("query") == "Rare Film" && q.Get("year") != "":
			fmt.Fprint(w, `{"results":[]}`) // wrong year in the file name
		case q.Get("query") == "Rare Film":
			fmt.Fprint(w, `{"results":[{"title":"Rare Film","release_date":"1975-01-01","overview":"rare","poster_path":"/rare.jpg"}]}`)
		case q.Get("query") == "The Office":
			fmt.Fprint(w, `{"results":[{"name":"The Office","first_air_date":"2005-03-24","overview":"us"},{"name":"The Office","first_air_date":"2001-07-09","overview":"uk"}]}`)
		case q.Get("query") == "Broken":
			w.WriteHeader(401)
		default:
			fmt.Fprint(w, `{"results":[]}`)
		}
	}))
	defer ts.Close()
	tm := New(func() string { return "k" })
	tm.Base = ts.URL
	ctx := context.Background()
	for _, tc := range []struct {
		kind, title string
		year        int
		want        string
	}{
		{"movie", "Dune", 1984, "old"},       // exact title beats the first (similarly named) result
		{"movie", "Dune", 0, "new"},          // no year: most popular
		{"movie", "Rare Film", 1976, "rare"}, // retried without the year
		{"show", "The Office", 2001, "uk"},
		{"show", "The Office", 0, "us"},
		{"movie", "Nothing Like This", 2000, ""},
	} {
		ov, _, _, err := tm.Lookup(ctx, tc.kind, tc.title, tc.year)
		if err != nil || ov != tc.want {
			t.Errorf("%s %q (%d) = %q, %v; want %q", tc.kind, tc.title, tc.year, ov, err, tc.want)
		}
	}
	if _, _, _, err := tm.Lookup(ctx, "movie", "Broken", 0); err == nil {
		t.Error("a rejected key must be an error, not \"no match\"")
	}
}

// Genres and the audience rating come with the match; a rating from a handful of votes is left out.
func TestGenresAndRating(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("query") {
		case "Dune":
			fmt.Fprint(w, `{"results":[{"title":"Dune","release_date":"2021-09-15","overview":"o","genre_ids":[878,12,18],"vote_average":7.84,"vote_count":12000}]}`)
		default:
			fmt.Fprint(w, `{"results":[{"title":"Tiny","release_date":"2020-01-01","overview":"o","genre_ids":[99999,35],"vote_average":9.5,"vote_count":3}]}`)
		}
	}))
	defer ts.Close()
	tm := New(func() string { return "k" })
	tm.Base = ts.URL
	f, err := tm.Find(context.Background(), "movie", "Dune", 2021)
	if err != nil || f.Genres != "Science Fiction, Adventure" || f.Rating != 7.8 {
		t.Fatalf("Dune: %+v %v", f, err)
	}
	f, _ = tm.Find(context.Background(), "movie", "Tiny", 2020)
	if f.Genres != "Comedy" || f.Rating != 0 {
		t.Fatalf("Tiny: %+v", f)
	}
}
