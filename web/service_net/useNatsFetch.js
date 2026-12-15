import { useState, useEffect, useCallback } from "react";
import { hasProperty } from "../utils/utils.js";
import "../utils/util_str.js";
import TOPIC from "../../config/topic.json";
import * as QDPErr from "./QDPErr.js";
import {
    getNatsConnection,
    reqNATS,
    closeNats,
    NatsConnectError,
    NatsNotConnectedError,
    NatsRequestTimeoutError,
    NatsNoRespondersError,
    NatsRequestFailedError,
    NatsResponseParseError,
} from "./natsClient.js";
import {
    fetchFile,
    FetchFileInvalidPathError,
    FetchFileTimeoutError,
    FetchFileNetworkError,
    FetchFileNotFoundError,
    FetchFileHttpError,
    FetchFileReadError,
} from "./fetchClient.js";

// /////////////////////////////////////////////////////////////////////////////

// 把两个 client 抛出的分类错误翻译成人可读的中文提示，用于 message / UI 展示
function describeError(err) {
    if (err instanceof NatsConnectError) return "无法连接 NATS 服务器";
    if (err instanceof NatsNotConnectedError) return "NATS 连接不可用，请稍后重试";
    if (err instanceof NatsRequestTimeoutError) return "请求超时";
    if (err instanceof NatsNoRespondersError) return "没有服务在处理该请求";
    if (err instanceof NatsResponseParseError) return "响应内容格式错误";
    if (err instanceof NatsRequestFailedError) return "请求失败";
    if (err instanceof FetchFileInvalidPathError) return "文件路径非法";
    if (err instanceof FetchFileTimeoutError) return "文件拉取超时";
    if (err instanceof FetchFileNetworkError) return "文件拉取网络错误";
    if (err instanceof FetchFileNotFoundError) return "文件不存在";
    if (err instanceof FetchFileHttpError) return `文件拉取失败(HTTP ${err.status})`;
    if (err instanceof FetchFileReadError) return "文件内容读取失败";
    return err?.message ?? String(err);
}

export function useNatsFetch() {
    const [status, setStatus] = useState("连接中...");
    const [loading, setLoading] = useState(true);
    const [connError, setConnError] = useState(null);

    useEffect(() => {
        let cancelled = false;

        async function initNats() {
            try {
                const nc = await getNatsConnection();
                if (cancelled) return;
                setStatus("已连接 NATS");
                setConnError(null);
                setLoading(false);

                (async () => {
                    try {
                        for await (const statusEvent of nc.status()) {
                            if (cancelled) break;
                            setStatus(`连接状态: ${statusEvent.type}`);
                            if (statusEvent.type === "disconnect" || statusEvent.type === "error") {
                                setLoading(true);
                            }
                            if (statusEvent.type === "reconnect") {
                                setLoading(false);
                                setConnError(null);
                            }
                        }
                    } catch (err) {
                        if (!cancelled) {
                            setStatus("连接监听中断");
                            setConnError(err);
                            setLoading(true);
                        }
                    }
                })();
            } catch (err) {
                if (!cancelled) {
                    setStatus("连接失败");
                    setConnError(err);
                    setLoading(false);
                }
            }
        }

        initNats();

        return () => {
            cancelled = true;
            // 注意：连接是单例，组件卸载不代表要关闭连接 —— 别的组件可能还在用。
            // 只有在确定整个应用退出 / 彻底离开该功能模块时才调用 closeNats()。
            // closeNats();
        };
    }, []);

    const check_user = useCallback(async (user) => {
        const payload = user;
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_USER_CHECK, payload, { timeout: 10000 });
            if (Array.isArray(result)) {
                return result
            }
            if (result == true || result == false) {
                return JSON.parse(result);
            }
            throw new NatsResponseParseError(
                "返回格式错误",
                JSON.stringify(result)
            );
        } catch (err) {
            throw new QDPErr.UserCheckError(
                `查询用户/列表失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const list_quiz = useCallback(async (user) => {
        const payload = user;
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUIZ_LIST, payload, { timeout: 10000 });
            if (!Array.isArray(result)) {
                throw new NatsResponseParseError(
                    "返回非数组,格式错误",
                    JSON.stringify(result)
                );
            };
            return result
        } catch (err) {
            throw new QDPErr.QuizListError(
                `获取题目列表失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const fetch_question = useCallback(async (user, quiz, qid) => {
        const payload = { user, quiz, qid };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUESTION_FETCH, payload, { timeout: 10000 });
            return result;
        } catch (err) {
            throw new QDPErr.QuestionSearchError(
                `搜索题目失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const delete_question = useCallback(async (user, quiz, qid) => {
        const payload = { user, quiz, qid };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUESTION_DELETE, payload, { timeout: 10000 });
            return result;
        } catch (err) {
            throw new QDPErr.QuestionDeleteError(
                `题目删除失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const rate_question = useCallback(async (user, quiz, qid, rating, evalMode) => {
        const payload = { user, quiz, qid, rating, evalMode };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUESTION_RATE, payload, { timeout: 10000 });
            return result;
        } catch (err) {
            throw new QDPErr.QuestionRateError(
                `题目权重标注失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const fetch_rate_question = useCallback(async (user, quiz, qid = 0) => {
        const topic = qid == 0 ? TOPIC.T_QUESTIONS_RATE_FETCH : TOPIC.T_QUESTION_RATE_FETCH;
        const payload = qid == 0 ? { user, quiz } : { user, quiz, qid };
        setLoading(true);
        try {
            const result = await reqNATS(topic, payload, { timeout: 10000 });
            return result;
        } catch (err) {
            throw new QDPErr.QuestionRateFetchError(
                `获取题目重要度失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const fetch_prevnext_qid = useCallback(async (user, quiz, qid) => {
        const payload = { user, quiz, qid };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QID_PREVNEXT, payload, { timeout: 10000 });
            return result;
        } catch (err) {
            throw new QDPErr.QuestionPrevNextError(
                `获取前置、后置题目ID失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    // quiz: "*ALL*" to fetch all quizzes' count
    // count_type: "question_count" | "obj_correct_count" | "obj_incorrect_count" | "raw"
    const count_qa = useCallback(async (user, quiz, count_type = "raw") => {
        const payload = { user, quiz };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QA_COUNT, payload, { timeout: 10000 });
            if (quiz === "*ALL*") {
                return result;
            }
            if (count_type === "raw") {
                return result?.[quiz];
            }
            if (result && !hasProperty(result[quiz], count_type)) {
                throw new NatsResponseParseError(
                    `Invalid field '${count_type}', cannot be found in response JSON`,
                    JSON.stringify(result?.[quiz])
                );
            };
            return result[quiz][count_type];
        } catch (err) {
            throw new QDPErr.QACountError(
                `获取考题记录失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const fetch_quiz = useCallback(async (user, quiz, count) => {
        const payload = {
            user,
            quiz,
            count,
        };

        let path = "";

        // 1) 通过 NATS 请求获取文件路径
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUIZ_FETCH, payload, { timeout: 10000 });
            if (result === null || !result.path) {
                // 请求成功但响应内容不符合预期，也算作一种"响应格式错误"
                throw new NatsResponseParseError(
                    "响应中缺少 path 字段",
                    JSON.stringify(result)
                );
            }
            path = result.path;
        } catch (err) {
            throw new QDPErr.QuizFetchError(
                `获取题目路径失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }

        // 2) 用拿到的 path 去 Caddy 拉取实际文件内容
        setLoading(true);
        try {
            return await fetchFile(path);
        } catch (err) {
            throw new QDPErr.QuizFetchError(
                `拉取题目文件失败: ${describeError(err)}`,
                "fetch",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const record_answer = useCallback(async (user, quiz, ids_correct, ids_incorrect, ids_blank) => {
        const payload = {
            user,
            quiz,
            correct: ids_correct,
            incorrect: ids_incorrect,
            blank: ids_blank,
        };

        // console.log("record_answer payload:", payload);

        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_ANS_REC, payload, { timeout: 10000 });
            if (result === null || !result.status) {
                // 请求成功但响应内容不符合预期，也算作一种"响应格式错误"
                throw new NatsResponseParseError(
                    "响应中缺少 status 字段",
                    JSON.stringify(result)
                );
            }
            return result;
        } catch (err) {
            throw new QDPErr.AnswerRecordError(
                `记录答题结果失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const new_quiz = useCallback(async (user, quiz) => {
        const payload = {
            user,
            quiz,
        }
        console.log("new_quiz payload:", payload);

        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUIZ_NEW, payload, { timeout: 10000 });
            if (result === null || !result.status) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 字段",
                    JSON.stringify(result)
                );
            }
            return result.status;
        } catch (err) {
            throw new QDPErr.QuizNewError(
                `新建题库失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const delete_quiz = useCallback(async (user, quiz) => {
        const payload = {
            user,
            quiz,
        }
        console.log("delete_quiz payload:", payload);

        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUIZ_DELETE, payload, { timeout: 10000 });
            if (result === null || !result.status) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 字段",
                    JSON.stringify(result)
                );
            }
            return result.status;
        } catch (err) {
            throw new QDPErr.QuizDeleteError(
                `删除题库失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const make_quiz = useCallback(async (user, quiz, qid, type, group, question, options, answers, skills, question_field_type, eval_mode) => {
        if (!qid.isValidGuid()) {
            qid = "";               // backend will make an id for empty qid
        }
        if (!Array.isArray(options)) {
            throw new QuizMakeError("选项必须是数组", "validate");
        }
        if (!Array.isArray(answers)) {
            throw new QuizMakeError("答案必须是数组", "validate");
        }

        const payload = {
            user,
            quiz,
            question_id: qid,
            question_type: type,
            group,
            question: question.toLiteral(),
            options,
            answers,
            skills,
            question_field_type,
            eval_mode
        };

        console.log("make_quiz payload:", payload);

        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_QUIZ_MAKE, payload, { timeout: 10000 });
            if (result === null || !result.status) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 字段",
                    JSON.stringify(result)
                );
            }
            return result.question_id;
        } catch (err) {
            throw new QDPErr.QuizMakeError(
                `上传题目失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const fetch_group_ref = useCallback(async (user, quiz, group, ...other_groups) => {
        const topic = other_groups.length ? TOPIC.T_GROUPS_REF_FETCH : TOPIC.T_GROUP_REF_FETCH;
        const payload = other_groups.length ? {
            user,
            quiz,
            groups: [group, ...other_groups],
        } : {
            user,
            quiz,
            group
        }
        setLoading(true);
        try {
            const result = await reqNATS(topic, payload, { timeout: 10000 });
            if (result === null || !result.status || !Object.hasOwn(result, 'content')) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 或 content 字段",
                    JSON.stringify(result)
                );
            }
            return result.content; // both topics have .content
        } catch (err) {
            throw new QDPErr.GroupRefFetchError(
                `组引用内容获取失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const delete_group_ref = useCallback(async (user, quiz, group) => {
        const payload = {
            user,
            quiz,
            group
        };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_GROUP_REF_DELETE, payload, { timeout: 10000 });
            if (result === null || !result.status) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 字段",
                    JSON.stringify(result)
                );
            }
            return result;
        } catch (err) {
            throw new QDPErr.GroupRefDeleteError(
                `组引用内容删除失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const fetch_question_note = useCallback(async (user, quiz, qid) => {
        const topic = TOPIC.T_QUESTION_NOTE_FETCH;
        const payload = { user, quiz, qid };
        setLoading(true);
        try {
            const result = await reqNATS(topic, payload, { timeout: 10000 });
            if (result === null || !result.status || !Object.hasOwn(result, 'note')) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 或 note 字段",
                    JSON.stringify(result)
                );
            }
            return result.note; // both topics have .content
        } catch (err) {
            throw new QDPErr.QuestionNoteFetchError(
                `题笔记获取失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const save_question_note = useCallback(async (user, quiz, qid, note) => {
        const topic = TOPIC.T_QUESTION_NOTE_SAVE;
        const payload = {
            user,
            quiz,
            qid,
            note: note.toLiteral(),
        }
        setLoading(true);
        try {
            const result = await reqNATS(topic, payload, { timeout: 10000 });
            if (result === null || !result.status || !Object.hasOwn(result, 'path')) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 或 path 字段",
                    JSON.stringify(result)
                );
            }
            return result.path;
        } catch (err) {
            throw new QDPErr.QuestionNoteSaveError(
                `题笔记上传失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const save_group_ref = useCallback(async (user, quiz, group, content) => {
        const payload = {
            user,
            quiz,
            group,
            content: content.toLiteral(),
        };
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_GROUP_REF_SAVE, payload, { timeout: 10000 });
            if (result === null || !result.status || !Object.hasOwn(result, 'path')) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 或 path 字段",
                    JSON.stringify(result)
                );
            }
            return result.path;
        } catch (err) {
            throw new QDPErr.GroupRefSaveError(
                `组引用内容上传失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, []);

    const list_group = useCallback(async (user, quiz) => {
        const payload = {
            user,
            quiz
        }
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_GROUP_LIST, payload, { timeout: 10000 });
            if (result === null || !result.status || !Object.hasOwn(result, 'groups')) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 或 groups 字段",
                    JSON.stringify(result)
                );
            }
            return result.groups;
        } catch (err) {
            throw new QDPErr.GroupListError(
                `获取组列表失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const list_skill = useCallback(async (user, quiz) => {
        const payload = {
            user,
            quiz
        }
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_SKILL_LIST, payload, { timeout: 10000 });
            if (result === null || !result.status || !Object.hasOwn(result, 'skills')) {
                throw new NatsResponseParseError(
                    "响应中缺少 status 或 skills 字段",
                    JSON.stringify(result)
                );
            }
            return result.skills;
        } catch (err) {
            throw new QDPErr.SkillListError(
                `获取技能列表失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    const list_group_ref = useCallback(async (user, quiz) => {
        const payload = {
            user,
            quiz
        }
        setLoading(true);
        try {
            const result = await reqNATS(TOPIC.T_GROUP_REF_LIST, payload, { timeout: 10000 });
            if (!Array.isArray(result)) {
                throw new NatsResponseParseError(
                    "应返回数组",
                    JSON.stringify(result)
                );
            }
            return result;
        } catch (err) {
            throw new QDPErr.GroupRefListError(
                `获取组引用列表失败: ${describeError(err)}`,
                "request",
                { cause: err }
            );
        } finally {
            setLoading(false);
        }
    }, [])

    return {
        status, loading, connError,
        check_user,
        list_quiz,
        count_qa,
        fetch_question,
        delete_question,
        rate_question,
        fetch_rate_question,
        fetch_prevnext_qid,
        fetch_quiz,
        record_answer,
        make_quiz,
        new_quiz,
        delete_quiz,
        save_group_ref,
        fetch_group_ref,
        list_group,
        list_group_ref,
        list_skill,
        delete_group_ref,
        fetch_question_note,
        save_question_note
        // TODO: fetch_question_prompt
        // TODO: save_question_prompt
    };
}

if (import.meta.hot) {
    import.meta.hot.accept();
    import.meta.hot.dispose(() => {
        console.log("Cleaning up useNatsFetch...");
    });
}