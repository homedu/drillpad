#!/usr/bin/env bash

set -euo pipefail

##########################################################

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
pushd ${SCRIPT_DIR} > /dev/null
on_exit() {
    popd > /dev/null
}
trap on_exit EXIT

source "./utils/path_assign.sh"
source "./utils/trap_ex.sh"
source "./utils/trim.sh"

##########################################################

# 获取当前时间（格式可根据需要修改，例如 2026-08-27 09:59:00）
CURRENT_TIME=$(date "+%Y-%m-%d %H:%M:%S")

# 请求内容在 stdin 中也可以通过环境变量拿到
PARAM="${NATS_REQUEST_BODY:-${1:-}}"

# 如果 PARAM 是一个存在的文件路径，就读取该文件的内容
[[ -f "${PARAM}" ]] && PARAM=$(cat "${PARAM}")

# 使用 jq 尝试解析参数，检查它是否为合法的 JSON 对象或数组
if jq -e . <<< "${PARAM}" >/dev/null 2>&1; then

    # CUR_USER should be extract from token
    CUR_USER=$(jq -r '.user // ""' <<< "${PARAM}")
    QID=$(jq -r '.qid // ""' <<< "${PARAM}")

    require_dir DIR_USER="../users/${CUR_USER}" || {
        echo "error: user not found: ${CUR_USER}"
        exit 1
    }

    ensure_dir DIR_QB="${DIR_USER}/quiz_bank" || { echo $?; exit 1;}

    # 校验参数是否为合法 GUID 格式
    if [[ ! "$QID" =~ ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$ ]]; then
        echo "参数QID不是合法的 GUID: $QID" >&2
        exit 1
    fi

    result=""
    found=0
    while IFS= read -r -d '' f; do
        if awk -F'\t' -v target="${QID,,}" '
        function isguid(s,   t) {
            if (length(s) != 36) return 0
            if (substr(s,9,1) != "-" || substr(s,14,1) != "-" ||
                substr(s,19,1) != "-" || substr(s,24,1) != "-") return 0
            t = s; gsub(/-/, "", t)
            return (length(t) == 32 && t ~ /^[0-9a-f]+$/)
        }
        {
            sub(/\r$/, "")              # 兼容 Windows 换行
            if ($0 == "") next          # 跳过空行
            k = tolower($1)
            if (!isguid(k)) { bad = 1; exit }   # 有一行首字段不是 GUID，整个文件不合格
            if (k == target) hit = 1
        }
        END { exit (bad || !hit) ? 1 : 0 }
        ' "$f"; then
            result="${f##*/}"              # 只输出文件名，不含路径
            found=1
            break
        fi
    done < <(find "${DIR_QB}" -type f -iname '*.tsv' -print0)

    # 找到至少一个返回 0，否则返回 1，方便在脚本中判断
    # (( found )) && exit 0 || exit 1

    trim_inplace result ".tsv"

    jq -n --arg t "${CURRENT_TIME}" --argjson found "${found}" --arg quiz "${result}" '{ time: $t, found: ($found == 1), quiz: $quiz }'

else

    # 如果不是 JSON，作为普通字符串输出该参数加上当前时间
    echo "${PARAM} ${CURRENT_TIME} - DO NOTHING, Accept JSON Only"

fi
