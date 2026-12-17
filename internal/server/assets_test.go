package server

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestVersionAssets(t *testing.T) {
	files := fstest.MapFS{
		"app.css": {Data: []byte("body{}")},
		"app.js":  {Data: []byte("run()")},
	}
	page := []byte(`<link href="/static/app.css"><script src="/static/app.js"></script><img src="/static/missing.png">`)

	got := string(versionAssets(page, files))

	if !strings.Contains(got, `"/static/app.css?v=`) || !strings.Contains(got, `"/static/app.js?v=`) {
		t.Fatalf("assets not versioned: %s", got)
	}
	if !strings.Contains(got, `"/static/missing.png"`) {
		t.Fatalf("unknown asset should stay untouched: %s", got)
	}

	files["app.css"] = &fstest.MapFile{Data: []byte("body{color:red}")}
	if again := string(versionAssets(page, files)); again == got {
		t.Fatal("changed asset must change its version")
	}
}
