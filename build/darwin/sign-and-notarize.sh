#!/usr/bin/env bash
# Sign macOS release artifacts with Developer ID. Notarize when credentials exist.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ENTITLEMENTS="$SCRIPT_DIR/entitlements.plist"
TEAM_ID="${APPLE_TEAM_ID:-8UHQGNUA55}"

usage() {
  echo "usage: $0 sign-app <App.app>" >&2
  echo "       $0 sign-dmg <file.dmg>" >&2
  echo "       $0 notarize-dmg <file.dmg>" >&2
  exit 2
}

die() {
  echo "error: $*" >&2
  exit 1
}

resolve_target() {
  local p="$1"
  if [ -e "$p" ]; then
    if [ -d "$p" ]; then
      (cd "$p" && pwd)
    else
      echo "$(cd "$(dirname "$p")" && pwd)/$(basename "$p")"
    fi
    return
  fi
  local root
  root="$(cd "$SCRIPT_DIR/../.." && pwd)"
  if [ -e "$root/$p" ]; then
    resolve_target "$root/$p"
    return
  fi
  die "not found: $p"
}

resolve_identity() {
  if [ -n "${CODESIGN_IDENTITY:-}" ]; then
    printf '%s\n' "$CODESIGN_IDENTITY"
    return
  fi
  security find-identity -v -p codesigning | awk -F'"' '/Developer ID Application/ {print $2; exit}'
}

require_identity() {
  local identity
  identity="$(resolve_identity)"
  [ -n "$identity" ] || die "没有 Developer ID Application 证书，拒绝打未签名安装包。请安装证书或设置 CODESIGN_IDENTITY。"
  printf '%s\n' "$identity"
}

sign_app() {
  local app
  app="$(resolve_target "$1")"
  [ -d "$app" ] || die "app bundle not found: $app"
  [ -f "$ENTITLEMENTS" ] || die "missing entitlements: $ENTITLEMENTS"
  local identity
  identity="$(require_identity)"
  local binary
  binary="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$app/Contents/Info.plist")"
  echo "Signing $app with $identity (hardened runtime)"
  codesign --force --options runtime --timestamp --entitlements "$ENTITLEMENTS" --sign "$identity" "$app/Contents/MacOS/$binary"
  codesign --force --options runtime --timestamp --entitlements "$ENTITLEMENTS" --sign "$identity" "$app"
  codesign --verify --deep --strict --verbose=2 "$app"
}

sign_dmg() {
  local dmg
  dmg="$(resolve_target "$1")"
  [ -f "$dmg" ] || die "dmg not found: $dmg"
  local identity
  identity="$(require_identity)"
  echo "Signing $dmg with $identity"
  codesign --force --sign "$identity" --timestamp "$dmg"
  codesign --verify --verbose=2 "$dmg"
}

detect_notary_profile() {
  if [ -n "${NOTARY_KEYCHAIN_PROFILE:-}" ]; then
    printf '%s\n' "$NOTARY_KEYCHAIN_PROFILE"
    return 0
  fi
  local profile
  for profile in xiaoha-notary notarytool AC_PASSWORD; do
    if xcrun notarytool history --keychain-profile "$profile" >/dev/null 2>&1; then
      printf '%s\n' "$profile"
      return 0
    fi
  done
  return 1
}

submit_notary() {
  local file="$1"
  if [ -n "${APP_STORE_CONNECT_API_KEY_PATH:-}" ] && [ -n "${APP_STORE_CONNECT_API_KEY_ID:-}" ] && [ -n "${APP_STORE_CONNECT_ISSUER_ID:-}" ]; then
    xcrun notarytool submit "$file" \
      --key "$APP_STORE_CONNECT_API_KEY_PATH" \
      --key-id "$APP_STORE_CONNECT_API_KEY_ID" \
      --issuer "$APP_STORE_CONNECT_ISSUER_ID" \
      --wait
    return
  fi
  if [ -n "${APPLE_ID:-}" ] && [ -n "${APPLE_APP_SPECIFIC_PASSWORD:-}" ]; then
    xcrun notarytool submit "$file" \
      --apple-id "$APPLE_ID" \
      --password "$APPLE_APP_SPECIFIC_PASSWORD" \
      --team-id "$TEAM_ID" \
      --wait
    return
  fi
  local profile
  if profile="$(detect_notary_profile)"; then
    echo "Notarizing with keychain profile $profile"
    xcrun notarytool submit "$file" --keychain-profile "$profile" --wait
    return
  fi
  return 1
}

notarize_dmg() {
  local dmg
  dmg="$(resolve_target "$1")"
  [ -f "$dmg" ] || die "dmg not found: $dmg"
  if [ "${SKIP_NOTARIZE:-}" = "1" ]; then
    echo "SKIP_NOTARIZE=1, skipping notarization"
    return 0
  fi
  if submit_notary "$dmg"; then
    echo "Stapling notarization ticket to $dmg"
    xcrun stapler staple "$dmg"
    xcrun stapler validate "$dmg"
    spctl --assess --type install --verbose=2 "$dmg" || true
    return 0
  fi
  if [ "${REQUIRE_NOTARIZE:-}" = "1" ]; then
    die "没有 Apple 公证凭证。请先执行: xcrun notarytool store-credentials xiaoha-notary --apple-id 你的AppleID --team-id $TEAM_ID"
  fi
  echo "warning: 已用 Developer ID 签名，但本机没有公证凭证，从网上下载仍可能提示无法验证开发者。"
  echo "一次配置后，以后打包会自动公证："
  echo "  xcrun notarytool store-credentials xiaoha-notary --apple-id 你的AppleID --team-id $TEAM_ID"
}

cmd="${1:-}"
target="${2:-}"
[ -n "$cmd" ] && [ -n "$target" ] || usage

case "$cmd" in
  sign-app) sign_app "$target" ;;
  sign-dmg) sign_dmg "$target" ;;
  notarize-dmg) notarize_dmg "$target" ;;
  *) usage ;;
esac
