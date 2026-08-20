package bridge

import "github.com/pkg/browser"

const footerAuthorHomeURL = "https://github.com/xiaoha-6/cursor-"

var footerAuthorInfo = FooterAuthorInfo{
	ButtonText:        "GitHub xiaoha-6",
	DialogTitle:       "小哈 Cursor 助手",
	DialogContent:     "请从 GitHub 下载小哈 Cursor 助手。官方 Cursor 不支持网页一键导入。\n下载页：https://github.com/xiaoha-6/cursor-/releases",
	DialogConfirmText: "打开 GitHub",
	DialogCancelText:  "关闭",
}

// FooterAuthorInfo 定义首页底部作者入口的展示信息。
type FooterAuthorInfo struct {
	ButtonText        string `json:"buttonText"`
	DialogTitle       string `json:"dialogTitle"`
	DialogContent     string `json:"dialogContent"`
	DialogConfirmText string `json:"dialogConfirmText"`
	DialogCancelText  string `json:"dialogCancelText"`
}

// GetFooterAuthorInfo 返回首页底部作者入口的展示信息。
func (s *WindowService) GetFooterAuthorInfo() FooterAuthorInfo {
	return footerAuthorInfo
}

// OpenFooterAuthorHome 打开作者主页。
func (s *WindowService) OpenFooterAuthorHome() error {
	return browser.OpenURL(footerAuthorHomeURL)
}
