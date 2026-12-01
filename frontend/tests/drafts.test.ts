// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { createProjectDraft, createServerDraft } from '@/drafts'

describe('dialog drafts', () => {
  it('does not carry runtime timestamps from a previous edit into a create form', () => {
    createProjectDraft({ lastBackup: '2026-01-01T00:00:00Z' } as never)
    const project = createProjectDraft()
    expect(project.lastBackup).toBeUndefined()
    expect(project.nextBackup).toBeUndefined()
    expect(project.lastBackupError).toBe('')

    createServerDraft({ lastConnected: '2026-01-01T00:00:00Z' } as never)
    expect(createServerDraft().lastConnected).toBeUndefined()
  })
})
