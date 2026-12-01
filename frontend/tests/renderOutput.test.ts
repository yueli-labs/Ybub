import { expect, it } from 'vitest'
import { Terminal } from '@xterm/xterm'

it('renders remote markup as literal terminal text and redraws the same row', async () => {
  const term = new Terminal({ cols: 80, rows: 8 })
  try {
    const write = (data: string) => new Promise<void>((done) => term.write(data, done))
    const row = () => term.buffer.active.getLine(0)?.translateToString(true)
    await write('<img src=x>\x1b[31m<script>\x1b[0m')
    expect(row()).toBe('<img src=x><script>')
    await write('\r\x1b[2KTasks: 3')
    expect(row()).toBe('Tasks: 3')
  } finally {
    term.dispose()
  }
})
