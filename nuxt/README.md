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

The Nuxt module of laravel-nuxt: your Nuxt app, served by [Laravel Go](https://github.com/orls0xF/laravel-nuxt/tree/main/go#readme) or [Laravel Rust](https://github.com/orls0xF/laravel-nuxt/tree/main/rust#readme). Setup and recipes are in the [main README](https://github.com/orls0xF/laravel-nuxt#readme).

## Install

In the Laravel app's `resources/nuxt`:

```sh
cd resources/nuxt && pnpm add -D @orls0xf/laravel-nuxt
```

```ts
// resources/nuxt/nuxt.config.ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
})
```

The build is `nuxt generate`; `nuxt build` is disabled. Pages with data from Laravel have `ssr: false`.

## Options

`origins` lists the hosts Laravel is opened at in development, besides `localhost` and `127.0.0.1`:

```ts
export default defineNuxtConfig({
  modules: ['@orls0xf/laravel-nuxt'],
  laravel: {
    origins: ['http://my-app.test', /^http:\/\/[a-z-]+\.my-app\.test$/],
  },
})
```

## Requirements

Nuxt's default Vite builder and `buildDir`.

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
