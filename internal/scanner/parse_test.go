package scanner

import "testing"

func TestParseVideo(t *testing.T) {
	m := ParseVideo("/m/The.Matrix.1999.1080p.BluRay.x264.mkv", "movie")
	if m.Title != "The Matrix" || m.Year != 1999 {
		t.Fatalf("movie: %+v", m)
	}
	m = ParseVideo("/m/Inception (2010).mp4", "movie")
	if m.Title != "Inception" || m.Year != 2010 {
		t.Fatalf("movie2: %+v", m)
	}
	e := ParseVideo("/tv/Breaking Bad/Season 1/Breaking.Bad.S01E02.720p.mkv", "show")
	if e.Show != "Breaking Bad" || e.Season != 1 || e.Episode != 2 {
		t.Fatalf("ep: %+v", e)
	}
	e = ParseVideo("/tv/Lost/Season 2/S02E05.mkv", "show")
	if e.Show != "Lost" || e.Season != 2 || e.Episode != 5 {
		t.Fatalf("ep2: %+v", e)
	}
	e = ParseVideo("/tv/Futurama/Futurama 3x07.avi", "show")
	if e.Show != "Futurama" || e.Season != 3 || e.Episode != 7 {
		t.Fatalf("ep3: %+v", e)
	}
}

func TestParseAudio(t *testing.T) {
	a := ParseAudio("/music/Daft Punk/Discovery/03 - Digital Love.flac")
	if a.Artist != "Daft Punk" || a.Album != "Discovery" || a.Title != "Digital Love" {
		t.Fatalf("%+v", a)
	}
}
