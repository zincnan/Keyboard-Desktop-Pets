package office

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// PickFolder opens the Shell's IFileOpenDialog in folder selection mode.
// The caller must still confirm the resulting path before recycling it.
func PickFolder(owner uintptr, title string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		return "", err
	}
	defer windows.CoUninitialize()
	class := windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	iid := windows.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	var dialog *comObject
	hr, _, _ := createCOM.Call(uintptr(unsafe.Pointer(&class)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))
	if err := checkHR(hr); err != nil {
		return "", err
	}
	defer dialog.call(2)
	// FOS_PICKFOLDERS | FOS_FORCEFILESYSTEM | FOS_PATHMUSTEXIST | FOS_NOCHANGEDIR | FOS_DONTADDTORECENT
	if err := dialog.call(9, 0x20|0x40|0x800|8|0x2000000); err != nil {
		return "", err
	}
	if err := dialog.call(17, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(title)))); err != nil {
		return "", err
	}
	if err := dialog.call(3, owner); err != nil {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return "", nil
		}
		return "", err
	}
	var item *comObject
	if err := dialog.call(20, uintptr(unsafe.Pointer(&item))); err != nil {
		return "", err
	}
	defer item.call(2)
	var path *uint16
	const sigdnFileSysPath = 0x80058000
	if err := item.call(5, sigdnFileSysPath, uintptr(unsafe.Pointer(&path))); err != nil {
		return "", err
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(path))
	return windows.UTF16PtrToString(path), nil
}
