import { mkdirSync, rmSync, writeFileSync } from 'node:fs'
import type { IncomingMessage, ServerResponse } from 'node:http'
import { dirname, join } from 'node:path'
import { addVitePlugin, defineNuxtModule } from '@nuxt/kit'
import { joinURL } from 'ufo'

export interface ModuleOptions {
  /**
   * Origins allowed to load the modules of `nuxt dev`: the origins Laravel serves the app from.
   * @default any port of localhost and 127.0.0.1
   */
  origins: (string | RegExp)[]
}

/** What Laravel reads to proxy `nuxt dev`. */
export interface HotFile {
  /** The origin of `nuxt dev`, such as `http://localhost:3000`. */
  url: string
  /** The path of Nuxt's build assets, such as `/_nuxt/`. */
  assets: string
}

export default defineNuxtModule<ModuleOptions>({
  meta: {
    name: '@orls0xf/laravel-nuxt',
    configKey: 'laravel',
    compatibility: { nuxt: '>=4.0.0' },
  },
  defaults: {
    origins: [/^https?:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/],
  },
  setup(options, nuxt) {
    if (!nuxt.options.dev) {
      // Laravel serves a static build. `nuxt build` makes a Node server instead, whose
      // .output/public has the assets but no pages: every page would be Laravel's 404
      nuxt.hook('build:before', () => {
        if (nuxt.options.test || nuxt.options._prepare || nuxt.options._generate || nuxt.options.nitro.static) return
        throw new Error('[@orls0xf/laravel-nuxt] Build with `nuxt generate`: Laravel serves its static output (.output/public). `nuxt build` makes a Node server, which Laravel doesn\'t run.')
      })
      return
    }

    // While `nuxt dev` runs, tell Laravel where it is
    const file = join(nuxt.options.buildDir, 'laravel-hot')
    nuxt.hook('listen', (_server, listener) => {
      const hot: HotFile = {
        // The origin only: Laravel adds the request's path, baseURL included
        url: new URL(listener.url).origin,
        assets: joinURL(nuxt.options.app.baseURL, nuxt.options.app.buildAssetsDir, '/'),
      }
      mkdirSync(dirname(file), { recursive: true })
      writeFileSync(file, JSON.stringify(hot))
    })
    nuxt.hook('close', () => rmSync(file, { force: true }))

    // Pages come from Laravel's origin, their modules straight from `nuxt dev`
    addVitePlugin({
      name: 'laravel-nuxt:cors',
      configureServer(server) {
        server.middlewares.use(cors(options.origins))
      },
    })
  },
})

function cors(origins: (string | RegExp)[]) {
  return (req: IncomingMessage, res: ServerResponse, next: () => void) => {
    const origin = req.headers.origin
    if (origin && origins.some(allowed => typeof allowed === 'string' ? allowed === origin : allowed.test(origin))) {
      res.setHeader('Access-Control-Allow-Origin', origin)
      res.setHeader('Vary', 'Origin')
    }
    next()
  }
}
