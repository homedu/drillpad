import path from "path";
import { useState, useEffect } from "react";
import { cn, joinUrl } from "../../../utils/utils.js"
import "../../../utils/util_str.js";
import { showWangEditorModal, makeUploadConfig } from "../utils/ShowWangEditorModal.jsx";
import { showConfirmModal } from "../utils/ShowConfirmModal.jsx";
import { showSimpleInputModal } from "../utils/ShowSimpleInputModal.jsx";
import RichTextEditor from "../utils/RichTextEditor.jsx";
import { styles as tw } from "./styles.js";
import { ArrowIcon } from "../icons.js";
import { useNatsFetch } from "../../../service_net/useNatsFetch.js";
import { useAlert } from "../utils/alert/useAlert.js";
import { AlertBanner } from "../utils/alert/AlertBanner.jsx";
import { QuizEditorTitle } from "./QuizTitle.jsx";
import { IP_SERVER_UPLOAD } from "../../../config.js";

/**
 * QuestionUploadForm
 * -------------------
 * 选择题录入表单：
 *  - 1 个题干输入框
 *  - 8 个选项输入框，每个选项后有一个"正确答案"复选框
 *  - 提交按钮：整理数据后调用 submitQuestionToServer()
 *  - 清空按钮：重置所有输入
 */

const MIN_OPTION_COUNT = 8;
const MAX_OPTION_COUNT = 20;

// 生成初始选项数组：[{ text: "", isCorrect: false }, ...]
const createEmptyOptions = (oc = MIN_OPTION_COUNT) => Array.from({ length: oc }, () => ({ text: "", isCorrect: false }));

const INITIAL_SET_OPT_COUNT_BY = { MANUAL: false, FETCH: false };

export default function QuizEditor({ user, selectedQuiz }) {
    const { alertState, showAlert, hideAlert } = useAlert(6000);
    const { loading, connError,
        count_qa,
        fetch_question,
        delete_question,
        fetch_prevnext_qid,
        make_quiz,
        save_group_ref,
        fetch_group_ref,
        list_group,
        list_group_ref,
        delete_group_ref,
    } = useNatsFetch();

    const isQuizReady = !!selectedQuiz && selectedQuiz?.trim() !== "";

    const [selectedQuestionType, setSelectedQuestionType] = useState('SS'); // 'SS', 'MS', 'FI', 'WR'
    const [QType, setQType] = useState({ SS: true, MS: false, FI: false, OPT: true, WR: false });
    const [questionCount, setQuestionCount] = useState(0);
    const [qid, setQid] = useState("");
    const [qnum, setQnum] = useState(0);
    const [group, setGroup] = useState("");
    const [idxGrp, setIdxGrp] = useState("");
    const [groupRef, setGroupRef] = useState("");
    const [listGroup, setListGroup] = useState([]);
    const [listGroupRef, setListGroupRef] = useState([]);
    const [question, setQuestion] = useState("");
    const [questionFieldType, setQuestionFieldType] = useState("TXT"); // "TXT" or "BIN"
    const [evalMode, setEvalMode] = useState("OBJ"); // "SUB", "OBJ"
    const [optCount, setOptCount] = useState(MIN_OPTION_COUNT);
    const [OptCountBy, setOptCountBy] = useState(INITIAL_SET_OPT_COUNT_BY);
    const [options, setOptions] = useState(createEmptyOptions());
    const [fillCount, setFillCount] = useState(0);
    const [skillStr, setSkillStr] = useState("");
    const [submitting, setSubmitting] = useState(false);
    const [keepQuestion, setKeepQuestion] = useState(false); // 提交后保留题目内容
    const [keepOptions, setKeepOptions] = useState(false); // 提交后保留选项内容

    const SetOptCountBy = (by) => {
        if (by in INITIAL_SET_OPT_COUNT_BY) {
            setOptCountBy({
                ...INITIAL_SET_OPT_COUNT_BY,
                [by]: true,
            })
        } else {
            console.warn(`SetOptCountBy: invalid value '${by}'`);
        }
    }

    const handleOptionTextChange = (index, text, toTrim = false) => {
        const isEmpty = !text.trim();
        setOptions((prev) =>
            prev.map((opt, i) => {
                if (i === index) {
                    // 当前项：文本为空时同步取消"正确"
                    return { ...opt, text: toTrim ? text.trim() : text, isCorrect: isEmpty ? false : opt.isCorrect };
                }
                if (isEmpty && i > index) {
                    // 当前项被清空：后面的选项全部清空
                    return { ...opt, text: "", isCorrect: false };
                }
                return opt;
            })
        );
    };

    const handleOptionCheck = (index) => {
        setOptions((prev) =>
            prev.map((opt, i) => {
                // radio 模式下，当前选项无法被取消勾选；下面逻辑无法执行
                if (QType.SS) {
                    return i === index ? { ...opt, isCorrect: !opt.isCorrect } : { ...opt, isCorrect: false };
                }
                return i === index ? { ...opt, isCorrect: !opt.isCorrect } : opt;
            })
        );
    };

    const resetForm = () => {
        setQid("");
        setQnum(0);
        setGroup("");
        setIdxGrp("");
        setQuestion("");
        setOptions(createEmptyOptions());
        setSkillStr("");
    };

    const validate = () => {
        if (!selectedQuestionType) return "请选择题型";
        if (!question.trim()) return "输入题目内容";

        const count = options.filter((opt) => opt.text.trim()).length;

        if (QType.OPT && count < 2) return "至少填写两个选项";
        if (evalMode !== "SUB" && QType.FI && count < 1) return "至少填写一个空格的答案"; // 主观题可以不填写参考答案

        // 填空题选项内容为正确答案
        const correctCount = QType.FI || QType.WR ? count : options.filter((opt) => opt.isCorrect).length;
        if (correctCount === 0) return "至少勾选/填写一个正确答案";
        if (QType.WR && correctCount > 1) return "写作题目最多只能填写一个参考答案";

        const hasGap = options.some((opt, i) => opt.text.trim() && options.slice(0, i).some((o) => !o.text.trim()));
        if (hasGap) return "选项必须从上到下依次填写";

        return null;
    };

    const handleSubmit = async () => {
        if (qid.isValidGuid()) {
            if (!await showConfirmModal({ title: "Updating Question ?", text: `${qid}` })) {
                return;
            }
        }

        const err = validate();
        if (err) {
            showAlert(err)
            return;
        }

        const opts = options.filter((opt) => opt.text.trim()).map((opt) => opt.text);
        const answers = options.filter((opt) => QType.FI || QType.WR ? opt.text.trim() : opt.isCorrect).map((opt) => opt.text);
        const type = selectedQuestionType;
        const skills = skillStr.trim().replace(/^;+|;+$/g, '').split(";").filter(s => s.trim()).map(s => s.trim());

        setSubmitting(true);
        try {
            const id = await make_quiz(user, selectedQuiz, qid, type, group, question, opts, answers, skills, questionFieldType, evalMode);
            resetForm();
            setQuestionCount(await count_qa(user, selectedQuiz, "question_count")); // update new question count
            setQid("");
            await question_fetch(user, selectedQuiz, id, { question: !keepQuestion, option: !keepOptions }); // 提交后的刷新，某些字段需要清空，方便继续录入下一题
            showAlert(`提交成功! 题目ID: ${id}`, "success")
        } catch (err) {
            showAlert("提交失败!");
        } finally {
            setSubmitting(false);
        }
    };

    const qid_prevnext_fetch = async (user, quiz, qid, pn) => {
        const r = await fetch_prevnext_qid(user, quiz, qid);
        if (r.success === true && r.status === "found") {
            if (["P", "p", "U", "u"].some(p => p === pn)) {
                setQid(r.prev.id)
                setQnum(r.prev.line)
            }
            if (["N", "n", "D", "d"].some(n => n === pn)) {
                setQid(r.next.id)
                setQnum(r.next.line)
            }
        }
    }

    const question_fetch = async (user, quiz, qid, clearMap) => {
        try {
            const result = await fetch_question(user, quiz, qid.trim());
            if (result.status === "success") {

                const fields = result.question_line.split("\t");

                const qType = fields[1];
                const qGroup = fields[2];
                const qGroupIdx = +fields[3];

                const qText = fields[+fields[4]].fromLiteral();
                const qOptions = fields.slice(+fields[5], +fields[6] - 1).filter(o => o.trim()); // "- 1" is skip "A:" 
                const qAnswers = fields.slice(+fields[6], +fields[7] - 1).filter(a => a.trim()); // "- 1" is skip "S:"
                const qSkills = fields.slice(+fields[7]);
                const qFieldType = fields[8]; // "TXT" or "BIN"

                const ref_id = fields[9];
                const prev_id = fields[10];
                const next_id = fields[11];
                const prompt_id = fields[12];
                const eval_mode = fields[14]; // "SUB" or "OBJ"

                // console.log("Q:", qText);
                // console.log("O:", qOptions);
                // console.log("A:", qAnswers);
                // console.log("S:", qSkills);

                setSelectedQuestionType(qType);
                setGroup(qGroup);
                setIdxGrp(qGroupIdx);
                setSkillStr(qSkills.join("; "))
                setQuestion(clearMap?.question ? "" : qText);
                setQuestionFieldType(qFieldType || "TXT");
                setEvalMode(eval_mode || "OBJ");
                SetOptCountBy("FETCH");
                const oc = qOptions.length < MIN_OPTION_COUNT ? MIN_OPTION_COUNT : qOptions.length;
                setOptCount(oc);
                setOptions(createEmptyOptions(oc).map((opt, index) => ({
                    text: clearMap?.option ? "" : (qOptions[index] || ""),
                    isCorrect: clearMap?.option ? false : (qOptions[index] ? qAnswers.includes(qOptions[index]) : false),
                })));

            } else if (result.status === "failure") {
                resetForm();
                showAlert("搜索失败");
            }
        } catch (err) {
            resetForm();
            showAlert("搜索失败");
        }
    }

    const question_delete = async (user, quiz, qid) => {
        try {
            const result = await delete_question(user, quiz, qid.trim());
            if (result.status === "success") {
                resetForm();
                setQuestionCount(await count_qa(user, quiz, "question_count"));
                showAlert("删除成功", "success");
            } else if (result.status === "failure") {
                resetForm();
                showAlert("删除失败");
            }
        } catch (err) {
            resetForm();
            showAlert("删除失败");
        }
    };

    // 更换不同的QUIZ，清空页面，刷新不同题库题数
    useEffect(() => {
        (async () => {
            selectedQuiz && setQuestionCount(await count_qa(user, selectedQuiz, "question_count"))
            selectedQuiz && setListGroup(await list_group(user, selectedQuiz))
            selectedQuiz && setListGroupRef(await list_group_ref(user, selectedQuiz))
            resetForm()
        })();
    }, [selectedQuiz]);

    useEffect(() => {
        setQType({
            SS: selectedQuestionType === 'SS',
            MS: selectedQuestionType === 'MS',
            FI: selectedQuestionType === 'FI',
            WR: selectedQuestionType === 'WR',
            OPT: selectedQuestionType === 'SS' || selectedQuestionType === 'MS'
        })
    }, [selectedQuestionType]);

    useEffect(() => {
        // 变为单选题，只保留第一个正确答案
        if (QType.SS) {
            setOptions((prev) => {
                const correctCount = prev.filter((o) => o.isCorrect).length;
                if (correctCount <= 1) return prev;
                let found = false;
                return prev.map((o) => {
                    if (o.isCorrect && !found) {
                        found = true;
                        return o;
                    }
                    return { ...o, isCorrect: false };
                });
            });
        }
        if (QType.OPT) {
            setEvalMode("OBJ"); // 选择题只能是客观题
            setFillCount(0);    // 选择题的填空数量为 0
        }

        if (QType.FI) {
            const matches = question.match(/_{4,}/g);
            const n = matches ? matches.length : 0;
            setFillCount(n);
        }
        if (QType.WR) {
            setFillCount(1);    // 作文题的填空数量为1
        }
    }, [QType]);

    useEffect(() => {
        if (QType.FI) {
            const matches = question.match(/_{4,}/g);
            const n = matches ? matches.length : 0;
            setFillCount(n);
        } else if (QType.WR) {
            setFillCount(1);
        } else {
            setFillCount(0);
        }
    }, [question]);

    useEffect(() => {
        const func = async () => {
            if (qid === "##") { setQid(`#${questionCount}`) }
            const r = await fetch_prevnext_qid(user, selectedQuiz, qid);
            if (r.success === true && r.status === "found") {
                if (!qid.isValidGuid()) {
                    setQid(r.target.id)
                    return
                }
                setQnum(r.target.line)
                await question_fetch(user, selectedQuiz, qid)
            }
        }
        if (qid.match(/^#\d+$/)) {
            const timer = setTimeout(() => func(), 1500);
            return () => clearTimeout(timer);
        }
        if (qid.isValidGuid() || qid.isValidGuid(5) || qid === "##") func()
    }, [qid])

    useEffect(() => {
        if (OptCountBy.MANUAL) {
            const newOptions = createEmptyOptions(optCount);
            newOptions.map((opt, index) => {
                if (index < options.length) {
                    newOptions[index] = options[index];
                }
            });
            setOptions(newOptions);
        }
    }, [optCount, OptCountBy])

    return (
        <div className={tw.container}>

            <AlertBanner alert={alertState} onClose={hideAlert} className={cn(alertState.visible ? "mb-4" : "")} />

            <QuizEditorTitle
                quiz={selectedQuiz}
                questionCount={0}
                objQuestionCount={0}
                subQuestionCount={0}
                groupCount={0}
            />

            {isQuizReady && (<div>

                <div className="flex items-center gap-2 mt-5">

                    <label className={cn(tw.label, "font-bold")}>序号 {qnum}/{questionCount}</label>

                    <div className="flex items-center gap-2 ml-auto">
                        <label className={cn(tw.label, "font-bold", "mr-1.5")}>搜索</label>
                        <input
                            type="text"
                            value={qid}
                            disabled={!selectedQuiz?.trim()}
                            onChange={(e) => setQid(e.target.value)}
                            placeholder="Question ID"
                            className={cn(tw.input, "w-80 disabled:opacity-50 disabled:cursor-not-allowed")}
                        />
                        {["U", "D"].map((e, i) => {
                            return (
                                <button
                                    key={i}
                                    onClick={async () => { await qid_prevnext_fetch(user, selectedQuiz, qid, e) }}
                                    disabled={!selectedQuiz?.trim() || !qid.isValidGuid()}
                                    className="cursor-pointer disabled:cursor-not-allowed"
                                >
                                    <ArrowIcon direction={e} className="w-5 h-5 text-gray-600 hover:text-black" />
                                </button>
                            )
                        })}
                        <button
                            onClick={
                                async () => {
                                    if (await showConfirmModal({ title: "Deleting Question ?", text: `${qid}` })) {
                                        await question_delete(user, selectedQuiz, qid)
                                    }
                                }
                            }
                            disabled={!selectedQuiz?.trim() || !qid.trim().isValidGuid()}
                            className={cn(tw.button, tw.primaryButton, "bg-red-500", "ml-4 disabled:opacity-50 disabled:cursor-not-allowed")}
                        >
                            删除
                        </button>
                    </div>
                </div>

                {/*  */}

                <div className="flex items-center gap-6 mt-6">
                    <div className="flex items-center gap-3">
                        <label className={cn(tw.label, "font-bold")}>题型</label>
                        <select
                            value={selectedQuestionType}
                            onChange={(e) => {
                                setSelectedQuestionType(e.target.value)
                                if (e.target.value === 'WR') { // 写作题肯定是主观题
                                    setEvalMode("SUB")
                                }
                            }}
                            disabled={connError || loading || !selectedQuiz?.trim()}
                            className={cn(tw.input, "w-45 rounded-sm disabled:opacity-50 disabled:cursor-not-allowed")}
                        >
                            <>
                                <option value='' disabled hidden>题型</option>
                                <option value='SS'>单选题</option>
                                <option value='MS'>多选题</option>
                                <option value='FI'>填空题</option>
                                <option value='WR'>写作题</option>
                            </>
                        </select>
                    </div>
                    <div className="flex flex-1 min-w-0 items-center">
                        <label className={cn(tw.label, "shrink-0 font-bold mr-3 mt-0 mb-0")}>技能知识点</label>
                        <input
                            type="text"
                            value={skillStr}
                            disabled={!selectedQuiz?.trim()}
                            className={cn(tw.input, "w-full disabled:opacity-50 disabled:cursor-not-allowed")}
                            onChange={(e) => setSkillStr(e.target.value)}
                            placeholder="分号(;)分隔多个技能知识点"
                        />
                    </div>
                </div>

                <div className="shrink-0 flex items-center gap-3 mt-5">
                    <label className={cn(tw.label, "font-bold")}>类组</label>
                    <select
                        value={group}
                        onChange={(e) => { setGroup(e.target.value) }}
                        disabled={connError || loading || !selectedQuiz?.trim()}
                        className={cn(tw.input, "w-75 rounded-sm disabled:opacity-50 disabled:cursor-not-allowed")}
                    >
                        <option value=''>选择题目组</option>
                        <hr />
                        {listGroup.sort().map((gr) => (<option key={gr} value={gr}>{gr}</option>))}
                        <hr />
                        {listGroupRef.filter((gr) => !listGroup.includes(gr)).sort().map((gr) => (<option key={gr} value={gr}>{gr}</option>))}
                    </select>

                    {/* {!!idxGrp && <label className={cn(tw.label)}> 组内序号: {idxGrp}</label>} */}

                    <button
                        disabled={!selectedQuiz?.trim()}
                        className={cn(tw.button, tw.primaryButton, "bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed")}
                        onClick={async () => {
                            let grp = await showSimpleInputModal({ title: "新建题目组", label: "" });
                            if (!grp) return
                            // console.log(grp)
                            grp = grp.replace(/[\s-]+/g, '-');
                            if (listGroup.includes(grp) || listGroupRef.includes(grp)) {
                                showAlert(`${grp} exists already`, "warning")
                                return;
                            }
                            setGroup(grp);
                            setListGroup([grp, ...listGroup]);
                        }}
                    >
                        新建
                    </button>

                    <button onClick={async () => {
                        const content = await fetch_group_ref(user, selectedQuiz, group)
                        setGroupRef(content);

                        const dir_image = path.join(user, selectedQuiz, "GC", group, "image");
                        const dir_video = path.join(user, selectedQuiz, "GC", group, "video");
                        const result = await showWangEditorModal({
                            title: group,
                            defaultValue: content,
                            editorConfig: makeUploadConfig(joinUrl(IP_SERVER_UPLOAD), { dir_image, dir_video }),
                        });
                        if (result !== null) {
                            setGroupRef(result.html);
                            await save_group_ref(user, selectedQuiz, group, result.html);
                        }
                    }}
                        disabled={!selectedQuiz?.trim() || !group.trim()}
                        className={cn(tw.button, tw.primaryButton, "bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed")}
                    >
                        编辑
                    </button>

                    <button
                        onClick={
                            async () => {
                                if (await showConfirmModal({ title: "Deleting Group Reference ?", text: `${group}` })) {
                                    if (listGroup.includes(group)) {
                                        showAlert(`${group} 被引用中, 不能删除`, "warning")
                                        return;
                                    }
                                    try {
                                        await delete_group_ref(user, selectedQuiz, group);
                                        setListGroupRef(listGroupRef.filter((gr) => gr !== group));
                                        setGroup("");
                                        setGroupRef("");
                                        showAlert(`${group} 删除成功`, "success")
                                    } catch (err) {
                                        showAlert(`${group} 删除失败`, "error")
                                    }
                                }
                            }
                        }
                        disabled={!selectedQuiz?.trim() || !group.trim()}
                        className={cn(tw.button, tw.primaryButton, "bg-red-500", "disabled:opacity-50 disabled:cursor-not-allowed")}
                    >
                        删除
                    </button>

                    {/* test: show group ref content */}
                    {/* <div
                    className="border border-[#ccc] p-3 min-h-10"
                    dangerouslySetInnerHTML={{ __html: groupRef }}
                /> */}

                </div>

                <div className="flex items-center mt-4">
                    <label className={cn(tw.label, "block font-bold")}>题目</label>
                    <label className={cn(tw.label, "block font-bold ml-auto")}>
                        <span className="me-1">提交后保留内容</span>
                        <input
                            type='checkbox'
                            name="keep-question"
                            checked={keepQuestion}
                            onChange={(e) => setKeepQuestion(e.target.checked)}
                        />
                    </label>
                </div>

                <RichTextEditor
                    className={tw.textarea}
                    value={question}
                    onChange={(e) => setQuestion(e.target.value)}
                    onBlur={(e) => setQuestion(e.target.value.trim())}
                    placeholder="输入题目内容"
                    rows={3}
                />

                <div className="flex items-center gap-2 mt-5">
                    <label className={cn(tw.label, "block font-bold", QType.OPT && "hidden")}>
                        <span className={cn("me-2")}>主观题 ?</span>
                        <input
                            type='checkbox'
                            name="subjective-answer"
                            disabled={QType.OPT || QType.WR} // 选择题只能是客观题；写作题只能是主观题；两种情况都不可更改
                            checked={evalMode === "SUB"}
                            onChange={(e) => setEvalMode(QType.FI && e.target.checked ? "SUB" : "OBJ")} // 只可针对填空题设置主客观
                        />
                    </label>
                    <div className="ml-auto">
                        <label className={cn(tw.label, "font-bold me-1")}>答案数量</label>
                        <input
                            type="number"
                            min={MIN_OPTION_COUNT}
                            max={MAX_OPTION_COUNT}
                            value={optCount}
                            onChange={(e) => {
                                SetOptCountBy("MANUAL");
                                const value = e.target.value;
                                if (value === "") {
                                    setOptCount(MIN_OPTION_COUNT); // 允许输入框暂时清空，而不是被 Number('') 强行变成 0
                                    return;
                                }
                                const n = Number(value);
                                if (!Number.isNaN(n) && n >= MIN_OPTION_COUNT && n <= MAX_OPTION_COUNT) {
                                    setOptCount(n);
                                }
                            }}
                            className={cn(tw.input, "w-12 text-center")}
                        />
                    </div>
                </div>

                <div className="flex items-center mt-2 mb-2">
                    <label className={cn(tw.label, "block font-bold")}>
                        {QType.FI || QType.WR ? "答案（该项内容即为对应空位的参考答案）" : "选项（勾选表示该项为正确答案）"}
                    </label>
                    <label className={cn(tw.label, "block font-bold ml-auto")}>
                        <span className="me-1">提交后保留内容</span>
                        <input
                            type='checkbox'
                            name="keep-options"
                            checked={keepOptions}
                            onChange={(e) => setKeepOptions(e.target.checked)}
                        />
                    </label>
                </div>

                <div className={tw.optionsList}>
                    {options.map((opt, index) => {

                        let canEdit = false;
                        if (QType.OPT) canEdit = options.slice(0, index).every((o) => o.text.trim()); // 选择题：前面所有选项都已填写，当前行才可编辑；
                        if (QType.FI) canEdit = index < fillCount; // 填空题：根据下划线判断
                        if (QType.WR) canEdit = index === 0; // 作文题: 仅第一项可以编辑

                        return (
                            <div key={index} className={tw.optionRow}>
                                <span className={tw.optionIndex}>{String.fromCharCode(65 + index)}</span>
                                <textarea
                                    className={tw.optionInput}
                                    value={opt.text}
                                    disabled={!canEdit}
                                    onChange={(e) => handleOptionTextChange(index, e.target.value)}
                                    onBlur={(e) => handleOptionTextChange(index, e.target.value, true)}
                                    placeholder={canEdit ?
                                        (QType.OPT ? `选项 ${index + 1} 内容` : (QType.FI ? `第 ${index + 1} 空格处答案内容` : "参考样文")) :
                                        (QType.OPT ? `先填写选项 ${String.fromCharCode(64 + index)}` : (QType.FI ? "匹配题目中的待填空'____'" : ""))}
                                />
                                <label className={tw.checkLabel(!opt.text.trim())} title={opt.text.trim() ? "" : "先填写选项内容"}>
                                    <input
                                        type={QType.SS ? 'radio' : 'checkbox'}
                                        name="correct-option"
                                        checked={QType.FI || QType.WR ? true : opt.isCorrect}
                                        disabled={!opt.text.trim()}
                                        onChange={() => handleOptionCheck(index)}
                                    />
                                    <span className="ml-1">正确</span>
                                </label>
                            </div>
                        );
                    })}
                </div>

                <div className="flex items-center mt-1">
                    <div className={cn(tw.buttonRow, "ml-auto")}>
                        <button className={cn(tw.button, tw.primaryButton)} onClick={handleSubmit} disabled={submitting}>
                            {submitting ? "提交中..." : "提交"}
                        </button>
                        <button className={cn(tw.button, tw.secondaryButton)} onClick={resetForm} disabled={submitting}>
                            清空
                        </button>
                    </div>
                </div>

            </div>)}

        </div>
    );
}