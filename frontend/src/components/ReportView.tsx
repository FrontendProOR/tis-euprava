import '../styles/report.css'

export type ReportSlice = { label: string; value: number }
export type ReportStat = { label: string; value: string }
export type ReportSection = { title: string; chart: 'pie' | 'bar'; data: ReportSlice[] }
export type ReportDocument = {
  title: string
  type: string
  generatedAt: string
  sourceId: string
  summary: ReportStat[]
  sections: ReportSection[]
  narrative: string
}

const VIZ_COLORS = ['var(--viz-1)', 'var(--viz-2)', 'var(--viz-3)', 'var(--viz-4)', 'var(--viz-5)', 'var(--viz-6)', 'var(--viz-7)', 'var(--viz-8)']

const REPORT_TYPE_LABELS: Record<string, string> = {
  TRAFFIC_SAFETY: 'Bezbednost u saobraćaju',
  CRIME_STATISTICS: 'Kriminalitet',
  RESIDENCE_STATISTICS: 'Prebivalište',
  SURVEY_ANALYSIS: 'Analiza ankete',
}

const fmtNum = (n: number) => Number(n).toLocaleString('sr-RS')

export function parseReportContent(content?: string): ReportDocument | null {
  if (!content) return null
  try {
    const doc = JSON.parse(content)
    if (doc && Array.isArray(doc.sections) && Array.isArray(doc.summary)) return doc as ReportDocument
    return null
  } catch {
    return null
  }
}

function polar(cx: number, cy: number, r: number, angleDeg: number): [number, number] {
  const a = ((angleDeg - 90) * Math.PI) / 180
  return [cx + r * Math.cos(a), cy + r * Math.sin(a)]
}

function arcPath(cx: number, cy: number, r: number, start: number, end: number): string {
  const [x1, y1] = polar(cx, cy, r, start)
  const [x2, y2] = polar(cx, cy, r, end)
  const large = end - start > 180 ? 1 : 0
  return `M ${cx} ${cy} L ${x1} ${y1} A ${r} ${r} 0 ${large} 1 ${x2} ${y2} Z`
}

function PieChart({ data, size = 200 }: { data: ReportSlice[]; size?: number }) {
  const total = data.reduce((s, d) => s + d.value, 0) || 1
  const cx = size / 2
  const cy = size / 2
  const r = size / 2 - 4
  const inner = r * 0.58

  let angle = 0
  const arcs = data.map((d) => {
    const frac = d.value / total
    const start = angle
    const end = angle + frac * 360
    angle = end
    return { frac, start, end }
  })

  return (
    <div className="pie-wrap">
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} role="img" aria-label="Kružni grafikon">
        {arcs.map((a, i) => {
          const color = VIZ_COLORS[i % VIZ_COLORS.length]
          if (a.frac >= 0.9999) {
            return <circle key={i} cx={cx} cy={cy} r={r} fill={color} stroke="var(--viz-surface)" strokeWidth={2} />
          }
          if (a.frac <= 0) return null
          return <path key={i} d={arcPath(cx, cy, r, a.start, a.end)} fill={color} stroke="var(--viz-surface)" strokeWidth={2} />
        })}
        <circle cx={cx} cy={cy} r={inner} fill="var(--viz-surface)" />
        <text x={cx} y={cy - 2} textAnchor="middle" fontSize={22} fontWeight={700} fill="var(--viz-ink)">{fmtNum(total)}</text>
        <text x={cx} y={cy + 16} textAnchor="middle" fontSize={11} fill="var(--viz-ink-2)">Ukupno</text>
      </svg>
      <div className="pie-legend">
        {data.map((d, i) => (
          <div className="pie-legend-row" key={i}>
            <span className="pie-swatch" style={{ background: VIZ_COLORS[i % VIZ_COLORS.length] }} />
            <span className="pie-legend-label">{d.label}</span>
            <span className="pie-legend-value">{fmtNum(d.value)}</span>
            <span className="pie-legend-pct">{Math.round((d.value / total) * 100)}%</span>
          </div>
        ))}
      </div>
    </div>
  )
}

function BarList({ data }: { data: ReportSlice[] }) {
  const max = data.reduce((m, d) => Math.max(m, d.value), 0) || 1
  return (
    <div className="bar-list">
      {data.map((d, i) => (
        <div key={i}>
          <div className="bar-row-head">
            <strong>{d.label}</strong>
            <span className="bar-row-value">{fmtNum(d.value)}</span>
          </div>
          <div className="bar-track">
            <div className="bar-fill" style={{ width: `${Math.max(3, Math.round((d.value / max) * 100))}%` }} />
          </div>
        </div>
      ))}
    </div>
  )
}

export default function ReportView({ doc }: { doc: ReportDocument }) {
  return (
    <div className="report-view">
      <div className="report-header">
        <h3>{doc.title}</h3>
        <div className="report-meta">
          {REPORT_TYPE_LABELS[doc.type] ?? doc.type} · {doc.generatedAt ? new Date(doc.generatedAt).toLocaleString('sr-RS') : ''}
        </div>
      </div>

      {doc.narrative && <p className="report-narrative">{doc.narrative}</p>}

      {doc.summary.length > 0 && (
        <div className="report-kpis">
          {doc.summary.map((s, i) => (
            <div className="report-kpi" key={i}>
              <div className="kpi-value">{s.value}</div>
              <div className="kpi-label">{s.label}</div>
            </div>
          ))}
        </div>
      )}

      {doc.sections.map((sec, i) => (
        <div className="report-section" key={i}>
          <h4>{sec.title}</h4>
          {sec.data.length === 0 ? (
            <div className="report-meta">Nema podataka.</div>
          ) : sec.chart === 'pie' ? (
            <PieChart data={sec.data} />
          ) : (
            <BarList data={sec.data} />
          )}
        </div>
      ))}
    </div>
  )
}
