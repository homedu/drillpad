import { useState, useEffect } from "react";
import { useLocation, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { buildTree } from "../../utils/utils.js";
import { useAlert } from "./utils/alert/useAlert.js";
import { AlertBanner } from "./utils/alert/AlertBanner.jsx";
import { showSimpleInputModal } from "./utils/ShowSimpleInputModal.jsx";
import { useNatsFetch } from "../../service_net/useNatsFetch.js";
import { showConfirmModal } from "./utils/ShowConfirmModal.jsx";
import { showFloatingWindow } from "./utils/ShowFloatingWindow.jsx";
import { ContextMenu } from "./utils/ContextMenu.jsx";
import SidebarLite from "./components/SidebarLite";
import AccordionSidebar from "./components/AccordionSidebar";
import QuizPage from './components/QuizPage';
import QuizEditor from "./components/QuizEditor";

// SIDEBAR 树数据：有 children 的是分支（点击折叠/展开），没有的是叶节点（点击触发 onSelect）
// const treeData = [
//     {
//         id: "guide",
//         label: "入门指南",
//         children: [
//             { id: "guide/install", label: "安装" },
//             { id: "guide/quickstart", label: "快速开始" },
//         ],
//     },
//     {
//         id: "components",
//         label: "组件",
//         children: [
//             { id: "components/button", label: "Button 按钮" },
//             {
//                 id: "components/form",
//                 label: "表单",
//                 children: [
//                     { id: "components/form/input", label: "Input 输入框" },
//                     { id: "components/form/select", label: "Select 选择器" },
//                 ],
//             },
//         ],
//     },
//     {
//         id: "changelog",
//         label: "更新日志"
//     }, // 顶层叶节点也可以
// ];

// 通用的"下一级选择列表"。项目里换成需要的组件
function ItemList({ items, selected, onPick }) {
    return (
        <ul className="m-0 list-none p-0">
            {items.map((it) => (
                <li key={it} className="m-0 p-0">
                    <button
                        type="button"
                        onClick={() => onPick(it)}
                        className={`m-0 box-border block h-6 w-full cursor-pointer appearance-none truncate border-0 pl-8 pr-2 text-left text-[13px] leading-6 focus:outline-none focus-visible:outline-1 focus-visible:-outline-offset-1 focus-visible:outline-[#007fd4] ${selected === it
                            ? "bg-[#094771] text-white"
                            : "bg-transparent text-[#cccccc] hover:bg-[#2a2d2e]"
                            }`}
                    >
                        {it}
                    </button>
                </li>
            ))}
        </ul>
    );
}

export default function App() {
    const location = useLocation();
    const navigate = useNavigate();
    const { alertState, showAlert, hideAlert } = useAlert(3000);
    const { connError, list_quiz, new_quiz, delete_quiz, count_qa } = useNatsFetch();
    const [sidebarOpen, setSidebarOpen] = useState(undefined);
    const [sidebarDisable, setSidebarDisable] = useState(false);
    const [user, setUser] = useState(location.state?.username ?? "");
    const [mode, setMode] = useState("QUIZ");

    // 挂载后立即用 replace: true 覆盖当前历史记录，清空 state
    useEffect(() => {
        const navEntry = performance.getEntriesByType('navigation')[0];
        if (navEntry?.type === 'reload' && location.state) {
            navigate("/", { replace: true });
        }
        if (location.state) {
            navigate(location.pathname + location.search, { replace: true, state: null });
        }
    }, [location, navigate]);

    useEffect(() => {
        if (connError) showAlert(`⚠️ NATS 连接异常，功能不可用：${connError.message}`)
    }, [connError])

    const [quizList, setQuizList] = useState([]);
    const [quizTree, setQuizTree] = useState([]);
    const [quiz, setQuiz] = useState(null);

    useEffect(() => {
        if (!user) {
            showAlert('⚠️ 无效用户, 跳转至登录页...')
            navigate('/'); // 刷新后，user 会变成 undefined，可在此做兜底处理
        }
        if (user?.part(-1) === "editor" || user?.part(-1) === "EDITOR") {
            setMode("EDITOR");
            setUser(user.replace(/\/editor$/, ""));
            return;
        }
        (async () => { setQuizList(await list_quiz(user)); })()
    }, [user]);

    useEffect(() => {
        setQuizTree(buildTree(quizList))
    }, [quizList])

    function SlotCtxQuizLeaf({ quiz }) {
        const [menu, setMenu] = useState(null); // { x, y } | null
        const handleClick = (e) => {
            e.stopPropagation(); // 阻止事件冒泡到父元素，避免触发折叠/展开
            if (menu) return setMenu(null);
            const r = e.currentTarget.getBoundingClientRect();
            setMenu({ x: r.left, y: r.bottom + 4 });
        };
        const items = [
            {
                label: 'Info',
                icon: InfoQuizIcon(),
                onClick: async () => {
                    if (quiz == null || quiz?.length === 0) return
                    const qaCount = await count_qa(user, quiz);
                    showFloatingWindow(
                        (
                            <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'center' }}>
                                <thead>
                                    <tr style={{ backgroundColor: '#f5f5f5', borderBottom: '1px solid #ddd' }}>
                                        <th style={{ padding: '8px' }}>Questions</th>
                                        <th style={{ padding: '8px' }}>Correct</th>
                                        <th style={{ padding: '8px' }}>Incorrect</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        <td style={{ padding: '8px', fontWeight: 'bold' }}>{qaCount.question_count}</td>
                                        <td style={{ padding: '8px', color: 'green', fontWeight: 'bold' }}>{qaCount.correct_count}</td>
                                        <td style={{ padding: '8px', color: 'red', fontWeight: 'bold' }}>{qaCount.incorrect_count}</td>
                                    </tr>
                                </tbody>
                            </table>
                        ),
                        {
                            title: `Quiz Info: ${quiz}`,
                            modal: true,
                            width: 400,
                            height: 200,
                        }
                    )
                }
            },
            {
                label: 'Transfer',
                icon: TransferQuizIcon(),
                onClick: async () => {
                    if (quiz == null || quiz?.length === 0) return

                }
            },
            {
                label: 'Delete',
                icon: DelQuizIcon(),
                onClick: async () => {
                    if (quiz == null || quiz?.length === 0) return
                    if (await showConfirmModal({ title: "Deleting Quiz?", text: `${quiz}` })) {
                        const c = await count_qa(user, quiz, "question_count")
                        if (c > 0) {
                            showAlert('非空题库不可删除', 'warning')
                            return
                        }
                        await delete_quiz(user, quiz);
                        setQuiz(null);
                        setQuizList(await list_quiz(user));
                    }
                }
            },
        ];
        return (
            <div
                className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-xs font-semibold uppercase cursor-pointer"
                onClick={handleClick}>
                ...
                {menu && (<ContextMenu x={menu.x} y={menu.y} items={items} onClose={() => setMenu(null)} />)}
            </div>
        );
    }

    function SlotCtxUserBadge({ user = "" }) {
        const [menu, setMenu] = useState(null); // { x, y } | null
        const handleClick = (e) => {
            // 再次点击按钮时：mousedown 已先关闭菜单，这里避免立刻重新打开
            if (menu) return setMenu(null);
            const r = e.currentTarget.getBoundingClientRect();
            setMenu({ x: r.left, y: r.bottom + 4 });
        };
        const items = [
            // {
            //     label: '复制链接',
            //     onClick: async () => {
            //         await navigator.clipboard.writeText(location.href);
            //         alert('链接已复制');
            //     },
            // },
            // { divider: true },
            {
                label: 'Logout',
                icon: LogoutIcon(),
                onClick: async () => {
                    if (await showConfirmModal({ title: "Logout ?" })) {
                        navigate('/')
                    }
                }
            },
        ];
        return (
            <div
                className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-slate-800 text-xs font-semibold text-white uppercase cursor-pointer"
                onClick={handleClick}>
                {user?.trim()?.charAt(0) || "U"}
                {menu && (
                    <ContextMenu x={menu.x} y={menu.y} items={items} onClose={() => setMenu(null)} />
                )}
            </div>
        );
    }

    function SlotCtxSection({ sectionId }) {
        const [menu, setMenu] = useState(null); // { x, y } | null
        const handleClick = (e) => {
            e.stopPropagation(); // 阻止事件冒泡到父元素，避免触发折叠/展开
            if (menu) return setMenu(null);
            const r = e.currentTarget.getBoundingClientRect();
            setMenu({ x: r.left, y: r.bottom + 4 });
        };

        let items = [];
        switch (sectionId) {
            case "quiz":
                items = [
                    {
                        label: 'New Quiz',
                        icon: NewQuizIcon(),
                        onClick: async () => {
                            let qz = await showSimpleInputModal({ title: "新建题库名", label: "" });
                            if (!qz) return
                            // console.log(qz)
                            qz = qz.replace(/[\s-]+/g, '-');
                            await new_quiz(user, qz)
                            setQuiz(qz);
                            setQuizList(await list_quiz(user))
                        }
                    },
                ];
                break;

            case "note":
                items = [
                    {
                        label: 'Note Action',
                        onClick: async () => {
                            showAlert('Note Action Clicked', 'success')
                        }
                    },
                ];
                break;
        }

        return (
            <div
                className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-xs font-semibold uppercase cursor-pointer"
                onClick={handleClick}>
                ...
                {menu && (<ContextMenu x={menu.x} y={menu.y} items={items} onClose={() => setMenu(null)} />)}
            </div>
        );
    }

    ////////////////////////////////////////////////////////////////////////////////

    const [picked, setPicked] = useState(null); // 例：{ section: "quizzes", item: "项目 A" }
    const pick = (section) => (item) => setPicked({ section, item });
    const sel = (section) => (picked?.section === section ? picked.item : null);

    const sections = [
        {
            id: "quiz",
            title: "题库",
            content: (
                <SidebarLite
                    title="题库"
                    data={quizTree}
                    defaultExpandedIds={["components"]}
                    selectedId={quiz?.id}
                    onSelect={(node) => setQuiz(node)} // 在这里接路由，如 navigate(node.path)
                    // 
                    renderCtxQuizLeaf={mode === "EDITOR" ? (props) => <SlotCtxQuizLeaf {...props} /> : null}
                />
            ),
        },
        {
            id: "note",
            title: "笔记 - 不可用",
            content: (
                <ItemList items={["项目 A", "项目 B", "项目 C"]} selected={sel("notes")} onPick={pick("notes")} />
            ),
        },
        {
            id: "file",
            title: "文件 - 不可用",
            content: (
                <ItemList
                    items={Array.from({ length: 10 }, (_, i) => `文件 ${i + 1}.txt`)} // 内容多时面板内部自动滚动
                    selected={sel("files")}
                    onPick={pick("files")}
                />
            ),
        },
        {
            id: "setting",
            title: "设置 - 不可用",
            content: (
                <ItemList items={["外观", "快捷键", "账号"]} selected={sel("settings")} onPick={pick("settings")} />
            ),
        },
    ];

    ////////////////////////////////////////////////////////////////////////////////

    return (
        <>
            <AlertBanner alert={alertState} onClose={hideAlert} />

            {/* 关键布局：父容器 flex + 固定高度，右侧内容 flex-1 + min-w-0 */}
            <div className="flex h-screen w-screen overflow-hidden">
                <AccordionSidebar
                    title="导航"
                    sections={sections}
                    defaultActiveId="quiz"
                    open={sidebarOpen} // 控制展开状态
                    disablePanel={sidebarDisable} // 禁用展开按钮(外观)
                    // 想知道当前展开了哪个分区：onActiveChange={(id) => ...}
                    user={user}
                    SlotCtxUserBadge={< SlotCtxUserBadge user={user} />}
                    SlotCtxSecQuiz={mode === "EDITOR" ? <SlotCtxSection sectionId="quiz" /> : null}
                    SlotCtxSecNote={mode === "EDITOR" ? <SlotCtxSection sectionId="note" /> : null}
                />
                <main className="min-w-0 flex-1 overflow-auto pt-6 pr-6">
                    {
                        mode === "QUIZ" ?
                            (<QuizPage
                                user={user}
                                selectedQuiz={quiz?.id}
                                onQuestionsReady={() => { setSidebarOpen(false); setSidebarDisable(true) }}
                                onSubmitQuiz={() => { setSidebarOpen(undefined); setSidebarDisable(false) }}
                                onNoQuestions={() => { setSidebarOpen(undefined); setSidebarDisable(false) }}
                            />) :
                            (< QuizEditor
                                user={user}
                                selectedQuiz={quiz?.id}
                            />)
                    }
                </main>
            </div>
        </>
    );
}

function NewQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M11 3.5H5.5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V9" />
            <path d="M15.5 2.5a1.414 1.414 0 0 1 2 2L10.5 11.5 8 12l.5-2.5 7-7Z" />
        </svg>
    );
}

function DelQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M3.5 5.5h13" />
            <path d="M8 5.5V4a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1v1.5" />
            <path d="M5 5.5l.8 10a1.5 1.5 0 0 0 1.5 1.5h5.4a1.5 1.5 0 0 0 1.5-1.5l.8-10" />
            <path d="M8.5 9v4.5M11.5 9v4.5" />
        </svg>
    );
}

function TransferQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M4 7h12" />
            <path d="M13 4l3 3-3 3" />
            <path d="M16 13H4" />
            <path d="M7 10l-3 3 3 3" />
        </svg>
    );
}

function InfoQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <circle cx="10" cy="10" r="7" />
            <path d="M10 9.5v4" />
            <circle cx="10" cy="6.8" r="0.5" fill="currentColor" stroke="none" />
        </svg>
    );
}

function LogoutIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M10 3.5H5.5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2H10" />
            <path d="M15.5 10H7.5" />
            <path d="M12.5 7l3 3-3 3" />
        </svg>
    );
}

