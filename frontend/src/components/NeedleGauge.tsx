import {useMemo} from 'react'

type Props = {
    watts: number
    maxWatts?: number
    accent: string
}

const PIVOT = {x: 110, y: 118}
const R_OUTER = 96
const R_TICK_IN_MAJOR = 80
const R_TICK_IN_MINOR = 88
const R_LABEL = 66
const START_A = 200 // degrees: angle of the 0W tick
const END_A = -20 // degrees: angle of the maxWatts tick
const SWEEP = START_A - END_A // 220 degree total sweep

function angleForFraction(fraction: number) {
    return START_A - SWEEP * fraction
}

function pointOnArc(angleDeg: number, r: number) {
    const rad = (angleDeg * Math.PI) / 180
    return {
        x: PIVOT.x + r * Math.cos(rad),
        y: PIVOT.y - r * Math.sin(rad),
    }
}

function arcPath(r: number) {
    const start = pointOnArc(START_A, r)
    const end = pointOnArc(END_A, r)
    return `M ${start.x} ${start.y} A ${r} ${r} 0 1 1 ${end.x} ${end.y}`
}

export default function NeedleGauge({watts, maxWatts = 100, accent}: Props) {
    const fraction = Math.min(Math.max(watts / maxWatts, 0), 1)
    const needleDeg = -110 + 220 * fraction

    const minorStepW = 5
    const majorStepW = 20

    const ticks = useMemo(() => {
        const majors: {key: number; x1: number; y1: number; x2: number; y2: number; lx: number; ly: number; label: number}[] = []
        const minors: {key: number; x1: number; y1: number; x2: number; y2: number}[] = []
        for (let w = 0; w <= maxWatts; w += minorStepW) {
            const f = w / maxWatts
            const a = angleForFraction(f)
            const isMajor = w % majorStepW === 0
            const inner = pointOnArc(a, isMajor ? R_TICK_IN_MAJOR : R_TICK_IN_MINOR)
            const outer = pointOnArc(a, R_OUTER)
            if (isMajor) {
                const label = pointOnArc(a, R_LABEL)
                majors.push({key: w, x1: inner.x, y1: inner.y, x2: outer.x, y2: outer.y, lx: label.x, ly: label.y, label: w})
            } else {
                minors.push({key: w, x1: inner.x, y1: inner.y, x2: outer.x, y2: outer.y})
            }
        }
        return {majors, minors}
    }, [maxWatts])

    return (
        <svg className="needle-gauge" viewBox="0 0 220 130" role="img" aria-label={`${watts.toFixed(1)} watts`}>
            <path className="gauge-track" d={arcPath(R_OUTER)}/>
            <path
                className="gauge-fill"
                style={{stroke: accent}}
                d={arcPath(R_OUTER)}
                pathLength={100}
                strokeDasharray={`${fraction * 100} 100`}
            />
            {ticks.minors.map((t) => (
                <line key={`m${t.key}`} className="tick tick-minor" x1={t.x1} y1={t.y1} x2={t.x2} y2={t.y2}/>
            ))}
            {ticks.majors.map((t) => (
                <g key={`M${t.key}`}>
                    <line className="tick tick-major" x1={t.x1} y1={t.y1} x2={t.x2} y2={t.y2}/>
                    <text className="tick-label" x={t.lx} y={t.ly}>
                        {t.label}
                    </text>
                </g>
            ))}
            <line
                className="needle"
                style={{
                    stroke: accent,
                    transform: `rotate(${needleDeg}deg)`,
                    transformOrigin: `${PIVOT.x}px ${PIVOT.y}px`,
                }}
                x1={PIVOT.x}
                y1={PIVOT.y}
                x2={PIVOT.x}
                y2={PIVOT.y - 78}
            />
            <circle className="pivot" cx={PIVOT.x} cy={PIVOT.y} r={6}/>
        </svg>
    )
}
