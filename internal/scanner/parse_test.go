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

func TestParseMovieNames(t *testing.T) {
	for path, want := range map[string]Info{
		"/m/Blade.Runner.2049.2017.2160p.UHD.BluRay.x265.mkv": {Title: "Blade Runner 2049", Year: 2017},
		"/m/2012 (2009).mkv":                                    {Title: "2012", Year: 2009},
		"/m/1917.2019.1080p.WEBRip.mkv":                         {Title: "1917", Year: 2019},
		"/m/[GROUP] Spirited Away (2001) [1080p].mkv":           {Title: "Spirited Away", Year: 2001},
		"/m/Inception (2010)/inception.1080p.mkv":               {Title: "Inception", Year: 2010},
		"/m/Heat (1995)/Heat (1995) Remastered.mkv":             {Title: "Heat", Year: 1995},
		"/m/The.Lord.of.the.Rings.Extended.4K.HDR.mkv":          {Title: "The Lord of the Rings"},
		"/m/Multi (2020).mkv":                                   {Title: "Multi", Year: 2020},
		"/m/The Web (2019).mkv":                                 {Title: "The Web", Year: 2019},
		"/m/Limited.mkv":                                        {Title: "Limited"},
		"/m/Extended.mkv":                                       {Title: "Extended"},
		"/m/Movies/Alien.mkv":                                   {Title: "Alien"},
		"/m/Spider-Man.No.Way.Home.2021.IMAX.WEB-DL.DDP5.1.mkv": {Title: "Spider-Man No Way Home", Year: 2021},
	} {
		if got := ParseVideo(path, "movie"); got != want {
			t.Errorf("%s:\n got %+v\nwant %+v", path, got, want)
		}
	}
	if title, year := SplitYear("Doctor Who (2005)"); title != "Doctor Who" || year != 2005 {
		t.Errorf("show year: %q %d", title, year)
	}
	if title, year := SplitYear("Breaking Bad"); title != "Breaking Bad" || year != 0 {
		t.Errorf("show without year: %q %d", title, year)
	}
}
