package office

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecycleOnlyFixture(t *testing.T) {
	if os.Getenv("PET_RECYCLE_TEST") != "1" {
		t.Skip("opt in to recycle a temporary test file")
	}
	path := filepath.Join(t.TempDir(), "Pet-recycle-test.txt")
	if e := os.WriteFile(path, []byte("test fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	files := []string{path}
	plan, e := PrepareRecycle(files)
	if e != nil {
		t.Fatal(e)
	}
	if e = plan.Run(context.Background(), files); e != nil {
		t.Fatal(e)
	}
}

func TestWindowsNoReplace(t *testing.T) {
	dir := t.TempDir()
	s := file(t, filepath.Join(dir, "source.txt"), "a")
	d := file(t, filepath.Join(dir, "target.txt"), "b")
	if e := publish(s, d); e == nil || data(t, d) != "b" {
		t.Fatal("replaced existing destination")
	}
}

func TestRecycleFolderFixture(t *testing.T) {
	if os.Getenv("PET_RECYCLE_TEST") != "1" {
		t.Skip("opt in to recycle a temporary folder with contents")
	}
	dir := filepath.Join(t.TempDir(), "Pet-test= PDF with spaces-拆分")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	file(t, filepath.Join(dir, "page-1.pdf"), tinyPDF())
	other := file(t, filepath.Join(filepath.Dir(dir), "Pet-test-混合选择.txt"), "test fixture")
	paths := []string{other, dir}
	plan, e := PrepareRecycle(paths)
	if e != nil {
		t.Fatal(e)
	}
	if !plan.IsFolder(dir) || plan.IsFolder(other) {
		t.Fatal("not recognized as a folder")
	}
	result, e := (Task{Action: Delete, Files: paths, Recycle: plan.Run}).Run(t.Context(), nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, path := range paths {
		if _, e := os.Stat(path); !os.IsNotExist(e) {
			t.Fatal("item not recycled", path, e)
		}
	}
	t.Log(dir, result.Message)
}

func TestRecycleProtection(t *testing.T) {
	for _, root := range []string{`C:\`, `\\server\share`, `relative`} {
		if _, e := PrepareRecycle([]string{root}); e == nil {
			t.Fatal("accepted", root)
		}
	}
	for _, hr := range []uintptr{0x80270036, 0x80270037, 0x80270038, 0x8027003a} {
		if e := checkHR(hr); e == nil || strings.Contains(e.Error(), "HRESULT") {
			t.Errorf("no explanation for %x", hr)
		}
	}
}
