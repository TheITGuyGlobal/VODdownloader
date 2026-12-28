package provider

import (
	"encoding/json"
	"fmt"
	"strings"
)

// mediaLabels returns the picture and sound labels of a file, for example
// "1080p", "HDR10" and "Dolby Digital 5.1". The input is the "video" and
// "audio" details of the provider, which have the field names of ffprobe.
// A part that the provider does not give has no label. The names are the
// same as in MyTVPlayer (MediaLabels.kt and PictureQuality.kt).
func mediaLabels(video, audio json.RawMessage) []string {
	var v, a map[string]flex
	decodeObject(video, &v)
	decodeObject(audio, &a)
	var out []string
	for _, l := range []string{
		pictureSize(v["width"].Int(), v["height"].Int()),
		dynamicRange(v, video),
		soundName(a),
	} {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// pictureSize names the size of a picture. A wide picture counts by its
// width, so 1920 by 800 is "1080p".
func pictureSize(width, height int) string {
	lines := max(height, width*9/16)
	switch {
	case lines <= 0:
		return ""
	case lines >= 2000:
		return "4K"
	case lines >= 1400:
		return "1440p"
	case lines >= 1000:
		return "1080p"
	case lines >= 700:
		return "720p"
	case lines >= 560:
		return "576p"
	case lines >= 460:
		return "480p"
	}
	return "SD"
}

func dynamicRange(v map[string]flex, raw json.RawMessage) string {
	switch strings.ToLower(v["codec_tag_string"].String()) {
	case "dvhe", "dvh1", "dvav", "dva1":
		return "Dolby Vision"
	}
	var side struct {
		List []struct {
			Type flex `json:"side_data_type"`
		} `json:"side_data_list"`
	}
	decodeObject(raw, &side)
	for _, d := range side.List {
		if strings.Contains(d.Type.String(), "DOVI") {
			return "Dolby Vision"
		}
	}
	switch v["color_transfer"].String() {
	case "smpte2084":
		return "HDR10"
	case "arib-std-b67":
		return "HLG"
	}
	return ""
}

// soundName names the sound format. It adds the channels when there are
// more than two.
func soundName(a map[string]flex) string {
	codec, profile := strings.ToLower(a["codec_name"].String()), a["profile"].String()
	name := strings.ToUpper(codec)
	switch codec {
	case "truehd":
		name = "TrueHD"
	case "eac3":
		name = "Dolby Digital+"
	case "ac3":
		name = "Dolby Digital"
	case "dts", "dca":
		name = "DTS"
		if strings.Contains(profile, "MA") {
			name = "DTS-HD MA"
		}
	}
	if strings.Contains(strings.ToLower(profile), "atmos") {
		name = "Dolby Atmos"
	}
	if n := a["channels"].Int(); name != "" && n > 2 {
		name += fmt.Sprintf(" %d.1", n-1)
	}
	return name
}

// audioLang returns the language code of the audio track that the provider
// describes, for example "eng", or "" when it is not known.
func audioLang(audio json.RawMessage) string {
	var a struct {
		Tags json.RawMessage `json:"tags"`
	}
	decodeObject(audio, &a)
	var tags map[string]flex
	decodeObject(a.Tags, &tags)
	for k, v := range tags {
		if l := strings.ToLower(v.String()); strings.EqualFold(k, "language") && l != "und" {
			return l
		}
	}
	return ""
}
