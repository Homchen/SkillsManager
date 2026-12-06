/** True when a message is asking the user to get administrator rights from Settings. */
export function isAdminElevationPrompt(message: string): boolean {
  const text = message.trim()
  if (!text) return false
  return text.includes('以管理员身份重启') || text.includes('需要管理员权限')
}
