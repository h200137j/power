type Props = {
    model: string
    serial: string
    status: string
    capacityPct: number
}

function stateInfo(status: string, capacityPct: number): { label: string; className: string; breathe: boolean } {
    switch (status) {
        case 'Charging':
            return {label: 'Charging', className: 'copper', breathe: true}
        case 'Discharging':
            return capacityPct <= 15
                ? {label: 'Low battery', className: 'warn', breathe: true}
                : {label: 'Discharging', className: 'teal', breathe: false}
        case 'Full':
            return {label: 'Full', className: 'teal', breathe: false}
        default:
            return {label: status || 'Unknown', className: 'dim', breathe: false}
    }
}

export default function Nameplate({model, serial, status, capacityPct}: Props) {
    const state = stateInfo(status, capacityPct)
    return (
        <div className="nameplate">
            <div className="nameplate-id">
                <svg className="nameplate-mark" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                    <path d="M8 2v7M16 2v7M5 9h14l-1.5 6.5A5 5 0 0 1 12.6 19h-1.2a5 5 0 0 1-4.9-3.5L5 9Z"
                          stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round"/>
                    <path d="M12 19v3" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round"/>
                </svg>
                <span className="nameplate-eyebrow">Power</span>
                <span className="nameplate-model">{model || 'Unknown battery'}</span>
                {serial && <span className="nameplate-serial">SN {serial}</span>}
            </div>
            <div className="nameplate-state">
                <span className={`state-led ${state.className} ${state.breathe ? 'breathe' : ''}`}/>
                <span className="nameplate-eyebrow">{state.label}</span>
            </div>
        </div>
    )
}
