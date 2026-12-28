// Package probe reads the audio and subtitle tracks of a video file with
// ffprobe, which is part of FFmpeg.
package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Timeout is the longest time that one check can take.
const Timeout = 60 * time.Second

// Track is one audio or subtitle track of a file.
type Track struct {
	Type  string `json:"type"` // audio or subtitle
	Codec string `json:"codec"`
	// Lang is the language code in the file, for example "eng". It is empty
	// when the file does not say.
	Lang            string `json:"lang"`
	Title           string `json:"title,omitempty"`
	Channels        int    `json:"channels,omitempty"`
	Default         bool   `json:"default"`
	Forced          bool   `json:"forced"`
	HearingImpaired bool   `json:"hearing_impaired"`
}

// bin is the name of the program. Tests change it.
var bin = "ffprobe"

// URL reads the tracks of a video at an HTTP address. ffprobe reads only
// the parts of the file that describe the tracks.
func URL(ctx context.Context, url, userAgent string) ([]Track, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return nil, errors.New("the address of the video is not an HTTP address")
	}
	return run(ctx, "-protocol_whitelist", "http,https,httpproxy,tcp,tls,crypto", "-user_agent", userAgent, "-i", url)
}

// File reads the tracks of a video on the disk.
func File(ctx context.Context, path string) ([]Track, error) {
	return run(ctx, "-protocol_whitelist", "file", "-i", "file:"+path)
}

func run(ctx context.Context, input ...string) ([]Track, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	args := append([]string{"-v", "error", "-of", "json", "-show_streams"}, input...)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.WaitDelay = 2 * time.Second
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		switch {
		case errors.Is(err, exec.ErrNotFound):
			return nil, errors.New("ffprobe is not installed on the server")
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return nil, errors.New("the provider did not send the file in time")
		case ctx.Err() != nil:
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("could not read the file: %s", reason(stderr.String(), err))
	}
	return parse(out.Bytes())
}

var urlRe = regexp.MustCompile(`https?://\S+`)

// reason returns the last line that ffprobe wrote. It removes addresses,
// because they can contain the password of the provider.
func reason(stderr string, err error) string {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	s := strings.Trim(urlRe.ReplaceAllString(lines[len(lines)-1], ""), " :")
	if s == "" {
		return err.Error()
	}
	return s
}

func parse(b []byte) ([]Track, error) {
	var r struct {
		Streams []struct {
			Type        string            `json:"codec_type"`
			Codec       string            `json:"codec_name"`
			Channels    int               `json:"channels"`
			Tags        map[string]string `json:"tags"`
			Disposition map[string]int    `json:"disposition"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("could not read the result of ffprobe: %w", err)
	}
	if len(r.Streams) == 0 {
		return nil, errors.New("could not read the file: it has no video or audio tracks")
	}
	out := []Track{}
	for _, s := range r.Streams {
		if s.Type != "audio" && s.Type != "subtitle" {
			continue
		}
		t := Track{Type: s.Type, Codec: s.Codec, Channels: s.Channels,
			Default: s.Disposition["default"] == 1, Forced: s.Disposition["forced"] == 1,
			HearingImpaired: s.Disposition["hearing_impaired"] == 1}
		for k, v := range s.Tags {
			switch strings.ToLower(k) {
			case "language":
				if l := strings.ToLower(strings.TrimSpace(v)); l != "und" {
					t.Lang = l
				}
			case "title":
				t.Title = strings.TrimSpace(v)
			}
		}
		// Many files say "forced" only in the name of the track.
		if t.Type == "subtitle" && strings.Contains(strings.ToLower(t.Title), "forced") {
			t.Forced = true
		}
		out = append(out, t)
	}
	return out, nil
}
