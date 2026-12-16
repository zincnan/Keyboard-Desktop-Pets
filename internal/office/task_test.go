package office

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func file(t *testing.T, p, s string) string {
	t.Helper()
	if e := os.WriteFile(p, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
	return p
}
func data(t *testing.T, p string) string {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func run(t *testing.T, task Task) Result {
	t.Helper()
	r, e := task.Run(t.Context(), nil)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func archive(t *testing.T, path string, files map[string]string) string {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, value := range files {
		f, e := w.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(value)); e != nil {
			t.Fatal(e)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return file(t, path, b.String())
}
func mockReview(t *testing.T, answer string) *Service {
	t.Helper()
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
	}))
	t.Cleanup(h.Close)
	return &Service{Endpoint: h.URL, Model: "local"}
}
func TestReview(t *testing.T) {
	dir := t.TempDir()
	src := "再接再励。\r\n我们们的的计划,继续（执行】。特殊名词。"
	path := file(t, filepath.Join(dir, "计划.TXT"), src)
	task := Task{Action: Check, Files: []string{path}, AI: mockReview(t, `[{"from":"再接再励","to":"再接再厉","kind":"错字","confidence":"high"},{"from":"我们们","to":"我们","kind":"重字","confidence":"high"},{"from":",","to":"，","kind":"错字","confidence":"high"},{"from":"】","to":"）","kind":"错字","confidence":"high"},{"from":"特殊名词","to":"新名字","kind":"错字","confidence":"high"}]`)}
	r := run(t, task).Report
	var changes []string
	for _, x := range r.Issues {
		changes = append(changes, x.To)
	}
	if !reflect.DeepEqual(changes, []string{"再接再厉", "我们"}) {
		t.Fatal(r.Issues)
	}
	if r.Issues[1].Column != 1 || r.Issues[1].Location() != "第 2 行" {
		t.Fatal(r.Issues[1])
	}
	if e := os.Mkdir(OutputDir(path), 0700); e != nil {
		t.Fatal(e)
	}
	old := file(t, filepath.Join(OutputDir(path), "计划-校对.TXT"), "保留")
	copy, e := r.Save(t.Context(), []bool{true, false})
	if e != nil {
		t.Fatal(e)
	}
	if filepath.Dir(copy) != OutputDir(path) || data(t, path) != src || data(t, old) != "保留" || data(t, copy) != "再接再厉。\r\n我们们的的计划,继续（执行】。特殊名词。" {
		t.Fatal(data(t, copy))
	}
}
func TestDocxRunBoundaries(t *testing.T) {
	text := `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>前言 &amp; 再接</w:t></w:r><w:r><w:rPr><w:b/></w:rPr><w:t>再励！我们们</w:t></w:r></w:p><w:p><w:r><w:t>结尾</w:t></w:r></w:p></w:body></w:document>`
	path := archive(t, filepath.Join(t.TempDir(), "测试.docx"), map[string]string{"word/document.xml": text, "word/media/logo.png": "unrelated"})
	r := run(t, Task{Files: []string{path}, AI: mockReview(t, `[{"from":"再接再励","to":"再接再厉","kind":"错字","confidence":"high"},{"from":"我们们","to":"我们","kind":"重字","confidence":"high"}]`)}).Report
	if len(r.Issues) != 2 {
		t.Fatal(r.Issues)
	}
	dst, e := r.Save(t.Context(), []bool{true, true})
	if e != nil {
		t.Fatal(e)
	}
	d, e := readDocument(dst)
	if e != nil {
		t.Fatal(e)
	}
	if d.text != "前言 & 再接再厉！我们\n结尾" || !bytes.Contains(d.body, []byte("<w:b/></w:rPr><w:t>再厉")) || len(d.archive.File) != 2 {
		t.Fatal(string(d.body))
	}
}

func TestService(t *testing.T) {
	path := file(t, filepath.Join(t.TempDir(), "memo.md"), "再接再励。会议要点")
	const answer = `[{"from":"再接再励","to":"再接再厉","kind":"错字","confidence":"high"},{"from":"会议要点","to":"会议重点","reason":"建议"},{"from":"不存在","to":"忽略"}]`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer testing" {
			t.Error("missing test token")
		}
		if strings.HasPrefix(r.URL.Path, "/error/") {
			w.WriteHeader(503)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/summary/") {
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "摘要"}}}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
	}))
	defer server.Close()

	task := Task{Files: []string{path}, AI: &Service{Endpoint: server.URL, Model: "local", Key: "testing"}}
	r := run(t, task).Report
	if len(r.Issues) != 1 || r.Issues[0].To != "再接再厉" {
		t.Fatal(r)
	}
	task.AI.Endpoint = server.URL + "/error"
	if out, e := task.Run(t.Context(), nil); e == nil || out.Report != nil || !strings.Contains(e.Error(), "503") {
		t.Fatal(out, e)
	}
	task.AI.Endpoint = server.URL + "/summary"
	task.Action = Summary
	if run(t, task).Message != "摘要" {
		t.Fatal("summary")
	}
	if (Service{Endpoint: "http://203.0.113.12", Model: "test"}).Validate() == nil {
		t.Fatal("plain remote HTTP")
	}
}
func TestArchiveAndCancellation(t *testing.T) {
	dir := t.TempDir()
	files := []string{file(t, filepath.Join(dir, "甲.txt"), "甲"), file(t, filepath.Join(dir, "乙.txt"), "乙")}
	packed := run(t, Task{Action: Compress, Files: files}).Path
	task := Task{Action: Extract, Files: []string{packed}}
	for range 2 {
		out := run(t, task).Path
		for _, p := range files {
			if data(t, p) != data(t, filepath.Join(out, filepath.Base(p))) {
				t.Fatal(p)
			}
		}
	}
	for _, name := range []string{"../outside", "a/../../evil", "x:stream", "/absolute", "a\\..\\b"} {
		task.Files[0] = archive(t, filepath.Join(dir, "invalid.zip"), map[string]string{name: "bad"})
		if _, e := task.Run(t.Context(), nil); e == nil {
			t.Fatal(name)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	path := filepath.Join(dir, "cancel.pdf")
	_, e := produce(ctx, path, false, func(p string) error { file(t, p, "temp"); cancel(); return nil })
	if e == nil {
		t.Fatal("should cancel")
	}
	if _, e = os.Stat(path); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if _, e = (Task{Action: Delete, Files: files}).Run(t.Context(), nil); e == nil {
		t.Fatal("missing recycle callback")
	}
	if data(t, files[0]) != "甲" {
		t.Fatal("changed input")
	}
}
func tinyPDF() string {
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, obj := range []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Count 1 /Kids [3 0 R] >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Resources << >> >>"} {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	x := b.Len()
	b.WriteString("xref\n0 4\n0000000000 65535 f \n")
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 4 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", x)
	return b.String()
}
func TestPDFRoundtrip(t *testing.T) {
	dir := t.TempDir()
	files := []string{file(t, filepath.Join(dir, "x.pdf"), tinyPDF()), file(t, filepath.Join(dir, "y.pdf"), tinyPDF())}
	one := run(t, Task{Action: Merge, Files: files})
	n, e := api.PageCount(t.Context(), strings.NewReader(data(t, one.Path)), model.NewStatelessConfiguration())
	if e != nil || n != 2 {
		t.Fatal(n, e)
	}
	pieces := run(t, Task{Action: Split, Span: 1, Files: []string{one.Path}})
	items, e := os.ReadDir(pieces.Path)
	if e != nil || len(items) != 2 {
		t.Fatal(items, e)
	}
}

func TestProviders(t *testing.T) {
	for _, tc := range []struct {
		address string
		format  Protocol
		want    string
	}{
		{"http://172.16.0.10/v1/completions", OpenAI, "http://172.16.0.10/v1/chat/completions"},
		{"192.168.0.1:8080", OpenAI, "http://192.168.0.1:8080/v1/chat/completions"},
		{"https://test.example/prefix/v1/", Anthropic, "https://test.example/prefix/v1/messages"},
		{"https://test.example/v1/messages", OpenAI, "https://test.example/v1/chat/completions"},
		{"localhost:3000/v1/chat/completions/", Anthropic, "http://localhost:3000/v1/messages"},
	} {
		got, e := CompleteEndpoint(tc.address, tc.format)
		if e != nil || got != tc.want {
			t.Fatal(got, e)
		}
	}
	for _, mode := range []Protocol{OpenAI, Anthropic} {
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Messages      []map[string]string
				System, Model string
				Max           int `json:"max_tokens"`
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != "test-model" || body.Messages[len(body.Messages)-1]["content"] != "ping" {
				t.Error("wrong probe body")
			}
			if mode == OpenAI {
				if r.URL.Path != "/v1/chat/completions" || len(body.Messages) != 2 || r.Header.Get("Authorization") != "Bearer key" {
					t.Error("bad OpenAI request")
				}
				fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
			} else {
				if r.URL.Path != "/v1/messages" || body.System == "" || body.Max == 0 || r.Header.Get("x-api-key") != "key" || r.Header.Get("anthropic-version") == "" || r.Header.Get("Authorization") != "" {
					t.Error("bad Anthropic request")
				}
				fmt.Fprint(w, `{"content":[{"type":"thinking","thinking":"ignore"},{"type":"text","text":"ok"}]}`)
			}
		}))
		s := Service{Protocol: mode, Endpoint: h.URL, Key: "key", Model: "test-model"}
		if e := s.Test(t.Context()); e != nil {
			t.Fatal(e)
		}
		h.Close()
	}
	p := file(t, filepath.Join(t.TempDir(), "a.txt"), "再接再励")
	for _, op := range []Action{Check, Summary} {
		if _, e := (Task{Action: op, Files: []string{p}}).Run(t.Context(), nil); e == nil {
			t.Fatal("AI required")
		}
	}
}
func TestPDFRangeWorkflow(t *testing.T) {
	for _, invalid := range []string{"0", "4", "2-1", "1,1", "1;", "2-3,3", "abc"} {
		if _, _, e := PageGroups(invalid, 3); e == nil {
			t.Fatal(invalid)
		}
	}
	base := file(t, filepath.Join(t.TempDir(), "base.pdf"), tinyPDF())
	source := run(t, Task{Action: Merge, Files: []string{base, base, base}}).Path
	if filepath.Dir(source) != OutputDir(base) {
		t.Fatal(source)
	}
	result := run(t, Task{Action: Merge, Files: []string{source, base}, Ranges: []string{"1，3", ""}, OutputName: "selected.pdf"})
	if n, e := PageCount(t.Context(), result.Path); n != 3 || e != nil || filepath.Dir(result.Path) != OutputDir(base) {
		t.Fatal(result, n, e)
	}
	part := run(t, Task{Action: Split, Files: []string{source}, Ranges: []string{"1,3"}})
	if n, e := PageCount(t.Context(), part.Path); e != nil || n != 2 {
		t.Fatal(e, n)
	}
	folder := run(t, Task{Action: Split, Files: []string{source}, Ranges: []string{"1;2-3"}})
	if items, e := os.ReadDir(folder.Path); e != nil || len(items) != 2 {
		t.Fatal(e, items)
	}
}

func TestFolderSelection(t *testing.T) {
	dir := t.TempDir()
	files := []string{file(t, filepath.Join(dir, "source.pdf"), tinyPDF()), filepath.Join(dir, "sample= with spaces-拆分")}
	if err := os.Mkdir(files[1], 0700); err != nil {
		t.Fatal(err)
	}
	called := false
	job := Task{Action: Delete, Files: files, Recycle: func(_ context.Context, selected []string) error {
		called = true
		if len(selected) != 2 || selected[1] != files[1] {
			t.Fatal(selected)
		}
		return nil
	}}
	if result, e := job.Run(t.Context(), nil); e != nil || !called || result.Message != "2 项已移入回收站" {
		t.Fatal(result, e)
	}
	job.Action = Compress
	if _, e := job.Run(t.Context(), nil); e == nil {
		t.Fatal("folder passed to file-only task")
	}
}
