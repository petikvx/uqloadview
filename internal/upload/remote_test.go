package upload

import (
	"testing"

	"uqloadview/internal/api"
)

func TestMatchURLUpload(t *testing.T) {
	items := []api.URLUpload{
		{RemoteURL: "https://a/x.mp4", FileCode: "abc", Progress: 10, Status: "PENDING"},
	}
	got, ok := MatchURLUpload(items, "abc", "")
	if !ok || got.Progress.Int() != 10 {
		t.Fatalf("by code: %+v %v", got, ok)
	}
	got, ok = MatchURLUpload(items, "", "https://a/x.mp4")
	if !ok {
		t.Fatal("by url")
	}
	_, ok = MatchURLUpload(items, "zzz", "https://nope")
	if ok {
		t.Fatal("expected miss")
	}
}

func TestInterpretRemote(t *testing.T) {
	done, fail := InterpretRemote("PENDING", 40)
	if done || fail {
		t.Fatal("pending")
	}
	done, fail = InterpretRemote("ENCODING", 100)
	if !done || fail {
		t.Fatal("100%")
	}
	done, fail = InterpretRemote("ERROR", 0)
	if done || !fail {
		t.Fatal("error")
	}
}
