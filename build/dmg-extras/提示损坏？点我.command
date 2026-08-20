#!/bin/bash
set -euo pipefail

candidates=(
  "/Applications/Cursor助手.app"
  "$HOME/Desktop/Cursor助手.app"
  "$(cd "$(dirname "$0")" && pwd)/Cursor助手.app"
)

APP_PATH=""
for candidate in "${candidates[@]}"; do
  if [ -d "$candidate" ]; then
    APP_PATH="$candidate"
    break
  fi
done

if [ -z "$APP_PATH" ]; then
  echo "没有找到 Cursor助手.app。"
  echo "请先把应用拖到「应用程序」或桌面，然后再点这个脚本。"
  read -r -p "按回车退出..."
  exit 1
fi

echo "正在处理: $APP_PATH"
xattr -cr "$APP_PATH" 2>/dev/null || true
/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$APP_PATH" >/dev/null 2>&1 || true
open "$APP_PATH"
echo "已移除隔离属性并尝试打开。如果菜单栏还没有图标，请再双击一次应用。"
read -r -p "按回车退出..."
