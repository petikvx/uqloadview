package upload

import (
	"bytes"
	"io"
	"mime/multipart"
	"testing"
)

func TestBuildMultipartFormMatchesWriter(t *testing.T) {
	payload := []byte("hello video bytes")
	form, err := buildMultipartForm(multipartFields{
		Key:   "secret",
		Title: "My Title",
		FldID: "16",
		Tags:  "a, b",
	}, "clip.mp4", int64(len(payload)))
	if err != nil {
		t.Fatal(err)
	}

	var want bytes.Buffer
	mw := multipart.NewWriter(&want)
	_ = mw.SetBoundary(stringsBoundary(form.contentType))
	_ = mw.WriteField("key", "secret")
	_ = mw.WriteField("file_title", "My Title")
	_ = mw.WriteField("fld_id", "16")
	_ = mw.WriteField("tags", "a, b")
	part, err := mw.CreateFormFile("file", "clip.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}

	got := io.MultiReader(bytes.NewReader(form.prefix), bytes.NewReader(payload), bytes.NewReader(form.suffix))
	gotBytes, err := io.ReadAll(got)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBytes, want.Bytes()) {
		t.Fatalf("multipart body mismatch\ngot len=%d want len=%d", len(gotBytes), want.Len())
	}
	if form.contentLen != int64(len(gotBytes)) {
		t.Fatalf("contentLen=%d body=%d", form.contentLen, len(gotBytes))
	}
}

func stringsBoundary(contentType string) string {
	const p = "boundary="
	i := bytes.Index([]byte(contentType), []byte(p))
	if i < 0 {
		return ""
	}
	return contentType[i+len(p):]
}
