import { describe, expect, it } from 'vitest'
import { appendOutput, settleCommand } from '@/output'

describe('bounded command output', () => {
  it('caps individual lines and drains old output by line and total size', () => {
    const output: string[] = []
    appendOutput(output, 'x'.repeat(20_000))
    expect(output[0]).toContain('[显示已截断]')
    expect(output[0].length).toBeLessThan(8_300)

    for (let i = 0; i < 2_100; i++) appendOutput(output, `${i}:${'y'.repeat(200)}`)
    expect(output.length).toBeLessThanOrEqual(2_000)
    expect(output.reduce((size, line) => size + line.length, 0)).toBeLessThanOrEqual(256 * 1024)
    expect(output.at(-1)).toContain('2099:')
  })

  it('does not let an earlier command settle the currently displayed command', () => {
    const current = { commandId: 'command-b', status: 'working' }
    expect(settleCommand(current, 'command-a', 'finish')).toBe(false)
    expect(current.status).toBe('working')
    expect(settleCommand(current, 'command-b', 'finish')).toBe(true)
    expect(current.status).toBe('finish')
  })
})
