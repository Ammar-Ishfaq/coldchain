// Regenerates every app icon from one drawing. Run from the repo root:
//   npm i --no-save puppeteer-core && node brand/generate.js
const puppeteer = require('puppeteer-core')
const fs = require('fs')
const path = require('path')

const CHROME = process.env.CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
const gradient = '<defs><linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#22b8f0"/><stop offset="1" stop-color="#123a82"/></linearGradient></defs>'
// Thermometer (left) and snowflake (right), drawn on a 1024 grid.
const flake = [0, 60, 120].map((a) => `<g transform="rotate(${a})"><path d="M0-150V150M-42-132 0-92 42-132M-42 132 0 92 42 132"/></g>`).join('')
const mark = `
  <rect x="268" y="176" width="176" height="520" rx="88" fill="#fff"/>
  <circle cx="356" cy="700" r="148" fill="#fff"/>
  <rect x="322" y="420" width="68" height="260" rx="34" fill="#14b8a6"/>
  <circle cx="356" cy="700" r="90" fill="#14b8a6"/>
  <g transform="translate(674 372)" stroke="#fff" stroke-width="42" stroke-linecap="round" stroke-linejoin="round" fill="none">${flake}</g>`

const svg = (body) => `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024">${gradient}${body}</svg>`
const scaled = (k) => `<g transform="translate(512 512) scale(${k}) translate(-512 -512)">${mark}</g>`
const variants = {
  rounded: svg(`<rect width="1024" height="1024" rx="224" fill="url(#bg)"/>${mark}`), // favicons, logos, splash
  square: svg(`<rect width="1024" height="1024" fill="url(#bg)"/>${mark}`), // iOS masks it itself
  maskable: svg(`<rect width="1024" height="1024" fill="url(#bg)"/>${scaled(0.8)}`),
  foreground: svg(scaled(0.68)), // Android adaptive icon safe zone
}

const web = 'web/dashboard/public'
const app = 'flutter/coldchain_app'
const res = `${app}/android/app/src/main/res`
const ios = `${app}/ios/Runner/Assets.xcassets`
const targets = [
  [`${web}/favicon-32.png`, 32, 'rounded'],
  [`${web}/apple-touch-icon.png`, 180, 'square'],
  [`${app}/assets/icon.png`, 512, 'rounded'],
  [`${app}/web/favicon.png`, 32, 'rounded'],
  [`${app}/web/icons/Icon-192.png`, 192, 'rounded'],
  [`${app}/web/icons/Icon-512.png`, 512, 'rounded'],
  [`${app}/web/icons/Icon-maskable-192.png`, 192, 'maskable'],
  [`${app}/web/icons/Icon-maskable-512.png`, 512, 'maskable'],
]
for (const [density, k] of [['mdpi', 1], ['hdpi', 1.5], ['xhdpi', 2], ['xxhdpi', 3], ['xxxhdpi', 4]]) {
  targets.push([`${res}/mipmap-${density}/ic_launcher.png`, 48 * k, 'rounded'])
  targets.push([`${res}/mipmap-${density}/ic_launcher_foreground.png`, 108 * k, 'foreground'])
  targets.push([`${res}/mipmap-${density}/launch_image.png`, 96 * k, 'rounded'])
}
for (const { filename, size, scale } of JSON.parse(fs.readFileSync(`${ios}/AppIcon.appiconset/Contents.json`)).images) {
  targets.push([`${ios}/AppIcon.appiconset/${filename}`, Math.round(parseFloat(size) * parseInt(scale)), 'square'])
}
for (const [suffix, k] of [['', 1], ['@2x', 2], ['@3x', 3]]) targets.push([`${ios}/LaunchImage.imageset/LaunchImage${suffix}.png`, 120 * k, 'rounded'])

;(async () => {
  fs.mkdirSync(web, { recursive: true })
  fs.writeFileSync('brand/icon.svg', variants.rounded)
  fs.writeFileSync(`${web}/icon.svg`, variants.rounded)
  const browser = await puppeteer.launch({ executablePath: CHROME, headless: true })
  const page = await browser.newPage()
  for (const [file, size, variant] of targets) {
    fs.mkdirSync(path.dirname(file), { recursive: true })
    await page.setViewport({ width: size, height: size })
    await page.setContent(`<style>html,body{margin:0;background:transparent}svg{display:block;width:${size}px;height:${size}px}</style>${variants[variant]}`)
    await page.screenshot({ path: file, omitBackground: variant !== 'square' && variant !== 'maskable' })
  }
  await browser.close()
  console.log(`${targets.length} icons written`)
})()
