import { useState, useEffect, useCallback } from "react";
import "../utils/util_str.js";
import {
    checkUser,
    countQA,
    deleteGroupRef,
    deleteQuestion,
    deleteQuiz,
    fetchGroupRef,
    fetchPrevNextQid,
    fetchQuestion,
    fetchQuestionNote,
    fetchQuestionRate,
    fetchQuiz,
    listGroup,
    listGroupRef,
    listQuiz,
    listSkill,
    makeQuiz,
    newQuiz,
    rateQuestion,
    recordAnswer,
    saveGroupRef,
    saveQuestionNote,
    fetchQuestionPrompt,
    saveQuestionPrompt,
} from "./handlers.js";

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
        setLoading(true);
        try { return await checkUser(user); } finally { setLoading(false); }
    }, []);

    const list_quiz = useCallback(async (user) => {
        setLoading(true);
        try { return await listQuiz(user); } finally { setLoading(false); }
    }, []);

    const fetch_question = useCallback(async (user, quiz, qid) => {
        setLoading(true);
        try { return await fetchQuestion(user, quiz, qid); } finally { setLoading(false); }
    }, []);

    const delete_question = useCallback(async (user, quiz, qid) => {
        setLoading(true);
        try { return await deleteQuestion(user, quiz, qid); } finally { setLoading(false); }
    }, []);

    const rate_question = useCallback(async (user, quiz, qid, rating, evalMode) => {
        setLoading(true);
        try { return await rateQuestion(user, quiz, qid, rating, evalMode) } finally { setLoading(false); }
    }, [])

    const fetch_rate_question = useCallback(async (user, quiz, qid = 0) => {
        setLoading(true);
        try { return await fetchQuestionRate(user, quiz, qid) } finally { setLoading(false); }
    }, [])

    const fetch_prevnext_qid = useCallback(async (user, quiz, qid) => {
        setLoading(true);
        try { return await fetchPrevNextQid(user, quiz, qid); } finally { setLoading(false); }
    }, [])

    // quiz: "*ALL*" to fetch all quizzes' count
    // count_type: "question_count" | "obj_correct_count" | "obj_incorrect_count" | "raw"
    const count_qa = useCallback(async (user, quiz, count_type = "raw") => {
        setLoading(true);
        try { return await countQA(user, quiz, count_type); } finally { setLoading(false); }
    }, []);

    const fetch_quiz = useCallback(async (user, quiz, count) => {
        setLoading(true);
        try { return await fetchQuiz(user, quiz, count) } finally { setLoading(false); }
    }, []);

    const record_answer = useCallback(async (user, quiz, ids_correct, ids_incorrect, ids_blank) => {
        setLoading(true);
        try { return await recordAnswer(user, quiz, ids_correct, ids_incorrect, ids_blank); } finally { setLoading(false); }
    }, []);

    const new_quiz = useCallback(async (user, quiz) => {
        setLoading(true);
        try { return await newQuiz(user, quiz) } finally { setLoading(false); }
    }, [])

    const delete_quiz = useCallback(async (user, quiz) => {
        setLoading(true);
        try { return await deleteQuiz(user, quiz) } finally { setLoading(false); }
    }, [])

    const make_quiz = useCallback(async (user, quiz, qid, type, group, question, options, answers, skills, question_field_type, eval_mode) => {
        setLoading(true);
        try {
            return await makeQuiz(user, quiz, qid, type, group, question, options, answers, skills, question_field_type, eval_mode);
        } finally {
            setLoading(false);
        }
    }, []);

    const fetch_group_ref = useCallback(async (user, quiz, group, ...other_groups) => {
        setLoading(true);
        try { return await fetchGroupRef(user, quiz, group, ...other_groups) } finally { setLoading(false); }
    }, []);

    const delete_group_ref = useCallback(async (user, quiz, group) => {
        setLoading(true);
        try { return await deleteGroupRef(user, quiz, group) } finally { setLoading(false); }
    }, []);

    const save_group_ref = useCallback(async (user, quiz, group, content) => {
        setLoading(true);
        try { return await saveGroupRef(user, quiz, group, content); } finally { setLoading(false); }
    }, []);

    const fetch_question_note = useCallback(async (user, quiz, qid) => {
        setLoading(true);
        try { return await fetchQuestionNote(user, quiz, qid) } finally { setLoading(false); }
    }, []);

    const save_question_note = useCallback(async (user, quiz, qid, note) => {
        setLoading(true);
        try { return await saveQuestionNote(user, quiz, qid, note) } finally { setLoading(false); }
    }, []);

    const list_group = useCallback(async (user, quiz) => {
        setLoading(true);
        try { return await listGroup(user, quiz) } finally { setLoading(false); }
    }, [])

    const list_group_ref = useCallback(async (user, quiz) => {
        setLoading(true);
        try { return await listGroupRef(user, quiz) } finally { setLoading(false); }
    }, [])

    const list_skill = useCallback(async (user, quiz) => {
        setLoading(true);
        try { return await listSkill(user, quiz) } finally { setLoading(false); }
    }, [])

    const fetch_question_prompt = useCallback(async (user, quiz, qid) => {
        setLoading(true);
        try { return await fetchQuestionPrompt(user, quiz, qid) } finally { setLoading(false); }
    }, [])

    const save_question_prompt = useCallback(async (user, quiz, qid) => {
        setLoading(true);
        try { return await saveQuestionPrompt(user, quiz, qid) } finally { setLoading(false); }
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
        save_question_note,
        fetch_question_prompt,
        save_question_prompt
    };
}

if (import.meta.hot) {
    import.meta.hot.accept();
    import.meta.hot.dispose(() => {
        console.log("Cleaning up useNatsFetch...");
    });
}