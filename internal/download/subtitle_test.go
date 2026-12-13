package download

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPickVTT(t *testing.T) {
	blob := `x https://strm10.uqload.vc/vtt/01/06203/q6iqxdd256jz_fre.vtt y ` +
		`https://strm10.uqload.vc/vtt/01/06203/q6iqxdd256jz_eng.vtt`
	u := pickVTT(blob, "q6iqxdd256jz", "fre")
	if !strings.Contains(u, "_fre.vtt") {
		t.Fatalf("got %q", u)
	}
	if SubtitleBasename("Show Name") != "Show Name_fre.vtt" {
		t.Fatal("basename")
	}
	p := SubtitlePath("/dl", "Show Name")
	if p != filepath.Join("/dl", "Show Name_fre.vtt") {
		t.Fatalf("path %q", p)
	}
}