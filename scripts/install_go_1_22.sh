#!/usr/bin/env bash
set -euo pipefail

ARCH=$(uname -m)
case "$ARCH" in
  x86_64) ARCH=amd64 ;; 
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 2 ;;
esac

GO_MAJOR=1.22
TMPDIR=$(mktemp -d)
cd "$TMPDIR"

# Use Python to query go.dev JSON and find the first matching file URL
URL=$(python3 - "$ARCH" "$GO_MAJOR" <<'PY'
import json,sys,urllib.request
arch = sys.argv[1]
major = sys.argv[2]
req = urllib.request.urlopen('https://go.dev/dl/?mode=json')
data = json.load(req)
for rel in data:
  ver = rel.get('version','')
  if not ver.startswith('go'+major):
    continue
  files = rel.get('files',[])
  for f in files:
    if f.get('os')=='linux' and f.get('arch')==arch and f.get('kind')=='archive':
      print(f.get('url') if f.get('url','').startswith('http') else 'https://go.dev'+f.get('url'))
      sys.exit(0)
sys.exit(1)
PY
)

if [ -z "$URL" ]; then
  echo "Failed to find Go 1.22.x archive URL on go.dev" >&2
  exit 4
fi
echo "Found URL: $URL"

if command -v curl >/dev/null 2>&1; then
  curl -fSL -o go.tgz "$URL"
else
  wget -q -O go.tgz "$URL"
fi

sudo rm -rf /usr/local/go || true
sudo tar -C /usr/local -xzf go.tgz

cd ~
rm -rf "$TMPDIR"

for rc in ~/.bashrc ~/.zshrc; do
  touch "$rc"
  if ! grep -q '/usr/local/go/bin' "$rc" 2>/dev/null; then
    printf "\nexport PATH=\$PATH:/usr/local/go/bin\n" >> "$rc"
    echo "Added /usr/local/go/bin to $rc"
  fi
done

export PATH=$PATH:/usr/local/go/bin
if command -v go >/dev/null 2>&1; then
  go version
else
  echo "go not found after install" >&2
  exit 5
fi
