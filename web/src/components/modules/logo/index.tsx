import { useId } from 'react';

// Logo 渲染 Octopus Roam 标识：戴牛仔帽、举着指南针的章鱼。
export default function Logo({ size = 48 }: { size?: number | string }) {
    const clipId = useId();
    const line = { fill: 'none', stroke: 'currentColor', strokeWidth: 6, strokeLinecap: 'round', strokeLinejoin: 'round' } as const;
    return (
        <svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg" width={size} height={size} className="text-primary">
            <defs>
                <clipPath id={clipId}>
                    <path transform="translate(-3 -4) rotate(-10 50 30)" d="M2 26 Q6 36 20 33 Q50 41 80 33 Q94 36 98 26 L160 26 V200 H-60 V26 Z" />
                </clipPath>
            </defs>
            <g transform="translate(8 17) scale(0.74)">
                <path {...line} clipPath={`url(#${clipId})`} d="M20 90 Q30 90 30 83 Q30 80 27.88 77.88 C25 75 15 65 15 50 C15 30 30 15 50 15 C70 15 85 30 85 50 C85 65 75 75 72.12 77.88 Q70 80 70 83 Q70 90 80 90 C92 90 96 78 103 78 A14 14 0 1 0 103 50 A14 14 0 1 0 103 78" />
                <path {...line} d="M43 77 L43 85 C43 87.76 40.76 90 38 90" />
                <path {...line} d="M57 77 L57 85 C57 87.76 59.24 90 62 90" />
                <path {...line} strokeWidth={4.5} d="M99 68 L108 59 M102 59 L108 59 L108 65" />
                <g transform="translate(-3 -4) rotate(-10 50 30)">
                    <path {...line} d="M27 32 C26 12 33 1 40 4 Q50 9 60 4 C67 1 74 12 73 32" />
                    <path {...line} strokeWidth={3.5} d="M28 24 Q50 29 72 24" />
                    <path {...line} d="M2 26 Q6 36 20 33 Q50 41 80 33 Q94 36 98 26" />
                </g>
            </g>
        </svg>
    );
}
