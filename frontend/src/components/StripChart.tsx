import {useId, useMemo} from 'react'

type Props = {
    samples: number[]
    maxWatts?: number
    accent: string
}

const WIDTH = 600
const HEIGHT = 60

export default function StripChart({samples, maxWatts = 100, accent}: Props) {
    const gradientId = useId()

    const {points, areaPoints} = useMemo(() => {
        if (samples.length < 2) return {points: '', areaPoints: ''}
        const n = samples.length
        const coords = samples.map((w, i) => {
            const x = (i / (n - 1)) * WIDTH
            const y = HEIGHT - (Math.min(Math.max(w, 0), maxWatts) / maxWatts) * HEIGHT
            return [x, y] as const
        })
        const pts = coords.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' ')
        const area = `0,${HEIGHT} ${pts} ${WIDTH},${HEIGHT}`
        return {points: pts, areaPoints: area}
    }, [samples, maxWatts])

    return (
        <svg className="strip-chart" viewBox={`0 0 ${WIDTH} ${HEIGHT}`} preserveAspectRatio="none">
            <defs>
                <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="currentColor" stopOpacity="0.4"/>
                    <stop offset="100%" stopColor="currentColor" stopOpacity="0"/>
                </linearGradient>
            </defs>
            <g style={{color: accent}}>
                <line x1={0} y1={HEIGHT * 0.25} x2={WIDTH} y2={HEIGHT * 0.25} className="strip-grid"/>
                <line x1={0} y1={HEIGHT * 0.6} x2={WIDTH} y2={HEIGHT * 0.6} className="strip-grid"/>
                <line x1={0} y1={HEIGHT - 0.5} x2={WIDTH} y2={HEIGHT - 0.5} className="strip-baseline"/>
                {areaPoints && <polygon className="strip-area" points={areaPoints} fill={`url(#${gradientId})`}/>}
                {points && (
                    <polyline className="strip-trace" style={{stroke: 'currentColor'}} points={points}/>
                )}
            </g>
        </svg>
    )
}
