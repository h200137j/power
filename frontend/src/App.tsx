import {useEffect, useState} from 'react'
import {GetPowerInfo} from '../wailsjs/go/main/App'
import {EventsOn} from '../wailsjs/runtime/runtime'
import {battery} from '../wailsjs/go/models'
import Nameplate from './components/Nameplate'
import NeedleGauge from './components/NeedleGauge'
import LcdReadout from './components/LcdReadout'
import StripChart from './components/StripChart'
import './App.css'

const MAX_WATTS = 50
const HISTORY_LEN = 90

function accentFor(status: string): string {
    if (status === 'Charging') return 'var(--copper)'
    if (status === 'Discharging') return 'var(--teal)'
    return 'var(--text-dim)'
}

function formatDuration(ns: number): string {
    if (!ns || ns <= 0) return '—'
    const totalMinutes = Math.round(ns / 1e9 / 60)
    const h = Math.floor(totalMinutes / 60)
    const m = totalMinutes % 60
    if (h === 0) return `${m}m`
    return `${h}h ${m}m`
}

export default function App() {
    const [info, setInfo] = useState<battery.Info | null>(null)
    const [history, setHistory] = useState<number[]>([])

    useEffect(() => {
        GetPowerInfo().then((initial) => {
            setInfo(initial)
            setHistory([initial.PowerW])
        })

        const unsubscribe = EventsOn('power:update', (data: battery.Info) => {
            setInfo(data)
            setHistory((prev) => {
                const next = [...prev, data.PowerW]
                return next.length > HISTORY_LEN ? next.slice(next.length - HISTORY_LEN) : next
            })
        })
        return unsubscribe
    }, [])

    if (!info) {
        return (
            <div className="stage">
                <div className="loading">Reading battery…</div>
            </div>
        )
    }

    const accent = accentFor(info.Status)
    const timeLabel =
        info.Status === 'Charging' ? 'Time to full' : info.Status === 'Discharging' ? 'Time left' : 'Time'

    return (
        <div className="stage">
            <div className="device">
                <span className="screw screw-tl"/>
                <span className="screw screw-tr"/>
                <span className="screw screw-bl"/>
                <span className="screw screw-br"/>

                <Nameplate
                    model={info.ModelName}
                    serial={info.SerialNumber}
                    status={info.Status}
                    capacityPct={info.CapacityPct}
                    acOnline={info.ACOnline}
                />

                <div className="readout-row">
                    <div className="gauge-block">
                        <NeedleGauge watts={info.PowerW} maxWatts={MAX_WATTS} accent={accent}/>
                        <div className="gauge-readout">
                            <span className="gauge-value">{info.PowerW.toFixed(1)}</span>
                            <span className="gauge-unit">W</span>
                        </div>
                    </div>

                    <div className="lcd-grid">
                        <LcdReadout label="Voltage" value={info.VoltageV.toFixed(2)} unit="V"/>
                        <LcdReadout label="Current" value={info.CurrentA.toFixed(2)} unit="A"/>
                        <LcdReadout label="Charge" value={String(info.CapacityPct)} unit="%"/>
                        <LcdReadout label="Health" value={info.HealthPct.toFixed(1)} unit="%"/>
                        <LcdReadout label="Cycles" value={String(info.CycleCount)}/>
                        <LcdReadout label={timeLabel} value={formatDuration(info.TimeRemaining)}/>
                    </div>
                </div>

                <div className="strip-chart-wrap">
                    <span className="strip-chart-label">Power draw · last {HISTORY_LEN}s</span>
                    <StripChart samples={history} maxWatts={MAX_WATTS} accent={accent}/>
                </div>
            </div>
        </div>
    )
}
