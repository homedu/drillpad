#!/usr/bin/env bash
# 用法: ./find_conflicts.sh [--fix] [--backup] <目录> [报告文件]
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

detail="$work/detail"     # 冲突明细: 文件 TAB 行号 TAB GUID TAB answer位置 TAB quiz位置
excluded="$work/excluded" # 满足 answer_record 条件但不满足 quiz_bank 条件的记录
skipped="$work/skipped"   # 被跳过的 rating 文件夹及原因
aidx="$work/aidx"         # answer_record 的 GUID 索引
qidx="$work/qidx"         # quiz_bank 的 GUID 索引（仅 SUB 后接 Q: 的行）
dellist="$work/dellist"   # 待删除: 文件 TAB 行号 TAB GUID(小写)
fixlog="$work/fixlog"     # 实际删除记录: 行号 TAB 文件 TAB GUID
: > "$detail"; : > "$excluded"; : > "$skipped"; : > "$dellist"; : > "$fixlog"

rating_dirs=0
rating_files=0

while IFS= read -r -d '' rdir; do
    base="$(dirname "$rdir")"
    adir="$base/answer_record"
    qdir="$base/quiz_bank"

    if [[ ! -d "$adir" ]]; then
        printf '%s\t缺少同级 answer_record\n' "$rdir" >> "$skipped"
        continue
    fi
    if [[ ! -d "$qdir" ]]; then
        printf '%s\t缺少同级 quiz_bank\n' "$rdir" >> "$skipped"
        continue
    fi
    ((rating_dirs++))

    # 1) answer_record 索引: guid TAB 文件 TAB 行号
    : > "$aidx"
    while IFS= read -r -d '' af; do
        awk -F'\t' -v f="$af" '
        function isguid(s,   t) {
            if (length(s) != 36) return 0
            if (substr(s,9,1) != "-" || substr(s,14,1) != "-" ||
                substr(s,19,1) != "-" || substr(s,24,1) != "-") return 0
            t = s; gsub(/-/, "", t)
            return (length(t) == 32 && t ~ /^[0-9a-f]+$/)
        }
        { sub(/\r$/, ""); k = tolower($1); if (isguid(k)) print k "\t" f "\t" NR }
        ' "$af" >> "$aidx"
    done < <(find "$adir" -type f \( -iname 'correct.tsv' -o -iname 'incorrect.tsv' -o -iname 'ebhs.tsv' \) -print0)

    # 2) quiz_bank 索引: 首字段为 GUID，且存在 SUB 字段，其后紧跟 Q: 字段
    : > "$qidx"
    while IFS= read -r -d '' qf; do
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

    # 3) 遍历 rating 下所有 TSV，必须同时命中两个索引
    while IFS= read -r -d '' rf; do
        ((rating_files++))
        [[ -s "$aidx" ]] || continue
        awk -F'\t' -v aidx="$aidx" -v qidx="$qidx" -v rf="$rf" -v exf="$excluded" '
        BEGIN {
            while ((getline line < aidx) > 0) {
                split(line, p, "\t")
                loc = p[2] ":" p[3]
                if (p[1] in a) a[p[1]] = a[p[1]] "\034" loc
                else           a[p[1]] = loc
            }
            close(aidx)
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
            if (!(k in a)) next
            if (k in q) print rf "\t" NR "\t" $1 "\t" a[k] "\t" q[k]
            else        print rf "\t" NR "\t" $1 >> exf
        }
        ' "$rf" >> "$detail"
    done < <(find "$rdir" -type f -iname '*.tsv' -print0)
done < <(find "$DIR" -type d -iname 'rating' -print0)

# 4) 整理明细，同时统计
body="$work/body"; stats="$work/stats"
sort -t$'\t' -k1,1 -k2,2n "$detail" | awk -F'\t' -v stats="$stats" '
function show(s, label, count_type,   n, arr, i, path, ln, b) {
    n = split(s, arr, "\034")
    for (i = 1; i <= n; i++) {
        if (arr[i] == "") continue
        match(arr[i], /:[0-9]+$/)
        path = substr(arr[i], 1, RSTART - 1)
        ln   = substr(arr[i], RSTART + 1)
        print "      " label ": " path "  (第 " ln " 行)"
        if (count_type) { b = path; sub(/.*\//, "", b); type[tolower(b)]++ }
    }
}
{
    if ($1 != cur) {
        if (cur != "") print ""
        print "文件: " $1
        cur = $1; nfiles++
    }
    nconf++
    ug[tolower($3)] = 1
    print "  第 " $2 " 行  " $3
    show($4, "answer_record", 1)
    show($5, "quiz_bank(SUB→Q:)", 0)
}
END {
    u = 0; for (g in ug) u++
    print "冲突记录: " nconf " 条（涉及 " nfiles " 个 rating 文件，" u " 个不同 GUID）" > stats
    for (t in type) print "  其中在 " t " 中命中: " type[t] " 次" > stats
}' > "$body"

excluded_n=$(grep -c '' "$excluded")

# 5) 解决冲突：仅删除 answer_record 下三个文件中的冲突行
fixed_files=0
if (( FIX )) && [[ -s "$detail" ]]; then
    # 从明细中提取待删除位置（文件 行号 GUID），去重
    awk -F'\t' '{
        n = split($4, arr, "\034")
        for (i = 1; i <= n; i++) {
            if (arr[i] == "") continue
            match(arr[i], /:[0-9]+$/)
            print substr(arr[i], 1, RSTART - 1) "\t" substr(arr[i], RSTART + 1) "\t" tolower($3)
        }
    }' "$detail" | sort -u > "$dellist"

    while IFS= read -r f; do
        # 安全检查：只允许这三个文件名
        bn="${f##*/}"; bn="${bn,,}"
        case "$bn" in
            correct.tsv|incorrect.tsv|ebhs.tsv) ;;
            *) echo "跳过非目标文件: $f" >&2; continue ;;
        esac

        tmp=$(mktemp -p "$work") || continue
        # 只有"行号匹配 且 该行首字段 GUID 仍然等于记录的 GUID"才删除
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

# 6) 生成报告
{
    echo "===== 冲突统计报告 ====="
    echo "目录: $DIR"
    echo "时间: $(date '+%Y-%m-%d %H:%M:%S')"
    if (( FIX )); then echo "模式: 修复（已删除冲突行）"; else echo "模式: 仅检查（未修改任何文件；加 --fix 才会删除）"; fi
    echo "规则: rating 下 TSV 的首字段 GUID 须同时满足:"
    echo "      (1) 出现在同级 answer_record 下任意深度的 correct.tsv / incorrect.tsv / ebhs.tsv 的首字段中"
    echo "      (2) 出现在同级 quiz_bank 下任意深度 TSV 的首字段中，且该行有 SUB 字段、其后紧跟 Q: 字段"
    echo "扫描: $rating_dirs 个 rating 文件夹，$rating_files 个 rating TSV 文件"
    if [[ -s "$stats" ]]; then cat "$stats"; else echo "冲突记录: 0 条"; fi
    echo "已排除（满足 (1) 但不满足 (2)）: $excluded_n 条"
    if (( FIX )); then
        echo "已删除: $deleted_n 行（涉及 $fixed_files 个 answer_record 文件）"
    fi
    if [[ -s "$skipped" ]]; then
        echo "已跳过的 rating 文件夹:"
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
