#!/usr/bin/env node
const http = require('http')
const https = require('https')
const { URL } = require('url')

function fetchRaw(url) {
  return new Promise((resolve, reject) => {
    const u = new URL(url)
    const lib = u.protocol === 'https:' ? https : http
    const opts = { method: 'GET', headers: { 'Accept': 'text/html, */*' } }
    const req = lib.request(u, opts, (res) => {
      let data = ''
      res.setEncoding('utf8')
      res.on('data', (chunk) => (data += chunk))
      res.on('end', () => resolve({ status: res.statusCode, body: data }))
    })
    req.on('error', reject)
    req.end()
  })
}

async function run() {
  try {
    const base = process.env.FRONTEND_URL || 'http://localhost:5173'
    console.log(`Checking frontend base URL: ${base}`)

    const home = await fetchRaw(base + '/')
    if (home.status !== 200) {
      console.error(`FAIL: GET / returned status ${home.status}`)
      process.exit(2)
    }
    if (!home.body.includes('<div id="root">')) {
      console.error('FAIL: index.html does not contain <div id="root">')
      process.exit(3)
    }
    console.log('OK: index.html returned and contains #root')

    // check main module served by Vite
    const main = await fetchRaw(base + '/src/main.tsx')
    if (main.status !== 200) {
      console.error(`WARN: GET /src/main.tsx returned status ${main.status} (not fatal)`)
    } else {
      if (!main.body.includes('createRoot')) {
        console.error('WARN: /src/main.tsx served but does not contain createRoot')
      } else {
        console.log('OK: /src/main.tsx served and contains createRoot')
      }
    }

    // quick check for CSS/tailwind injection
    if (home.body.includes('@vite/client')) {
      console.log('OK: Vite client present in index.html')
    }

    console.log('SMOKE CHECK: PASS')
    process.exit(0)
  } catch (err) {
    console.error('SMOKE CHECK: ERROR', err && err.message ? err.message : err)
    process.exit(1)
  }
}

run()
