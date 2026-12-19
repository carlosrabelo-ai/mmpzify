package lmms

import (
	"bufio"
	"encoding/xml"
	"errors"
	"os"
	"strconv"
	"strings"
)

const defaultMaxBytes = 512 << 20

// ErrXMLTooLarge is returned when the configured XML limit is exceeded.
var ErrXMLTooLarge = errors.New("E_XML_TOO_LARGE")

type writerFrame struct {
	name        string
	startClosed bool
	hasContent  bool
}

// Writer emits deterministic LMMS XML.
type Writer struct {
	file     *os.File
	buffer   *bufio.Writer
	written  int
	maxBytes int
	err      error
	stack    []writerFrame
}

// NewWriter creates an XML writer for path.
func NewWriter(path string, maxBytes int) (*Writer, error) {
	if maxBytes <= 0 {
		maxBytes = defaultMaxBytes
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &Writer{
		file:     file,
		buffer:   bufio.NewWriter(file),
		maxBytes: maxBytes,
	}, nil
}

// Declaration writes the XML declaration.
func (w *Writer) Declaration() error {
	return w.writeString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
}

// Doctype writes the LMMS doctype.
func (w *Writer) Doctype() error {
	return w.writeString("<!DOCTYPE lmms-project>\n")
}

// OpenTag starts an element.
func (w *Writer) OpenTag(name string) error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) > 0 {
		parent := &w.stack[len(w.stack)-1]
		if !parent.startClosed {
			if err := w.writeString(">"); err != nil {
				return err
			}
			parent.startClosed = true
		}
		parent.hasContent = true
	}
	if err := w.writeString("<" + name); err != nil {
		return err
	}
	w.stack = append(w.stack, writerFrame{name: name})
	return nil
}

// Attr writes an escaped attribute in call order.
func (w *Writer) Attr(name, value string) error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 {
		return errors.New("lmms: attribute outside element")
	}
	frame := &w.stack[len(w.stack)-1]
	if frame.startClosed {
		return errors.New("lmms: attribute after element content")
	}
	var out strings.Builder
	out.WriteByte(' ')
	out.WriteString(name)
	out.WriteString(`="`)
	if err := xml.EscapeText(&out, []byte(cleanXML(value))); err != nil {
		return err
	}
	out.WriteByte('"')
	return w.writeString(out.String())
}

// AttrInt writes an integer attribute.
func (w *Writer) AttrInt(name string, value int) error {
	return w.Attr(name, strconv.Itoa(value))
}

// AttrFloat writes a decimal attribute with trimmed trailing zeros.
func (w *Writer) AttrFloat(name string, value float64, decimals int) error {
	if value == 0 {
		value = 0
	}
	if decimals < 0 {
		decimals = 0
	}
	text := strconv.FormatFloat(value, 'f', decimals, 64)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(text, "0")
		text = strings.TrimRight(text, ".")
	}
	if text == "-0" {
		text = "0"
	}
	return w.Attr(name, text)
}

// Text writes escaped element text.
func (w *Writer) Text(value string) error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 {
		return errors.New("lmms: text outside element")
	}
	frame := &w.stack[len(w.stack)-1]
	if !frame.startClosed {
		if err := w.writeString(">"); err != nil {
			return err
		}
		frame.startClosed = true
	}
	frame.hasContent = true
	var out strings.Builder
	if err := xml.EscapeText(&out, []byte(cleanXML(value))); err != nil {
		return err
	}
	return w.writeString(out.String())
}

// CloseTag closes the current element.
func (w *Writer) CloseTag() error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 {
		return errors.New("lmms: close tag without open element")
	}
	frame := w.stack[len(w.stack)-1]
	w.stack = w.stack[:len(w.stack)-1]
	if !frame.startClosed {
		return w.writeString("/>")
	}
	return w.writeString("</" + frame.name + ">")
}

// Close flushes and closes the writer.
func (w *Writer) Close() error {
	if w.buffer != nil {
		if err := w.buffer.Flush(); err != nil && w.err == nil {
			w.err = err
		}
	}
	if w.file != nil {
		if err := w.file.Close(); err != nil && w.err == nil {
			w.err = err
		}
	}
	return w.err
}

func (w *Writer) writeString(value string) error {
	if w.err != nil {
		return w.err
	}
	if w.maxBytes > 0 && w.written+len(value) > w.maxBytes {
		w.err = ErrXMLTooLarge
		return w.err
	}
	written, err := w.buffer.WriteString(value)
	w.written += written
	if err != nil {
		w.err = err
		return err
	}
	return nil
}

func cleanXML(value string) string {
	return strings.Map(func(r rune) rune {
		if r <= 0x08 || r == 0x0B || r == 0x0C || (r >= 0x0E && r <= 0x1F) {
			return -1
		}
		return r
	}, value)
}
