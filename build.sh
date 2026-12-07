#!/bin/sh
# Byg PLC Værktøjer.exe (Windows, 64-bit) – kan køres på Linux/macOS/Windows (Git Bash) med Go 1.22+.
# Brug: ./build.sh [udfil.exe]
set -e
cd "$(dirname "$0")/app"
OUT="${1:-../PLC-Vaerktoejer.exe}"
cp ../src/shell.html ../src/fd.html ../src/ss.html ../src/skin.css ../src/split.js ../src/info.js .
# Ikoner + manifest (DPI) -> .syso (kræver llvm-rc/llvm-cvtres; springes over, hvis filen allerede findes)
if [ ! -f rsrc_windows_amd64.syso ] && command -v llvm-rc >/dev/null; then
  llvm-rc -no-preprocess -fo app.res app.rc && llvm-cvtres /machine:x64 /out:rsrc_windows_amd64.syso app.res && rm -f app.res
fi
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o "$OUT" .
echo "Bygget: $OUT"
