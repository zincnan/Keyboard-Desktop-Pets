package office

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type piece struct {
	pos, lo, hi int
	text        string
}
type document struct {
	path, text        string
	body              []byte
	pieces            []piece
	pages, paragraphs []int
	pageCount         int
	archive           *zip.Reader
}

func readDocument(path string) (*document, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 64<<20+1))
	if e != nil {
		return nil, e
	}
	if len(b) > 64<<20 {
		return nil, errors.New("文档超过 64 MiB")
	}
	d := &document{path: path}
	if !strings.EqualFold(filepath.Ext(path), ".docx") {
		if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
			return nil, errors.New("请先将文件另存为 UTF-8 文本")
		}
		d.text = string(b)
	} else {
		d.archive, e = zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if e != nil {
			return nil, e
		}
		for _, file := range d.archive.File {
			if file.Name == "docProps/app.xml" && file.UncompressedSize64 <= 1<<20 {
				// A single-page file typically has no rendered page breaks.
				if in, err := file.Open(); err == nil {
					var meta struct{ Pages int }
					if xml.NewDecoder(in).Decode(&meta) == nil {
						d.pageCount = meta.Pages
					}
					in.Close()
				}
			}
			if file.Name != "word/document.xml" {
				continue
			}
			if d.body != nil || file.UncompressedSize64 > 32<<20 {
				return nil, errors.New("Word 正文异常或超过 32 MiB")
			}
			in, err := file.Open()
			if err != nil {
				return nil, err
			}
			d.body, e = io.ReadAll(in)
			in.Close()
			if e != nil {
				return nil, e
			}
		}
		if e = d.parseWord(); e != nil {
			return nil, e
		}
	}
	if strings.TrimSpace(d.text) == "" {
		return nil, errors.New("未找到可检查的正文")
	}
	if len(d.text) > 4<<20 {
		return nil, errors.New("请分段检查，正文不能超过 4 MiB")
	}
	return d, nil
}

// Preserve the original XML, including namespace prefixes, drawing objects,
// paragraph styles and run boundaries. Only replace character data in w:t.
func (d *document) parseWord() error {
	dec := xml.NewDecoder(bytes.NewReader(d.body))
	var text strings.Builder
	var inText, inParagraph, section bool
	// A manual break can be immediately followed by Word's rendered break
	// marker. Count it once, even when split across differently styled runs.
	lastBreak := ""
	pageBreak := func(kind string) {
		if lastBreak != "" && lastBreak != kind && (kind == "rendered" || lastBreak == "rendered") {
			lastBreak = kind
			return
		}
		if kind == "rendered" && lastBreak == kind {
			return
		}
		if kind == "before" && text.Len() == 0 {
			return
		}
		if text.Len() > 0 {
			text.WriteByte('\n')
		}
		d.pages = append(d.pages, text.Len())
		lastBreak = kind
	}
	for {
		start := int(dec.InputOffset())
		tok, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		switch v := tok.(type) {
		case xml.StartElement:
			if !strings.HasSuffix(v.Name.Space, "/wordprocessingml/2006/main") && !strings.HasSuffix(v.Name.Space, "/wordprocessingml/main") {
				continue
			}
			switch v.Name.Local {
			case "t":
				inText = true
			case "lastRenderedPageBreak":
				pageBreak("rendered")
			case "pageBreakBefore":
				enabled := true
				for _, a := range v.Attr {
					if a.Name.Local == "val" && (a.Value == "0" || a.Value == "false" || a.Value == "off") {
						enabled = false
					}
				}
				if enabled {
					pageBreak("before")
				}
			case "br":
				manual := false
				for _, a := range v.Attr {
					if a.Name.Local == "type" && a.Value == "page" {
						manual = true
					}
				}
				if manual {
					pageBreak("manual")
				} else {
					text.WriteByte('\n')
				}
			case "tab", "cr":
				text.WriteByte('\n')
			case "sectPr":
				section = inParagraph
			case "type":
				if section {
					for _, a := range v.Attr {
						if a.Name.Local == "val" && a.Value != "nextPage" {
							section = false
						}
					}
				}
			case "p":
				inParagraph = true
				d.paragraphs = append(d.paragraphs, text.Len())
				if text.Len() > 0 {
					text.WriteByte('\n')
				}
			}
		case xml.CharData:
			if inText {
				if len(v) > 0 {
					lastBreak = ""
				}
				d.pieces = append(d.pieces, piece{text.Len(), start, int(dec.InputOffset()), string(v)})
				text.Write(v)
			}
		case xml.EndElement:
			switch v.Name.Local {
			case "t":
				inText = false
			case "p":
				inParagraph = false
			case "sectPr":
				if section {
					pageBreak("section")
				}
				section = false
			}
		}
	}
	d.text = text.String()
	return nil
}

// Save selected corrections into the output folder. Offsets always refer to the snapshot that
// was reviewed, even if the original was changed in the meantime.
func (r *Report) Save(ctx context.Context, selected []bool) (string, error) {
	d := r.doc
	edits := []Issue{}
	for i, x := range r.Issues {
		if i < len(selected) && selected[i] {
			// Keep matching letters in their own styled Word runs.
			if d.archive != nil {
				for x.From != "" && x.To != "" {
					a, n := utf8.DecodeRuneInString(x.From)
					b, _ := utf8.DecodeRuneInString(x.To)
					if a != b || n == len(x.From) {
						break
					}
					x.start += n
					x.From = x.From[n:]
					x.To = x.To[n:]
				}
				for x.From != "" && x.To != "" {
					a, n := utf8.DecodeLastRuneInString(x.From)
					b, _ := utf8.DecodeLastRuneInString(x.To)
					if a != b || n == len(x.From) {
						break
					}
					x.end -= n
					x.From = x.From[:len(x.From)-n]
					x.To = x.To[:len(x.To)-n]
				}
			}
			edits = append(edits, x)
		}
	}
	if len(edits) == 0 {
		return "", errors.New("请至少采用一条建议")
	}
	ext := filepath.Ext(d.path)
	return produce(ctx, strings.TrimSuffix(d.path, ext)+"-校对"+ext, false, func(dst string) error {
		if d.archive == nil {
			var b strings.Builder
			pos := 0
			for _, x := range edits {
				b.WriteString(d.text[pos:x.start])
				b.WriteString(x.To)
				pos = x.end
			}
			b.WriteString(d.text[pos:])
			return os.WriteFile(dst, []byte(b.String()), 0600)
		}
		var body bytes.Buffer
		last := 0
		for _, p := range d.pieces {
			stop := p.pos + len(p.text)
			for len(edits) > 0 && edits[0].end <= p.pos {
				edits = edits[1:]
			}
			if len(edits) == 0 || edits[0].start >= stop {
				continue
			}
			body.Write(d.body[last:p.lo])
			last = p.hi
			pos := p.pos
			for _, x := range edits {
				if x.start >= stop {
					break
				}
				if x.start >= p.pos {
					if e := xml.EscapeText(&body, []byte(d.text[pos:x.start]+x.To)); e != nil {
						return e
					}
				}
				pos = min(stop, x.end)
			}
			if e := xml.EscapeText(&body, []byte(d.text[pos:stop])); e != nil {
				return e
			}
		}
		body.Write(d.body[last:])
		out, e := os.Create(dst)
		if e != nil {
			return e
		}
		defer out.Close()
		w := zip.NewWriter(out)
		for _, file := range d.archive.File {
			if e = ctx.Err(); e != nil {
				return e
			}
			if file.Name != "word/document.xml" {
				if e = w.Copy(file); e != nil {
					return e
				}
				continue
			}
			entry, e := w.Create(file.Name)
			if e != nil {
				return e
			}
			if _, e = entry.Write(body.Bytes()); e != nil {
				return e
			}
		}
		if e = w.Close(); e != nil {
			return e
		}
		return out.Close()
	})
}
