import { useState } from "react";
import ExamTimerButton, { formatTime } from "../../../resource/QuizTimerButton";

// 使用示例：页面只需要关心“提示文字”，计时逻辑全在按钮里
export default function App() {
    const [status, setStatus] = useState("idle");
    const [elapsed, setElapsed] = useState(0);

    const hint = {
        idle: "点击右下角按钮开始答题并计时。",
        running: "答题进行中，再次点击按钮结束计时。",
        finished: `答题已结束，总用时 ${formatTime(elapsed)}。`,
    }[status];

    return (
        <div className="min-h-screen bg-slate-50 text-slate-800">
            <main className="mx-auto max-w-2xl space-y-4 p-6 pb-28">
                <h1 className="text-2xl font-semibold">答题计时示例</h1>
                <p className="text-slate-600">{hint}</p>

                {Array.from({ length: 30 }).map((_, i) => (
                    <p key={i} className="rounded-lg bg-white p-4 shadow-sm">
                        第 {i + 1} 题：这里是示例题目内容，用来让页面变长以便滚动。
                    </p>
                ))}
            </main>

            <ExamTimerButton
                onStatusChange={(s, ms) => {
                    setStatus(s);
                    setElapsed(ms);
                }}
                onFinish={(ms) => console.log("总用时(ms):", ms)}
            />
            
        </div>
    );
}
