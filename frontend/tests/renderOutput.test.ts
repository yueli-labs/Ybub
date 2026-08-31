import { describe, expect, it } from 'vitest'
import { renderOutput } from '@/utils'

describe('remote output rendering', () => {
  it('escapes HTML with and without ANSI sequences', () => {
    expect(renderOutput('<img src=x onerror=alert(1)>')).not.toContain('<img')
    expect(renderOutput('\u001b[31m<script>alert(1)</script>\u001b[0m')).not.toContain('<script>')
  })
})
