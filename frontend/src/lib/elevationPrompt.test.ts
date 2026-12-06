import {describe, expect, it} from 'vitest'
import {isAdminElevationPrompt} from './elevationPrompt'

describe('isAdminElevationPrompt', () => {
  it('matches symlink and settings copy', () => {
    expect(
      isAdminElevationPrompt(
        '需要管理员权限才能创建符号链接，请在设置中打开「以后都用管理员启动」',
      ),
    ).toBe(true)
    expect(isAdminElevationPrompt('请在设置中点击「以管理员身份重启」')).toBe(true)
  })

  it('ignores unrelated errors', () => {
    expect(isAdminElevationPrompt('')).toBe(false)
    expect(isAdminElevationPrompt('源仓路径不存在')).toBe(false)
  })
})
