//go:build windows

package deeplink

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func RegisterCurrentExecutable(exePath string) error {
	exePath = strings.TrimSpace(exePath)
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return err
		}
	}
	exePath, err := filepath.Abs(exePath)
	if err != nil {
		return err
	}

	rootPath := `Software\Classes\` + Scheme
	root, _, err := registry.CreateKey(registry.CURRENT_USER, rootPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.SetStringValue("", "URL:小哈 Cursor 助手导入"); err != nil {
		return err
	}
	if err := root.SetStringValue("URL Protocol", ""); err != nil {
		return err
	}

	icon, _, err := registry.CreateKey(registry.CURRENT_USER, rootPath+`\DefaultIcon`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer icon.Close()
	if err := icon.SetStringValue("", exePath+",0"); err != nil {
		return err
	}

	command, _, err := registry.CreateKey(registry.CURRENT_USER, rootPath+`\shell\open\command`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer command.Close()
	return command.SetStringValue("", fmt.Sprintf(`"%s" "%%1"`, exePath))
}
