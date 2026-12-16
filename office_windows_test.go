package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"desktop-pet/internal/office"
	"desktop-pet/internal/pet"
	"golang.org/x/sys/windows"
)

func TestOfficeDropMenu(t *testing.T) {
	a := &application{preferences: preferences{Language: defaultLanguage}}
	for _, tc := range []struct {
		paths []string
		want  []office.Action
	}{
		{[]string{"照片.JpEg"}, []office.Action{office.Compress, office.Delete, office.ImageWordAI, office.ImageExcelAI}},
		{[]string{"一.png", "二.png"}, []office.Action{office.Compress, office.Delete}},
		{[]string{"表格.XLSX"}, []office.Action{office.Print, office.Compress, office.Delete}},
		{[]string{"单份.PDF"}, []office.Action{office.Merge, office.Split, office.Compress, office.Delete, office.PDFWordAI, office.PDFExcelAI, office.PDFWord, office.PDFExcel, office.PDFPNG}},
		{[]string{"一.pdf", "二.PDF"}, []office.Action{office.Merge, office.Compress, office.Delete}},
		{[]string{"说明.md"}, []office.Action{office.Compress, office.Delete, office.Check, office.Summary}},
		{[]string{"test.zip"}, []office.Action{office.Compress, office.Extract, office.Delete}},
	} {
		var got []office.Action
		items := a.officeItems(tc.paths)
		for _, item := range items {
			items = append(items, item.children...)
		}
		for _, i := range items {
			if i.id >= officeFirst+uintptr(office.Count) {
				continue
			}
			if i.id != 0 {
				got = append(got, office.Action(i.id-officeFirst))
			}
		}
		if len(got) != len(tc.want) {
			t.Fatal(tc.paths, got)
		}
		for i, v := range got {
			if v != tc.want[i] {
				t.Fatal(tc.paths, got)
			}
		}
	}
}

func TestDroppedPaths(t *testing.T) {
	b := utf16.Encode([]rune("C:\\a b.txt\x00C:\\c 文档.pdf\x00\x00"))
	// HDROP is a DROPFILES header followed by a double-terminated list.
	k := windows.NewLazySystemDLL("kernel32.dll")
	h, _, _ := k.NewProc("GlobalAlloc").Call(0x42, uintptr(20+len(b)*2))
	if h == 0 {
		t.Fatal("GlobalAlloc")
	}
	p, _, _ := k.NewProc("GlobalLock").Call(h)
	if p == 0 {
		t.Fatal("GlobalLock")
	}
	ptr := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	buf := unsafe.Slice((*uint16)(ptr), 10+len(b))
	buf[0] = 20
	buf[8] = 1
	copy(buf[10:], b)
	k.NewProc("GlobalUnlock").Call(h)
	paths := droppedPaths(h)
	if len(paths) != 2 || paths[0] != "C:\\a b.txt" || paths[1] != "C:\\c 文档.pdf" {
		t.Fatal(paths)
	}
}
func TestOfficeCancelBeforeRecycle(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &application{model: pet.New(pet.Usagi, time.Now()), visible: true, dpi: 96, preferences: preferences{Scale: 100}}
	// Deliberately do not register an actual desktop window for this test.
	a.runJob(office.Delete, []string{filepath.Join(t.TempDir(), "placeholder")}, true, func(context.Context, office.Progress) (office.Result, error) {
		t.Error("unexpected recycle")
		return office.Result{}, nil
	})
	a.officeCommand(officeCancel, nil)
	select {
	case finished := <-a.job.finish:
		if finished.err != context.Canceled {
			t.Fatal(finished.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("job did not cancel")
	}
	a.job.close()
}
func TestLocalKey(t *testing.T) {
	b, e := protectKey([]byte("local-test"), false)
	if e != nil || string(b) == "local-test" {
		t.Fatal(e)
	}
	plain, e := protectKey(b, true)
	if e != nil || string(plain) != "local-test" {
		t.Fatal(e)
	}
}

func TestChangedFileRefusesRecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "changed.txt")
	if e := os.WriteFile(path, []byte("first"), 0600); e != nil {
		t.Fatal(e)
	}
	files := []string{path}
	plan, e := office.PrepareRecycle(files)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = plan.Run(t.Context(), files); e == nil {
		t.Fatal("unexpected recycle")
	}
	if _, e = os.Stat(path); e != nil {
		t.Fatal(e)
	}
}

func TestFileActionsByVisibleLabel(t *testing.T) {
	for lang, want := range map[language][3]string{
		"zh-CN": {"删除文件（夹）", "文件压缩", "文件解压"}, "zh-TW": {"刪除檔案（資料夾）", "檔案壓縮", "檔案解壓縮"},
		"ja": {"ファイル・フォルダーを削除", "圧縮", "展開"}, "ko": {"파일 또는 폴더 삭제", "파일 압축", "압축 풀기"}, "en": {"Delete files or folders", "Compress files", "Extract ZIP"},
	} {
		a := &application{preferences: preferences{Language: lang}}
		for _, paths := range [][]string{nil, {"file.zip"}} {
			labels := map[string]uintptr{}
			for _, item := range a.officeItems(paths) {
				labels[item.label] = item.id
			}
			for i, action := range []office.Action{office.Delete, office.Compress, office.Extract} {
				if labels[want[i]] != officeFirst+uintptr(action) {
					t.Fatalf("%s %s bound to %d", lang, want[i], labels[want[i]])
				}
			}
		}
		for _, configured := range []bool{false, true} {
			if configured {
				a.preferences.Office = officeSettings{Endpoint: "localhost:8080", Model: "test"}
			}
			ai := a.officeItems(nil)[0].children
			if len(ai) < 3 || ai[0].disabled == configured || ai[1].disabled == configured || ai[len(ai)-1].id != officeAI {
				t.Fatal(ai)
			}
		}
	}
}

func TestFolderMenu(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Pet= sample-拆分.pdf")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for lang, labels := range officeLabels {
		a := &application{preferences: preferences{Language: lang}}
		found := false
		for _, item := range a.officeItems(nil) {
			if item.id == officeFirst+uintptr(office.Delete) && item.label != "" && item.label == labels.actions[office.Delete] {
				found = true
			}
		}
		if !found {
			t.Fatal(lang, "missing combined delete action")
		}
		for _, paths := range [][]string{{dir}, {dir, "other.pdf"}} {
			menu := a.officeItems(paths)
			if len(menu) != 1 || menu[0].id != officeFirst+uintptr(office.Delete) || menu[0].label != labels.actions[office.Delete] || menu[0].label == "" {
				t.Fatal(lang, menu)
			}
		}
	}
}

func TestOutfitPreviewDoesNotCommit(t *testing.T) {
	now := time.Now()
	for _, character := range pet.DesktopCharacters() {
		saved := pet.Outfit{Headwear: "beret", Eyewear: "sunglasses", Facewear: "medical-mask"}
		a := &application{model: pet.New(character, now), preferences: preferences{Language: defaultLanguage, Outfits: map[pet.Character]pet.Outfit{character: saved}}}
		a.model.SetOutfit(saved)
		items, err := pet.Accessories(character)
		if err != nil {
			t.Fatal(err)
		}
		for i, item := range items {
			a.highlightAccessory(menuAccessoryFirst+uintptr(i), now)
			pose := a.model.Frame(now)
			a.previewOutfit(&pose, now)
			expected := saved
			switch item.Slot {
			case pet.Headwear:
				expected.Headwear = item.ID
			case pet.Eyewear:
				expected.Eyewear = item.ID
			case pet.Facewear:
				expected.Facewear = item.ID
			}
			if pose.Outfit != expected {
				t.Fatal(character, item.ID, pose.Outfit)
			}
			a.highlightAccessory(0, now)
			if a.previewSlot != "" || a.preferences.Outfits[character] != saved || a.model.Frame(now).Outfit != saved {
				t.Fatal("hover committed", character, item.ID)
			}
		}
		a.highlightAccessory(menuEyewearNone, now)
		pose := a.model.Frame(now)
		a.previewOutfit(&pose, now)
		if pose.Outfit.Eyewear != pet.NoAccessory || pose.Outfit.Headwear != saved.Headwear {
			t.Fatal("preview cleared wrong slot")
		}
	}
}

func TestVehicleSpeed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs.json")
	a := &application{settingsPath: path, preferences: preferences{Language: defaultLanguage, Office: officeSettings{VehicleSpeed: 7}}}
	if a.preferences.Office.speed() != 1 {
		t.Fatal("invalid speed")
	}
	for _, item := range a.speedMenu().children {
		a.officeCommand(item.id, nil)
		speed := map[string]float64{"0.5×": .5, "1×": 1, "2×": 2}[item.label]
		if cfg := readPreferences(path).Office; cfg.speed() != speed {
			t.Fatal("speed not persisted", cfg)
		}
		for _, other := range a.speedMenu().children {
			if other.checked != (other.id == item.id) {
				t.Fatal("wrong checkmark")
			}
		}
		start := time.Now()
		job := &officeJob{started: start, lastFrame: start}
		for i := 1; i <= 150; i++ {
			job.advance(start.Add(time.Duration(i)*10*time.Millisecond), speed)
		}
		if diff := job.elapsed - speed; diff > 1e-7 || diff < -1e-7 {
			t.Fatal("speed", speed, "elapsed", job.elapsed)
		}
		old := job.elapsed
		job.advance(job.lastFrame.Add(20*time.Millisecond), 1)
		if job.elapsed <= old || job.elapsed > old+.02 {
			t.Fatal("jump on change")
		}
	}
}

func TestPDFDisplayNames(t *testing.T) {
	for _, name := range []string{"short.pdf", "会议记录📘.pdf"} {
		if compactName(name, 44) != name {
			t.Fatal(name)
		}
	}
	long := strings.Repeat("项目文件", 20) + "_014.pdf"
	got := compactName(long, 44)
	if !strings.HasSuffix(got, "_014.pdf") || len([]rune(got)) != 44 || !strings.Contains(got, "…") {
		t.Fatal(got)
	}
	if pageLabel("1-3,5") != "第 1–3、5 页" {
		t.Fatal("page label")
	}
}

func TestMainMenuOfficeFirst(t *testing.T) {
	for lang, labels := range officeLabels {
		a := &application{model: pet.New(pet.DesktopCharacters()[0], time.Now()), preferences: preferences{Language: lang, Scale: 1}}
		entries := a.menuEntries()
		if len(entries) < 3 || entries[0].label != labels.title || entries[1].label != "" || entries[1].id != 0 || entries[2].label == "" {
			t.Fatal(lang, entries)
		}
		var deletes, converts int
		for _, entry := range entries[0].children {
			if entry.id == officeFirst+uintptr(office.Delete) {
				deletes++
			}
			if entry.label == labels.convert {
				converts++
				if len(entry.children) != 3 {
					t.Fatal(lang, entry)
				}
				for i, op := range []office.Action{office.PDFWord, office.PDFExcel, office.PDFPNG} {
					it := entry.children[i]
					if it.label == "" || it.label != labels.actions[op] || it.id != officeFirst+uintptr(op) {
						t.Fatal(lang, it)
					}
				}
			}
		}
		if deletes != 1 || converts != 1 {
			t.Fatal(lang, deletes, converts)
		}
	}
}

func TestRecycleSelection(t *testing.T) {
	files, err := recycleSelection([]string{`C:\work\one.txt`}, []string{`C:\Work\ONE.txt`, `C:\work\folder`})
	if err != nil || len(files) != 2 {
		t.Fatal(err, files)
	}
	for _, order := range [][]string{{`C:\WORK`, `C:\work\dir\one.txt`}, {`C:\work\one.txt`, `C:\work`}} {
		if _, e := recycleSelection(nil, order); e == nil {
			t.Fatal(order)
		}
	}
}

func TestOfficeAIAndMinimize(t *testing.T) {
	f := newForm("功能", panelWidth, 120)
	if f.data[1]&2 == 0 || f.data[3]&4 == 0 {
		t.Fatal("dialog needs minimize and taskbar styles")
	}
	for lang, labels := range officeLabels {
		for _, configured := range []bool{true, false} {
			a := &application{preferences: preferences{Language: lang}}
			if configured {
				a.preferences.Office = officeSettings{Endpoint: "localhost:8000/custom?api-version=1", ExactURL: true, Model: "local"}
			}
			for _, paths := range [][]string{nil, {"demo.pdf"}, {"图片.png"}} {
				menu := a.officeItems(paths)[0]
				if menu.label != labels.ai {
					t.Fatal(menu)
				}
				for _, op := range []office.Action{office.PDFWordAI, office.PDFExcelAI, office.ImageWordAI, office.ImageExcelAI} {
					if paths != nil && !op.Accepts(paths) {
						continue
					}
					found := false
					for _, item := range menu.children {
						if item.id == officeFirst+uintptr(op) {
							found = true
							if item.label == "" || item.label != labels.actions[op] || item.disabled == configured {
								t.Fatal(lang, op, item)
							}
						}
					}
					if !found {
						t.Fatal(lang, op)
					}
				}
			}
		}
	}
}

func TestOfficeTeamAssignments(t *testing.T) {
	for action, want := range map[office.Action]pet.Assignment{
		office.Check: pet.Ambulance, office.Summary: pet.Detective,
		office.PDFWordAI: pet.Magic, office.ImageWordAI: pet.Magic,
		office.PDFExcelAI: pet.Vault, office.ImageExcelAI: pet.Vault,
		office.PDFWord: pet.Binder, office.PDFExcel: pet.Notebook,
		office.Merge: pet.Binder, office.Split: pet.Scissors,
	} {
		if got := assignment[action]; got != want {
			t.Errorf("action %v: got %s, want %s", action, got, want)
		}
	}
}

func TestFacewearMenuAndLegacySave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"outfits":{"usagi":{"headwear":"beret","eyewear":"sunglasses"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	saved := readPreferences(path)
	want := pet.Outfit{Headwear: "beret", Eyewear: "sunglasses", Facewear: pet.NoAccessory}
	if got := saved.Outfits[pet.Usagi]; got != want {
		t.Fatalf("legacy selection: %v", got)
	}
	a := &application{model: pet.New(pet.Usagi, time.Now()), preferences: saved, settingsPath: path, visible: true}
	for lang, labels := range translations {
		a.preferences.Language = lang
		menus := a.outfitMenu(labels)
		if len(menus) != 3 || labels.facewear == "" || menus[2].label != labels.facewear {
			t.Fatal(lang, menus)
		}
		active := want.Facewear
		for i, row := range menus[2].children {
			if row.id == 0 {
				continue
			}
			slot, id := a.menuAccessory(row.id)
			if slot != pet.Facewear || row.label == "" || row.checked != (id == active) {
				t.Fatal(lang, i, id, row)
			}
			a.selectAccessory(slot, id)
			want.Facewear = id
			if got := readPreferences(path).Outfits[pet.Usagi]; got != want {
				t.Fatalf("%s: saved %v, want %v", lang, got, want)
			}
		}
	}
}
