#!/bin/sh
# Redraws the dark and tinted app icons (iOS 18+ home screens) with headless Chrome: the GN letters of
# web/static/favicon.svg without their background, which the system draws itself. It takes them from the
# Android icon's foreground layer (mobile/android/icon/foreground.svg), cut to the favicon's 512 square.
# The default icon, AppIcon.png, is favicon.svg itself at 1024.
set -eu
cd "$(dirname "$0")"
chrome="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
out=../App/App/Assets.xcassets/AppIcon.appiconset
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
sed 's/viewBox="-176 -176 864 864" width="864" height="864"/viewBox="0 0 512 512" width="512" height="512"/' \
	../../android/icon/foreground.svg > "$tmp/letters.svg"
render() { # name, CSS filter
	printf '<!doctype html><style>html,body{margin:0;background:transparent;overflow:hidden}img{display:block;width:1024px;height:1024px;filter:%s}</style><img src="%s">' \
		"$2" "file://$tmp/letters.svg" > "$tmp/page.html"
	"$chrome" --headless=new --disable-gpu --hide-scrollbars --user-data-dir="$tmp/profile" --force-device-scale-factor=1 \
		--default-background-color=00000000 --window-size=1024,1024 \
		--screenshot="$PWD/$out/$1" "file://$tmp/page.html" >/dev/null 2>&1
}
render AppIcon-dark.png none
# Tinted: the system colors it by brightness, so the letters go light gray.
render AppIcon-tinted.png 'grayscale(1) brightness(1.8)'
echo "icons written to $out/"
