#!/bin/bash

set -e
set -o pipefail

readonly max_lines="${1:-400}"

status=0
while IFS= read -r file; do
    lines=$(wc -l < "$file" | tr -d ' ')
    if (( lines > max_lines )); then
        echo "${file}: ${lines} lines (exceeds limit of ${max_lines})" >&2
        status=1
    fi
done < <(find . -name '*.go' ! -name '*_generated.go' -not -path './.git/*' | sort)

exit "$status"
