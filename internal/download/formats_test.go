package download

import "testing"

func TestParseFormatsAndSpec(t *testing.T) {
	raw := []byte(`{"formats":[
		{"format_id":"audio0-Français","resolution":"audio only","vcodec":"none","acodec":"unknown","language":"fr","format_note":"Français","tbr":128},
		{"format_id":"3026","resolution":"1920x800","width":1920,"height":800,"fps":24,"vcodec":"avc1.640028","acodec":"none","tbr":3027,"filesize_approx":2298472734},
		{"format_id":"images","vcodec":"none","acodec":"none"}
	]}`)
	fs, err := parseFormatsJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	v, a := SplitFormats(fs)
	if len(v) != 1 || v[0].ID != "3026" {
		t.Fatalf("video=%v", v)
	}
	if len(a) != 1 || a[0].ID != "audio0-Français" {
		t.Fatalf("audio=%v", a)
	}
	if DefaultAudioIndex(a) != 0 {
		t.Fatal("fr default")
	}
	if FormatSpec("3026", "audio0-Français") != "3026+audio0-Français" {
		t.Fatal(FormatSpec("3026", "audio0-Français"))
	}
}
