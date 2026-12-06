package download

import "testing"

func TestUnpackAndPick(t *testing.T) {
	// Dean Edwards-style: tokens 0 and 1 replaced from dict.
	p := "A 0 B 1"
	got := unpack(p, 36, 2, []string{"foo", "bar"})
	if got != "A foo B bar" {
		t.Fatalf("unpack=%q", got)
	}
	if toBase(10, 36) != "a" {
		t.Fatalf("toBase 10 = %s", toBase(10, 36))
	}

	urls := []string{
		"https://x/taunt/promo/promo.mp4",
		"https://strm15.uqload.vc/hls2/03/06475/abc_n/master.m3u8?t=1",
		"https://strm15.uqload.vc/hls2/03/06475/abc_h/master.m3u8?t=1",
	}
	if pickQuality(urls, "abc", "") != urls[2] {
		t.Fatalf("prefer _h, got %s", pickQuality(urls, "abc", ""))
	}
	if pickQuality(urls, "abc", "n") != urls[1] {
		t.Fatalf("quality n")
	}
	if !isPromo(urls[0]) {
		t.Fatal("promo")
	}
}
