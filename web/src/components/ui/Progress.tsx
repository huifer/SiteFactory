import { forwardRef } from 'react'

export interface ProgressProps {
  label: string
  value: number
  weight?: number
  className?: string
}

export const Progress = forwardRef<HTMLDivElement, ProgressProps>(
  ({ label, value, weight, className = '' }, ref) => (
    <div ref={ref} className={className}>
      <div className="flex justify-between text-xs mb-1">
        <span className="text-text-secondary">{label}</span>
        <span className="font-mono font-semibold text-brand-600">{value}</span>
      </div>
      <div className="h-2 bg-surface-tertiary rounded-full overflow-hidden">
        <div className="h-full bg-brand-500 rounded-full transition-all" style={{width: `${Math.min(100, Math.max(0, value))}%`}}></div>
      </div>
      {weight !== undefined && <p className="text-xs text-text-tertiary mt-1">权重: {weight}%</p>}
    </div>
  )
)
Progress.displayName = 'Progress'