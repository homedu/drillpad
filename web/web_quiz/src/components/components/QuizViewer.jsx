import path from "path";
import { useMemo, useState, useCallback, useEffect, useRef } from "react";
import { styles as tw } from "./styles.js";
import { cn, joinUrl } from "../../../../utils/utils.js";
import "../../../../utils/util_str.js";
import { useNatsFetch } from "../../../../service_net/useNatsFetch.js";
import { AnswerRecordError, QuestionRateError, QuestionRateFetchError } from "../../../../service_net/QDPErr.js";
import { AiHelpIcon, NoteIcon, BookmarkIcon, RatingIcon } from "./icons.js";
import { getPrompt } from "../../../../prompts/prompt_util.js";
import { questionTypes } from "./questionTypes/index.js";
import { showFloatingWindow } from "../../utils/FloatingWindow";
import { showRatingModal } from "../../utils/ShowRatingModal";
import { showInputModal } from "../../utils/ShowInputModal.jsx";
import { showWangEditorModal, makeUploadConfig } from "../../utils/ShowWangEditorModal";
import { IP_SERVER_UPLOAD } from "../../../../config.js";

// 判定一道题的作答状态: "blank" | "correct" | "incorrect" | "AI-judge"
// 题型未注册时按未作答处理
const judge = (q, answer) => {
    if (q.evalMode === "SUB" || q.type === "WR") return "AI-judge"; // 主观题交给AI评判
    const handler = questionTypes[q.type];
    if (!handler || !handler.hasAnswered(q, answer)) return "blank";
    return handler.isCorrect(q, answer) ? "correct" : "incorrect";
};

// 选择题渲染与交互组件
export default function QuizViewer({ user, quiz, quizFileContent, mGroupContent, filter = { evalMode: "", rating: 0 }, onSubmit, onInvalidSubmit, onNoQuestions, onQuestionsReady, onReset }) {
    // userAnswers: { [questionId]: 由各题型自己定义形状的作答状态 }
    const [userAnswers, setUserAnswers] = useState({});
    const [submitted, setSubmitted] = useState(false);
    const { record_answer,
        rate_question,
        fetch_rate_question,
        fetch_question_note,
        save_question_note
    } = useNatsFetch();
    const hasOutAlerted = useRef(false);
    const formAIRef = useRef(null);
    const inputPromptRef = useRef(null);
    const [questionMod, setQuestionMod] = useState({}); // 填空题交互时候花样翻新
    const [bookmarked, setBookmarked] = useState([]);
    const curIdxRef = useRef(-1);
    const curIdxCandRef = useRef([]);
    const togglingBookmarkIndexRef = useRef(-1);
    const cardsRef = useRef({});
    const [ratings, setRatings] = useState({});
    const [questionNote, setQuestionNote] = useState("");

    // 1. 解析 TSV 格式数据
    const questions = useMemo(() => {
        if (!quizFileContent) return [];
        return quizFileContent
            .trim()
            .split("\n")
            .map((line) => line.trim())
            .filter((line) => line.length > 0)
            .map((line) => {
                const fields = line.split("\t").map((f) => f.trim());
                const [id, qType, qGroup, qIdxGrp, iQuestion, iOption, iAnswer, iSkill, qFieldType, ref_id, prev_id, next_id, prompt_id, _reserved, qEvalMode] = fields;
                const question = fields[+iQuestion].fromLiteral();
                const options = fields.slice(+iOption, +iAnswer - 1).filter(o => o.trim());
                const answers = fields.slice(+iAnswer, +iSkill - 1).filter(a => a.trim());
                const skills = fields.slice(+iSkill).filter(s => s.trim());
                const opts = options.map((opt, index) => ({
                    label: String.fromCharCode(65 + index), // A, B, C...
                    text: opt
                }));

                if (qType === 'SS' && answers.length > 1) {
                    throw Error(`Question - ${id} is Multiple Choice Single Answer, but got Multiple Answers from Quiz Bank`);
                }

                const ansMap = new Map([
                    ['SS', answers[0]],   // multiple choice, single answer
                    ['MS', answers],        // multiple select, array answer
                    ['FI', answers]       // fill, array answer
                ]);

                return {
                    id,
                    question,
                    type: qType,
                    group: qGroup,
                    groupContent: mGroupContent.get(qGroup) ?? "",
                    options: opts,
                    correctAnswer: ansMap.get(qType),
                    humanReadableQuestion: `${question}` + (qEvalMode !== "SUB" ? `选项: ${opts.map((o) => `${o.label}. ${o.text}`).join("; ")}` : ``),
                    answerRef: opts.map((o) => o.text).join(";; "),
                    questionFieldType: qFieldType,
                    evalMode: qEvalMode // SUB, OBJ
                };
            })
            .filter((q) =>
                (!filter.evalMode || q.evalMode === filter.evalMode) &&
                (!(filter.rating > 0) || q.rating >= filter.rating)
            )
            .filter(Boolean);
    }, [quizFileContent]);

    // 2. 统一的作答入口：各题型组件通过 onChange(newAnswer) 调用
    const setAnswer = useCallback((questionId, value) => {
        // console.log("setAnswer value:", value);
        if (submitted) return;
        setUserAnswers((prev) => ({ ...prev, [questionId]: value }));
    }, [submitted]);

    // 3. 计算客观题得分
    const score = useMemo(() => {
        // console.log("userAnswers:", userAnswers);
        if (!submitted) return 0;
        return questions.filter((q) => q.evalMode === "OBJ").reduce((acc, q) => (judge(q, userAnswers[q.id]) === "correct" ? acc + 1 : acc), 0);
    }, [submitted, questions, userAnswers]);

    // 4. 提交答案
    const handleSubmit = useCallback(async () => {

        // validate...
        for (const q of questions) {
            // 作文题目必须作答
            if (q.type === 'WR' && !userAnswers[q.id]) {
                onInvalidSubmit?.("作文题目必须作答，不可为空")
                return;
            }
        }

        // 统计答案, 根据当前 userAnswers 直接计算答案分类
        const correct = [];
        const incorrect = [];
        const blank = [];

        questions.forEach((q) => {
            const status = judge(q, userAnswers[q.id]);
            if (status === "correct") correct.push(q.id);
            else if (status === "incorrect") incorrect.push(q.id);
            else if (status === "blank") blank.push(q.id);
            else return;
        });

        // 先让 UI 进入“已提交”状态
        setSubmitted(true);

        try {
            // 等待后台保存完成
            const result = await record_answer(user, quiz, correct, incorrect, blank);
            // console.log(result);

            // record_answer 成功完成后，再通知父组件进行后续刷新
            onSubmit?.();

        } catch (err) {
            const message = err instanceof AnswerRecordError ? err.message : `未知错误: ${err?.message ?? err}`;
            console.error(message);
        }
    }, [questions, userAnswers, user, quiz, record_answer, onSubmit]);

    // 5. 双击触发的处理函数
    const handleDoubleClick = (key, group, evalMode, event) => {
        console.log("question id:", key);
        console.log("question group:", group);
        console.log("evaluation mode:", evalMode);
    };

    const aiSubmittingRef = useRef(false);
    const handleAI = async (key, type, group_content, eval_mode, answer_ref, event) => {
        console.log("question id:", key, "; question type", type);

        if (aiSubmittingRef.current) return;
        const question = questions.filter((q) => q.id === key)[0];
        if (question == null) {
            throw Error(`cannot find question - ${key}`);
        }
        try {
            event.preventDefault();
            const answered_sub = (userAnswers[key]?.map((a) => a.text.trim() ? a.text : "[NOT ANSWERED]"))?.join(" ;; ") ?? "[NOT ANSWERED]"
            const r = await showInputModal({
                title: "编辑提示词",
                defaultValue: getPrompt(quiz, type, question.humanReadableQuestion, group_content, eval_mode, answered_sub, answer_ref),
            });
            if (r !== null) {
                // console.log(r);
                // TODO: save a modified copy to user's own question's prompt
                //
                inputPromptRef.current.value = r.text;
                aiSubmittingRef.current = true;
                formAIRef.current.requestSubmit();
            }
        } catch (err) {
            throw err
        } finally {
            aiSubmittingRef.current = false;
        }
    };

    const handleNote = async (qid, type, event) => {
        const note = await fetch_question_note(user, quiz, qid);
        setQuestionNote(note);

        const dir_image = path.join(user, quiz, "QN", qid, "image");
        const dir_video = path.join(user, quiz, "QN", qid, "video");
        const result = await showWangEditorModal({
            title: qid.part(1),
            defaultValue: note,
            editorConfig: makeUploadConfig(joinUrl(IP_SERVER_UPLOAD), { dir_image, dir_video }),
        })
        if (result !== null) {
            setQuestionNote(result.html);
            await save_question_note(user, quiz, qid, result.html);
        }
    };

    const handleBookmark = (qid, type, index, event) => {
        togglingBookmarkIndexRef.current = index;
        setBookmarked(prev => (prev.includes(index) ? prev.filter(i => i !== index) : [...prev, index]).sort((a, b) => a - b));
        cardsRef.current?.[qid]?.focus();
    };

    const handleCardClick = (index, event) => {
        // bookmarked 稳定之后，再调用此函数计算curIdxRef
        const prevBookmarked = bookmarked;
        let pMarked = prevBookmarked.findIndex(item => item === index);
        if (pMarked != -1) {
            curIdxRef.current = pMarked
            // console.log("curIdxRef", curIdxRef.current);
        } else {
            pMarked = prevBookmarked.findIndex(item => item > index);
            if (pMarked === -1) {
                pMarked = prevBookmarked.length
            }
            if (prevBookmarked.length >= 2) {
                const p = pMarked - 1 < 0 ? prevBookmarked.length - 1 : pMarked - 1;
                pMarked %= prevBookmarked.length
                curIdxCandRef.current = [p, pMarked];
                // console.log("curIdxCandRef", curIdxCandRef.current);
            }
        }
    }

    const handleRating = async (qid, type, index, event) => {
        let defaultRating = 0;
        try {
            const result = await fetch_rate_question(user, quiz, qid);
            // console.log(result)
            defaultRating = result?.rating ?? 0;
        } catch (err) {
            const message = err instanceof QuestionRateFetchError ? err.message : `未知错误: ${err?.message ?? err}`;
            console.error(message);
            return;
        }

        const rating = (await showRatingModal({ title: `题目(${index + 1})权重`, defaultValue: defaultRating })) ?? -1;
        if (rating === -1) return
        try {
            const result = await rate_question(user, quiz, qid, rating);
            // console.log(result);
            setRatings((prev) => ({ ...prev, [qid]: rating }))
        } catch (err) {
            const message = err instanceof QuestionRateError ? err.message : `未知错误: ${err?.message ?? err}`;
            console.error(message);
        }
    };

    useEffect(() => {
        if (!questions.length) {
            if (!hasOutAlerted.current) {
                hasOutAlerted.current = true
                onNoQuestions?.();
            }
        } else {
            if (!submitted) {
                onQuestionsReady?.(); // answering 状态下，且有题目，则通知外部
            }
            hasOutAlerted.current = false
        }
    }, [questions, onNoQuestions, onQuestionsReady]);

    if (!questions.length) { return null }

    useEffect(() => {
        const init = async () => {
            try {
                const result = await fetch_rate_question(user, quiz);
                // console.log(result)
                setRatings(result);
            } catch (err) {
                const message = err instanceof QuestionRateFetchError ? err.message : `未知错误: ${err?.message ?? err}`;
                console.error(message);
                return;
            }
        }
        init();
        return () => { }
    }, []);

    const bookmarkJump = () => {
        const activeBookmarks = document.querySelectorAll('button[data-bookmark="true"]');
        const n = activeBookmarks.length;
        if (n === 0) return;
        const targetElement = activeBookmarks[curIdxRef.current];
        targetElement.scrollIntoView({ behavior: 'auto', block: 'nearest' });
        targetElement.focus({ preventScroll: true });
        // console.log(`跳转到第 ${curIdxRef.current + 1} 个激活的书签`);
    }

    useEffect(() => {
        const handleKeyDown = (event) => {
            if (event.ctrlKey && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
                event.preventDefault(); // 避免浏览器/页面的默认滚动行为
                const n = bookmarked.length
                if (n === 0) return;
                if (event.key === 'ArrowDown') {
                    if (curIdxCandRef.current.length) {
                        curIdxRef.current = curIdxCandRef.current[0]
                        curIdxCandRef.current = []
                    }
                    curIdxRef.current = (curIdxRef.current + 1) % n
                } else if (event.key === 'ArrowUp') {
                    if (curIdxCandRef.current.length) {
                        curIdxRef.current = curIdxCandRef.current[1]
                        curIdxCandRef.current = []
                    }
                    curIdxRef.current = curIdxRef.current <= 0 ? n - 1 : curIdxRef.current - 1
                }
                if (curIdxRef.current >= n) {
                    curIdxRef.current = n - 1
                }
                // console.log("bookmarked@", curIdxRef.current, bookmarked[curIdxRef.current]);
                bookmarkJump();
            }
        };

        // bookmarked 此时已稳定更新
        handleCardClick(togglingBookmarkIndexRef.current);

        window.addEventListener('keydown', handleKeyDown);
        return () => { window.removeEventListener('keydown', handleKeyDown); }; // 🟢 返回一个清理函数（Cleanup）

    }, [bookmarked]);

    const RichDiv = ({ value }) => {
        if (value == null) return null;
        return value.isHTML?.() ? <div dangerouslySetInnerHTML={{ __html: value }} /> : <div>{value}</div>;
    }

    return (
        <div className="mt-6 scroll-smooth">
            {questions.map((q, index) => {
                const handler = questionTypes[q.type];
                const answered = userAnswers[q.id];
                const status = submitted ? judge(q, answered) : null;
                const isBookmarked = bookmarked.includes(index);

                return (
                    <div key={q.id}
                        ref={(el) => { if (el) { cardsRef.current[q.id] = el } else { delete cardsRef.current[q.id] } }}
                        className={cn(tw.card, "relative transform-3d")}
                        onClick={(e) => handleCardClick(index, e)}>

                        {/* 左侧题号：绝对定位到卡片左边框外面，靠上 */}
                        <div className={cn(tw.cardNum, q.evalMode === "SUB" ? "bg-green-200" : "bg-blue-200")} onDoubleClick={(e) => handleDoubleClick(q.id, q.group, q.evalMode, e)}>
                            <span className="inline-block transform -translate-y-1.25">
                                {index + 1}
                            </span>
                        </div>

                        {/* 右侧功能键：绝对定位到卡片右边框外面，从上往下排 */}
                        <div className={tw.cardButtonGrp}>
                            <button type="button" className={tw.cardButton} onClick={(e) => handleBookmark(q.id, q.type, index, e)} data-bookmark={isBookmarked}>
                                <BookmarkIcon index={index} bookmarked={bookmarked} />
                            </button>
                            {submitted && (
                                <div>
                                    <button type="button" className={tw.cardButton} onClick={(e) => handleRating(q.id, q.type, index, e)}>
                                        <RatingIcon value={ratings?.[q.id]} />
                                    </button>
                                    <button type="button" className={tw.cardButton} onClick={(e) => handleNote(q.id, q.type, e)}>
                                        <NoteIcon />
                                    </button>
                                    <form
                                        ref={formAIRef}
                                        action="https://www.google.com/search" method="get" target="_blank" className={cn(tw.cardButton, "inline")}
                                        onSubmit={(e) => handleAI(q.id, q.type, q.groupContent, q.evalMode === "SUB", q.answerRef, e)}
                                    >
                                        <input type="hidden" name="q" ref={inputPromptRef} />
                                        <input type="hidden" name="udm" value="50" />
                                        <input type="hidden" name="btnK" value="Google Search" />
                                        <input type="hidden" name="hl" value="zh-CN" />
                                        <button type="submit" className={tw.cardButton}>
                                            <AiHelpIcon />
                                        </button>
                                    </form>
                                </div>
                            )}
                        </div>

                        {/* 题组 */}
                        <div>
                            <h3 className={cn(tw.question, "whitespace-pre-line")}>
                                <div className="flex items-center">
                                    {q.group.trim() && (
                                        <span className="me-2" > {q.group} </span>
                                    )}
                                    {q.groupContent.trim() && (
                                        <span
                                            className="me-3 text-sm text-zinc-500 cursor-pointer"
                                            onClick={(e) => { showFloatingWindow(q.groupContent, { title: q.group }) }} >...
                                        </span>
                                    )}
                                    {/* 提示label 单选/多选/填空/作文 (主观题) */}
                                    {handler && (
                                        <span className="text-sm text-zinc-500 ml-auto me-2">{handler.label} {q.evalMode === "SUB" && "(主观题)"}</span>
                                    )}
                                </div>
                            </h3>
                        </div>

                        {/* 题组内容 */}
                        {/* {q.groupContent.trim() && (
                            <div
                                className="border border-[#ccc] p-3 min-h-10"
                                dangerouslySetInnerHTML={{ __html: q.groupContent }}
                            />
                        )} */}

                        {/* 题干 */}
                        <div className={cn(tw.question, "whitespace-pre-line")} >
                            <RichDiv value={questionMod?.[index] ?? q.question} />
                        </div>

                        {/* 作答区域：完全交给题型组件 */}
                        <div className={tw.optionsContainer}>
                            {
                                handler ?
                                    (<handler.Input
                                        q={q}
                                        answer={answered}
                                        submitted={submitted}
                                        onChangeToSetAnswer={(a) => setAnswer(q.id, a)}
                                        onFocus={(n) => {
                                            // HERE is only for Fill-Type
                                            const currBlank = q.evalMode !== "SUB" ? `___${String.fromCharCode(65 + n)} 🖊___` : "___🖊___";
                                            const qMod = q.question.replaceNth("____", n, currBlank);
                                            setQuestionMod(prev => ({ ...prev, [index]: qMod }));
                                            // For all Types
                                            cardsRef.current?.[q.id]?.focus();
                                        }}
                                    />) :
                                    (<p className="text-sm text-zinc-500">⚠️ 不支持的题型：{q.type}</p>)
                            }
                        </div>

                        {/* 对错提示 */}
                        {submitted && handler && (
                            <div className="mt-3 text-sm">
                                {q.correctAnswer && status === "correct" && (<span className="text-green-500 font-bold"> ✅ 正确 </span>)}
                                {q.correctAnswer && status === "incorrect" && (<span className="text-red-500"> ❌ 错误 (正确答案：{handler.formatCorrect(q)})  </span>)}
                                {status === "blank" && (<span className="text-zinc-500"> ⚠️ 未作答 (正确答案：{handler.formatCorrect(q)})  </span>)}
                                {status === "AI-judge" && (<span className="text-blue-500"> 🤖 点击右侧AI按钮，由AI评判结果，根据结果进行星号标注... </span>)}
                            </div>
                        )}
                    </div>
                );
            })}

            <div className="mt-5 flex items-center gap-4">
                {!submitted
                    ? (<button onClick={handleSubmit} className={tw.submitBtn}> 提交答案 </button>)
                    : (<>
                        {/* <button onClick={onReset} className={tw.resetBtn}> 重新作答 </button> */}
                        <div className="text-lg font-bold text-[#24292e]"> 客观题得分：{score} / {questions.filter((q) => q.evalMode !== "SUB").length} </div>
                    </>)
                }
            </div>

        </div>
    );
}