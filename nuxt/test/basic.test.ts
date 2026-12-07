import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { fetch, setup, url, useTestContext } from '@nuxt/test-utils/e2e'
import type { HotFile } from '../src/module'

const rootDir = fileURLToPath(new URL('./fixtures/basic', import.meta.url))

describe('nuxt dev', async () => {
  await setup({ rootDir, dev: true })

  it('tells Laravel its address and assets path', () => {
    const { buildDir } = useTestContext().nuxt!.options
    const hot: HotFile = JSON.parse(readFileSync(`${buildDir}/laravel-hot`, 'utf8'))

    expect(new URL(hot.url).port).toBe(new URL(url('/')).port)
    expect(hot.url).not.toMatch(/\/$/)
    expect(hot.assets).toBe('/_nuxt/')
  })

  it('lets pages served by Laravel load its modules', async () => {
    const res = await fetch('/_nuxt/@vite/client', { headers: { origin: 'http://localhost:8000' } })

    expect(res.status).toBe(200)
    expect(res.headers.get('access-control-allow-origin')).toBe('http://localhost:8000')
  })

  it('refuses other origins', async () => {
    const res = await fetch('/_nuxt/@vite/client', { headers: { origin: 'https://example.com' } })

    expect(res.headers.get('access-control-allow-origin')).toBeNull()
  })
})
