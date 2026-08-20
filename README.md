# 小哈 Cursor 助手

基于开源项目 [leookun/cursor-byok](https://github.com/leookun/cursor-byok) 的小哈改版。保留原项目的 Cursor 本地模型网关能力，并加上网页一键导入：在小哈控制台点「导入 Cursor 助手」，就会通过 `xiaohacursor://` 把线路、密钥和模型写进本助手。

[下载安装包](https://github.com/xiaoha-6/cursor-/releases/latest) · [上游项目](https://github.com/leookun/cursor-byok) · [中文说明](./README-CN.md)

[![Release](https://img.shields.io/github/v/release/xiaoha-6/cursor-?style=flat-square)](https://github.com/xiaoha-6/cursor-/releases/latest)
[![License](https://img.shields.io/github/license/xiaoha-6/cursor-?style=flat-square)](./LICENSE)

## 下载

请只从本仓库的 [GitHub Releases](https://github.com/xiaoha-6/cursor-/releases/latest) 下载：

| 电脑 | 文件 | 说明 |
| --- | --- | --- |
| Windows x64 | `xiaoha-cursor-版本-windows-amd64-setup.exe` | 双击安装。安装后可在网页一键导入。 |
| Mac Apple 芯片 | `xiaoha-cursor-版本-macos-arm64.dmg` | M1 / M2 / M3 / M4 |
| Mac Intel | `xiaoha-cursor-版本-macos-intel.dmg` | 「关于本机」显示 Intel |

Mac 第一次打开如果提示损坏，请右键打开，或到系统设置里允许该应用。Windows 便携包也会一并发布：`xiaoha-cursor-版本-windows-amd64.zip`。

## 一键导入

1. 安装并打开 Cursor 助手，它会停在菜单栏或托盘。
2. 打开小哈控制台的「API 密钥」，点密钥旁边的「导入 Cursor 助手」，选好线路。
3. 浏览器会唤起助手并写入配置。打开 Cursor，选择刚导入的模型即可。

导入协议：`xiaohacursor://v1/import?name=...&endpoint=...&apiKey=...&type=openai|anthropic&model=...&tooltip=...`

未安装助手时，网站会跳转到本仓库 Releases 下载页。

## 和上游的关系

本仓库 fork 自 MIT 许可的 cursor-byok。核心本地代理、模型管理和 Agent 转发仍来自上游；小哈改版主要增加网页回调导入、安装包发布地址，以及指向本仓库的更新入口。

本项目不是 Cursor 官方产品。
