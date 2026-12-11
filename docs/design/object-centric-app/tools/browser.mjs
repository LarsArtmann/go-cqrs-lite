import { spawn } from 'node:child_process';
import { accessSync, constants, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { delimiter, dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const START_TIMEOUT_MS = 60000;
const COMMAND_TIMEOUT_MS = 30000;
const CLOSED = 'the browser connection closed';
const BROWSER_NAMES = ['chromium', 'chrome-headless-shell', 'google-chrome', 'chrome'];
const USAGE = 'node tools/browser.mjs <url> [--eval "<expression>"] [--shot <file>] [--width N] [--height N]';
const KEY_TABLE = [
  ['Enter', 13, '\r'], ['Tab', 9], ['Escape', 27], ['Space', 32, ' '], ['Backspace', 8], ['Delete', 46], ['Insert', 45], ['Home', 36],
  ['End', 35], ['PageUp', 33], ['PageDown', 34], ['ArrowLeft', 37], ['ArrowUp', 38], ['ArrowRight', 39], ['ArrowDown', 40],
];
const NAMED_KEYS = Object.fromEntries(KEY_TABLE.map(([name, keyCode, text]) => [name, { key: name === 'Space' ? ' ' : name, code: name, keyCode, text }]));
const SHIFTED_SYMBOLS = '~!@#$%^&*()_+{}|:"<>?';
const BASE_SYMBOLS = '`1234567890-=[]\\;\',./';
const SYMBOL_CODES = {
  ' ': ['Space', 32], '`': ['Backquote', 192], '-': ['Minus', 189], '=': ['Equal', 187], '[': ['BracketLeft', 219], ']': ['BracketRight', 221],
  '\\': ['Backslash', 220], ';': ['Semicolon', 186], "'": ['Quote', 222], ',': ['Comma', 188], '.': ['Period', 190], '/': ['Slash', 191],
};

const delay = (ms) => new Promise((done) => setTimeout(done, ms));
const running = (child) => child.exitCode === null && child.signalCode === null;

function isExecutableFile(file) {
  try {
    accessSync(file, constants.X_OK);
    return statSync(file).isFile();
  } catch {
    return false;
  }
}

function findChrome(explicit) {
  const given = explicit ?? process.env.CHROME;
  if (given && isExecutableFile(given)) return given;
  const directories = (process.env.PATH || '').split(delimiter);
  const found = BROWSER_NAMES.flatMap((name) => directories.map((dir) => join(dir, name))).find(isExecutableFile);
  if (found) return found;
  throw new Error('no Chrome or Chromium found: set CHROME to a browser executable, for example export CHROME="$(command -v chromium)"');
}

function exceptionText(details) {
  const lines = ((details.exception && details.exception.description) || details.text).split('\n');
  const frame = lines.slice(1).find((line) => line.trim().startsWith('at '));
  return frame ? `${lines[0]} ${frame.trim()}` : lines[0];
}

function describeKey(name) {
  if (Object.hasOwn(NAMED_KEYS, name)) return NAMED_KEYS[name];
  if (name.length !== 1) return /^F([1-9]|1[0-2])$/.test(name) ? { key: name, code: name, keyCode: 111 + Number(name.slice(1)) } : null;
  const shifted = SHIFTED_SYMBOLS.indexOf(name);
  const base = shifted === -1 ? name : BASE_SYMBOLS[shifted];
  const upper = base.toUpperCase();
  let code = SYMBOL_CODES[base] || null;
  if (upper.length === 1 && upper >= 'A' && upper <= 'Z') code = ['Key' + upper, upper.charCodeAt(0)];
  if (base >= '0' && base <= '9') code = ['Digit' + base, base.charCodeAt(0)];
  if (!code) return null;
  return { key: name, code: code[0], keyCode: code[1], text: name, modifiers: base !== name || upper === name && name !== name.toLowerCase() ? 8 : 0 };
}

function openSocket(url) {
  return new Promise((done, reject) => {
    const socket = new WebSocket(url);
    socket.addEventListener('open', () => done(socket));
    socket.addEventListener('error', () => reject(new Error(`could not connect to the browser at ${url}`)));
  });
}

class Browser {
  constructor(binary, profile, width, height) {
    this.profile = profile;
    this.child = spawn(binary, [
      '--headless', '--no-first-run', '--disable-gpu', `--user-data-dir=${profile}`, '--remote-debugging-port=0',
      '--remote-allow-origins=*', `--window-size=${width},${height}`, 'about:blank',
    ], { stdio: ['ignore', 'ignore', 'pipe'] });
    Object.assign(this, { socket: null, sessionId: null, lastId: 0, pending: new Map(), listeners: new Set(), exceptions: [], output: '', failure: null, closed: false });
    this.exited = new Promise((done) => this.child.once('exit', done));
    this.child.stderr.on('data', (chunk) => {
      this.output = (this.output + chunk).slice(-2000);
    });
    this.child.on('error', (error) => {
      this.failure = error;
    });
  }

  async connect() {
    const file = join(this.profile, 'DevToolsActivePort');
    const deadline = Date.now() + START_TIMEOUT_MS;
    for (let lines = []; lines.filter(Boolean).length < 2; await delay(50)) {
      try {
        lines = readFileSync(file, 'utf8').split('\n');
      } catch {
        lines = [];
      }
      if (this.failure) throw this.failure;
      if (!running(this.child)) throw new Error(`the browser exited before it opened its DevTools port\n${this.output}`);
      if (Date.now() > deadline) throw new Error(`the browser did not open its DevTools port within ${START_TIMEOUT_MS} ms\n${this.output}`);
    }
    this.socket = await openSocket(`ws://127.0.0.1:${lines[0]}${lines[1]}`);
    this.socket.addEventListener('message', (event) => this.receive(event.data));
    this.socket.addEventListener('close', () => this.failPending(new Error(CLOSED)));
  }

  receive(text) {
    const message = JSON.parse(text);
    if (message.id === undefined) {
      if (message.method === 'Runtime.exceptionThrown' && message.sessionId === this.sessionId) this.exceptions.push(exceptionText(message.params.exceptionDetails));
      for (const listener of this.listeners) listener(message);
      return;
    }
    const waiter = this.pending.get(message.id);
    if (!waiter) return;
    this.pending.delete(message.id);
    clearTimeout(waiter.timer);
    if (message.error) waiter.reject(new Error(`${waiter.method}: ${message.error.message}`));
    else waiter.resolve(message.result);
  }

  failPending(error) {
    for (const waiter of this.pending.values()) {
      clearTimeout(waiter.timer);
      waiter.reject(error);
    }
    this.pending.clear();
  }

  send(method, params = {}, sessionId = this.sessionId) {
    const id = ++this.lastId;
    const reply = new Promise((resolve, reject) => {
      this.pending.set(id, { method, resolve, reject, timer: setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`${method} got no answer within ${COMMAND_TIMEOUT_MS} ms`));
      }, COMMAND_TIMEOUT_MS) });
    });
    if (this.socket && this.socket.readyState === WebSocket.OPEN) this.socket.send(JSON.stringify({ id, method, params, sessionId }));
    else this.failPending(new Error(CLOSED));
    return reply;
  }

  async waitExit(timeout) {
    let timer;
    if (running(this.child)) {
      await Promise.race([this.exited, new Promise((done) => {
        timer = setTimeout(done, timeout);
      })]);
      clearTimeout(timer);
    }
    return running(this.child);
  }

  async close() {
    if (this.closed) return;
    this.closed = true;
    if (running(this.child)) {
      if (this.socket) this.send('Browser.close', {}, undefined).catch(() => {});
      if (!(await this.waitExit(3000))) this.child.kill('SIGKILL');
      await this.waitExit(5000);
    }
    if (this.socket) this.socket.close();
    this.failPending(new Error(CLOSED));
    try {
      rmSync(this.profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
    } catch {}
  }

  waitEvent(method, timeout = START_TIMEOUT_MS) {
    return new Promise((resolve, reject) => {
      const listener = (message) => {
        if (message.method !== method || message.sessionId !== this.sessionId) return;
        clearTimeout(timer);
        this.listeners.delete(listener);
        resolve(message.params);
      };
      const timer = setTimeout(() => {
        this.listeners.delete(listener);
        reject(new Error(`the page did not fire ${method} within ${timeout} ms`));
      }, timeout);
      this.listeners.add(listener);
    });
  }

  async evaluate(expression) {
    const reply = await this.send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (reply.exceptionDetails) throw new Error(`the page threw in evaluate(${expression}): ${exceptionText(reply.exceptionDetails)}`);
    return reply.result.value;
  }

  async waitFor(expression, { timeout = 5000 } = {}) {
    const deadline = Date.now() + timeout;
    let last = null;
    while (Date.now() <= deadline) {
      try {
        const value = await this.evaluate(expression);
        if (value) return value;
      } catch (error) {
        last = error;
      }
      await delay(50);
    }
    throw new Error(`waitFor gave up after ${timeout} ms on: ${expression}${last ? ` (last error: ${last.message})` : ''}`);
  }

  async locate(selector, scroll) {
    const intoView = scroll ? "node.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' });" : '';
    const found = `const node = document.querySelector(${JSON.stringify(selector)}); if (!node) return 'missing'; ${intoView}`;
    const box = "const box = node.getBoundingClientRect(); if (!box.width || !box.height) return 'empty';";
    const point = await this.evaluate(`(() => { ${found} ${box} return { x: box.left + box.width / 2, y: box.top + box.height / 2 }; })()`);
    if (point === 'missing') throw new Error(`nothing matches ${selector}`);
    if (point === 'empty') throw new Error(`${selector} has no box to point at`);
    return point;
  }

  async hover(selector) {
    const { x, y } = await this.locate(selector, true);
    await this.mouseMove(x, y);
  }

  async click(selector) {
    const { x, y } = await this.locate(selector, true);
    await this.clickAt(x, y);
  }

  center(selector) {
    return this.locate(selector, false);
  }

  mouseMove(x, y) {
    return this.send('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y });
  }

  async clickAt(x, y) {
    await this.mouseMove(x, y);
    const press = { x, y, button: 'left', clickCount: 1 };
    for (const type of ['mousePressed', 'mouseReleased']) await this.send('Input.dispatchMouseEvent', { type, ...press });
  }

  async press(name) {
    const key = describeKey(name);
    if (!key) throw new Error(`press: unknown key ${name}`);
    const down = { type: 'keyDown', key: key.key, code: key.code, windowsVirtualKeyCode: key.keyCode, modifiers: key.modifiers || 0, text: key.text };
    await this.send('Input.dispatchKeyEvent', down);
    await this.send('Input.dispatchKeyEvent', { ...down, type: 'keyUp', text: undefined });
  }

  async type(text) {
    for (const char of text) {
      const name = char === '\n' ? 'Enter' : char;
      if (describeKey(name)) await this.press(name);
      else await this.send('Input.insertText', { text: char });
    }
  }

  setViewport(width, height) {
    return this.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false });
  }

  back() {
    return this.evaluate('void history.back()');
  }

  url() {
    return this.evaluate('location.href');
  }

  async screenshot(file, { maxBytes = 150000 } = {}) {
    let bytes;
    for (let quality = 90; ; quality -= 10) {
      bytes = Buffer.from((await this.send('Page.captureScreenshot', { format: 'jpeg', quality })).data, 'base64');
      if (bytes.length <= maxBytes || quality <= 20) break;
    }
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(file, bytes);
    return bytes.length;
  }
}

export async function open(url, { chrome, width = 1440, height = 900, reducedMotion = true } = {}) {
  const browser = new Browser(findChrome(chrome), mkdtempSync(join(tmpdir(), 'lineage-chrome-')), width, height);
  try {
    await browser.connect();
    const { targetId } = await browser.send('Target.createTarget', { url: 'about:blank' }, undefined);
    browser.sessionId = (await browser.send('Target.attachToTarget', { targetId, flatten: true }, undefined)).sessionId;
    await browser.setViewport(width, height);
    if (reducedMotion) await browser.send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-reduced-motion', value: 'reduce' }] });
    for (const domain of ['Page', 'Runtime']) await browser.send(domain + '.enable');
    const loaded = browser.waitEvent('Page.loadEventFired');
    const navigation = await browser.send('Page.navigate', { url });
    if (navigation.errorText) throw new Error(`the browser could not open ${url}: ${navigation.errorText}`);
    await loaded;
    return browser;
  } catch (error) {
    await browser.close();
    throw error;
  }
}

function toUrl(argument) {
  if (/^[a-z][a-z0-9+.-]*:/i.test(argument)) return argument;
  const hash = argument.indexOf('#');
  const path = hash === -1 ? argument : argument.slice(0, hash);
  return pathToFileURL(resolve(path)).href + (hash === -1 ? '' : argument.slice(hash));
}

function parseArguments(argv) {
  const [url, ...pairs] = argv;
  const options = { url, width: 1440, height: 900 };
  for (let index = 0; index < pairs.length; index += 2) {
    const [name, value] = pairs.slice(index, index + 2);
    if (value === undefined || !['--eval', '--shot', '--width', '--height'].includes(name)) throw new Error(`bad arguments: ${pairs.join(' ')}\n${USAGE}`);
    options[name.slice(2)] = name === '--width' || name === '--height' ? Number(value) : value;
  }
  if (!url || !(options.width > 0 && options.height > 0)) throw new Error(USAGE);
  return options;
}

async function main(argv) {
  const options = parseArguments(argv);
  const page = await open(toUrl(options.url), options);
  let failure = null;
  try {
    if (options.eval) console.log(JSON.stringify(await page.evaluate(options.eval)));
    if (options.shot) await page.screenshot(options.shot);
  } catch (error) {
    failure = error;
  } finally {
    await page.close();
  }
  console.log(`exceptions: ${page.exceptions.length}`);
  for (const text of page.exceptions) console.log(text);
  if (failure) throw failure;
  process.exitCode = page.exceptions.length > 0 ? 1 : 0;
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main(process.argv.slice(2)).catch((error) => {
    console.error(error.message);
    process.exitCode = 1;
  });
}
