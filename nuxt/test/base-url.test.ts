import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { setup, url, useTestContext } from '@nuxt/test-utils/e2e'
import type { HotFile } from '../src/module'

describe('nuxt dev with a baseURL', async () => {
  await setup({ rootDir: fileURLToPath(new URL('./fixtures/base-url', import.meta.url)), dev: true })

  it('gives Laravel its origin, and the baseURL in the assets path', () => {
    const { buildDir } = useTestContext().nuxt!.options
    const hot: HotFile = JSON.parse(readFileSync(`${buildDir}/laravel-hot`, 'utf8'))

    expect(hot.url).toBe(new URL(url('/')).origin)
    expect(hot.assets).toBe('/app/_nuxt/')
  })
})
