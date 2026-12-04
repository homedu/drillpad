import { useLayoutEffect, useRef, useState } from 'react';

/* ============ 👇 后期微调边距就改这里(单位 px)============ */
const FIXED_RIGHT = 30;    // 距离浏览器左边界
const FIXED_BOTTOM = 80;  // 距离浏览器下边界
/* ======================================================== */

export function RadioGroup({
    name,
    options,
    value,
    onChange,
    disabled = false,
    vertical = false, // 是否竖向排列
    fixed = false,    // 是否固定在页面角落
}) {
    const containerRef = useRef(null);
    const itemRefs = useRef({});
    const [rect, setRect] = useState(null);   // 滑块位置与尺寸
    const [ready, setReady] = useState(false); // 首次定位不播放动画

    const measure = () => {
        const el = itemRefs.current[value];
        if (!el) return setRect(null);
        setRect({
            left: el.offsetLeft,
            top: el.offsetTop,
            width: el.offsetWidth,
            height: el.offsetHeight,
        });
    };

    useLayoutEffect(() => {
        measure();
        // 首次测量完成后,下一帧再开启过渡动画
        const id = requestAnimationFrame(() => setReady(true));
        return () => cancelAnimationFrame(id);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [value, options, vertical]);

    // 容器尺寸变化(换行、窗口缩放等)时重新定位
    useLayoutEffect(() => {
        if (!containerRef.current || typeof ResizeObserver === 'undefined') return;
        const ro = new ResizeObserver(measure);
        ro.observe(containerRef.current);
        return () => ro.disconnect();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [value]);

    const group = (
        <div
            ref={containerRef}
            role="radiogroup"
            className={`relative p-1 bg-slate-100 rounded-xl border border-slate-200/70 transition-opacity
                ${vertical ? 'inline-flex flex-col gap-1' : 'inline-flex flex-wrap gap-1'}
                ${disabled ? 'opacity-50 pointer-events-none select-none' : ''}`}
        >
            {/* 滑动高亮块 */}
            {rect && (
                <span
                    aria-hidden
                    className={`absolute rounded-lg bg-white shadow-sm pointer-events-none
                        ${ready ? 'transition-all duration-300 ease-out' : ''}`}
                    style={{
                        left: rect.left,
                        top: rect.top,
                        width: rect.width,
                        height: rect.height,
                    }}
                />
            )}

            {options.map((opt) => (
                <label
                    key={opt.value}
                    ref={(el) => (itemRefs.current[opt.value] = el)}
                    className={`relative z-10 select-none ${vertical ? 'w-full' : ''} ${disabled ? 'cursor-not-allowed' : 'cursor-pointer'
                        }`}
                >
                    <input
                        type="radio"
                        name={name}
                        value={opt.value}
                        checked={value === opt.value}
                        disabled={disabled}
                        onChange={() => !disabled && onChange?.(opt.value)}
                        className="peer sr-only"
                    />
                    <span
                        className="block px-3.5 py-1.5 text-sm font-medium rounded-lg text-slate-600 transition-colors duration-200
                        hover:text-slate-900
                        peer-checked:text-indigo-600
                        peer-focus-visible:ring-2 peer-focus-visible:ring-indigo-400"
                    >
                        {opt.label}
                    </span>
                </label>
            ))}
        </div>
    );

    if (!fixed) return group;

    return (
        <div
            className="fixed z-50"
            style={{ right: FIXED_RIGHT, bottom: FIXED_BOTTOM }}
        >
            {group}
        </div>
    );
}