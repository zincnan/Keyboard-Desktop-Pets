package office

import (
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// User paths are passed as data, never interpolated into PowerShell source.
// Open read-only, disable macros and avoid closing existing PowerPoint sessions.
const officeScript = `
$ErrorActionPreference = 'Stop'
$src=$env:PET_INPUT
$pdf=$env:PET_OUTPUT
$app=$doc=$null
$quit=$true
try {
 switch ([IO.Path]::GetExtension($src)) {
 '.docx' {
 $app=New-Object -ComObject Word.Application
 $app.AutomationSecurity=3
 $app.DisplayAlerts=0
 $doc=$app.Documents.Open($src,$false,$true,$false)
 $doc.ExportAsFixedFormat($pdf,17)
 }
 '.xlsx' {
 $app=New-Object -ComObject Excel.Application
 $app.AutomationSecurity=3
 $app.DisplayAlerts=$false
 $doc=$app.Workbooks.Open($src,0,$true)
 $doc.ExportAsFixedFormat(0,$pdf)
 }
 '.pptx' {
 $app=New-Object -ComObject PowerPoint.Application
 $quit=$false
 $old=$app.AutomationSecurity
 try {
 $app.AutomationSecurity=3
 $doc=$app.Presentations.Open($src,-1,-1,0)
 } finally {$app.AutomationSecurity=$old}
 $doc.SaveAs($pdf,32)
 }
 }
} finally {
 if ($null -ne $doc) { $doc.Close() }
 if ($null -ne $app -and $quit) {$app.Quit()}
}`

func PowerShell(ctx context.Context, script string, env ...string) ([]byte, error) {
	system, e := windows.GetSystemDirectory()
	if e != nil {
		return nil, e
	}
	cmd := exec.CommandContext(ctx, filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), env...)
	return cmd.Output()
}

func ExportPDF(ctx context.Context, path, dst string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	timeout, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()
	// Let Office close its COM objects even if the user cancels the export.
	_, e := PowerShell(timeout, officeScript, "PET_INPUT="+path, "PET_OUTPUT="+dst)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if timeout.Err() != nil {
		return timeout.Err()
	}
	if info, err := os.Stat(dst); e != nil || err != nil || info.Size() == 0 {
		return fmt.Errorf("PDF 导出失败，请确认已安装对应的 Microsoft Office 桌面应用，且 %s 文件可以正常打开。", strings.ToUpper(filepath.Ext(path)))
	}
	return nil
}
