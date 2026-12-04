import { useState } from "react";

// 固定在视口右下角的按钮：
// fixed        -> 相对浏览器视口定位，不随页面滚动
// bottom-6     -> 距离视口底部 1.5rem（24px）
// right-6      -> 距离视口右侧 1.5rem（24px）
// z-50         -> 保证始终浮在内容上方
function FixedCornerButton({ onClick }) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="fixed bottom-6 right-6 z-50 rounded-full bg-indigo-600 px-5 py-3 text-sm font-medium text-white shadow-lg transition hover:bg-indigo-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:ring-offset-2 active:scale-95"
        >
            联系我们
        </button>
    );
}

export default function App() {
    const [count, setCount] = useState(0);

    return (
        <div className="min-h-screen bg-slate-50 text-slate-800">
            <main className="mx-auto max-w-2xl space-y-4 p-6">
                <h1 className="text-2xl font-semibold">固定按钮示例</h1>
                <p className="text-slate-600">
                    向下滚动页面，或者缩放浏览器窗口，右下角的按钮始终与视口底部、右侧保持固定距离。
                    已点击 {count} 次。
                </p>

                {/* 用大量内容撑出滚动条，便于演示 */}
                {Array.from({ length: 30 }).map((_, i) => (
                    <p key={i} className="rounded-lg bg-white p-4 shadow-sm">
                        这是第 {i + 1} 段示例内容，用来让页面变长。
                    </p>
                ))}
            </main>

            <FixedCornerButton onClick={() => setCount((c) => c + 1)} />
        </div>
    );
}
