export function NewQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M11 3.5H5.5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V9" />
            <path d="M15.5 2.5a1.414 1.414 0 0 1 2 2L10.5 11.5 8 12l.5-2.5 7-7Z" />
        </svg>
    );
}

export function DelQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M3.5 5.5h13" />
            <path d="M8 5.5V4a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1v1.5" />
            <path d="M5 5.5l.8 10a1.5 1.5 0 0 0 1.5 1.5h5.4a1.5 1.5 0 0 0 1.5-1.5l.8-10" />
            <path d="M8.5 9v4.5M11.5 9v4.5" />
        </svg>
    );
}

export function TransferQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M4 7h12" />
            <path d="M13 4l3 3-3 3" />
            <path d="M16 13H4" />
            <path d="M7 10l-3 3 3 3" />
        </svg>
    );
}

export function InfoQuizIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <circle cx="10" cy="10" r="7" />
            <path d="M10 9.5v4" />
            <circle cx="10" cy="6.8" r="0.5" fill="currentColor" stroke="none" />
        </svg>
    );
}

export function LogoutIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M10 3.5H5.5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2H10" />
            <path d="M15.5 10H7.5" />
            <path d="M12.5 7l3 3-3 3" />
        </svg>
    );
}

export function ChevronIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <path d="M7 4l6 6-6 6" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

export function OpenFolderIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path d="M2 6a2 2 0 012-2h5l2 2h5a2 2 0 012 2v6a2 2 0 01-2 2H4a2 2 0 01-2-2V6z" />
        </svg>
    );
}

export function ClosedFolderIcon() {
    return (
        <svg viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path d="M10.707 2.293a1 1 0 00-1.414 0l-7 7a1 1 0 001.414 1.414L 10 4.414l6.293 6.293a1 1 0 001.414-1.414l-7-7z" />
            <path d="M3 9a2 2 0 012-2h10a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2V9z" />
        </svg>
    );
}

export const PenIcon = () => (
    <svg xmlns="http://w3.org" fill="none" viewBox="0 0 24 24" strokeWidth="2" stroke="currentColor" className="w-5 h-5">
        <path strokeLinecap="round" strokeLinejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L6.832 19.82a4.5 4.5 0 0 1-1.897 1.13l-2.685.8.8-2.685a4.5 4.5 0 0 1 1.13-1.897L16.863 4.487Zm0 0L19.5 7.125" />
    </svg>
);

export const ArrowIcon = ({ direction, className = 'w-5 h-5' }) => {
    const svgProps = {
        xmlns: 'http://w3.org',
        fill: 'none',
        viewBox: '0 0 24 24',
        strokeWidth: '2',
        stroke: 'currentColor',
        className: className,
        strokeLinecap: 'round',
        strokeLinejoin: 'round',
    };
    switch (direction) {
        case 'L': // 左箭头
            return (<svg {...svgProps}> <path d="M15.75 19.5 8.25 12l7.5-7.5" /> </svg>);
        case 'R': // 右箭头
            return (<svg {...svgProps}> <path d="M8.25 4.5l7.5 7.5-7.5 7.5" /> </svg>);
        case 'U': // 上箭头
            return (<svg {...svgProps}> <path d="M4.5 15.75L12 8.25l7.5 7.5" /> </svg>);
        case 'D': // 下箭头
            return (<svg {...svgProps}> <path d="M19.5 8.25l-7.5 7.5-7.5-7.5" /> </svg>);
        default:
            return null;
    }
};

export const BookmarkIcon = ({ index, bookmarked }) => {
    const markedColor = bookmarked.includes(index) ? "#2F80ED" : "#FFFFFF"
    return (
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" width="256" height="256">
            <title>书签 Bookmark</title>
            <desc>极简风格的蓝色书签图标，带有星标、层叠效果与装饰性闪光</desc>
            <path d="M91 39h110a15 15 0 0 1 15 15v157l-70-43-70 43V54a15 15 0 0 1 15-15z" fill="#EAF0F8" />
            <path d="M67 27h110a15 15 0 0 1 15 15v177l-70-45-70 45V42a15 15 0 0 1 15-15z" fill="#FFFFFF" stroke="#172B4D" strokeWidth="6" strokeLinejoin="round" />
            <path d="M67 42a15 15 0 0 1 15-15h80a15 15 0 0 1 15 15v139l-55-35-55 35z" fill={markedColor} />
            <path d="M67 42a15 15 0 0 1 15-15h80a15 15 0 0 1 15 15v139l-55-35-55 35z" fill="none" stroke="#172B4D" strokeWidth="6" strokeLinejoin="round" />
            <path d="M122 65l8 16 18 3-13 13 3 18-16-9-16 9 3-18-13-13 18-3z" fill="#FFFFFF" stroke="#172B4D" strokeWidth="4" strokeLinejoin="round" />
            <path d="M122 71l6 12 13 2-10 10 2 13-11-6-11 6 2-13-10-10 13-2z" fill="#FFFFFF" />
        </svg>
    )
};

export const RatingIcon = ({ value = 0 }) => {
    const rating = Math.min(5, Math.max(0, Math.round(value)));
    const isActive = rating > 0;
    const scale = rating <= 1 ? 1 : 1 + (rating - 1) * 0.1;   // 可调：0.12
    const fontSize = rating === 0 ? 0 : 45;                   // 可调：数字字号

    // 星星包围盒（含 translate(0 38) 与描边余量）
    const VB = { x: 50, y: 47, w: 156, h: 156 };              // 可调：收紧 viewBox 放大星星

    // 以星星中心缩放
    const cx = 128;
    const cy = 99 + 38; // 

    const priorityColors = {
        2: '#1E6FF9', // 蓝 —— 与黄互补，对比强
        3: '#0EAF6E', // 绿 —— 冷暖对比，清晰
        4: '#7A3FF2', // 紫 —— 色相远，醒目
        5: '#EE2F2F', // 红 —— 最重、最警示，且与黄对比强
    };

    return (
        <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox={`${VB.x} ${VB.y} ${VB.w} ${VB.h}`}
            width={VB.w * scale}
            height={VB.h * scale}
        >
            <title>星级评分 Rating</title>
            <desc>星评分图标，当前评分 {rating}</desc>
            <g transform={`translate(${cx} ${cy}) scale(${scale}) translate(${-cx} ${-cy})`}>
                <g transform="translate(0 38)">
                    <path
                        d="M128 29 L145 65 L185 71 L156 99 L163 139 L128 120 L93 139 L100 99 L71 71 L111 65 Z"
                        fill={isActive ? '#F2B84B' : '#C1C7D0'}
                        stroke="#172B4D"
                        strokeWidth="1"
                        strokeLinejoin="round"
                    />
                    {(isActive && rating != 1) && (
                        <text
                            x={128}
                            y={92 + fontSize * 0.35}
                            textAnchor="middle"
                            fontSize={fontSize}
                            fill={priorityColors[rating]}
                            fontFamily="'Avenir Next', 'Futura', 'Century Gothic', 'Helvetica Neue', sans-serif"
                            fontStyle="italic"
                            style={{ userSelect: 'none' }}
                        >
                            {rating}
                        </text>
                    )}
                </g>
            </g>
        </svg>
    );
};

export const NoteIcon = () => (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" width="256" height="256">
        <title>笔记 Note</title>
        <desc>极简风格的笔记本与笔图标</desc>
        <rect x="43" y="35" width="156" height="188" rx="18" fill="#EAF0F8" />
        <rect x="35" y="27" width="156" height="188" rx="18" fill="#FFFFFF" stroke="#172B4D" strokeWidth="6" />
        <path d="M35 68h156" fill="none" stroke="#172B4D" strokeWidth="6" />
        <circle cx="59" cy="48" r="5" fill="#2F80ED" />
        <circle cx="89" cy="48" r="5" fill="#2F80ED" />
        <circle cx="119" cy="48" r="5" fill="#2F80ED" />
        <circle cx="149" cy="48" r="5" fill="#2F80ED" />
        <circle cx="58" cy="96" r="4" fill="#2F80ED" />
        <path d="M73 96h82" stroke="#B7C4D8" strokeWidth="6" strokeLinecap="round" />
        <circle cx="58" cy="124" r="4" fill="#2F80ED" />
        <path d="M73 124h68" stroke="#B7C4D8" strokeWidth="6" strokeLinecap="round" />
        <circle cx="58" cy="152" r="4" fill="#2F80ED" />
        <path d="M73 152h78" stroke="#B7C4D8" strokeWidth="6" strokeLinecap="round" />
        <path d="M55 181c18-15 31-15 42-2 9 10 19 10 29 0" fill="none" stroke="#F2B84B" strokeWidth="5" strokeLinecap="round" />
        <g transform="translate(18, -25) rotate(35 145 130)">
            <rect x="145" y="78" width="24" height="105" rx="10" fill="#2F80ED" stroke="#172B4D" strokeWidth="5" />
            <path d="M145 91h24" stroke="#8FC3FF" strokeWidth="5" strokeLinecap="round" />
            <path d="M145 178l12 20 12-20z" fill="#FFFFFF" stroke="#172B4D" strokeWidth="5" strokeLinejoin="round" />
            <path d="M157 198l-3 8 6-8" fill="#172B4D" />
            <path d="M145 78h24l-5-15h-14z" fill="#172B4D" />
            <path d="M169 83h8" stroke="#172B4D" strokeWidth="5" strokeLinecap="round" />
        </g>
        <path d="M207 48v12M201 54h12" stroke="#F2B84B" strokeWidth="5" strokeLinecap="round" />
        <path d="M215 190v9M210.5 194.5h9" stroke="#F2B84B" strokeWidth="4" strokeLinecap="round" />
    </svg>
);

export const AiHelpIcon = () => (
    <svg xmlns="http://w3.org" viewBox="0 0 256 256" width="256" height="256">
        <title>咨询AI Consult AI</title>
        <desc>极简风格的AI咨询、对话图标</desc>
        <path d="M48 178c0 10 8 18 18 18h110l38 32v-32c10 0 18-8 18-18V66c0-10-8-18-18-18H66c-10 0-18 8-18 18z" fill="#EAF0F8" />
        <path d="M40 170c0 10 8 18 18 18h110l38 32v-32c10 0 18-8 18-18V58c0-10-8-18-18-18H58c-10 0-18 8-18 18z" fill="#FFFFFF" stroke="#172B4D" strokeWidth="6" strokeLinejoin="round" />
        <text x="65" y="145" fontFamily="'Segoe UI', Roboto, Helvetica, Arial, sans-serif" fontWeight="900" fontSize="70" fill="#2F80ED">AI</text>
        <circle cx="155" cy="100" r="4" fill="#B7C4D8" />
        <circle cx="170" cy="100" r="4" fill="#B7C4D8" />
        <circle cx="185" cy="100" r="4" fill="#B7C4D8" />
        <path d="M148 123h32" stroke="#B7C4D8" strokeWidth="5" strokeLinecap="round" />
        <g transform="translate(140, 45) rotate(25 30 30)">
            <path d="M30 0l8 22 22 8-22 8-8 22-8-22-22-8 22-8z" fill="#F2B84B" stroke="#172B4D" strokeWidth="5" strokeLinejoin="round" />
            <circle cx="48" cy="12" r="3" fill="#8FC3FF" />
        </g>
        <path d="M25 210v8M21 214h8" stroke="#F2B84B" strokeWidth="4" strokeLinecap="round" />
    </svg>
);