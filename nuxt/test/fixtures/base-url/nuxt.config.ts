import LaravelNuxt from '../../../src/module'

export default defineNuxtConfig({
  modules: [LaravelNuxt],
  app: { baseURL: '/app/' },
})
