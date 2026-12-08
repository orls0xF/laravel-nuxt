<p>
  <a href="https://github.com/orls0xF/laravel-nuxt#readme">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo-dark.png">
      <img alt="laravel-nuxt" src="https://raw.githubusercontent.com/orls0xF/laravel-nuxt/main/.github/assets/logo.png" width="353" height="64">
    </picture>
  </a>
</p>

# @orls0xf/laravel-nuxt

[![npm version][npm-version-src]][npm-version-href]
[![npm downloads][npm-downloads-src]][npm-downloads-href]
[![License][license-src]][license-href]
[![Nuxt][nuxt-src]][nuxt-href]

Laravel and Nuxt as one app: Laravel Go or Laravel Rust serves your Nuxt frontend from Laravel's own origin, like Inertia, but your pages are a Nuxt app. Laravel's session cookie works as is, so there's no CORS and no second origin.

This is the Nuxt module. The serving is done by the backend package for [Laravel Go](https://github.com/orls0xF/laravel-nuxt/tree/main/go#readme) or [Laravel Rust](https://github.com/orls0xF/laravel-nuxt/tree/main/rust#readme), and the [main README](https://github.com/orls0xF/laravel-nuxt#readme) describes the whole setup.

## Install

The Nuxt app lives in `resources/nuxt` of your Laravel app, and the module is a dependency of that folder's `package.json`, which is separate from the one at the Laravel root:

```sh
cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
```

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
})
```

While `nuxt dev` runs, the module tells Laravel where to find it and lets pages served by Laravel load their modules straight from `nuxt dev`, so HMR works. In production Laravel serves the output of `nuxt generate`. The module stops `nuxt build` on purpose, because its output is a Node server that Laravel doesn't run.

`nuxt generate` renders your pages at build time, when there's no Laravel to ask for data. Pages that show data from Laravel are therefore rendered in the browser, with `routeRules: { '/dashboard/**': { ssr: false } }`, as [How pages are rendered](https://github.com/orls0xF/laravel-nuxt#how-pages-are-rendered) describes.

## Options

By default, pages from any port of `localhost` and `127.0.0.1` can load modules from `nuxt dev`. Another host that Laravel is opened at, such as a `.test` domain, is listed in `origins`. Strings have to match exactly, and regular expressions are tested against the origin:

```ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  laravel: {
    origins: ['http://my-app.test', /^http:\/\/[a-z-]+\.my-app\.test$/],
  },
})
```

Nuxt merges your list with the default, so `localhost` stays allowed. Only `localhost` origins are tested so far. With HTTPS, a page loading modules from `http://localhost:3000` may also run into the browser's mixed-content rules.

## Requirements

The module needs Nuxt 4 or later with the default Vite builder, since the CORS headers come from a Vite plugin (webpack and rspack aren't supported). Laravel looks for the dev server's address in `.nuxt/laravel-hot`, so `buildDir` has to stay at Nuxt's default.

## License

[MIT](https://github.com/orls0xF/laravel-nuxt/blob/main/LICENSE)

<!-- Badges -->
[npm-version-src]: https://img.shields.io/npm/v/@orls0xf/laravel-nuxt/latest.svg?style=flat&colorA=18181B&colorB=28CF8D
[npm-version-href]: https://npmjs.com/package/@orls0xf/laravel-nuxt
[npm-downloads-src]: https://img.shields.io/npm/dm/@orls0xf/laravel-nuxt.svg?style=flat&colorA=18181B&colorB=28CF8D
[npm-downloads-href]: https://npm.chart.dev/@orls0xf/laravel-nuxt
[license-src]: https://img.shields.io/npm/l/@orls0xf/laravel-nuxt.svg?style=flat&colorA=18181B&colorB=28CF8D
[license-href]: https://npmjs.com/package/@orls0xf/laravel-nuxt
[nuxt-src]: https://img.shields.io/badge/Nuxt-18181B?logo=nuxt.js
[nuxt-href]: https://nuxt.com
