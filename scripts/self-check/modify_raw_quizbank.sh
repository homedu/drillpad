#!/usr/bin/env bash
# 用法: ./replace_tsv.sh <目录>

DIR="${1:-}"
[[ -n "$DIR" && -d "$DIR" ]] || { echo "用法: $0 <目录>" >&2; exit 1; }

count=0
while IFS= read -r -d '' f; do
    tmp=$(mktemp) || exit 1

    awk -F'\t' -v OFS='\t' '
    {
        # 只处理中间字段（第2个到倒数第2个），即两侧都有制表符的字段
        for (i = 2; i < NF; i++) {
            if      ($i == "MCSA") $i = "SS"
            else if ($i == "FILL") $i = "FI"
        }
        print
    }' "$f" > "$tmp"

    # 内容有变化才写回；用 cat 覆盖写入，保留原文件的权限和属主
    if ! cmp -s "$f" "$tmp"; then
        cat "$tmp" > "$f"
        echo "已处理: $f"
        ((count++))
    fi
    rm -f "$tmp"
done < <(find "$DIR" -type f -iname '*.tsv' -print0)

echo "完成，共修改(MCSA, FILL) $count 个文件"
echo "接着处理OBJ补充填写..."

count=0
while IFS= read -r -d '' f; do
    tmp=$(mktemp) || exit 1

    awk -F'\t' -v OFS='\t' '
    function isguid(s,   t) {
        if (length(s) != 36) return 0
        if (substr(s,9,1) != "-" || substr(s,14,1) != "-" ||
            substr(s,19,1) != "-" || substr(s,24,1) != "-") return 0
        t = s; gsub(/-/, "", t)
        return (length(t) == 32 && t ~ /^[0-9a-f]+$/)
    }
    {
        cr = sub(/\r$/, "")                      # 暂时去掉行尾 \r，处理完再还原

        # 第一字段为 GUID，第二字段为 MS 或 SS，才继续处理
        if (isguid(tolower($1)) && ($2 == "MS" || $2 == "SS")) {
            # Q: 字段必须在第二字段之后，且它前一个字段（i-1 >= 3）为空
            for (i = 4; i <= NF; i++) {
                if ($i == "Q:" && $(i-1) == "") $(i-1) = "OBJ"
            }
        }

        print (cr ? $0 "\r" : $0)
    }' "$f" > "$tmp"

    # 内容有变化才写回；用 cat 覆盖写入，保留原文件的权限和属主
    if ! cmp -s "$f" "$tmp"; then
        cat "$tmp" > "$f"
        echo "已处理: $f"
        ((count++))
    fi
    rm -f "$tmp"
done < <(find "$DIR" -type f -iname '*.tsv' -print0)

echo "完成，共修改（OBJ填写） $count 个文件"
