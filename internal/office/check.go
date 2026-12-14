package office

import (
	"context"
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

type Issue struct {
	From, To, Reason string
	Line, Column     int
	Context          string
	start, end       int
}
type Report struct {
	doc    *document
	Issues []Issue
	Mode   string
}

func (r *Report) add(start int, from, to, reason string) {
	if from == to || from == "" || len(r.Issues) >= 2000 || strings.ContainsAny(from, "\r\n") || strings.ContainsAny(to, "\r\n\x00") || len(to) > 512 {
		return
	}
	r.Issues = append(r.Issues, Issue{From: from, To: to, Reason: reason, start: start, end: start + len(from)})
}
func (r *Report) finish() {
	sort.SliceStable(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.start == b.start {
			return a.end > b.end
		}
		return a.start < b.start
	})
	out := r.Issues[:0]
	last, line, lineStart, column := 0, 1, 0, 1
	s := r.doc.text
	for _, x := range r.Issues {
		if x.start < last {
			continue
		}
		for i, ch := range s[last:x.start] {
			if ch == '\n' {
				line++
				lineStart = last + i + 1
				column = 1
			} else {
				column++
			}
		}

		x.Line = line
		x.Column = column
		column += utf8.RuneCountInString(x.From)
		a, b := x.start, x.end
		for i := 0; i < 25 && a > lineStart; i++ {
			_, n := utf8.DecodeLastRuneInString(s[:a])
			a -= n
		}
		for i := 0; i < 25 && b < len(s) && s[b] != '\n'; i++ {
			_, n := utf8.DecodeRuneInString(s[b:])
			b += n
		}
		x.Context = s[a:x.start] + "【" + x.From + "】" + s[x.end:b]
		last = x.end
		out = append(out, x)
	}
	r.Issues = out
}
func (t Task) processText(ctx context.Context, progress Progress) (Result, error) {
	if t.AI == nil {
		return Result{}, errors.New("请先配置 AI 服务")
	}
	if e := t.AI.Validate(); e != nil {
		return Result{}, e
	}
	d, e := readDocument(t.Files[0])
	if e != nil {
		return Result{}, e
	}
	if t.Action == Summary {
		summary, e := t.AI.summarize(ctx, d.text, progress)
		return Result{Message: summary}, e
	}
	r := &Report{Mode: "AI 校对", doc: d}
	if e = t.AI.enhance(ctx, r, progress); e != nil {
		return Result{}, e
	}
	if len(r.Issues) >= 2000 {
		r.Mode += "（仅显示首批建议）"
	}
	r.finish()
	return Result{Report: r}, nil
}
