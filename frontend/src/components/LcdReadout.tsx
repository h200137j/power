type Props = {
    label: string
    value: string
    unit?: string
}

export default function LcdReadout({label, value, unit}: Props) {
    return (
        <div className="lcd-readout">
            <span className="lcd-label">{label}</span>
            <span className="lcd-value">
                {value}
                {unit && <span className="lcd-unit">{unit}</span>}
            </span>
        </div>
    )
}
