#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
if [ "$#" -lt 1 ]; then
  echo "usage: ./install.sh /path/to/project [--dry-run] [--force] [--no-migrate-legacy]" >&2
  exit 2
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "ERROR: Python 3.10+ is required." >&2
  exit 127
fi
if ! python3 -c 'import sys; raise SystemExit(0 if sys.version_info >= (3, 10) else 1)' >/dev/null 2>&1; then
  echo "ERROR: Python 3.10+ is required." >&2
  exit 2
fi
export PYTHONDONTWRITEBYTECODE=1
exec python3 "$ROOT/installer.py" install "$@"
