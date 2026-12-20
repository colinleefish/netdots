// Capture the production Vue views without reading a user's config or probing hosts.
import {readFile} from 'node:fs/promises'
import {chromium} from 'playwright-core'
import {preview} from 'vite'

const version = (await readFile('../VERSION', 'utf8')).trim()
const checks = [
  ['Router', 'PING', 2], ['DNS', 'PING', 12], ['Office', 'PING', 36],
  ['NAS', 'TCP', 4], ['Database', 'TCP', 28], ['Staging', 'TCP', null],
  ['Website', 'HTTP', 83], ['Docs', 'HTTP', 246], ['API', 'HTTP', 42]
]
const slots = checks.map(([name, kind]) => ({
  name, kind, enabled: true, intervalMs: 10000, timeoutMs: 2000, slowAboveMs: 200,
  target: {PING: '192.168.1.1', TCP: 'example.com:443', HTTP: 'https://example.com'}[kind]
}))
const results = checks.map(([, , latencyMs]) => ({
  checkedAt: 1, latencyMs,
  state: latencyMs === null ? 'offline' : latencyMs > 200 ? 'slow' : 'healthy',
  error: latencyMs === null ? 'timeout' : ''
}))
const responses = {
  Status: {config: {slots, shape: 'circle', launchAtLogin: false}, results, paused: false},
  Version: version, EditorDefaults: {}, Preview: null
}

const browser = await chromium.launch({channel: 'chrome'})
const server = await preview({preview: {host: '127.0.0.1', port: 0, open: false}})
try {
  const root = server.resolvedUrls.local[0]
  async function capture(width, height, html, path, scene = '') {
    const page = await browser.newPage({
      viewport: {width, height}, deviceScaleFactor: 2, reducedMotion: 'reduce'
    })
    const data = structuredClone(responses)
    data.Status.paused = scene === '04-paused'
    await page.route('**/wails/runtime.js', route => route.fulfill({
      contentType: 'text/javascript',
      body: `window.wails = {Call: {ByName: async key => (${JSON.stringify(data)})[key.split('.').pop()]}}`
    }))
    await page.route('**/capture', route => route.fulfill({contentType: 'text/html', body: html}))
    await page.goto(root + 'capture')
    const frame = page.frameLocator('iframe')
    await frame.getByText('246 ms', {exact: false}).first().waitFor({timeout: 5000})
    if (scene === '02-editor') {
      await frame.getByRole('button', {name: /^Website,/}).click()
      await frame.getByRole('dialog').waitFor()
      await frame.getByLabel('Name', {exact: true}).blur()
    }
    if (scene === '03-settings') {
      await frame.getByRole('button', {name: 'Settings'}).click()
      await frame.getByText('Launch at login').waitFor()
    }
    if (scene === '04-paused') await frame.getByText('Resume checks').waitFor()
    await page.mouse.move(0, 0)
    await page.screenshot({path, animations: 'disabled'})
    await page.close()
  }

  for (const [name, width, height, inset] of [
    ['dashboard', 738, 568, 39], ['menu-bar', 336, 408, 24]
  ]) {
    const dashboard = name === 'dashboard'
    const html = `<style>
        body { margin: 0; display: grid; place-items: center; height: 100vh;
          background: linear-gradient(128deg, #d3ede7, #e4edf5 52%, #dee2f3) }
        iframe { border: 0; border-radius: ${dashboard ? 15 : 12}px;
          box-shadow: 0 1px 3px #1b35462b, 0 8px 21px #1b354622 }
      </style><iframe width="${width}" height="${height}" src="/${dashboard ? '' : '?view=tray'}"></iframe>`
    await capture(width + 2 * inset, height + 2 * inset, html, `../docs/images/${name}.png`)
  }

  const template = await readFile('scripts/showcase.html', 'utf8')
  const scenes = {
    '01-dashboard': [
      ['Spot a slow connection', 'See the latest reading for each host, port or website.'],
      ['哪里变慢，一眼看清', '主机、端口和网站的最新读数，都在九宫格里。']
    ],
    '02-editor': [
      ['Set your own thresholds', 'Choose how often to check and when a dot turns yellow.'],
      ['每个目标，单独设置', '自己决定多久检查一次，延迟多高时亮黄灯。']
    ],
    '03-settings': [
      ['Ready when you log in', 'Turn on automatic launch and choose circles or squares.'],
      ['登录后自动开始检查', '开启登录时启动，再选一组喜欢的圆点或方块。']
    ],
    '04-paused': [
      ['Pause without losing sight', 'Keep the last readings on screen until you resume checks.'],
      ['暂停检查，保留读数', '下次继续检查前，仍能看到暂停时的延迟。']
    ],
    '05-menubar': [
      ['Your network<br>at a glance', 'Nine checks in your menu bar.<br>Click to see what slowed down.'],
      ['九个监控点<br>尽在菜单栏', '看颜色就知道哪里变慢了。<br>点一下，查看每项延迟。']
    ]
  }
  for (const [scene, captions] of Object.entries(scenes)) {
    const tray = scene === '05-menubar'
    for (const [index, lang] of ['en', 'zh-Hans'].entries()) {
      const [title, description] = captions[index]
      const frame = tray ? '<iframe src="/?view=tray" width="336" height="408"></iframe>'
                         : '<iframe src="/" width="738" height="568"></iframe>'
      const fields = {title, description, lang, frame, layout: tray ? 'tray' : 'desktop'}
      const html = template.replace(/{{(\w+)}}/g, (_, key) => fields[key])
      if (tray && !index) await capture(660, 790, html, '../docs/images/menu-bar-demo.png')
      await capture(1440, 900, html, `../store/app-store/screenshots/${lang}/${scene}.png`, scene)
    }
  }
} finally {
  await server.close()
  await browser.close()
}
