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

##########################################################

PARAM="${NATS_REQUEST_BODY:-${1:-}}"

# 如果 PARAM 是一个存在的文件路径，就读取该文件的内容
[[ -f "${PARAM}" ]] && PARAM=$(cat "${PARAM}")

# 获取当前时间（格式可根据需要修改，例如 2026-08-27 09:59:00）
CURRENT_TIME=$(date "+%Y-%m-%d %H:%M:%S")

# 使用 jq 尝试解析参数，检查它是否为合法的 JSON 对象或数组
if jq -e . <<< "${PARAM}" >/dev/null 2>&1; then

    # CUR_USER should be extract from token
    CUR_USER=$(jq -r '.user // ""' <<< "${PARAM}")
    QUIZ=$(jq -r '.quiz // ""' <<< "${PARAM}")

    [[ -z "${CUR_USER}" || -z "${QUIZ}" ]] && {
        jq -n '{question_count: 0, correct_count: 0, incorrect_count: 0}'
        exit 0
    }

    require_dir DIR_USER="../users/${CUR_USER}" || {
        echo "错误: 用户目录不存在: ${DIR_USER}" >&2
        exit 1
    }

    quiz_stat() {
        local quiz="$1"
        local quiz_file="${DIR_USER}/quiz_bank/${quiz}.tsv"
        local rec_correct="${DIR_USER}/answer_record/${quiz}/correct.tsv"
        local rec_incorrect="${DIR_USER}/answer_record/${quiz}/incorrect.tsv"

        # 只读统计：文件不存在时按 0 处理，不创建任何文件
        local nQ=0 nC=0 nI=0
        [[ -f "$quiz_file" ]] && nQ=$(awk 'END {print NR}' "$quiz_file")
        [[ -f "$rec_correct" ]] && nC=$(awk 'END {print NR}' "$rec_correct")
        [[ -f "$rec_incorrect" ]] && nI=$(awk 'END {print NR}' "$rec_incorrect")

        jq -n --arg QUIZ "$quiz" --argjson nQ "$nQ" --argjson nC "$nC" --argjson nI "$nI" \
            '{($QUIZ): {question_count: $nQ, correct_count: $nC, incorrect_count: $nI}}'
    }

    if [[ "$QUIZ" = "ALL" ]]; then
        # 返回值是 JSON 数组，用 jq 逐个取出(-r 去掉引号)
        while IFS= read -r q; do
            [[ -n "$q" ]] && quiz_stat "$q"
        done < <(./QuizList.sh "$CUR_USER" | jq -r '.[]') | jq -s 'add // {}'
    else
        quiz_stat "$QUIZ"
    fi

else

    # 如果不是 JSON，作为普通字符串输出该参数加上当前时间
    echo "${PARAM} ${CURRENT_TIME} - DO NOTHING, Accept JSON with 'user', 'quiz' fields"

fi

# topic: qa-count
# nats reply "qa-count" --command="./reply_qa-count.sh"
# nats req "qa-count" -s nats://192.168.1.159:4222 ./example-args/reply_qa-count.json --raw 2>/dev/null
