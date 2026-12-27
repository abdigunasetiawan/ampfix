import {defineConfig} from 'astro/config'
export default defineConfig({
  base: process.env.AMPFIX_BASE || '/',
  trailingSlash: 'always'
})
