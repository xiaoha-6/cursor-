<div align="center">

# 小哈 Cursor 助手

基于 [leookun/cursor-byok](https://github.com/leookun/cursor-byok) 的小哈改版，支持网页一键导入。

**必须使用我们发布的助手。** 官方 Cursor（cursor.com）不支持一键导入。

[下载安装包](https://github.com/xiaoha-6/cursor-/releases) · [上游项目](https://github.com/leookun/cursor-byok) · [English / 简要说明](./README.md)

[![Release](https://img.shields.io/github/v/release/xiaoha-6/cursor-?style=flat-square)](https://github.com/xiaoha-6/cursor-/releases)
[![License](https://img.shields.io/github/license/xiaoha-6/cursor-?style=flat-square)](./LICENSE)

</div>

## 下载

请只从下面这个 GitHub 地址下载，点击即可跳转：

**https://github.com/xiaoha-6/cursor-/releases**

- Windows：`xiaoha-cursor-版本-windows-amd64-setup.exe`
- Mac Apple 芯片：`xiaoha-cursor-版本-macos-arm64.dmg`
- Mac Intel：`xiaoha-cursor-版本-macos-intel.dmg`

## 官方 Cursor 不支持

从 cursor.com 安装的官方 Cursor 编辑器无法接收小哈控制台的网页导入。必须先安装本仓库的「小哈 Cursor 助手」，再点「导入 Cursor 助手」。

## 一键导入

1. 从上面的 GitHub 下载并打开小哈 Cursor 助手（会停在菜单栏或托盘）。
2. 到小哈控制台「API 密钥」点「导入 Cursor 助手」。
3. 浏览器会打开 `xiaohacursor://` 回调，把线路、密钥和模型写入本助手。没装的话，网站会跳转到上面的 Releases 页面。

## 项目介绍

cursor-byok 是一个开源的 Cursor 本地模型接入工具。它通过运行在本机的服务连接 Cursor 与你配置的模型 API，让模型请求使用自己的渠道处理，同时保留 Cursor Agent 的工具调用、Skills 和 MCP 等能力。

小哈改版在此基础上增加了网页回调导入，并把安装包发布到本仓库。

> [!IMPORTANT]
> 本项目免费开源（MIT），但你接入的模型 API 可能由对应服务商收费。本项目不是 Cursor 官方产品。

## 核心能力

- **网页一键导入**：通过 `xiaohacursor://v1/import` 写入模型渠道。
- **自定义模型渠道**：配置自己的 API 地址、访问密钥和模型标识。
- **多种接口协议**：支持 OpenAI、Anthropic 兼容接口及自定义端点。
- **模型管理**：添加、复制、编辑、排序和批量测试多个模型配置。
- **Agent 工作流**：支持工具调用、Skills、MCP 和多轮会话。
- **跨平台运行**：支持 macOS、Windows 和 Linux。
