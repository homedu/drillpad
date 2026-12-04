import { useEffect, useRef, useState } from "react";

/**
 * ExamTimerButton —— 固定在视口右下角的“答题计时”按钮，状态与计时逻辑全部内置。
 *
 * 用法：
 *   <ExamTimerButton onStart={...} onFinish={(ms) => ...} />
 *
 * Props（均可选）：
 *   onStart(): 开始计时时触发
 *   onFinish(elapsedMs): 结束计时时触发，参数为总用时（毫秒）
 *   onStatusChange(status, elapsedMs): 状态变化时触发，status 为 idle | running | finished
 *   labels: 覆盖按钮文案，如 { idle: "开始答题", running: "结束答题", finished: "重新开始" }
 *   className: 追加到按钮上的类名，可用来调整位置，如 "bottom-4 left-4"（需配合 positionClass 清空默认值）
 */

const DEFAULT_LABELS = {
    idle: "开始答题",
    running: "结束答题",
    finished: "重新开始",
};

const STYLES = {
    idle: "bg-indigo-600 hover:bg-indigo-700 focus-visible:ring-indigo-400",
    running: "bg-rose-600 hover:bg-rose-700 focus-visible:ring-rose-400",
    finished: "bg-emerald-600 hover:bg-emerald-700 focus-visible:ring-emerald-400",
};

// 毫秒 -> mm:ss（超过 1 小时显示 h:mm:ss）。同时导出，方便页面其它地方复用
export function formatTime(ms) {
    const total = Math.floor(ms / 1000);
    const h = Math.floor(total / 3600);
    const m = String(Math.floor((total % 3600) / 60)).padStart(2, "0");
    const s = String(total % 60).padStart(2, "0");
    return h > 0 ? `${h}:${m}:${s}` : `${m}:${s}`;
}

function StatusIcon({ status }) {
    if (status === "running") {
        return (
            <span className="relative flex h-2.5 w-2.5">
                <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-white/70 motion-reduce:animate-none" />
                <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-white" />
            </span>
        );
    }
    if (status === "finished") {
        return (
            <svg viewBox="0 0 20 20" className="h-4 w-4" fill="currentColor" aria-hidden="true">
                <path
                    fillRule="evenodd"
                    d="M16.7 5.3a1 1 0 010 1.4l-7.5 7.5a1 1 0 01-1.4 0L3.3 9.7a1 1 0 111.4-1.4l3.8 3.8 6.8-6.8a1 1 0 011.4 0z"
                    clipRule="evenodd"
                />
            </svg>
        );
    }
    return (
        <svg viewBox="0 0 20 20" className="h-4 w-4" fill="currentColor" aria-hidden="true">
            <path d="M6 4.5v11a1 1 0 001.5.86l9-5.5a1 1 0 000-1.72l-9-5.5A1 1 0 006 4.5z" />
        </svg>
    );
}

export default function ExamTimerButton({
    onStart,
    onFinish,
    onStatusChange,
    labels,
    className = "bottom-6 right-6", // 位置类，默认右下角
}) {
    const [status, setStatus] = useState("idle"); // idle | running | finished
    const [elapsed, setElapsed] = useState(0); // 毫秒
    const startRef = useRef(0);

    // 把最新的回调存进 ref，避免父组件每次渲染都触发 effect
    const onStatusChangeRef = useRef(onStatusChange);
    onStatusChangeRef.current = onStatusChange;

    // 运行中每 250ms 刷新一次；用时间戳差值计算，避免 setInterval 漂移
    useEffect(() => {
        if (status !== "running") return;
        const id = setInterval(() => {
            setElapsed(Date.now() - startRef.current);
        }, 250);
        return () => clearInterval(id);
    }, [status]);

    const change = (next, ms) => {
        setStatus(next);
        setElapsed(ms);
        onStatusChangeRef.current?.(next, ms);
    };

    const handleClick = () => {
        if (status === "running") {
            const finalMs = Date.now() - startRef.current; // 停止时取最终精确值
            change("finished", finalMs);
            onFinish?.(finalMs);
        } else {
            startRef.current = Date.now();
            change("running", 0);
            onStart?.();
        }
    };

    const text = { ...DEFAULT_LABELS, ...labels }[status];

    return (
        <button
            type="button"
            onClick={handleClick}
            className={`fixed z-50 flex items-center gap-3 rounded-full px-5 py-3 text-white shadow-lg transition cursor-pointer
                active:scale-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 ${STYLES[status]} ${className}`}
        >
            <StatusIcon status={status} />
            <span className="text-sm font-medium">{text}</span>
            {status !== "idle" && (
                <>
                    <span className="h-4 w-px bg-white/40" />
                    <span className="min-w-[3.5ch] text-sm tabular-nums">{formatTime(elapsed)}</span>
                </>
            )}
        </button>
    );
}
