package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMediaLabels(t *testing.T) {
	const uhd = `"width":3840,"height":2160`
	for _, c := range []struct{ video, audio, want string }{
		{`{"width":640,"height":360}`, `{"codec_name":"aac","channels":2}`, "SD, AAC"},
		{`{"width":1920,"height":800}`, `{"codec_name":"ac3","channels":6}`, "1080p, Dolby Digital 5.1"},
		{`{"width":"1280","height":"720","tags":{"language":"eng"}}`, `{"codec_name":"eac3","channels":"6"}`, "720p, Dolby Digital+ 5.1"},
		{`{` + uhd + `,"color_transfer":"smpte2084"}`, ``, "4K, HDR10"},
		{`{` + uhd + `,"color_transfer":"arib-std-b67"}`, ``, "4K, HLG"},
		{`{` + uhd + `,"codec_tag_string":"dvhe","color_transfer":"smpte2084"}`, ``, "4K, Dolby Vision"},
		{`{` + uhd + `,"side_data_list":[{"side_data_type":"DOVI configuration record","dv_profile":8}]}`, ``, "4K, Dolby Vision"},
		{`{` + uhd + `,"side_data_list":"","color_transfer":"bt709"}`, ``, "4K"},
		{``, `{"codec_name":"truehd","profile":"Dolby TrueHD + Dolby Atmos","channels":8}`, "Dolby Atmos 7.1"},
		{``, `{"codec_name":"truehd","channels":8}`, "TrueHD 7.1"},
		{``, `{"codec_name":"dts","profile":"DTS-HD MA","channels":6}`, "DTS-HD MA 5.1"},
		{``, `{"codec_name":"dts","profile":"DTS"}`, "DTS"},
		// Panels send these when they know nothing about the file.
		{``, ``, ""},
		{`[]`, `[]`, ""},
		{`null`, `""`, ""},
		{`{}`, `{"channels":6}`, ""},
	} {
		if got := strings.Join(mediaLabels([]byte(c.video), []byte(c.audio)), ", "); got != c.want {
			t.Errorf("%s %s: got %q, want %q", c.video, c.audio, got, c.want)
		}
	}
}

func TestXtreamLabels(t *testing.T) {
	const file = `"video":{"width":1920,"height":1080},"audio":{"codec_name":"aac","channels":2}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("action") == "get_vod_info" {
			w.Write([]byte(`{"info":{` + file + `},"movie_data":{"name":"A"}}`))
			return
		}
		w.Write([]byte(`{"info":{},"episodes":{"1":[{"id":"1","episode_num":1,"season":1,"info":{` + file + `}},
			{"id":"2","episode_num":2,"season":1,"info":{"video":[],"audio":[]}}]}}`))
	}))
	defer srv.Close()
	x, err := NewXtream(srv.URL, "u", "p", "")
	if err != nil {
		t.Fatal(err)
	}
	mi, err := x.MovieInfo(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(mi.Labels, ", "); got != "1080p, AAC" {
		t.Errorf("movie labels = %q", got)
	}
	si, err := x.SeriesInfo(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	eps := si.Seasons[0].Episodes
	if got := strings.Join(eps[0].Labels, ", "); got != "1080p, AAC" {
		t.Errorf("episode labels = %q", got)
	}
	if len(eps[1].Labels) != 0 {
		t.Errorf("episode with no details has labels %q", eps[1].Labels)
	}
}

func TestAudioLang(t *testing.T) {
	for in, want := range map[string]string{
		`{"tags":{"language":"eng"}}`: "eng",
		`{"tags":{"LANGUAGE":"GER"}}`: "ger",
		`{"tags":{"language":"und"}}`: "",
		`{"tags":[]}`:                 "",
		`[]`:                          "",
		``:                            "",
	} {
		if got := audioLang([]byte(in)); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}
