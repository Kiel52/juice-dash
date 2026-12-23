package main

import (
	"encoding/base64"
	"strings"
)

func executableIcon(path string) string {
	if !executable(path) {
		return ""
	}
	code := "Add-Type -AssemblyName System.Drawing;$i=[System.Drawing.Icon]::ExtractAssociatedIcon('" + strings.ReplaceAll(path, "'", "''") + "');if($i){$b=$i.ToBitmap();$m=New-Object IO.MemoryStream;$b.Save($m,[System.Drawing.Imaging.ImageFormat]::Png);[Convert]::ToBase64String($m.ToArray());$m.Dispose();$b.Dispose();$i.Dispose()}"
	raw, e := ps(code)
	if e != nil {
		return ""
	}
	if _, e = base64.StdEncoding.DecodeString(raw); e != nil {
		return ""
	}
	return raw
}
