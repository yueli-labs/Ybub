const maxLines = 2000
const maxLineCharacters = 8192
const maxCharacters = 256 * 1024
const retainedSizes = new WeakMap<string[], number>()
export function appendOutput(outputs: string[], line: string) {
  const text =
    line.length > maxLineCharacters ? line.slice(0, maxLineCharacters) + ' [显示已截断]' : line
  let size =
    (retainedSizes.get(outputs) ?? outputs.reduce((n, item) => n + item.length, 0)) + text.length
  outputs.push(text)
  while (outputs.length > maxLines || size > maxCharacters) size -= outputs.shift()?.length ?? 0
  retainedSizes.set(outputs, size)
}

export function settleCommand(
  output: { commandId: string; status: string },
  commandId: string,
  status: string,
): boolean {
  if (output.commandId !== commandId) return false
  output.status = status
  return true
}
