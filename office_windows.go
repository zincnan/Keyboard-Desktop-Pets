package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
	"unsafe"

	"desktop-pet/internal/office"
	"desktop-pet/internal/pet"
	"golang.org/x/sys/windows"
)

const (
	officeFirst = 500
	officeAI    = 520 + iota
	officeAnimation
	officeCancel
	officeSkip
	officeResult
	officeSlow
	officeNormal
	officeFast
	wmDropFiles = 0x233
)

type officeText struct {
	actions                                                         [office.Count]string
	title, ai, service, animation, result, failure, skip, configure string
	addFolder, recycle, speed, convert                              string
}

var officeLabels = map[language]officeText{
	"zh-CN": {speed: "载具速度", addFolder: "添加文件夹", convert: "PDF 转换", recycle: "移入回收站", actions: [office.Count]string{office.Check: "文档错别字检查", office.Print: "文档打印为 PDF", office.Summary: "文档摘要", office.Merge: "PDF 合并", office.Split: "PDF 拆分", office.Delete: "删除文件（夹）", office.PDFWord: "PDF 转 Word", office.PDFExcel: "PDF 转 Excel", office.PDFPNG: "PDF 转 PNG 图片", office.PDFWordAI: "PDF转Word(AI处理)", office.PDFExcelAI: "PDF转Excel(AI处理)", office.ImageWordAI: "图片转Word(AI处理)", office.ImageExcelAI: "图片转Excel(AI处理)", office.Compress: "文件压缩", office.Extract: "文件解压"},
		title: "办公助手", ai: "AI 助手", service: "AI 服务配置…", animation: "剧情动画", result: "查看结果", failure: "查看失败原因", skip: "跳过动画", configure: "需配置"},
	"zh-TW": {speed: "載具速度", addFolder: "新增資料夾", convert: "PDF 轉換", recycle: "移至資源回收筒", actions: [office.Count]string{office.Check: "文件錯字檢查", office.Print: "文件列印為 PDF", office.Summary: "文件摘要", office.Merge: "PDF 合併", office.Split: "PDF 分割", office.Delete: "刪除檔案（資料夾）", office.PDFWord: "PDF 轉 Word", office.PDFExcel: "PDF 轉 Excel", office.PDFPNG: "PDF 轉 PNG 圖片", office.PDFWordAI: "PDF轉Word(AI處理)", office.PDFExcelAI: "PDF轉Excel(AI處理)", office.ImageWordAI: "圖片轉Word(AI處理)", office.ImageExcelAI: "圖片轉Excel(AI處理)", office.Compress: "檔案壓縮", office.Extract: "檔案解壓縮"},
		title: "辦公助手", ai: "AI 助手", service: "AI 服務設定…", animation: "劇情動畫", result: "查看結果", failure: "查看失敗原因", skip: "跳過動畫", configure: "需設定"},
	"en": {speed: "Vehicle speed", addFolder: "Add folder", convert: "Convert PDF", recycle: "Move to Recycle Bin", actions: [office.Count]string{office.Check: "Proofread document", office.Print: "Print to PDF", office.Summary: "Summarize document", office.Merge: "Merge PDFs", office.Split: "Split PDF", office.Delete: "Delete files or folders", office.PDFWord: "PDF to Word", office.PDFExcel: "PDF to Excel", office.PDFPNG: "PDF to PNG", office.PDFWordAI: "PDF to Word (AI)", office.PDFExcelAI: "PDF to Excel (AI)", office.ImageWordAI: "Image to Word (AI)", office.ImageExcelAI: "Image to Excel (AI)", office.Compress: "Compress files", office.Extract: "Extract ZIP"},
		title: "Office assistant", ai: "AI assistant", service: "AI service…", animation: "Story animations", result: "View result", failure: "View error", skip: "Skip animation", configure: "Set up AI"},
	"ja": {speed: "乗り物の速さ", addFolder: "フォルダーを追加", convert: "PDF 変換", recycle: "ごみ箱に移動", actions: [office.Count]string{office.Check: "誤字チェック", office.Print: "PDF に印刷", office.Summary: "文書の要約", office.Merge: "PDF を結合", office.Split: "PDF を分割", office.Delete: "ファイル・フォルダーを削除", office.PDFWord: "PDF を Word に変換", office.PDFExcel: "PDF を Excel に変換", office.PDFPNG: "PDF を PNG に変換", office.PDFWordAI: "PDF を Word に変換 (AI)", office.PDFExcelAI: "PDF を Excel に変換 (AI)", office.ImageWordAI: "画像を Word に変換 (AI)", office.ImageExcelAI: "画像を Excel に変換 (AI)", office.Compress: "圧縮", office.Extract: "展開"},
		title: "事務アシスタント", ai: "AI アシスタント", service: "AI 設定…", animation: "アニメーション", result: "結果を表示", failure: "エラーの詳細", skip: "アニメーションをスキップ", configure: "要設定"},
	"ko": {speed: "이동 속도", addFolder: "폴더 추가", convert: "PDF 변환", recycle: "휴지통으로 이동", actions: [office.Count]string{office.Check: "문서 교정", office.Print: "PDF로 인쇄", office.Summary: "문서 요약", office.Merge: "PDF 병합", office.Split: "PDF 분할", office.Delete: "파일 또는 폴더 삭제", office.PDFWord: "PDF를 Word로 변환", office.PDFExcel: "PDF를 Excel로 변환", office.PDFPNG: "PDF를 PNG로 변환", office.PDFWordAI: "PDF를 Word로 변환 (AI)", office.PDFExcelAI: "PDF를 Excel로 변환 (AI)", office.ImageWordAI: "이미지를 Word로 변환 (AI)", office.ImageExcelAI: "이미지를 Excel로 변환 (AI)", office.Compress: "파일 압축", office.Extract: "압축 풀기"},
		title: "사무 도우미", ai: "AI 도우미", service: "AI 설정…", animation: "애니메이션", result: "결과 보기", failure: "실패 원인 보기", skip: "애니메이션 건너뛰기", configure: "설정 필요"},
}

func (cfg officeSettings) speed() float64 {
	if cfg.VehicleSpeed == .5 || cfg.VehicleSpeed == 2 {
		return cfg.VehicleSpeed
	}
	return 1
}
func (a *application) speedMenu() menuEntry {
	selected := a.preferences.Office.speed()
	entry := menuEntry{label: officeLabels[a.preferences.Language].speed}
	for i, n := range []float64{.5, 1, 2} {
		entry.children = append(entry.children, menuEntry{id: officeSlow + uintptr(i), label: fmt.Sprintf("%g×", n), checked: selected == n})
	}
	return entry
}

func (a *application) officeItems(paths []string) []menuEntry {
	t := officeLabels[a.preferences.Language]
	var entries []menuEntry
	if j := a.job; j != nil {
		if !j.done {
			return []menuEntry{{label: j.status, disabled: true}, a.speedMenu(), {id: officeSkip, label: t.skip, disabled: !j.story}, {id: officeCancel, label: a.text().cancel, disabled: j.result != nil}}
		}
		if paths == nil {
			caption := t.result
			if j.result != nil && j.result.err != nil {
				caption = t.failure
			}
			entries = append(entries, menuEntry{id: officeResult, label: caption}, menuEntry{})
		}
	}
	// A folder, even one with a .pdf or .zip suffix, cannot be used as a document.
	for _, path := range paths {
		if info, err := os.Lstat(path); err == nil && info.IsDir() {
			return []menuEntry{{id: officeFirst + uintptr(office.Delete), label: t.actions[office.Delete]}}
		}
	}
	configured := a.preferences.Office.configured()
	action := func(op office.Action) menuEntry {
		return menuEntry{id: officeFirst + uintptr(op), label: t.actions[op]}
	}
	var ai []menuEntry
	for _, op := range []office.Action{office.Check, office.Summary, office.PDFWordAI, office.PDFExcelAI, office.ImageWordAI, office.ImageExcelAI} {
		if paths != nil && !op.Accepts(paths) {
			continue
		}
		item := action(op)
		item.disabled = !configured
		if item.disabled {
			item.shortcut = t.configure
		}
		ai = append(ai, item)
	}
	if len(ai) > 0 {
		ai = append(ai, menuEntry{}, menuEntry{id: officeAI, label: t.service})
		entries = append(entries, menuEntry{label: t.ai, children: ai})
	}
	for _, group := range [][]office.Action{{office.Print, office.Merge, office.Split}, {office.Compress, office.Extract}, {office.Delete}} {
		var section []menuEntry
		for _, op := range group {
			if paths == nil || op.Accepts(paths) || (op == office.Merge && office.Split.Accepts(paths)) {
				section = append(section, action(op))
				if op == office.Split {
					section = append(section, menuEntry{label: t.convert, children: []menuEntry{action(office.PDFWord), action(office.PDFExcel), action(office.PDFPNG)}})
				}
			}
		}
		if len(section) == 0 {
			continue
		}
		if len(entries) > 0 && entries[len(entries)-1].label != "" {
			entries = append(entries, menuEntry{})
		}
		entries = append(entries, section...)
	}
	if paths == nil {
		entries = append(entries, menuEntry{}, menuEntry{id: officeAnimation, label: t.animation, checked: !a.preferences.Office.NoStory}, a.speedMenu())
	}
	return entries
}

func (a *application) officeCommand(id uintptr, paths []string) {
	switch id {
	case officeSlow, officeNormal, officeFast:
		a.preferences.Office.VehicleSpeed = [...]float64{.5, 1, 2}[id-officeSlow]
		a.save()
	case officeAI:
		a.serviceDialog()
	case officeAnimation:
		a.preferences.Office.NoStory = !a.preferences.Office.NoStory
		a.save()
	case officeCancel:
		if j := a.job; j != nil && !j.done {
			j.cancel()
			j.story = false
			j.status = "正在取消…"
		}
	case officeSkip:
		if j := a.job; j != nil {
			j.skip()
		}
	case officeResult:
		a.openResult()
	default:
		if id >= officeFirst && id < officeFirst+uintptr(office.Count) {
			a.startTask(office.Action(id-officeFirst), paths)
		}
	}
}

// OPENFILENAMEW. With OFN_EXPLORER a multi-selection is a directory followed
// by NUL-separated base names. Spaces in filenames need no special handling.
type openFileName struct {
	size                           uint32
	owner, instance                uintptr
	filter, custom                 *uint16
	maxCustom, index               uint32
	file                           *uint16
	maxFile                        uint32
	titleFile                      *uint16
	maxTitle                       uint32
	initial, title                 *uint16
	flags                          uint32
	offset, ext                    uint16
	defExt                         *uint16
	data, hook, template, reserved uintptr
	dwReserved, flagsEx            uint32
}

func (a *application) pick(owner uintptr, op office.Action) ([]string, error) {
	label := officeLabels[a.preferences.Language].actions[op]
	filter := utf16.Encode([]rune(label + " (" + op.Filter() + ")\x00" + op.Filter() + "\x00\x00"))
	buf := make([]uint16, 65536)
	options := openFileName{size: uint32(unsafe.Sizeof(openFileName{})), owner: owner, filter: &filter[0], index: 1, file: &buf[0], maxFile: uint32(len(buf)), title: wide(label),
		flags: 0x80000 | 0x1000 | 0x800 | 0x8 | 0x4 | 0x02000000 | 0x00100000}
	if op.Multiple() {
		options.flags |= 0x200
	}
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&options)))
	if ok == 0 {
		code, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if code == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("文件选择失败 0x%x", code)
	}
	selection, _, _ := strings.Cut(string(utf16.Decode(buf)), "\x00\x00")
	parts := strings.Split(selection, "\x00")
	if len(parts) == 1 {
		return parts, nil
	}
	for i := 1; i < len(parts); i++ {
		parts[i] = filepath.Join(parts[0], parts[i])
	}
	return parts[1:], nil
}

func droppedPaths(h uintptr) []string {
	query := shell32.NewProc("DragQueryFileW")
	n, _, _ := query.Call(h, 0xffffffff, 0, 0)
	defer shell32.NewProc("DragFinish").Call(h)
	if n == 0 {
		return nil
	}
	var paths []string
	for i := uintptr(0); i < n; i++ {
		size, _, _ := query.Call(h, i, 0, 0)
		b := make([]uint16, size+1)
		query.Call(h, i, uintptr(unsafe.Pointer(&b[0])), size+1)
		paths = append(paths, windows.UTF16ToString(b))
	}
	return paths
}
func (a *application) drop(h uintptr) {
	paths := droppedPaths(h)
	if len(paths) == 0 || a.menuOpen || currentForm != nil {
		return
	}
	if a.job != nil && !a.job.done {
		a.notice("请等待当前任务完成或先取消。")
		return
	}
	a.holding = true
	a.paint(time.Now())
	a.showMenu(cursorPosition(), a.officeItems(paths), paths)
	a.holding = false
}
func (a *application) notice(s string) {
	f := newForm(officeLabels[a.preferences.Language].title, 258, 74)
	f.label(gutter, 11, 234, 27, s)
	f.button(1, 174, 43, buttonW, "关闭")
	f.show(a)
}
func (a *application) confirm(title, s string) bool {
	f := newForm(title, panelWidth, 136)
	f.primary = 15
	f.edit(10, gutter, 12, innerWidth, 83, crlf(s), 0x200844)
	f.button(2, 294, 105, buttonW, a.text().cancel)
	f.button(15, 216, 105, buttonW, "允许发送")
	f.command = func(id, event uintptr) bool {
		if id == 15 {
			endDialog.Call(f.hwnd, 1)
		}
		return true
	}
	return f.show(a)
}
func (a *application) startTask(op office.Action, paths []string) {
	if a.job != nil && !a.job.done {
		return
	}
	if op.NeedsAI() && !a.preferences.Office.configured() {
		a.notice("请先配置 AI 服务。")
		return
	}
	ownPicker := op == office.Merge || op == office.Delete
	if paths == nil && !ownPicker {
		var e error
		paths, e = a.pick(a.window, op)
		if e != nil {
			a.alert(e.Error())
			return
		}
	}
	if len(paths) == 0 && !ownPicker {
		return
	}
	if !ownPicker && !op.Accepts(paths) {
		a.alert("请选择符合要求的文件。合并 PDF 至少需要两份文件。")
		return
	}
	cfg := a.preferences.Office
	task := office.Task{Files: paths, Action: op, Export: office.ExportPDF}
	switch op {
	case office.Delete:
		selected, plan, ok := a.selectRecycle(paths)
		if !ok {
			return
		}
		task.Files = selected
		task.Recycle = plan.Run
	case office.ImageWordAI, office.ImageExcelAI:
		if !a.imageDialog(&task) {
			return
		}
	case office.PDFWord, office.PDFExcel, office.PDFPNG, office.PDFWordAI, office.PDFExcelAI:
		if !a.convertDialog(&task) {
			return
		}
	case office.Merge:
		if !a.mergePDF(&task) {
			return
		}
	case office.Split:
		if !a.splitPDF(&task) {
			return
		}
	}
	if op.NeedsAI() {
		service := cfg.service()
		endpoint, err := service.URL()
		if err != nil {
			a.alert(err.Error())
			return
		}
		payload := "文档正文"
		if op.ImageConversion() {
			payload = "整张图片（包含可见的签名、印章等信息，可能产生费用）"
		} else if op.AIConversion() {
			pages := strings.Join(task.Ranges, "")
			if pages == "" {
				pages = "全部页面"
			} else {
				pages = "页码 " + pages
			}
			payload = "PDF 的文字及坐标"
			if !task.TextOnly {
				payload += "和页面图片"
			}
			payload += "（" + pages + "，按页请求，可能产生费用）"
		}
		prompt := "允许将" + payload + "发送至 AI 服务？\n\n" + paths[0] + "\n\n" + endpoint + "\n" + cfg.Model
		if strings.HasPrefix(endpoint, "http://") {
			prompt += "\n\nHTTP 明文传输，请确认网络可信。"
		}
		if !a.confirm("AI · 文档授权", prompt) {
			return
		}
		key, err := protectKey(cfg.Secret, true)
		if err != nil {
			a.alert("密钥读取失败，请重新配置 AI 服务。")
			return
		}
		service.Key = string(key)
		task.AI = &service
	}
	a.runJob(op, task.Files, !cfg.NoStory, task.Run)
}

type outcome struct {
	result office.Result
	err    error
}
type officeJob struct {
	op                 office.Action
	files              []string
	started, lastFrame time.Time
	elapsed            float64
	status             string
	story, done        bool
	cancel             context.CancelFunc
	progress           chan string
	finish             chan outcome
	result             *outcome
	scene              *officeScene
	gate               chan struct{}
}

func (j *officeJob) release() {
	if j.gate != nil {
		close(j.gate)
		j.gate = nil
	}
}
func (j *officeJob) skip() { j.story = false; j.release() }

func (a *application) runJob(op office.Action, files []string, story bool, run func(context.Context, office.Progress) (office.Result, error)) {
	if a.job != nil {
		a.job.close()
	}
	a.setVisible(true)
	ctx, cancel := context.WithCancel(context.Background())
	j := &officeJob{
		op: op, files: files, started: time.Now(), status: "正在准备…", story: story,
		cancel: cancel, progress: make(chan string, 1), finish: make(chan outcome, 1),
	}
	a.job = j
	if story && op == office.Delete {
		j.gate = make(chan struct{})
		j.status = "准备移入回收站…"
	}
	gate := j.gate
	j.scene = a.newOfficeScene(ctx, op, files[0], story)
	j.lastFrame = time.Now()
	go func() {
		var out outcome
		defer func() {
			if v := recover(); v != nil {
				out.err = fmt.Errorf("文件处理失败 %v", v)
			}
			j.finish <- out
		}()
		if gate != nil {
			select {
			case <-gate:
			case <-ctx.Done():
				out.err = ctx.Err()
				return
			}
		}
		out.result, out.err = run(ctx, func(s string) {
			// A fast job may produce thousands of events between two frames.
			select {
			case <-j.progress:
			default:
			}
			j.progress <- s
		})
	}()
}
func (j *officeJob) close() {
	j.cancel()
	if j.scene != nil {
		j.scene.close()
	}
}
func (a *application) updateJob(now time.Time) {
	j := a.job
	if j == nil {
		return
	}
	if !j.done && j.story {
		j.advance(now, a.preferences.Office.speed())
	}
	elapsed := j.elapsed
	if elapsed >= storyDuration && !a.menuOpen {
		j.release()
	}
	if !j.done {
		select {
		case s := <-j.progress:
			j.status = s
		default:
		}
		if j.result == nil {
			select {
			case res := <-j.finish:
				j.result = &res
			default:
			}
		}
		if j.result != nil && (!j.story || elapsed >= storyDuration || j.result.err != nil) {
			if errors.Is(j.result.err, context.Canceled) {
				j.close()
				a.job = nil
				return
			}
			j.done = true
			j.cancel()
			if j.result.err != nil {
				j.status = "未完成 · 点击查看原因"
			} else {
				a.model.React(pet.Greeting, now)
				j.status = "已完成 · 点击查看结果"
				if j.result.result.Path != "" {
					j.status = "已完成 · 打开输出位置"
					if a.visible {
						a.reveal(j.result.result.Path)
					}
				}
				if r := j.result.result.Report; r != nil {
					j.status = fmt.Sprintf("发现 %d 处疑似问题 · 查看", len(r.Issues))
				}
			}
		}
	}
	if j.scene != nil {
		a.showScene(j, elapsed)
	}
}

func (a *application) openResult() {
	j := a.job
	if j == nil || !j.done {
		return
	}
	out := j.result
	if out.err != nil {
		a.textDialog("任务失败", officeLabels[a.preferences.Language].actions[j.op]+"  ·  "+filepath.Base(j.files[0]), out.err.Error())
		return
	}
	r := out.result
	switch {
	case r.Report != nil:
		a.review(r.Report, j.files)
	case r.Path != "":
		a.reveal(r.Path)
	case j.op == office.Summary:
		a.textDialog("文档摘要", filepath.Base(j.files[0])+" · AI 生成，请核对原文。", r.Message)
	default:
		a.notice(r.Message)
	}
}

func (a *application) reveal(path string) {
	root, err := windows.GetWindowsDirectory()
	if err != nil {
		a.alert(err.Error())
		return
	}
	cmd := exec.Command(filepath.Join(root, "explorer.exe"), "/select,", path)
	if e := cmd.Start(); e != nil {
		a.alert("请打开 " + path + "\n" + e.Error())
		return
	}
	cmd.Process.Release()
}
