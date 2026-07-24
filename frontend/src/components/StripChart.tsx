import {useMemo} from 'react'

type Props = {
    samples: number[]
    maxWatts?: number
    accent: string
}

const WIDTH = 600
const HEIGHT = 60

export default function StripChart({samples, maxWatts = 100, accent}: Props) {
    const points = useMemo(() => {
        if (samples.length < 2) return ''
        const n = samples.length
        return samples
            .map((w, i) => {
                const x = (i / (n - 1)) * WIDTH
                const y = HEIGHT - (Math.min(Math.max(w, 0), maxWatts) / maxWatts) * HEIGHT
                return `${x.toFixed(1)},${y.toFixed(1)}`
            })
            .join(' ')
    }, [samples, maxWatts])

    return (
        <svg className="strip-chart" viewBox={`0 0 ${WIDTH} ${HEIGHT}`} preserveAspectRatio="none">
            <line x1={0} y1={HEIGHT - 0.5} x2={WIDTH} y2={HEIGHT - 0.5} className="strip-baseline"/>
            {points && (
                <polyline className="strip-trace" style={{stroke: accent}} points={points}/>
            )}
        </svg>
    )
}
