package office

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell            = windows.NewLazySystemDLL("shell32.dll")
	shellItem        = shell.NewProc("SHCreateItemFromParsingName")
	createCOM        = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	knownFolderItem  = shell.NewProc("SHGetKnownFolderItem")
	transferHandler  = windows.GUID{Data1: 0xd5e346a1, Data2: 0xf753, Data3: 0x4932, Data4: [8]byte{0xb4, 0x03, 0x45, 0x74, 0x80, 0x0e, 0x24, 0x98}}
	transferSourceID = windows.GUID{Data1: 0x00adb003, Data2: 0xbde9, Data3: 0x45c6, Data4: [8]byte{0x8e, 0x29, 0xd0, 0x9f, 0x93, 0x53, 0xe1, 0x08}}
	shellItemID      = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

type comObject struct{ methods *[23]uintptr }

//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	hr, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return checkHR(hr)
}
func checkHR(hr uintptr) error {
	// Windows Shell COPYENGINE_E_RECYCLE_* errors.
	switch uint32(hr) {
	case 0x80270036:
		return errors.New("Windows 要求永久删除，桌宠已停止操作")
	case 0x80270037:
		return errors.New("项目过大，超过了 Windows 回收站的容量限制")
	case 0x80270038:
		return errors.New("项目路径过长，Windows 无法回收")
	case 0x8027003a:
		return errors.New("Windows 在此位置找不到可用的回收站")
	}
	if uint32(hr)&0xffff0000 == 0x80070000 {
		return syscall.Errno(hr & 0xffff)
	}
	if int32(hr) < 0 {
		return fmt.Errorf("Windows Shell HRESULT 0x%08x", uint32(hr))
	}
	return nil
}

// RecyclePlan binds the confirmation and the worker to the same selection.
type RecyclePlan struct {
	items map[string]os.FileInfo
}

func (plan *RecyclePlan) IsFolder(path string) bool {
	return plan.items[path].IsDir()
}

func PrepareRecycle(paths []string) (*RecyclePlan, error) {
	plan := &RecyclePlan{items: make(map[string]os.FileInfo, len(paths))}
	for _, p := range paths {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p || filepath.Dir(p) == p {
			return nil, fmt.Errorf("请选择具体的文件或文件夹，不能回收磁盘或共享根目录\n%s", p)
		}
		info, e := os.Lstat(p)
		if e != nil {
			return nil, e
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("只能回收普通文件和文件夹，不能选择链接或特殊文件\n%s", p)
		}
		// Lstat can defer resolving the Windows file ID until SameFile.
		f, e := os.Open(p)
		if e != nil {
			return nil, e
		}
		snapshot, e := f.Stat()
		f.Close()
		if e != nil {
			return nil, e
		}
		if !os.SameFile(snapshot, info) {
			return nil, fmt.Errorf("所选项目已变化，请重新选择\n%s", p)
		}
		plan.items[p] = snapshot
	}
	return plan, nil
}

func (plan *RecyclePlan) Run(ctx context.Context, files []string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if e := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); e != nil {
		return e
	}
	defer windows.CoUninitialize()
	for i, p := range files {
		if e := ctx.Err(); e != nil {
			if i > 0 {
				return fmt.Errorf("已取消，前 %d 项已移入回收站", i)
			}
			return e
		}
		before := plan.items[p]
		info, e := os.Lstat(p)
		if e == nil && (before == nil || before.Mode().Type() != info.Mode().Type() ||
			!os.SameFile(before, info) || before.Size() != info.Size() ||
			!before.ModTime().Equal(info.ModTime())) {
			e = errors.New("所选项目已变化，请重新选择")
		}
		if e == nil {
			e = recycleOne(p)
		}
		if e != nil {
			return fmt.Errorf("无法移入回收站，操作已停止（已回收 %d 项）\n%s\n%w", i, p, e)
		}
	}
	return nil
}

// Use the source folder's ITransferSource::RecycleItem directly. There is
// deliberately no DeleteItem/RemoveItem operation to fall back to.
func recycleOne(p string) error {
	name, e := windows.UTF16PtrFromString(p)
	if e != nil {
		return e
	}
	var item, bin, src, recycled *comObject
	hr, _, _ := shellItem.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&shellItemID)), uintptr(unsafe.Pointer(&item)))
	if e = checkHR(hr); e != nil {
		return e
	}
	defer item.call(2)
	hr, _, _ = knownFolderItem.Call(uintptr(unsafe.Pointer(windows.FOLDERID_RecycleBinFolder)), 0, 0, uintptr(unsafe.Pointer(&shellItemID)), uintptr(unsafe.Pointer(&bin)))
	if e = checkHR(hr); e != nil {
		return fmt.Errorf("无法打开 Windows 回收站：%w", e)
	}
	defer bin.call(2)
	// IShellItem::GetParent and BindToHandler(BHID_Transfer, ITransferSource).
	var parent *comObject
	if e = item.call(4, uintptr(unsafe.Pointer(&parent))); e != nil {
		return e
	}
	defer parent.call(2)
	if e = parent.call(3, 0, uintptr(unsafe.Pointer(&transferHandler)), uintptr(unsafe.Pointer(&transferSourceID)), uintptr(unsafe.Pointer(&src))); e != nil {
		return fmt.Errorf("此位置未提供 Windows 回收服务：%w", e)
	}
	defer src.call(2)
	const recycleIfPossible = 0x80
	if e = src.call(8, uintptr(unsafe.Pointer(item)), uintptr(unsafe.Pointer(bin)), recycleIfPossible, uintptr(unsafe.Pointer(&recycled))); e != nil {
		return e
	}
	if recycled == nil {
		return errors.New("Windows 未返回已回收的项目，操作已停止")
	}
	defer recycled.call(2)
	if _, e = os.Lstat(p); !os.IsNotExist(e) {
		return errors.New("无法确认原位置的项目已移入回收站，请检查原位置和回收站")
	}
	return nil
}
