import { useCallback, useEffect, useRef, useState } from "react";

/**
 * 可隐藏 / 可拖拽调宽 / "手风琴式长条按钮" 左侧边栏（VSCode 暗色风格）
 *
 * 效果：侧边栏里是一排长条按钮。点击某个按钮后，
 *   - 该按钮及它上面的按钮停靠在顶部；
 *   - 它下面的按钮沉到底部；
 *   - 中间腾出的空间显示该按钮对应的内容（panel），可放下一级的选择列表。
 *   再次点击已展开的按钮则收起，此时所有按钮都紧凑排列在顶部。
 *
 * 依赖：react、tailwindcss（v3.2+ 或 v4）。不依赖 preflight。
 *
 * sections 数据：
 *   { id: string, title: string, icon?: ReactNode, content: ReactNode }
 *
 * Props:
 *   sections                 分区数组（顺序即按钮顺序）
 *   title                    不需要顶部标题时传 null
 *   activeId / onActiveChange(id|null)  受控的当前展开项（null = 全部收起）；不传则内部管理
 *   defaultActiveId          非受控时的初始展开项，默认第一项；传 null 则初始全部收起
 *   open / onOpenChange      受控显示/隐藏；defaultOpen 初始状态
 *   defaultWidth / minWidth / maxWidth  宽度设置，默认 260 / 180 / 480
 */
export default function AccordionSidebar({
    sections = [],
    title = "Explorer",
    activeId: activeIdProp,
    onActiveChange,
    defaultActiveId,
    open: openProp,
    onOpenChange,
    defaultOpen = true,
    defaultWidth = 260,
    minWidth = 180,
    maxWidth = 480,
    //
    disablePanel = false, // 禁用展开按钮
    user = "",
    SlotCtxUserBadge = null,
    SlotCtxSecQuiz = null,
    SlotCtxSecNote = null,
}) {
    /* ---------- 显示 / 隐藏 ---------- */
    const [openState, setOpenState] = useState(defaultOpen);
    const open = openProp ?? openState;
    const setOpen = useCallback(
        (v) => {
            if (openProp === undefined) setOpenState(v);
            onOpenChange?.(v);
        },
        [openProp, onOpenChange]
    );

    // Ctrl/Cmd + B 切换（不需要可删除）
    useEffect(() => {
        const onKey = (e) => {
            if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "b") {
                e.preventDefault();
                setOpen(!open);
            }
        };
        window.addEventListener("keydown", onKey);
        return () => window.removeEventListener("keydown", onKey);
    }, [open, setOpen]);

    /* ---------- 拖拽调宽 ---------- */
    const [width, setWidth] = useState(defaultWidth);
    const [dragging, setDragging] = useState(false);
    const dragRef = useRef({ startX: 0, startWidth: 0 });
    const clamp = (w) => Math.min(maxWidth, Math.max(minWidth, w));

    const onPointerDown = (e) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        dragRef.current = { startX: e.clientX, startWidth: width };
        setDragging(true);
    };
    const onPointerMove = (e) => {
        if (!dragging) return;
        setWidth(clamp(dragRef.current.startWidth + e.clientX - dragRef.current.startX));
    };
    const onPointerUp = () => setDragging(false);

    useEffect(() => {
        if (!dragging) return;
        const { userSelect, cursor } = document.body.style;
        document.body.style.userSelect = "none";
        document.body.style.cursor = "col-resize";
        return () => {
            document.body.style.userSelect = userSelect;
            document.body.style.cursor = cursor;
        };
    }, [dragging]);

    /* ---------- 当前展开的分区（最多一个；null 表示全部收起） ---------- */
    const [innerActive, setInnerActive] = useState(
        defaultActiveId === undefined ? sections[0]?.id ?? null : defaultActiveId
    );
    const activeId = activeIdProp !== undefined ? activeIdProp : innerActive;
    // 点击未展开的 -> 展开它；点击已展开的 -> 收起（activeId 变为 null）
    const toggleSection = (id) => {
        const next = id === activeId ? null : id;
        if (activeIdProp === undefined) setInnerActive(next);
        onActiveChange?.(next);
    };

    return (
        <div
            className={`relative box-border h-full shrink-0 ${dragging ? "" : "transition-[width] duration-200 ease-out"}`}
            style={{ width: open ? width : 0 }}
        >
            <aside
                aria-label={title ?? "侧边栏"}
                aria-hidden={!open}
                className={`box-border h-full overflow-hidden bg-[#252526] text-[#cccccc] ${open ? "" : "invisible"
                    } ${dragging ? "" : "transition-[visibility] duration-200"}`}
                style={{
                    fontFamily: 'system-ui, -apple-system, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif',
                }}
            >
                {/* 内层固定为当前宽度，动画过程中内容不会反复换行 */}
                <div
                    className="box-border flex h-full flex-col border-r border-[#1e1e1e]"
                    style={{ width }}
                >
                    {/* 顶部标题栏 + 隐藏按钮 */}
                    <div className="box-border flex h-8.75 shrink-0 items-center justify-between pl-5 pr-2">
                        {/* <span className="truncate text-[11px] uppercase tracking-wide text-[#bbbbbb]">
                            {title}
                        </span> */}
                        <div className="flex items-center gap-2.5 py-1.5 min-w-0">
                            {/* 左侧首字母圆形微章 */}
                            <span className="-ml-3">
                                {SlotCtxUserBadge}
                            </span>
                            {/* 右侧用户名 */}
                            <span className="font-mono text-xs font-semibold text-white tracking-wider uppercase truncate">
                                {user}
                            </span>
                        </div>
                        <button
                            type="button"
                            onClick={() => setOpen(false)}
                            title="隐藏侧边栏 (Ctrl+B)"
                            aria-label="隐藏侧边栏"
                            className="m-0 flex cursor-pointer appearance-none items-center justify-center rounded border-0 bg-transparent p-1 text-[#c5c5c5] hover:bg-[#5a5d5e]/40 focus-visible:outline focus-visible:outline-[#007fd4]"
                        >
                            <PanelIcon />
                        </button>
                    </div>

                    {/* 分区列表：纵向 flex。 被点击的分区 flex-grow 从 0 变 1，占满剩余高度； 其它分区只剩 40px 的按钮条。DOM 顺序不变，所以上面的自然停在顶部，下面的自然沉到底部。 */}
                    <div className="box-border flex min-h-0 flex-1 flex-col overflow-hidden">
                        {sections.map((s) => {
                            const active = s.id === activeId;
                            return (
                                <section
                                    key={s.id}
                                    className="box-border flex min-h-10 flex-col overflow-hidden transition-[flex-grow] duration-200 ease-out"
                                    style={{ flexGrow: active ? 1 : 0, flexBasis: 0 }}
                                >
                                    <h2 className="m-0 p-0 text-inherit font-normal">
                                        <button
                                            type="button"
                                            id={`acc-btn-${s.id}`}
                                            aria-expanded={active}
                                            aria-controls={`acc-panel-${s.id}`}
                                            onClick={() => toggleSection(s.id)}
                                            className={`m-0 box-border flex h-10 w-full shrink-0 cursor-pointer appearance-none items-center gap-2 border-0 border-b border-t border-solid border-b-[#1e1e1e] border-t-[#1e1e1e] pl-3 pr-3 text-left text-[12px] font-semibold uppercase tracking-wide focus:outline-none focus-visible:outline focus-visible:-outline-offset-1 focus-visible:outline-[#007fd4] ${active
                                                ? "bg-[#37373d] text-white shadow-[inset_2px_0_0_#007fd4]"
                                                : "bg-[#2d2d30] text-[#bbbbbb] hover:bg-[#333337]"
                                                }`}
                                        >
                                            <div className="flex w-full items-center gap-2 truncate">
                                                <ChevronIcon className={`h-4 w-4 shrink-0 transition-transform duration-150 ${active ? "rotate-90" : ""}`} />
                                                {s.icon && (
                                                    <span className="flex h-4 w-4 shrink-0 items-center justify-center">
                                                        {s.icon}
                                                    </span>
                                                )}
                                                <span className="truncate">{s.title}</span>
                                            </div>

                                            {/* <span className="truncate" onClick={(e) => {
                                                e.stopPropagation();
                                                alert(`点击了...  ${s.title}`)
                                            }}>
                                                ...
                                            </span> */}

                                            {s.id === "quiz" && SlotCtxSecQuiz}
                                            {s.id === "note" && SlotCtxSecNote}

                                        </button>
                                    </h2>

                                    {/* 内容区：始终挂载（保留内部状态），未展开时隐藏且不可聚焦 */}
                                    <div
                                        id={`acc-panel-${s.id}`}
                                        role="region"
                                        aria-labelledby={`acc-btn-${s.id}`}
                                        className={`box-border min-h-0 flex-1 overflow-auto [scrollbar-color:#424242_transparent] scrollbar-thin ${active ? "" : "invisible"} transition-[visibility] duration-200`}
                                    >
                                        {s.content}
                                    </div>
                                </section>
                            );
                        })}
                    </div>
                </div>
            </aside>

            {/* 拖拽手柄：双击恢复默认宽度 */}
            {open && (
                <div
                    role="separator"
                    aria-orientation="vertical"
                    aria-label="调整侧边栏宽度"
                    onPointerDown={onPointerDown}
                    onPointerMove={onPointerMove}
                    onPointerUp={onPointerUp}
                    onPointerCancel={onPointerUp}
                    onDoubleClick={() => setWidth(defaultWidth)}
                    className={`absolute inset-y-0 -right-1 z-20 w-2 cursor-col-resize touch-none after:absolute after:inset-y-0 after:left-1/2 after:w-0.5 after:-translate-x-1/2 after:transition-colors after:delay-150 hover:after:bg-[#007fd4] ${dragging ? "after:bg-[#007fd4]" : ""}`}
                />
            )}

            {/* 隐藏后，左上角显示展开按钮 */}
            {!open && (
                <button
                    type="button"
                    disabled={disablePanel}
                    onClick={() => setOpen(true)}
                    title="展开侧边栏 (Ctrl+B)"
                    aria-label="展开侧边栏"
                    className="absolute left-2 top-2 z-20 m-0 flex cursor-pointer disabled:cursor-not-allowed appearance-none items-center justify-center
                             rounded border-0 bg-[#333333] p-1.5 text-[#cccccc] hover:bg-[#3c3c3c] focus-visible:outline focus-visible:outline-[#007fd4]"
                >
                    <PanelIcon />
                </button>
            )}
        </div>
    );
}

/* ---------- 内联图标 ---------- */
function ChevronIcon({ className }) {
    return (
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.4" className={className} aria-hidden="true">
            <path d="M6 4l4 4-4 4" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

function PanelIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.5" className="h-4 w-4" aria-hidden="true">
            <rect x="2.5" y="3.5" width="15" height="13" rx="1.5" />
            <path d="M8 3.5v13" />
        </svg>
    );
}
