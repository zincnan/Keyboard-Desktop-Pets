package office

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func pictureFixture(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 160, 80))
	img.SetRGBA(4, 4, color.RGBA{R: 230, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return file(t, filepath.Join(t.TempDir(), "合同.PNG"), buf.String()+"private-metadata")
}

func TestImageAIConversion(t *testing.T) {
	const result = `{"widths":[60,40],"rows":[{"kind":"title","cells":[{"text":"库存清单"}]},{"kind":"header","cells":[{"text":"编号"},{"text":"金额"}]},{"kind":"row","cells":[{"text":"0012"},{"text":"123.50","align":"right"}]},{"kind":"row","cells":[{"text":"A&B"},{"text":"=1+1"}]},{"kind":"image","box":[0,0,500,500]}]}`
	src := pictureFixture(t)
	original := data(t, src)
	for _, proto := range []Protocol{OpenAI, Anthropic} {
		t.Run(string(proto), func(t *testing.T) {
			h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Messages []struct{ Content json.RawMessage }
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) == 0 {
					t.Error(err)
					return
				}
				var blocks []struct {
					Image  struct{ URL string } `json:"image_url"`
					Source struct{ Data string }
				}
				if json.Unmarshal(body.Messages[len(body.Messages)-1].Content, &blocks) != nil || len(blocks) != 2 {
					t.Error("missing picture")
					return
				}
				encoded := blocks[1].Source.Data
				if proto == OpenAI {
					encoded = strings.TrimPrefix(blocks[1].Image.URL, "data:image/png;base64,")
				}
				raw, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil || bytes.Contains(raw, []byte("private-metadata")) {
					t.Error("image encoding", err)
				}
				img, err := png.Decode(bytes.NewReader(raw))
				if err != nil || img.Bounds() != image.Rect(0, 0, 160, 80) {
					t.Error(err)
				}
				answer, _ := json.Marshal(result)
				if proto == OpenAI {
					fmt.Fprintf(w, `{"choices":[{"message":{"content":%s}}]}`, answer)
				} else {
					fmt.Fprintf(w, `{"content":[{"type":"text","text":%s}]}`, answer)
				}
			}))
			defer h.Close()
			task := Task{Action: ImageWordAI, Files: []string{src}, AI: &Service{Endpoint: h.URL, Model: "vision", Protocol: proto}}
			word := run(t, task).Path
			if filepath.Dir(word) != OutputDir(src) || filepath.Ext(word) != ".docx" {
				t.Fatal(word)
			}
			doc, err := readDocument(word)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(doc.text, "库存清单") || !strings.Contains(doc.text, "A&B") || !bytes.Contains(doc.body, []byte("<w:tbl>")) || !bytes.Contains(doc.body, []byte(`w:orient="landscape"`)) {
				t.Fatal(doc.text)
			}
			crop, err := doc.archive.Open("word/media/image1.png")
			if err != nil {
				t.Fatal(err)
			}
			defer crop.Close()
			part, e := png.Decode(crop)
			if e != nil {
				t.Fatal(e)
			}
			if part.Bounds() != image.Rect(0, 0, 80, 40) {
				t.Fatal(part.Bounds())
			}
			task.Action = ImageExcelAI
			task.OutputName = "核对.xlsx"
			book := run(t, task).Path
			f, err := excelize.OpenFile(book)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			for addr, want := range map[string]string{"A1": "库存清单", "A3": "0012", "B3": "123.50", "B4": "=1+1"} {
				if value, e := f.GetCellValue("识别结果", addr); e != nil || value != want {
					t.Fatal(addr, value, e)
				}
			}
			if formula, err := f.GetCellFormula("识别结果", "B4"); err != nil || formula != "" {
				t.Fatal(formula, err)
			}
			if images, err := f.GetPictures("原图", "A1"); err != nil || len(images) != 1 {
				t.Fatal(images, err)
			}
		})
	}
	if data(t, src) != original {
		t.Fatal("source was changed")
	}
}

func TestImageFailureAndCancel(t *testing.T) {
	src := pictureFixture(t)
	for _, op := range []Action{ImageWordAI, ImageExcelAI} {
		for _, ext := range []string{".png", ".JPG", ".jpeg", ".WEBP", ".bmp"} {
			if !op.Accepts([]string{"img" + ext}) || !op.NeedsAI() {
				t.Fatal(op, ext)
			}
		}
		if op.Accepts([]string{"bad.pdf"}) || op.Accepts([]string{src, src}) {
			t.Fatal(op)
		}
		task := Task{Files: []string{src}, Action: op}
		if _, err := task.Run(t.Context(), nil); err == nil {
			t.Fatal("AI required")
		}
		task.AI = mockReview(t, `{"rows":[]}`)
		if res, err := task.Run(t.Context(), nil); err == nil || res.Path != "" || !strings.Contains(err.Error(), "未识别") {
			t.Fatal(err, res)
		}
		task.TextOnly = true
		if _, err := task.Run(t.Context(), nil); err == nil {
			t.Fatal("text-only mode")
		}
		task.TextOnly = false
		ctx, cancel := context.WithCancel(t.Context())
		_, err := task.Run(ctx, func(s string) {
			if strings.Contains(s, "读取图片") {
				cancel()
			}
		})
		cancel()
		if err != context.Canceled {
			t.Fatal(err)
		}
		task.Files = []string{file(t, filepath.Join(filepath.Dir(src), "bad.jpg"), "bogus")}
		if _, err = task.Run(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "读取图片") {
			t.Fatal(err)
		}
	}
	if items, e := os.ReadDir(OutputDir(src)); e != nil || len(items) != 0 {
		t.Fatal(e, items)
	}
}

func TestCameraOrientation(t *testing.T) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 20, 10)), nil); err != nil {
		t.Fatal(err)
	}
	exif := "Exif\x00\x00II\x2a\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00"
	var photo bytes.Buffer
	photo.Write([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(exif) + 2)})
	photo.WriteString(exif)
	b.Next(2)
	io.Copy(&photo, &b)
	path := file(t, filepath.Join(t.TempDir(), "camera.jpg"), photo.String())
	pic, err := readPicture(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if pic.Bounds() != image.Rect(0, 0, 10, 20) {
		t.Fatal(pic.Bounds())
	}
}
