type Props = {
  onClick: () => void
  disabled?: boolean
  compact?: boolean
}

/** Jumps to Settings → 系统与诊断 → 以后都用管理员启动. */
export default function ElevationSettingsButton({onClick, disabled, compact}: Props) {
  return (
    <button
      type="button"
      className={compact ? 'btn btn-sm' : 'btn'}
      disabled={disabled}
      onClick={onClick}
    >
      前往设置
    </button>
  )
}
