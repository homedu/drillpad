#!/usr/bin/env bash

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

# 如果 PARAM 是一个存在的文件路径,就读取该文件的内容
[[ -f "${PARAM}" ]] && PARAM=$(cat "${PARAM}")

CURRENT_TIME=$(date "+%Y-%m-%d %H:%M:%S")

if jq -e . <<< "${PARAM}" >/dev/null 2>&1; then

    # CUR_USER should be extract from token
    CUR_USER=$(jq -r '.user // ""' <<< "${PARAM}")
    QUIZ=$(jq -r '.quiz // ""' <<< "${PARAM}")

    [[ -z "${QUIZ}"  ]] && {
        jq -n --arg s "success" --argjson values '[]' --arg info "" '{ status: $s, skills: $values, info: $info }'
        exit 0
    }

    ensure_file QUIZ_FILE="../users/${CUR_USER}/quiz_bank/${QUIZ}.tsv"

    INFO=""
    VALUES=()

    # 取每行第一个 "S:" 字段之后直到行尾的所有字段，每个字段都是原子值（全局去重，保持首次出现顺序）
    mapfile -t VALUES < <(
    awk -F '\t' '
        { sub(/\r$/, "") }
        {
            for (i = 1; i <= NF; i++) {
                if ($i ~ /^S:$/) {
                    for (j = i + 1; j <= NF; j++) {      # 从 S: 后一个字段一直到行尾
                        v = $j
                        gsub(/^[ \t]+|[ \t]+$/, "", v)   # 去掉首尾空白
                        if (v != "" && !(v in seen)) {
                            seen[v] = 1
                            print v
                        }
                    }
                    break                                # 每行只处理第一个 S:
                }
            }
        }
    ' "${QUIZ_FILE}"
    )

    if [[ ${#VALUES[@]} -eq 0 ]]; then
        INFO="No data in quiz '${QUIZ}' for user '${CUR_USER}'"
    else
        INFO="${#VALUES[@]} distinct value(s) in column 'SKILLS'"
    fi

    # 数组 -> JSON 数组
    # if [[ ${#VALUES[@]} -gt 0 ]]; then
    #     VALUES_JSON=$(printf '%s\n' "${VALUES[@]}" | jq -R . | jq -s .)
    # else
    #     VALUES_JSON='[]'
    # fi

    # 数组 -> JSON 数组
    VALUES_JSON=$(jq -n --args '$ARGS.positional' "${VALUES[@]}")

    jq -n --argjson values "${VALUES_JSON}" --arg info "${INFO}" \
        '{status: "success", skills: $values, info: $info}'

else

    echo "${PARAM} ${CURRENT_TIME} - DO NOTHING, Accept JSON with 'user', 'quiz' fields"

fi
