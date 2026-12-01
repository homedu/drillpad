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

# 如果 PARAM 是一个存在的文件路径,就读取该文件的内容
[[ -f "${PARAM}" ]] && PARAM=$(cat "${PARAM}")

CURRENT_TIME=$(date "+%Y-%m-%d %H:%M:%S")

if jq -e . <<< "${PARAM}" >/dev/null 2>&1; then

    # CUR_USER should be extract from token
    CUR_USER=$(jq -r '.user // ""' <<< "${PARAM}")
    QUIZ=$(jq -r '.quiz // ""' <<< "${PARAM}")

    [[ -z "${QUIZ}" ]] && { jq -n '[]'; exit 0; }

    ensure_dir DIR_GROUP_REF="../users/${CUR_USER}/quiz_bank/${QUIZ}/group_ref/"

    GROUP_REF_LIST=$(find "${DIR_GROUP_REF}" -type f -iname "*.html" -printf "%p\n" | LC_ALL=C sort 2>/dev/null) # %p: path; %f: filename

    # trim path head to be relative to ***/group_ref/
    result=""
    while IFS= read -r line; do
        result+="${line#"${DIR_GROUP_REF}"}"$'\n'
    done <<< "${GROUP_REF_LIST}"
    GROUP_REF_LIST="${result}"
    #

    [[ -n "${GROUP_REF_LIST}" ]] || { jq -n '[]'; exit 0; }
    awk -F. '{print $1}' <<< "${GROUP_REF_LIST}" | jq -R -s 'split("\n") | map(select(length>0))'

else

    echo "${PARAM} ${CURRENT_TIME} - DO NOTHING, Accept JSON with 'user' and 'quiz' fields"

fi

# topic: quiz-list
# nats reply "quiz-list" --command="./reply_quiz-list.sh" 2>/dev/null
# nats req "quiz-list" user --raw
