import { cn } from "../../../utils/utils.js";

export const styles = {

    app: "p-[24px] font-[family-name:system-ui,-apple-system,sans-serif] max-w-[800px] m-auto",

    title: "text-[20px] font-semibold mb-[16px]",

    input: cn(
        "box-border h-10 align-middle text-sm mr-[5px] p-[5px] py-0",
        "inline-flex items-center justify-center",
        "leading-[normal]",
    ),

    fetchBtn: (canFetch) => cn(
        "px-3 py-3 bg-[#0070f3] text-white border-none rounded-md cursor-pointer opacity-100",
        !canFetch && "cursor-not-allowed opacity-60",
    ),

    container: "max-w-[800px] my-0 mx-auto p-[24px] font-[family-name:system-ui,-apple-system,sans-serif]",

    input: cn(
        "box-border w-45 h-10 align-middle text-sm mr-[5px] p-[5px] py-0",
        "inline-flex items-center justify-center",
        "leading-[normal]",
    ),

    title: "text-[20px] font-semibold mb-[16px]",

    label: "text-[15px] font-medium mt-[8px] mb-[8px] text-[#374151]",

    textarea: cn(
        "w-full box-border py-[8px] px-[10px] text-[14px]",
        "border border-solid border-[#d1d5db] rounded-[6px]",
        "resize-y font-[family-name:inherit]",
    ),

    optionsList: "flex flex-col gap-[8px]",

    optionRow: "flex items-center gap-[8px]",

    optionIndex: "w-[20px] text-[14px] font-semibold text-[#6b7280] text-center",

    optionInput: cn(
        "flex-1 box-border py-[6px] px-[10px] text-[15px] h-9",
        "border border-solid border-[#d1d5db] rounded-[6px]",
        "disabled:bg-gray-100 disabled:cursor-not-allowed disabled:text-gray-400"
    ),

    checkLabel: (disabled) => cn(
        "flex items-center text-[13px] whitespace-nowrap text-[#374151]",
        disabled && "text-[#9ca3af] cursor-not-allowed"
    ),

    message: "mt-[12px] text-[13px] text-[#15803d]",

    buttonRow: "flex gap-[12px] mt-[20px]",

    button: "py-[8px] px-[12px] text-[14px] rounded-[6px] border-none cursor-pointer",

    primaryButton: "bg-[#2563eb] text-white",

    secondaryButton: "bg-[#e5e7eb] text-[#111827]",
};
