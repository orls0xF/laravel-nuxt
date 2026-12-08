import { defineHandler } from 'nuxt/server'

// Only the Nitro setups use this; with Laravel, the same JSON comes from a Laravel route
export default defineHandler(() => ({
  message: 'Hello',
  items: Array.from({ length: 20 }, (_, i) => ({ id: i + 1, name: `Item ${i + 1}` })),
}))
