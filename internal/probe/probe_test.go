package probe

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := parse([]byte(`{"streams":[
		{"codec_type":"video","codec_name":"h264"},
		{"codec_type":"audio","codec_name":"ac3","channels":6,"tags":{"language":"eng"},"disposition":{"default":1}},
		{"codec_type":"audio","codec_name":"aac","channels":2,"tags":{"LANGUAGE":"und","title":"Commentary"}},
		{"codec_type":"subtitle","codec_name":"subrip","tags":{"language":"ger","title":"German (Forced)"},"disposition":{"forced":0}},
		{"codec_type":"subtitle","codec_name":"hdmv_pgs_subtitle","disposition":{"forced":1,"hearing_impaired":1}},
		{"codec_type":"attachment"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Track{
		{Type: "audio", Codec: "ac3", Lang: "eng", Channels: 6, Default: true},
		{Type: "audio", Codec: "aac", Title: "Commentary", Channels: 2},
		{Type: "subtitle", Codec: "subrip", Lang: "ger", Title: "German (Forced)", Forced: true},
		{Type: "subtitle", Codec: "hdmv_pgs_subtitle", Forced: true, HearingImpaired: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if _, err := parse([]byte(`{"streams":[]}`)); err == nil {
		t.Error("want an error for a file with no tracks")
	}
}

// fake puts a shell script in the place of ffprobe.
func fake(t *testing.T, script string) {
	t.Helper()
	old := bin
	t.Cleanup(func() { bin = old })
	bin = filepath.Join(t.TempDir(), "ffprobe")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestErrorHasNoPassword(t *testing.T) {
	fake(t, `echo "[http] a warning" >&2; echo "http://host/series/user/secret/1.mkv: Server returned 403 Forbidden (access denied)" >&2; exit 1`)
	_, err := URL(context.Background(), "http://host/series/user/secret/1.mkv", "ua")
	if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "403 Forbidden") {
		t.Errorf("err = %v", err)
	}
}

func TestOnlyHTTPAddresses(t *testing.T) {
	fake(t, `echo '{"streams":[{"codec_type":"audio"}]}'`)
	if _, err := URL(context.Background(), "http://host/1.mkv", "ua"); err != nil {
		t.Error(err)
	}
	for _, u := range []string{"/etc/passwd", "file:///etc/passwd", "concat:a|b", "-version", ""} {
		if _, err := URL(context.Background(), u, "ua"); err == nil {
			t.Errorf("%q: want an error", u)
		}
	}
}

func TestNotInstalled(t *testing.T) {
	old := bin
	defer func() { bin = old }()
	bin = "ffprobe-that-does-not-exist"
	if _, err := File(context.Background(), "/a.mkv"); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("err = %v", err)
	}
}
