import { useCallback, useState } from "react";

/**
 * 简化版左侧导航栏（树形结构）
 *
 * 与完整版的区别：
 *   - 没有拖拽调宽、没有隐藏/展开按钮、没有 Ctrl+B 快捷键
 *   - 宽高 100% 填满父容器；父容器的显示/隐藏、拖拽调宽会自然作用在本组件上
 *
 * 依赖：react、tailwindcss
 *
 * 树数据结构：
 *   { id: string, label: string, children?: Node[] }
 *   没有 children（或为空数组）的节点即叶节点，点击会触发 onSelect(node)
 *
 * Props（与完整版保持一致，其中布局相关的几项仅为兼容保留，不再生效）:
 *   data                 树数据 Node[]
 *   title                标题（可选）
 *   selectedId           当前选中的叶节点 id（受控；不传则组件内部管理）
 *   onSelect(node)       点击叶节点回调
 *   defaultExpandedIds   默认展开的分支节点 id 数组
 */
export default function SidebarLite({
    data = [],
    title = "导航",
    selectedId: selectedIdProp,
    onSelect,
    defaultExpandedIds = [],
    //
    renderCtxQuizLeaf = null,
}) {
    /* ---------- 树：展开 / 选中 ---------- */
    const [expanded, setExpanded] = useState(() => new Set(defaultExpandedIds));
    const toggle = useCallback((id) => {
        setExpanded((prev) => {
            const next = new Set(prev);
            next.has(id) ? next.delete(id) : next.add(id);
            return next;
        });
    }, []);

    const [innerSelected, setInnerSelected] = useState(null);
    const selectedId = selectedIdProp ?? innerSelected;
    const handleSelect = useCallback(
        (node) => {
            setInnerSelected(node.id);
            onSelect?.(node);
        },
        [onSelect]
    );

    return (
        // w-full / h-full：完全占满父容器；min-w-0 让它在父容器被压窄时能正常收缩
        <aside
            aria-label={title}
            className="flex h-full w-full min-w-0 flex-col overflow-hidden py-1.5 bg-slate-100 text-slate-700"
        >
            <nav className="min-h-0 flex-1 overflow-y-auto px-2 pb-4">
                <ul role="tree" className="space-y-px">
                    {data.map((node) => (
                        <TreeNode
                            key={node.id}
                            node={node}
                            depth={0}
                            expanded={expanded}
                            toggle={toggle}
                            selectedId={selectedId}
                            onSelect={handleSelect}
                            //
                            renderCtxQuizLeaf={renderCtxQuizLeaf}
                        />
                    ))}
                </ul>
            </nav>
        </aside>
    );
}

/* ---------- 递归树节点 ---------- */
function TreeNode({ node, depth, expanded, toggle, selectedId, onSelect, renderCtxQuizLeaf = null }) {
    const isBranch = Array.isArray(node.children) && node.children.length > 0;
    const isOpen = isBranch && expanded.has(node.id);
    const isSelected = !isBranch && selectedId === node.id;

    return (
        <li role="none">
            <button
                type="button"
                role="treeitem"
                aria-expanded={isBranch ? isOpen : undefined}
                aria-selected={isBranch ? undefined : isSelected}
                onClick={() => (isBranch ? toggle(node.id) : onSelect(node))}
                style={{ paddingLeft: 8 + depth * 16 }} // 每层缩进 16px
                className={`flex w-full cursor-pointer items-center gap-1 rounded py-1.5 pr-2 text-left text-sm focus-visible:outline focus-visible:outline-blue-500
                    ${isSelected
                        ? "bg-blue-100 font-medium text-blue-800"
                        : isBranch
                            ? "font-medium text-slate-800 hover:bg-slate-200/70"
                            : "hover:bg-slate-200/70"
                    }`}
            >

                <div className="flex items-center w-full gap-1">
                    <span className="inline-flex h-4 w-4 shrink-0 items-center justify-center leading-none -mt-1">
                        {isBranch ? (isOpen ? "📂" : "📁") : (isSelected ? "📝" : "📄")}
                    </span>
                    <span className="truncate leading-normal">{node.label}</span>
                </div>

                {!isBranch && renderCtxQuizLeaf?.({ quiz: node.id })}

            </button>

            {isOpen && (
                <ul role="group">
                    {node.children.map((child) => (
                        <TreeNode
                            key={child.id}
                            node={child}
                            depth={depth + 1}
                            expanded={expanded}
                            toggle={toggle}
                            selectedId={selectedId}
                            onSelect={onSelect}
                            //
                            renderCtxQuizLeaf={renderCtxQuizLeaf}
                        />
                    ))}
                </ul>
            )}
        </li>
    );
}

/* ---------- 内联图标（避免引入图标库） ---------- */
// function ChevronIcon({ className }) {
//     return (
//         <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2" className={className} aria-hidden="true">
//             <path d="M7 4l6 6-6 6" strokeLinecap="round" strokeLinejoin="round" />
//         </svg>
//     );
// }

// function OpenFolderIcon({ className }) {
//     return (
//         <svg viewBox="0 0 20 20" fill="currentColor" className={className} aria-hidden="true">
//             <path d="M2 6a2 2 0 012-2h5l2 2h5a2 2 0 012 2v6a2 2 0 01-2 2H4a2 2 0 01-2-2V6z" />
//         </svg>
//     );
// }

// function ClosedFolderIcon({ className }) {
//     return (
//         <svg viewBox="0 0 20 20" fill="currentColor" className={className} aria-hidden="true">
//             <path d="M10.707 2.293a1 1 0 00-1.414 0l-7 7a1 1 0 001.414 1.414L 10 4.414l6.293 6.293a1 1 0 001.414-1.414l-7-7z" />
//             <path d="M3 9a2 2 0 012-2h10a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2V9z" />
//         </svg>
//     );
// }
