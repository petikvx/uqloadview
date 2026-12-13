package download

import "testing"

func TestParseFileRef(t *testing.T) {
	ref, err := ParseFileRef("q6iqxdd256jz")
	if err != nil || ref.Code != "q6iqxdd256jz" || ref.MediaURL != "" {
		t.Fatalf("code: %+v %v", ref, err)
	}
	ref, err = ParseFileRef("https://uqload.vc/q6iqxdd256jz.html")
	if err != nil || ref.Code != "q6iqxdd256jz" {
		t.Fatalf("page: %+v %v", ref, err)
	}
	m3u8 := "https://strm10.uqload.vc/hls2/01/06203/x_.urlset/master.m3u8?t=1"
	ref, err = ParseFileRef(m3u8)
	if err != nil || ref.MediaURL != m3u8 || ref.Code != "" {
		t.Fatalf("m3u8: %+v %v", ref, err)
	}
	if _, err := ParseFileRef(""); err == nil {
		t.Fatal("empty")
	}
}