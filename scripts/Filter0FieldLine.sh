#!/usr/bin/env bash
# 用法: ./Filter0FieldLine.sh <file.tsv> <字段索引(从1开始)> [keep_header]
# 功能: 若指定字段的值为 0，则删除该行；处理结果写回原文件。
#       第三个参数填 keep_header 时，第一行(表头)原样保留。

set -euo pipefail

if [[ $# -lt 2 || $# -gt 3 ]]; then
    echo "用法: $0 <file.tsv> <字段索引(从1开始)> [keep_header]" >&2
    exit 1
fi

file="$1"
idx="$2"
keep_header="${3:-}"

if [[ ! -f "$file" ]]; then
    echo "错误: 文件不存在: $file" >&2
    exit 1
fi

if ! [[ "$idx" =~ ^[1-9][0-9]*$ ]]; then
    echo "错误: 字段索引必须是正整数(从1开始): $idx" >&2
    exit 1
fi

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

awk -F'\t' -v OFS='\t' -v idx="$idx" -v hdr="$keep_header" '
    NR == 1 && hdr == "keep_header" { print; next }
    # 字段值为 0（兼容 0、00、0.0 等写法）则跳过该行
    $idx ~ /^[[:space:]]*0+(\.0+)?[[:space:]]*$/ { next }
    { print }
' "$file" > "$tmp"

# 用 cat 写回，保留原文件的权限和属性
cat "$tmp" > "$file"
