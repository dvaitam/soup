package soup

import (
	"reflect"
	"testing"
)

const html = `<html>
<body>
<div id="container" class="cls1 cls2">
  <p class="cls2">Hello <span id="sp1">World</span></p>
  <br>
  <img src="img.png">
  <div id="inner">Inner Text</div>
</div>
<span class="cls2">Another</span>
</body>
</html>`

func TestGetTagOpen(t *testing.T) {
	s := `<div id="test">`
	tag := GetTag(s, 0, len(s)-1)
	if tag.closing {
		t.Error("expected opening tag")
	}
	if tag.elem != "div" {
		t.Errorf("expected elem div, got %s", tag.elem)
	}
	if tag.attrs["id"] != "test" {
		t.Errorf("expected id=test, got %s", tag.attrs["id"])
	}
}

func TestGetTagClose(t *testing.T) {
	s := `</div>`
	tag := GetTag(s, 0, len(s)-1)
	if !tag.closing {
		t.Error("expected closing tag")
	}
	if tag.elem != "div" {
		t.Errorf("expected elem div, got %s", tag.elem)
	}
}

func TestLoad(t *testing.T) {
	tags := Load(html)
	if len(tags) == 0 {
		t.Fatal("expected tags, got none")
	}
	if tags[0].elem != "html" || tags[0].closing {
		t.Error("first tag should be opening html")
	}
	last := tags[len(tags)-1]
	if last.elem != "html" || !last.closing {
		t.Error("last tag should be closing html")
	}
}

func TestById(t *testing.T) {
	// Test GetDivById
	div := GetDivById(html, "inner")
	wantDiv := `<div id="inner">Inner Text</div>`
	if div != wantDiv {
		t.Errorf("GetDivById: want %q, got %q", wantDiv, div)
	}
	// Test GetHtmlById
	htmlStr := GetHtmlById(html, "inner")
	if htmlStr != wantDiv {
		t.Errorf("GetHtmlById: want %q, got %q", wantDiv, htmlStr)
	}
	// Test GetTextById
	text := GetTextById(html, "inner")
	if text != "Inner Text" {
		t.Errorf("GetTextById: want Inner Text, got %q", text)
	}
	// nested span id
	text2 := GetTextById(html, "sp1")
	if text2 != "World" {
		t.Errorf("GetTextById sp1: want World, got %q", text2)
	}
}

func TestGetTextsByElement(t *testing.T) {
	texts := GetTextsByElement(html, "span")
	want := []string{"World", "Another"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("GetTextsByElement span: want %v, got %v", want, texts)
	}
}

func TestGetElementAttrs(t *testing.T) {
	srcs := GetElementAttrs(html, "img", "src")
	want := []string{"img.png"}
	if !reflect.DeepEqual(srcs, want) {
		t.Errorf("GetElementAttrs img src: want %v, got %v", want, srcs)
	}
}

func TestGetTextsFromClass(t *testing.T) {
	texts := GetTextsFromClass(html, "cls2")
	want := []string{"Hello World", "Another"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("GetTextsFromClass cls2: want %v, got %v", want, texts)
	}
}

func TestGetTagsElement(t *testing.T) {
	groups := GetTags(html, "p", ELEMENT)
	if len(groups) != 1 {
		t.Fatalf("expected one group for p, got %d", len(groups))
	}
	tags := groups[0]
	if tags[0].elem != "p" || tags[len(tags)-1].elem != "p" || !tags[len(tags)-1].closing {
		t.Errorf("invalid p tags group: %v", tags)
	}
}

func TestGetTagAttr(t *testing.T) {
	tags := Load(html)
	for _, tag := range tags {
		if tag.elem == "img" {
			v := GetTagAttr(tag, "src")
			if v != "img.png" {
				t.Errorf("GetTagAttr src: want img.png, got %s", v)
			}
			return
		}
	}
	t.Error("img tag not found")
}
