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

PARAM="${NATS_REQUEST_BODY:-${1:-}}"

# 如果 PARAM 是一个存在的文件路径，就读取该文件的内容
[[ -f "${PARAM}" ]] && PARAM=$(cat "${PARAM}")

# 获取当前时间（格式可根据需要修改，例如 2026-08-27 09:59:00）
CURRENT_TIME=$(date "+%Y-%m-%d %H:%M:%S")

# 记录本次运行中用过的锁文件，退出时统一清理
declare -A _LOCKS=()

# 使用 jq 尝试解析参数，检查它是否为合法的 JSON 对象或数组
if jq -e . <<< "${PARAM}" >/dev/null 2>&1; then

    # CUR_USER should be extract from token
    CUR_USER=$(jq -r '.user // ""' <<< "${PARAM}")
    QUIZ=$(jq -r '.quiz // ""' <<< "${PARAM}")
    COUNT=$(jq -r '.count // "1000"' <<< "${PARAM}")

    require_dir DIR_USER="../users/${CUR_USER}" || {
        echo "错误: 用户目录不存在: ${DIR_USER}" >&2
        exit 1
    }

    # arg
    ensure_file QUIZ_BANK="${DIR_USER}/quiz_bank/${QUIZ}.tsv" || { echo $?; exit 1;}

    # /var/www/qdp_users must exist AND be set in Caddyfile as "root * /var/www/qdp_users"
    require_dir FETCH_ROOT="/var/www/qdp_users" || { echo $?; exit 1;}
    # will be appended to /var/www/qdp_users/
    QUIZ_OUT="${CUR_USER}/quiz_gen/${QUIZ}.tsv"
    ensure_file QUIZ_OUT_ABS="${FETCH_ROOT}/${QUIZ_OUT}" || { echo $?; exit 1;}

    PATH_REC="${DIR_USER}/answer_record/${QUIZ}"
    # make ENV (get those from /answer_record/, rather than from the request)
    ensure_file REC_CORRECT="${PATH_REC}/correct.tsv" || { echo $?; exit 1;}
    ensure_file REC_INCORRECT="${PATH_REC}/incorrect.tsv" || { echo $?; exit 1;}
    ensure_file REC_BLANK="${PATH_REC}/blank.tsv" || { echo $?; exit 1;}

    PATH_RAT="${DIR_USER}/rating"
    ensure_file RATING="${PATH_RAT}/${QUIZ}.tsv" || { echo $?; exit 1;}

    # file lock
    ensure_file LOCK_FILE="${PATH_REC}/rec.lock" || { echo $?; exit 1;} # echo "${LOCK_FILE} --- reply_quiz-fetch" >> debug.txt

    _LOCKS["${LOCK_FILE}"]=1
    {
        flock -w 5 9 || {
            echo "error: ${REC_CORRECT} cannot be locked"
            exit 1
        }

        IDS_INC_1=$(cat "${REC_INCORRECT}" 2>/dev/null | awk -F'\t' '{print $1}' | tr '\n' ' ') # incorrect objective questions must do
        IDS_INC_2=$(cat "${REC_BLANK}" 2>/dev/null | awk -F'\t' '{print $1}' | tr '\n' ' ') # blank objective questions must do
        #
        # by default, all questions are fetched.
        # we excluded all rated questions into IDS_EXC.
        # only select questions by its importance and append them into IDS_INC
        #
        IDS_INC_3=$(awk -F'\t' -v now="$(date +%s)" '
        BEGIN { th[1]=60; th[2]=21; th[3]=7; th[4]=3; th[5]=1 }
        {
            id=$1; w=$2; dt=$3; em=$4
            if (id == "" || !(w in th) || em != "SUB") next
            split(dt, d, /[- :]/)
            ts = mktime(d[1] " " d[2] " " d[3] " " d[4] " " d[5] " " d[6])
            if (ts < 0) next
            if ((now - ts) > th[w] * 86400) printf "%s ", id
        }' "${RATING}")                                                                       # rated suitable subjective questions must do

        IDS_EXC_1=$(cat "${REC_CORRECT}" 2>/dev/null | awk -F'\t' '{print $1}' | tr '\n' ' ') # correct objective could ignore
        IDS_EXC_2=$(cat "${RATING}" 2>/dev/null | awk -F'\t' '{print $1}' | tr '\n' ' ') # by default, exclude all rated questions. only focus on included rated questions

        export IDS_INC="${IDS_INC_1% } ${IDS_INC_2% } ${IDS_INC_3% }"
        export IDS_EXC="${IDS_EXC_1% } ${IDS_EXC_2% }"

        # generate quiz here
        ./QuizGen.sh "${QUIZ_BANK}" "${QUIZ_OUT_ABS}" "${COUNT}"

    } 9>"${LOCK_FILE}"

    # 如果是合法的 JSON，添加最外层字段 "time" 并输出
    # --arg 会安全地将时间变量嵌入，防止注入或转义问题
    jq --arg t "${CURRENT_TIME}" --arg p "/${QUIZ_OUT}" '. + {time: $t, path: $p}' <<< "${PARAM}"

else

    # 如果不是 JSON，作为普通字符串输出该参数加上当前时间
    echo "${PARAM} ${CURRENT_TIME} - DO NOTHING, Accept JSON with 'count', 'include', 'exclude' fields"

fi

cleanup() {
    local l
    for l in "${!_LOCKS[@]}"; do
        rm -f "$l"
    done
}

# topic: quiz-fetch
# nats reply "quiz-fetch" --command="./reply_quiz-fetch.sh" 2>/dev/null
# nats req "quiz-fetch" test --raw
