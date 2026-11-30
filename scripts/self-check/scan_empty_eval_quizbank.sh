#!/usr/bin/env bash
# 用法: ./report_empty_before_q.sh <目录> [报告文件]
# 不指定报告文件则输出到标准输出

DIR="${1:-}"
REPORT="${2:-}"
[[ -n "$DIR" && -d "$DIR" ]] || { echo "用法: $0 <目录> [报告文件]" >&2; exit 1; }

tmp_report=$(mktemp) || exit 1
trap 'rm -f "$tmp_report"' EXIT

files=0 # 有问题的文件数
records=0 # 有问题的 GUID（行）数

while IFS= read -r -d '' f; do
    # 输出: 行号<TAB>GUID，每个命中的行一条
    hits=$(awk -F'\t' '
    function isguid(s,   t) {
        if (length(s) != 36) return 0
        if (substr(s,9,1) != "-" || substr(s,14,1) != "-" ||
            substr(s,19,1) != "-" || substr(s,24,1) != "-") return 0
        t = s; gsub(/-/, "", t)
        return (length(t) == 32 && t ~ /^[0-9a-f]+$/)
    }
    {
        sub(/\r$/, "")
        if (!isguid(tolower($1))) next
        # Q: 的前一个字段至少是第 2 字段，所以从 i = 3 开始
        for (i = 3; i <= NF; i++) {
            if ($i == "Q:" && $(i-1) == "") {
                print NR "\t" $1
                break                      # 同一行只记录一次
            }
        }
    }' "$f")

    if [[ -n "$hits" ]]; then
        n=$(grep -c '' <<< "$hits")
        ((files++))
        ((records += n))
        {
            echo "文件: $f"
            while IFS=$'\t' read -r lineno guid; do
                echo "  第 $lineno 行  $guid"
            done <<< "$hits"
            echo
        } >> "$tmp_report"
    fi
done < <(find "$DIR" -type f -iname '*.tsv' -print0)

# 生成最终报告
{
    echo "===== 检查报告 ====="
    echo "目录: $DIR"
    echo "时间: $(date '+%Y-%m-%d %H:%M:%S')"
    echo "条件: 第一字段为 GUID，且存在 Q: 字段，其前一个字段为空"
    echo "结果: $files 个文件，共 $records 条记录"
    echo "===================="
    echo
    if (( files > 0 )); then
        cat "$tmp_report"
    else
        echo "未发现符合条件的记录。"
    fi
} > "${REPORT:-/dev/stdout}"
