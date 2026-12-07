import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { loadNuxt } from '@nuxt/kit'

const rootDir = fileURLToPath(new URL('./fixtures/basic', import.meta.url))

describe('production builds', () => {
  it('refuses `nuxt build`, whose server Laravel does not run', async () => {
    const nuxt = await loadNuxt({ cwd: rootDir, dev: false, overrides: { test: false } })

    await expect(nuxt.callHook('build:before')).rejects.toThrow('Build with `nuxt generate`')
    await nuxt.close()
  })

  it('allows `nuxt prepare`, which runs the same hook', async () => {
    const nuxt = await loadNuxt({ cwd: rootDir, dev: false, overrides: { test: false, _prepare: true } })

    await expect(nuxt.callHook('build:before')).resolves.not.toThrow()
    await nuxt.close()
  })

  it('allows `nuxt generate`', async () => {
    const nuxt = await loadNuxt({ cwd: rootDir, dev: false, overrides: { test: false, _generate: true, nitro: { static: true } } })

    await expect(nuxt.callHook('build:before')).resolves.not.toThrow()
    await nuxt.close()
  })
})
