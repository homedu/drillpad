#!/usr/bin/env bash
# 用法: ./quiz_conflicts.sh [--fix] [--backup] <目录> [报告文件]
#   --fix     删除冲突行（仅限 answer_record 下的 correct/incorrect/ebhs.tsv）
#   --backup  与 --fix 合用：修改前为被改文件生成 .bak 备份
# 不指定报告文件则输出到标准输出

FIX=0; BACKUP=0; args=()
for a in "$@"; do
    case "$a" in
        --fix) FIX=1 ;;
        --backup) BACKUP=1 ;;
        -*) echo "未知参数: $a" >&2; exit 1 ;;
        *) args+=("$a") ;;
    esac
done
DIR="${args[0]:-}"
REPORT="${args[1]:-}"
[[ -n "$DIR" && -d "$DIR" ]] || { echo "用法: $0 [--fix] [--backup] <目录> [报告文件]" >&2; exit 1; }

work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' EXIT

qidx="$work/qidx"         # quiz_bank 索引: guid TAB 文件 TAB 行号
aidx="$work/aidx"         # answer_record 索引: guid TAB 文件 TAB 行号
detail="$work/detail"     # 冲突明细: answer文件 TAB 行号 TAB GUID TAB quiz位置列表
skipped="$work/skipped"   # 被跳过的 quiz_bank 及原因
dellist="$work/dellist"   # 待删除: 文件 TAB 行号 TAB GUID(小写)
fixlog="$work/fixlog"     # 实际删除记录: 行号 TAB 文件 TAB GUID
: > "$detail"; : > "$skipped"; : > "$dellist"; : > "$fixlog"

quiz_dirs=0
quiz_files=0
quiz_guids=0

while IFS= read -r -d '' qdir; do
    base="$(dirname "$qdir")"
    adir="$base/answer_record"

    if [[ ! -d "$adir" ]]; then
        printf '%s\t缺少同级 answer_record\n' "$qdir" >> "$skipped"
        continue
    fi
    ((quiz_dirs++))

    # 1) quiz_bank 索引: 首字段为 GUID，且存在 SUB 字段，其紧邻后一个字段为 Q:
    : > "$qidx"
    while IFS= read -r -d '' qf; do
        ((quiz_files++))
        awk -F'\t' -v f="$qf" '
        function isguid(s,   t) {
            if (length(s) != 36) return 0
            if (substr(s,9,1) != "-" || substr(s,14,1) != "-" ||
                substr(s,19,1) != "-" || substr(s,24,1) != "-") return 0
            t = s; gsub(/-/, "", t)
            return (length(t) == 32 && t ~ /^[0-9a-f]+$/)
        }
        {
            sub(/\r$/, ""); k = tolower($1)
            if (!isguid(k)) next
            for (i = 2; i < NF; i++) {
                if ($i == "SUB" && $(i+1) == "Q:") { print k "\t" f "\t" NR; break }
            }
        }
        ' "$qf" >> "$qidx"
    done < <(find "$qdir" -type f -iname '*.tsv' -print0)

    [[ -s "$qidx" ]] || continue
    quiz_guids=$((quiz_guids + $(cut -f1 "$qidx" | sort -u | grep -c '')))

    # 2) answer_record 下三个文件，首字段命中 quiz 索引则记为冲突
    while IFS= read -r -d '' af; do
        awk -F'\t' -v qidx="$qidx" -v af="$af" '
        BEGIN {
            while ((getline line < qidx) > 0) {
                split(line, p, "\t")
                loc = p[2] ":" p[3]
                if (p[1] in q) q[p[1]] = q[p[1]] "\034" loc
                else           q[p[1]] = loc
            }
            close(qidx)
        }
        {
            sub(/\r$/, ""); k = tolower($1)
            if (k in q) print af "\t" NR "\t" $1 "\t" q[k]
        }
        ' "$af" >> "$detail"
    done < <(find "$adir" -type f \( -iname 'correct.tsv' -o -iname 'incorrect.tsv' -o -iname 'ebhs.tsv' \) -print0)
done < <(find "$DIR" -type d -name 'quiz_bank' -print0)

# 3) 整理明细并统计
body="$work/body"; stats="$work/stats"
sort -t$'\t' -k1,1 -k2,2n "$detail" | awk -F'\t' -v stats="$stats" '
{
    if ($1 != cur) {
        if (cur != "") print ""
        print "文件: " $1
        cur = $1; nfiles++
    }
    nconf++
    ug[tolower($3)] = 1
    b = $1; sub(/.*\//, "", b); type[tolower(b)]++
    print "  第 " $2 " 行  " $3
    n = split($4, arr, "\034")
    for (i = 1; i <= n; i++) {
        if (arr[i] == "") continue
        match(arr[i], /:[0-9]+$/)
        print "      quiz_bank(SUB→Q:): " substr(arr[i], 1, RSTART - 1) "  (第 " substr(arr[i], RSTART + 1) " 行)"
    }
}
END {
    u = 0; for (g in ug) u++
    print "冲突记录: " nconf " 条（涉及 " nfiles " 个 answer_record 文件，" u " 个不同 GUID）" > stats
    for (t in type) print "  其中在 " t " 中: " type[t] " 条" > stats
}' > "$body"

# 4) 解决冲突：仅删除 answer_record 下三个文件中的冲突行
fixed_files=0
if (( FIX )) && [[ -s "$detail" ]]; then
    awk -F'\t' '{ print $1 "\t" $2 "\t" tolower($3) }' "$detail" | sort -u > "$dellist"

    while IFS= read -r f; do
        # 安全检查：只允许这三个文件名
        bn="${f##*/}"; bn="${bn,,}"
        case "$bn" in
            correct.tsv|incorrect.tsv|ebhs.tsv) ;;
            *) echo "跳过非目标文件: $f" >&2; continue ;;
        esac

        tmp=$(mktemp -p "$work") || continue
        # 只有"行号匹配 且 该行首字段 GUID 仍等于记录的 GUID"才删除
        if FIXFILE="$f" awk -F'\t' -v list="$dellist" -v logf="$fixlog" '
        BEGIN {
            f = ENVIRON["FIXFILE"]
            while ((getline line < list) > 0) {
                split(line, p, "\t")
                if (p[1] == f) del[p[2]] = p[3]
            }
            close(list)
        }
        {
            g = $1; sub(/\r$/, "", g)
            if ((NR in del) && tolower(g) == del[NR]) {
                print NR "\t" f "\t" g >> logf
                next
            }
            print
        }' "$f" > "$tmp"; then
            if ! cmp -s "$f" "$tmp"; then
                (( BACKUP )) && cp -p -- "$f" "$f.bak"
                cat "$tmp" > "$f"      # 覆盖写入，保留原文件权限和属主
                ((fixed_files++))
            fi
        else
            echo "处理失败，未修改: $f" >&2
        fi
        rm -f "$tmp"
    done < <(cut -f1 "$dellist" | sort -u)
fi
deleted_n=$(grep -c '' "$fixlog")

# 5) 生成报告
{
    echo "===== 冲突统计报告 ====="
    echo "目录: $DIR"
    echo "时间: $(date '+%Y-%m-%d %H:%M:%S')"
    if (( FIX )); then echo "模式: 修复（已删除冲突行）"; else echo "模式: 仅检查（未修改任何文件；加 --fix 才会删除）"; fi
    echo "规则: quiz_bank 下 TSV 中，首字段为 GUID 且该行有 SUB 字段、其后紧跟 Q: 字段的 GUID，"
    echo "      若出现在同级 answer_record 下任意深度的 correct.tsv / incorrect.tsv / ebhs.tsv 的首字段中，视为冲突"
    echo "扫描: $quiz_dirs 个 quiz_bank 文件夹，$quiz_files 个 quiz_bank TSV 文件，记录 $quiz_guids 个 SUB→Q: GUID"
    if [[ -s "$stats" ]]; then cat "$stats"; else echo "冲突记录: 0 条"; fi
    if (( FIX )); then
        echo "已删除: $deleted_n 行（涉及 $fixed_files 个 answer_record 文件）"
    fi
    if [[ -s "$skipped" ]]; then
        echo "已跳过的 quiz_bank 文件夹:"
        awk -F'\t' '{ print "  " $1 "（" $2 "）" }' "$skipped"
    fi
    echo "========================"
    echo
    if [[ -s "$body" ]]; then
        cat "$body"
    else
        echo "未发现冲突。"
    fi
    if (( FIX )) && [[ -s "$fixlog" ]]; then
        echo
        echo "----- 已删除的行 -----"
        sort -t$'\t' -k2,2 -k1,1n "$fixlog" | awk -F'\t' '{ print $2 "  第 " $1 " 行  " $3 }'
    fi
} > "${REPORT:-/dev/stdout}"
