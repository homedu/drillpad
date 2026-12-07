export function QuizPageTitle({
    quiz = "",
    objQuestionCount = 0,
    correctCount = 0,
    incorrectCount = 0,
    subQuestionCount = 0,
    subQuestionDidCount = 0,
    subQuestionMasteredCount = 0,
    subQuestionNeed2DoCount = 0,
}) {
    return (
        <div className="flex items-center justify-between gap-4 w-full">
            <span className="italic uppercase font-bold text-xl text-olive-900 pl-12 pt-3">
                {quiz?.part(-1) ?? "侧边栏选择题库进行题目练习"}
            </span>
            {quiz?.part(-1) && (
                <table className="shrink-0 whitespace-nowrap border-collapse text-center">
                    <thead>
                        <tr className="bg-[#f5f5f5] border-b border-[#ddd] text-gray-600 text-sm">
                            <th className="p-2"></th>
                            <th className="p-2">数量</th>
                            <th className="p-2">已练习</th>
                            <th className="p-2">掌握</th>
                            <th className="p-2">待练习/巩固</th>
                        </tr>
                    </thead>
                    <tbody className="text-sm">
                        <tr>
                            <td className="p-2">客观题</td>
                            <td className="p-2 font-bold">{objQuestionCount}</td>
                            <td className="p-2 text-blue-600 font-bold">{correctCount + incorrectCount}</td>
                            <td className="p-2 text-green-600 font-bold">{correctCount}</td>
                            <td className="p-2 text-red-600 font-bold">{objQuestionCount - correctCount}</td>
                        </tr>
                        <tr>
                            <td className="p-2">主观题</td>
                            <td className="p-2 font-bold">{subQuestionCount}</td>
                            <td className="p-2 text-blue-600 font-bold">{subQuestionDidCount}</td>
                            <td className="p-2 text-green-600 font-bold">{subQuestionMasteredCount}</td>
                            <td className="p-2 text-red-600 font-bold">{subQuestionNeed2DoCount}</td>
                        </tr>
                    </tbody>
                </table>
            )}
        </div>
    )
}

export function QuizEditorTitle({
    quiz = "",
    questionIdx = 0,
    questionCount = 0,
    objQuestionCount = 0,
    subQuestionCount = 0,
    groupCount = 0,
    groupRefCount = 0,
}) {
    return (
        <div className="flex items-center justify-between gap-4 w-full">
            <span className="italic uppercase font-bold text-xl text-olive-900 pl-12 pt-3">
                {(() => {
                    const q = quiz?.part(-1);
                    return q?.trim() ? q + ` (${questionIdx})` : "侧边栏选择题库进行题目录入/编辑"
                })()}
            </span>
            {quiz?.part(-1) && (
                <table className="shrink-0 whitespace-nowrap border-collapse text-center">
                    <thead>
                        <tr className="bg-[#f5f5f5] border-b border-[#ddd] text-gray-600 text-sm">
                            <th className="p-2"></th>
                            <th className="p-2">题目</th>
                            <th className="p-2">客观题</th>
                            <th className="p-2">主观题</th>
                            <th className="p-2">题目组</th>
                            <th className="p-2">组引用</th>
                        </tr>
                    </thead>
                    <tbody className="text-sm">
                        <tr>
                            <td className="p-2">数量</td>
                            <td className="p-2 font-bold">{questionCount}</td>
                            <td className="p-2 text-blue-600 font-bold">{objQuestionCount}</td>
                            <td className="p-2 text-green-600 font-bold">{subQuestionCount}</td>
                            <td className="p-2 text-red-600 font-bold">{groupCount}</td>
                            <td className="p-2 text-red-600 font-bold">{groupRefCount}</td>
                        </tr>
                    </tbody>
                </table>
            )}
        </div>
    )
}