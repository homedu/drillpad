import TOPIC from "../../config/topic.json";
import { hasProperty } from "../utils/utils.js";
import "../utils/util_str.js";
import * as QDPErr from "./QDPErr.js";
import {
    describeErrorN,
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
    describeErrorF,
} from "./fetchClient.js";

// 把两个 client 抛出的分类错误翻译成人可读的中文提示，用于 message / UI 展示
function describeError(err) {
    const errN = describeErrorN(err);
    const errF = describeErrorF(err);
    return errN ? errN : (errF ? errF : err?.message ?? String(err))
}

export const checkUser = async (user) => {
    const payload = user;
    try {
        const result = await reqNATS(TOPIC.T_USER_CHECK, payload, { timeout: 10000 });
        if (Array.isArray(result)) return result
        if (result == true || result == false) return JSON.parse(result);
        throw new NatsResponseParseError("返回格式错误", JSON.stringify(result));
    } catch (err) {
        throw new QDPErr.UserCheckError(
            `查询用户/列表失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// let r = await checkUser("*USER-LIST*")
// console.log(r)
// r = await checkUser("qmiao")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const listQuiz = async (user) => {
    const payload = user;
    try {
        const result = await reqNATS(TOPIC.T_QUIZ_LIST, payload, { timeout: 10000 });
        if (Array.isArray(result)) return result
        throw new NatsResponseParseError("返回非数组,格式错误", JSON.stringify(result));
    } catch (err) {
        throw new QDPErr.QuizListError(
            `获取题目列表失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// r = await listQuiz("haolin")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchQuestion = async (user, quiz, qid) => {
    const payload = { user, quiz, qid };
    try {
        return await reqNATS(TOPIC.T_QUESTION_FETCH, payload, { timeout: 10000 });
    } catch (err) {
        throw new QDPErr.QuestionSearchError(
            `搜索题目失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// r = await fetchQuestion("qmiao", "AZ-900", "83713497-20b5-459f-a42a-c0947ec368ff")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const deleteQuestion = async (user, quiz, qid) => {
    const payload = { user, quiz, qid };
    try {
        return await reqNATS(TOPIC.T_QUESTION_DELETE, payload, { timeout: 10000 });
    } catch (err) {
        throw new QDPErr.QuestionDeleteError(
            `题目删除失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// r = await deleteQuestion("qmiao", "AZ-900", "83713497-20b5-459f-a42a-c0947ec368fe")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const rateQuestion = async (user, quiz, qid, rating, evalMode) => {
    const payload = { user, quiz, qid, rating, evalMode };
    try {
        return await reqNATS(TOPIC.T_QUESTION_RATE, payload, { timeout: 10000 });
    } catch (err) {
        throw new QDPErr.QuestionRateError(
            `题目权重标注失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// r = await rateQuestion("qmiao", "AZ-900", "83713497-20b5-459f-a42a-c0947ec368ff", 3, "SUB")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchQuestionRate = async (user, quiz, qid = 0) => {
    const topic = qid == 0 ? TOPIC.T_QUESTIONS_RATE_FETCH : TOPIC.T_QUESTION_RATE_FETCH;
    const payload = qid == 0 ? { user, quiz } : { user, quiz, qid };
    try {
        return await reqNATS(topic, payload, { timeout: 10000 });
    } catch (err) {
        throw new QDPErr.QuestionRateFetchError(
            `获取题目重要度失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// r = await fetchQuestionRate("qmiao", "AZ-900", "83713497-20b5-459f-a42a-c0947ec368fe")
// console.log(r)
// r = await fetchQuestionRate("qmiao", "AZ-900")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchPrevNextQid = async (user, quiz, qid) => {
    const payload = { user, quiz, qid };
    try {
        return await reqNATS(TOPIC.T_QID_PREVNEXT, payload, { timeout: 10000 });
    } catch (err) {
        throw new QDPErr.QuestionPrevNextError(
            `获取前置、后置题目ID失败: ${describeError(err)}`,
            "request",
            { cause: err }
        );
    }
}

// r = await fetchPrevNextQid("qmiao", "AZ-900", "83713497-20b5-459f-a42a-c0947ec368ff")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const countQA = async (user, quiz, count_type = "raw") => {
    const payload = { user, quiz };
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
    }
}

// r = await countQA("qmiao", "*ALL*")
// console.log(r)
// r = await countQA("qmiao", "AZ-900")
// console.log(r)
// r = await countQA("qmiao", "AZ-900", "question_obj_count")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchQuiz = async (user, quiz, count) => {
    const payload = { user, quiz, count };
    let path = "";

    // 1) 通过 NATS 请求获取文件路径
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
    }

    console.log("-->", path)

    // 2) 用拿到的 path 去 Caddy 拉取实际文件内容
    try {
        return await fetchFile(path);
    } catch (err) {
        throw new QDPErr.QuizFetchError(
            `拉取题目文件失败: ${describeError(err)}`,
            "fetch",
            { cause: err }
        );
    }
}

// r = await fetchQuiz("qmiao", "AZ-900", "1")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const recordAnswer = async (user, quiz, ids_correct, ids_incorrect, ids_blank) => {
    const payload = {
        user,
        quiz,
        correct: ids_correct,
        incorrect: ids_incorrect,
        blank: ids_blank,
    };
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
    }
}

// r = await recordAnswer("qmiao", "AZ-900",
//     ["d7e65b0c-a045-4c65-a777-48a410323bd7"],
//     ["81494d4f-fb59-4307-a740-262b9f3b1cf8", "6756f648-dc0f-4e5b-8f9d-6af5e536eff3"],
//     ["1588a044-45cc-4874-b18d-054afff43443"]
// )
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const newQuiz = async (user, quiz) => {
    const payload = { user, quiz }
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
    }
}

// r = await newQuiz("qmiao", "AZ-800")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const deleteQuiz = async (user, quiz) => {
    const payload = { user, quiz }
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
    }
}

// r = await deleteQuiz("qmiao", "AZ-700")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const makeQuiz = async (user, quiz, qid, type, group, question, options, answers, skills, question_field_type, eval_mode) => {
    if (!qid.isValidGuid()) {
        qid = "";               // backend will make an id for empty qid
    }
    if (!Array.isArray(options)) {
        throw new QDPErr.QuizMakeError("选项必须是数组", "validate");
    }
    if (!Array.isArray(answers)) {
        throw new QDPErr.QuizMakeError("答案必须是数组", "validate");
    }
    if (!Array.isArray(skills)) {
        throw new QDPErr.QuizMakeError("技能必须是数组", "validate");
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
    }
}

// r = await makeQuiz("qmiao", "AZ-800", "", "SS", "A-GRP",
//     "question1", ["OPT-1", "OPT-2", "OPT-3"], ["OPT-3"],
//     ["S1", "S2"], "TXT", "OBJ")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchGroupRef = async (user, quiz, group, ...other_groups) => {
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
    }
}

// r = await fetchGroupRef("qmiao", "AZ-900", "GROUP", "GTEST")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const deleteGroupRef = async (user, quiz, group) => {
    const payload = { user, quiz, group };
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
    }
}

// r = await deleteGroupRef("qmiao", "AZ-900", "sdw")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const saveGroupRef = async (user, quiz, group, content) => {
    const payload = {
        user, quiz, group,
        content: content.toLiteral(),
    };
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
    }
}

// r = await saveGroupRef("qmiao", "AZ-900", "sdw", "<p>LSDJOIE</p>")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchQuestionNote = async (user, quiz, qid) => {
    const payload = { user, quiz, qid };
    try {
        const result = await reqNATS(TOPIC.T_QUESTION_NOTE_FETCH, payload, { timeout: 10000 });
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
    }
}

// r = await fetchQuestionNote("qmiao", "AZ-900", "c29cd93e-d4b0-433f-8de5-7b587c17b9bd")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const saveQuestionNote = async (user, quiz, qid, note) => {
    const payload = {
        user, quiz, qid,
        note: note.toLiteral(),
    }
    try {
        const result = await reqNATS(TOPIC.T_QUESTION_NOTE_SAVE, payload, { timeout: 10000 });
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
    }
}

// r = await saveQuestionNote("qmiao", "AZ-900", "c29cd93e-d4b0-433f-8de5-7b587c17b9bd", "NOTE-TEST-1")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const listGroup = async (user, quiz) => {
    const payload = { user, quiz }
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
    }
}

// r = await listGroup("qmiao", "AZ-900")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const listGroupRef = async (user, quiz) => {
    const payload = { user, quiz }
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
    }
}

// r = await listGroupRef("qmiao", "AZ-900")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const listSkill = async (user, quiz) => {
    const payload = { user, quiz }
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
    }
}

// r = await listSkill("qmiao", "AZ-900")
// console.log(r)

///////////////////////////////////////////////////////////////////////////////////

export const fetchQuestionPrompt = async (user, quiz, qid) => {
    return "TODO:"
}

export const saveQuestionPrompt = async (user, quiz, qid) => {
    return "TODO:"
}

// await closeNats();
