package office

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestProofFilterAndLocations(t *testing.T) {
	const edits = `[{"from":"再接再励","to":"再接再厉","kind":"错字","confidence":"high"},
 {"from":"重要","to":"主要","kind":"润色","confidence":"high"},
 {"from":"完成","to":"完城","kind":"错字","confidence":"low"},
 {"from":"2025","to":"2026","kind":"错字","confidence":"high"},
 {"from":"多少","to":"少多","kind":"颠倒","confidence":"high"}]`
	const text = `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>重要 2025 完成</w:t></w:r></w:p><w:p><w:r><w:br w:type="page"/><w:lastRenderedPageBreak/><w:t>大家再接再励。</w:t><w:lastRenderedPageBreak/><w:t>多少</w:t></w:r></w:p></w:body></w:document>`
	path := archive(t, filepath.Join(t.TempDir(), "页.docx"), map[string]string{"word/document.xml": text})
	result := run(t, Task{Action: Check, Files: []string{path}, AI: mockReview(t, edits)}).Report
	if len(result.Issues) != 2 || result.Issues[0].Location() != "第 2 页" || result.Issues[1].Location() != "第 3 页" {
		t.Fatal(result.Issues)
	}
	x := result.Issues[0]
	if x.Change() != "再接再励 → 再接再厉" || !strings.Contains(x.Details(), "大家再接再【厉】。") || strings.Contains(x.Details(), "AI") {
		t.Fatal(x.Details())
	}
	dst, e := result.Save(t.Context(), []bool{true, false})
	if e != nil {
		t.Fatal(e)
	}
	saved, e := readDocument(dst)
	if e != nil || !strings.Contains(saved.text, "再接再厉") || len(saved.pages) != 2 {
		t.Fatal(e, saved)
	}
}

func TestCustomPaths(t *testing.T) {
	for _, tc := range []struct {
		raw, want string
		proto     Protocol
	}{
		{"https://example.com/compatible-mode/v1", "https://example.com/compatible-mode/v1/chat/completions", OpenAI},
		{"https://example.com/apps/anthropic", "https://example.com/apps/anthropic/v1/messages", Anthropic},
		{"https://example.com/deployments/foo/chat/completions", "https://example.com/deployments/foo/chat/completions", OpenAI},
		{"https://example.com/api/v4", "https://example.com/api/v4/chat/completions", OpenAI},
	} {
		got, err := CompleteEndpoint(tc.raw, tc.proto)
		if err != nil || got != tc.want {
			t.Fatal(got, err)
		}
	}
	for _, address := range []string{"https://example.com/?api_key=bad", "http://203.0.113.12", "https://user:secret@example.com", "https://example.com/a#frag"} {
		if _, err := (Service{ExactURL: true, Endpoint: address}).URL(); err == nil {
			t.Fatal(address)
		}
	}
}

const tableLayout = `{"widths":[65,35],"rows":[{"kind":"header","fill":"#323456","color":"FFFFFF","cells":[{"ids":[1]},{"ids":[2]}]},{"kind":"row","cells":[{"ids":[3]},{"ids":[4],"text":"changed","align":"right"}]},{"kind":"row","cells":[{"ids":[5]},{"ids":[6]}]}]}`

func TestVisualConversion(t *testing.T) {
	src := file(t, filepath.Join(t.TempDir(), "原稿.pdf"), tablePDF())
	for _, mode := range []Protocol{OpenAI, Anthropic} {
		t.Run(string(mode), func(t *testing.T) {
			const route = "/proxy/vendor%2Fabc/infer/?api-version=2026"
			h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.RequestURI != route {
					t.Errorf("route %s", r.RequestURI)
				}
				data, _ := io.ReadAll(r.Body)
				body := string(data)
				answer := "OK"
				if !strings.Contains(body, `"content":"ping"`) {
					if strings.Contains(body, "没有上传图片") {
						if strings.Contains(body, "image/png") {
							t.Error("text mode leaked image")
						}
					} else if mode == OpenAI && !strings.Contains(body, "data:image/png;base64,") || mode == Anthropic && !strings.Contains(body, `"media_type":"image/png"`) {
						t.Error("missing image")
					}
					answer = tableLayout
					if !strings.Contains(body, "Product name") {
						answer = `{"rows":[{"kind":"title","cells":[{"text":"扫描页"}]},{"kind":"row","cells":[{"text":"00123"},{"text":"=1+2"}]}]}`
					}
				}
				encoded, _ := json.Marshal(answer)
				if mode == OpenAI {
					fmt.Fprintf(w, `{"choices":[{"message":{"content":%s}}]}`, encoded)
				} else {
					fmt.Fprintf(w, `{"content":[{"type":"text","text":%s}]}`, encoded)
				}
			}))
			defer h.Close()
			s := &Service{ExactURL: true, Endpoint: h.URL + route, Model: "test", Protocol: mode}
			if e := s.Test(t.Context()); e != nil {
				t.Fatal(e)
			}
			task := Task{Action: PDFWordAI, Files: []string{src}, AI: s}
			doc := run(t, task).Path
			d, err := readDocument(doc)
			if err != nil {
				t.Fatal(err)
			}
			for _, value := range []string{"<w:tbl>", `w:fill="323456"`, "Blue &amp; Red", "123.45", "扫描页", `w:w="7200" w:h="8640"`} {
				if !strings.Contains(string(d.body), value) {
					t.Fatal(value, string(d.body))
				}
			}
			task.Action = PDFExcelAI
			book := run(t, task).Path
			f, e := excelize.OpenFile(book)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			if len(f.GetSheetList()) != 4 {
				t.Fatal(f.GetSheetList())
			}
			if pics, e := f.GetPictures("原图1", "A1"); e != nil || len(pics) != 1 {
				t.Fatal(e, len(pics))
			}
			if val, _ := f.GetCellValue("第1页", "B2"); val != "123.45" {
				t.Fatal(val)
			}
			if val, _ := f.GetCellValue("第2页", "A2"); val != "00123" {
				t.Fatal(val)
			}
			if formula, _ := f.GetCellFormula("第2页", "B2"); formula != "" {
				t.Fatal(formula)
			}
			merged, e := f.GetMergeCells("第2页")
			if e != nil || len(merged) != 1 {
				t.Fatal(e, merged)
			}
			task.TextOnly = true
			task.Ranges = []string{"1"}
			run(t, task)
			if len(d.pages) != 1 {
				t.Error("section pagination", d.pages)
			}
			opts, err := f.GetSheetProps("第1页")
			if err != nil || opts.FitToPage == nil || !*opts.FitToPage {
				t.Error("fit to page", err)
			}

		})
	}
}
func TestAIRejectsBadLayout(t *testing.T) {
	src := file(t, filepath.Join(t.TempDir(), "input.pdf"), tablePDF())
	task := Task{Action: PDFWordAI, Files: []string{src}, Ranges: []string{"1"}}
	if _, e := task.Run(t.Context(), nil); e == nil {
		t.Fatal("missing AI")
	}
	for _, payload := range []string{`{"rows":[]}`, `{"rows":[{"kind":"row","cells":[{"ids":[1,1]}]}]}`, `{"rows":[{"kind":"image","box":[0,0,999999,1]}]}`, `{"rows":[{"kind":"row","cells":[{"ids":[7]}]}]}`} {
		task.AI = mockReview(t, payload)
		if r, e := task.Run(t.Context(), nil); e == nil || r.Path != "" {
			t.Fatal(e, r)
		}
	}
	if files, _ := os.ReadDir(OutputDir(src)); len(files) > 0 {
		t.Fatal(files)
	}
}

func TestProofFallbackAndSinglePage(t *testing.T) {
	const body = `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>开始</w:t></w:r></w:p><w:p><w:r><w:t>再接再励</w:t></w:r></w:p></w:body></w:document>`
	for _, tc := range []struct {
		pages int
		want  string
	}{{1, "第 1 页"}, {0, "第 2 段"}, {4, "第 2 段"}} {
		path := archive(t, filepath.Join(t.TempDir(), "page.docx"), map[string]string{"word/document.xml": body, "docProps/app.xml": fmt.Sprintf("<Properties><Pages>%d</Pages></Properties>", tc.pages)})
		r := run(t, Task{Files: []string{path}, Action: Check, AI: mockReview(t, `[{"from":"再接再励","to":"再接再厉","kind":"错字","confidence":"high"}]`)}).Report
		if len(r.Issues) != 1 || r.Issues[0].Location() != tc.want {
			t.Fatal(r.Issues)
		}
	}
}
