import { useState, useEffect } from "react"
import { useQuery } from "@tanstack/react-query"
import path from "path";
import { styles as tw } from "./styles.js";
import { cn, joinUrl } from "../../../utils/utils.js";
import { showSimpleInputModal } from "../utils/ShowSimpleInputModal.jsx";
import { showConfirmModal } from "../utils/ShowConfirmModal.jsx";
import { showWangEditorModal, makeUploadConfig } from "../utils/ShowWangEditorModal.jsx";
import { IP_SERVER_UPLOAD } from "../../../config.js";
import { useNatsFetch } from "../../../service_net/useNatsFetch.js";

export function QuizEditor_Group({
    user = "",
    quiz = "",
    group = "",
    setGroup = null,
    onGroupNewOk = null,
    onGroupDelOk = null,
    onGroupNewFail = null,
    onGroupDelFail = null,
    onGroupDelFatal = null,
    sig_submit = 0
}) {

    const { loading, connError,
        save_group_ref,
        fetch_group_ref,
        list_group,
        list_group_ref,
        delete_group_ref,
    } = useNatsFetch();

    const { data: LIST_GROUP = [], refetch: refetch_lg } = useQuery({
        queryKey: ['LIST_GROUP', user, quiz],
        queryFn: () => list_group(user, quiz),
        staleTime: 0,
        gcTime: 0,
    });

    const { data: LIST_GROUP_REF = [], refetch: refetch_lgr } = useQuery({
        queryKey: ['LIST_GROUP_REF', user, quiz],
        queryFn: () => list_group_ref(user, quiz),
        staleTime: 0,
        gcTime: 0,
    });

    const [listGroup, setListGroup] = useState(LIST_GROUP);
    const [listGroupRef, setListGroupRef] = useState(LIST_GROUP_REF);

    useEffect(() => {
        setListGroup(LIST_GROUP)
        setListGroupRef(LIST_GROUP_REF)
    }, [LIST_GROUP, LIST_GROUP_REF])

    useEffect(() => {
        (async () => {
            sig_submit && await refetch_lg()
            sig_submit && await refetch_lgr()
        })()
    }, [sig_submit])

    return (
        <div className="shrink-0 flex items-center gap-3 mt-5">

            <label className={cn(tw.label, "font-bold")}>类组</label>

            <select
                value={group}
                onChange={(e) => { setGroup(e.target.value) }}
                disabled={connError || loading || !quiz?.trim()}
                className={cn(tw.input, "w-75 rounded-sm disabled:opacity-50 disabled:cursor-not-allowed")}
            >
                <option value=''>选择题目类组</option>
                {LIST_GROUP?.sort().map((g) => (<option key={g} value={g} className="bg-green-100">{g}</option>))}
                {LIST_GROUP_REF?.filter((g) => !LIST_GROUP.includes(g)).sort().map((g) => (<option key={g} value={g} className="bg-blue-100">{g}</option>))}
                {listGroup?.filter((g) => !LIST_GROUP.includes(g) && !LIST_GROUP_REF.includes(g)).sort().map((g) => (<option key={g} value={g}>{g}</option>))}
            </select>

            <button
                disabled={!quiz?.trim()}
                className={cn(tw.button, tw.primaryButton, "bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed")}
                onClick={async () => {
                    let grp = await showSimpleInputModal({ title: "新建题目组", label: "" });
                    if (!grp) return
                    grp = grp.replace(/[\s-]+/g, '-');
                    if (listGroup?.includes(grp) || listGroupRef?.includes(grp)) { // 即便前端已经包含，也不可再添加
                        onGroupNewFail?.(`${grp} exists already`);
                        return;
                    }
                    setListGroup([grp, ...listGroup]); // 仅仅前端更改，后端未变
                    setGroup(grp); // Send 'Group' OUT
                }}
            >
                新建
            </button>

            <button onClick={async () => {
                const content = await fetch_group_ref(user, quiz, group)
                const dir_image = path.join(user, quiz, "GC", group, "image");
                const dir_video = path.join(user, quiz, "GC", group, "video");
                const result = await showWangEditorModal({
                    title: group,
                    defaultValue: content,
                    editorConfig: makeUploadConfig(joinUrl(IP_SERVER_UPLOAD), { dir_image, dir_video }),
                });
                if (result !== null) {
                    await save_group_ref(user, quiz, group, result.html);
                    await refetch_lg();
                    await refetch_lgr();
                }
            }}
                disabled={!quiz?.trim() || !group.trim()}
                className={cn(tw.button, tw.primaryButton, "bg-blue-500 disabled:opacity-50 disabled:cursor-not-allowed")}
            >
                编辑
            </button>

            <button
                onClick={
                    async () => {
                        if (await showConfirmModal({ title: "Deleting Group Reference ?", text: `${group}` })) {
                            if (LIST_GROUP?.includes(group)) {
                                onGroupDelFail?.(`${group} 被引用中, 不能删除`);
                                return;
                            }
                            try {
                                await delete_group_ref(user, quiz, group);
                                await refetch_lg();
                                await refetch_lgr();
                                setGroup(""); // Send 'Group' OUT
                                onGroupDelOk?.(`${group} 删除成功`);
                            } catch (err) {
                                onGroupDelFatal?.(`${group} 删除失败`);
                            }
                        }
                    }
                }
                disabled={!quiz?.trim() || !group.trim()}
                className={cn(tw.button, tw.primaryButton, " ml-auto bg-red-500 disabled:opacity-50 disabled:cursor-not-allowed")}
            >
                删除
            </button>

        </div>
    )
}