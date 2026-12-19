package lmms

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEscapeAttribute(t *testing.T) {
	path := filepath.Join(t.TempDir(), "escape.xml")
	writer, err := NewWriter(path, 0)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if err := writer.OpenTag("t"); err != nil {
		t.Fatalf("OpenTag() error = %v", err)
	}
	if err := writer.Attr("a", `&<>"'`); err != nil {
		t.Fatalf("Attr() error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	assertFile(t, path, `<t a="&amp;&lt;&gt;&#34;&#39;"/>`)
}

func TestDeterministicAttributeOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "order.xml")
	writer, err := NewWriter(path, 0)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if err := writer.OpenTag("t"); err != nil {
		t.Fatalf("OpenTag() error = %v", err)
	}
	if err := writer.Attr("b", "2"); err != nil {
		t.Fatalf("Attr(b) error = %v", err)
	}
	if err := writer.Attr("a", "1"); err != nil {
		t.Fatalf("Attr(a) error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	assertFile(t, path, `<t b="2" a="1"/>`)
}

func TestInvalidControlCharsRemoved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "control.xml")
	writer, err := NewWriter(path, 0)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if err := writer.OpenTag("t"); err != nil {
		t.Fatalf("OpenTag() error = %v", err)
	}
	if err := writer.Attr("v", "a\x01b\x0Bc\x1Fd"); err != nil {
		t.Fatalf("Attr() error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	assertFile(t, path, `<t v="abcd"/>`)
}

func TestFloatFormatting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "float.xml")
	writer, err := NewWriter(path, 0)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if err := writer.OpenTag("t"); err != nil {
		t.Fatalf("OpenTag() error = %v", err)
	}
	if err := writer.AttrFloat("a", 125.0, 1); err != nil {
		t.Fatalf("AttrFloat(a) error = %v", err)
	}
	if err := writer.AttrFloat("b", 125.5, 2); err != nil {
		t.Fatalf("AttrFloat(b) error = %v", err)
	}
	if err := writer.AttrFloat("c", -0.0, 3); err != nil {
		t.Fatalf("AttrFloat(c) error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	assertFile(t, path, `<t a="125" b="125.5" c="0"/>`)
}

func TestXMLSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "limit.xml")
	writer, err := NewWriter(path, 10)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if err := writer.Declaration(); !errors.Is(err, ErrXMLTooLarge) {
		t.Fatalf("Declaration() error = %v, want ErrXMLTooLarge", err)
	}
	if err := writer.Close(); !errors.Is(err, ErrXMLTooLarge) {
		t.Fatalf("Close() error = %v, want ErrXMLTooLarge", err)
	}
}

func TestWriterDefaultLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "default.xml")
	writer, err := NewWriter(path, 0)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if writer.maxBytes != 512<<20 {
		t.Fatalf("maxBytes = %d, want %d", writer.maxBytes, 512<<20)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestWriterElementShapes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shapes.xml")
	writer, err := NewWriter(path, 0)
	if err != nil {
		t.Fatalf("NewWriter() error = %v", err)
	}
	if err := writer.Declaration(); err != nil {
		t.Fatalf("Declaration() error = %v", err)
	}
	if err := writer.Doctype(); err != nil {
		t.Fatalf("Doctype() error = %v", err)
	}
	if err := writer.OpenTag("root"); err != nil {
		t.Fatalf("OpenTag(root) error = %v", err)
	}
	if err := writer.OpenTag("empty"); err != nil {
		t.Fatalf("OpenTag(empty) error = %v", err)
	}
	if err := writer.Attr("n", "1"); err != nil {
		t.Fatalf("Attr() error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag(empty) error = %v", err)
	}
	if err := writer.OpenTag("text"); err != nil {
		t.Fatalf("OpenTag(text) error = %v", err)
	}
	if err := writer.Text("hi & bye"); err != nil {
		t.Fatalf("Text() error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag(text) error = %v", err)
	}
	if err := writer.CloseTag(); err != nil {
		t.Fatalf("CloseTag(root) error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	assertFile(t, path, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE lmms-project>\n<root><empty n=\"1\"/><text>hi &amp; bye</text></root>")
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got := string(data); got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}
