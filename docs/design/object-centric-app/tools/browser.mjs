import { spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { delimiter, dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const START_TIMEOUT_MS = 60000;
const COMMAND_TIMEOUT_MS = 30000;
const BROWSER_NAMES = ['chromium', 'chrome-headless-shell', 'google-chrome', 'chrome'];
const USAGE = 'node tools/browser.mjs <url> [--eval "<expression>"] [--shot <file>] [--width N] [--height N]';
const NAMED_KEYS = {
  Enter: { key: 'Enter', code: 'Enter', keyCode: 13, text: '\r' }, Tab: { key: 'Tab', code: 'Tab', keyCode: 9 },
  Escape: { key: 'Escape', code: 'Escape', keyCode: 27 }, Space: { key: ' ', code: 'Space', keyCode: 32, text: ' ' },
  Backspace: { key: 'Backspace', code: 'Backspace', keyCode: 8 }, Delete: { key: 'Delete', code: 'Delete', keyCode: 46 },
  Insert: { key: 'Insert', code: 'Insert', keyCode: 45 }, Home: { key: 'Home', code: 'Home', keyCode: 36 },
  End: { key: 'End', code: 'End', keyCode: 35 }, PageUp: { key: 'PageUp', code: 'PageUp', keyCode: 33 },
  PageDown: { key: 'PageDown', code: 'PageDown', keyCode: 34 }, ArrowLeft: { key: 'ArrowLeft', code: 'ArrowLeft', keyCode: 37 },
  ArrowUp: { key: 'ArrowUp', code: 'ArrowUp', keyCode: 38 }, ArrowRight: { key: 'ArrowRight', code: 'ArrowRight', keyCode: 39 },
  ArrowDown: { key: 'ArrowDown', code: 'ArrowDown', keyCode: 40 },
};
const LOWER_KEYS = Object.fromEntries([...Object.keys(NAMED_KEYS), 'esc'].map((name) => [name.toLowerCase(), NAMED_KEYS[name] || NAMED_KEYS.Escape]));
const SHIFTED_SYMBOLS = '~!@#$%^&*()_+{}|:"<>?';
const BASE_SYMBOLS = '`1234567890-=[]\\;\',./';
const SYMBOL_CODES = {
  ' ': ['Space', 32], '`': ['Backquote', 192], '-': ['Minus', 189], '=': ['Equal', 187], '[': ['BracketLeft', 219],
  ']': ['BracketRight', 221], '\\': ['Backslash', 220], ';': ['Semicolon', 186], "'": ['Quote', 222], ',': ['Comma', 188],
  '.': ['Period', 190], '/': ['Slash', 191],
};

function delay(ms) {
  return new Promise((done) => setTimeout(done, ms));
}

function isExecutableFile(file) {
  try {
    const stats = statSync(file);
    return stats.isFile() && (stats.mode & 0o111) !== 0;
  } catch {
    return false;
  }
}

function findChrome(explicit) {
  const given = explicit ?? process.env.CHROME;
  if (given && isExecutableFile(given)) return given;
  const directories = (process.env.PATH || '').split(delimiter);
  for (const name of BROWSER_NAMES) {
    const found = directories.map((dir) => join(dir, name)).find(isExecutableFile);
    if (found) return found;
  }
  throw new Error('no Chrome or Chromium found: set CHROME to a browser executable, for example export CHROME="$(command -v chromium)"');
}

function exceptionText(details) {
  const description = details.exception && details.exception.description;
  if (!description) return [details.text, details.exception && details.exception.value].filter((part) => part !== undefined).join(' ');
  const [first, ...stack] = description.split('\n');
  const frame = stack.find((line) => line.trim().startsWith('at '));
  return frame ? `${first} ${frame.trim()}` : first;
}

function describeKey(name) {
  if (Object.hasOwn(NAMED_KEYS, name)) return NAMED_KEYS[name];
  if (name.length > 1) {
    if (/^F([1-9]|1[0-2])$/.test(name)) return { key: name, code: name, keyCode: 111 + Number(name.slice(1)) };
    return Object.hasOwn(LOWER_KEYS, name.toLowerCase()) ? LOWER_KEYS[name.toLowerCase()] : null;
  }
  const shifted = SHIFTED_SYMBOLS.indexOf(name);
  const base = shifted === -1 ? name : BASE_SYMBOLS[shifted];
  const upper = base.toUpperCase();
  let code = SYMBOL_CODES[base] || null;
  if (upper >= 'A' && upper <= 'Z') code = ['Key' + upper, upper.charCodeAt(0)];
  if (base >= '0' && base <= '9') code = ['Digit' + base, base.charCodeAt(0)];
  if (!code) return null;
  return { key: name, code: code[0], keyCode: code[1], text: name, modifiers: base !== name || upper === name && name !== name.toLowerCase() ? 8 : 0 };
}

function pointExpression(selector, scroll) {
  const intoView = scroll ? "node.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' });" : '';
  const start = `const node = document.querySelector(${JSON.stringify(selector)}); if (!node) return 'missing'; ${intoView}`;
  const box = "const box = node.getBoundingClientRect(); if (!box.width || !box.height) return 'empty';";
  return `(() => { ${start} ${box} return { x: box.left + box.width / 2, y: box.top + box.height / 2 }; })()`;
}

function readPortFile(file) {
  try {
    const [port, path] = readFileSync(file, 'utf8').split('\n');
    return port && path ? { port, path } : null;
  } catch {
    return null;
  }
}

function openSocket(url) {
  return new Promise((done, reject) => {
    const socket = new WebSocket(url);
    const timer = setTimeout(() => {
      socket.close();
      reject(new Error(`could not connect to ${url} within 10 s`));
    }, 10000);
    socket.addEventListener('open', () => {
      clearTimeout(timer);
      done(socket);
    });
    socket.addEventListener('error', () => {
      clearTimeout(timer);
      reject(new Error(`could not connect to ${url}`));
    });
  });
}

function removeDirectory(dir) {
  try {
    rmSync(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
    return true;
  } catch {
    return false;
  }
}

class Connection {
  constructor(socket) {
    this.socket = socket;
    this.pending = new Map();
    this.listeners = new Set();
    this.lastId = 0;
    socket.addEventListener('message', (event) => this.receive(event.data));
    socket.addEventListener('close', () => this.failPending(new Error('the browser connection closed')));
  }

  on(listener) {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  close() {
    this.failPending(new Error('the browser connection closed'));
    this.socket.close();
  }

  receive(text) {
    const message = JSON.parse(text);
    if (message.id === undefined) {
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

  send(method, params = {}, sessionId) {
    if (this.socket.readyState !== WebSocket.OPEN) return Promise.reject(new Error('the browser connection closed'));
    const id = ++this.lastId;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`${method} got no answer within ${COMMAND_TIMEOUT_MS} ms`));
      }, COMMAND_TIMEOUT_MS);
      this.pending.set(id, { method, resolve, reject, timer });
      this.socket.send(JSON.stringify({ id, method, params, sessionId }));
    });
  }
}

class Browser {
  constructor(binary, profile, width, height) {
    this.profile = profile;
    this.connection = null;
    this.failure = null;
    this.output = '';
    this.closed = false;
    this.child = spawn(binary, [
      '--headless', '--no-first-run', '--disable-gpu', `--user-data-dir=${profile}`, '--remote-debugging-port=0',
      '--remote-allow-origins=*', `--window-size=${width},${height}`, 'about:blank',
    ], { stdio: ['ignore', 'ignore', 'pipe'] });
    this.exited = new Promise((done) => this.child.once('exit', done));
    this.child.stderr.on('data', (chunk) => {
      this.output = (this.output + chunk).slice(-2000);
    });
    this.child.on('error', (error) => {
      this.failure = error;
    });
  }

  hasExited() {
    return this.child.exitCode !== null || this.child.signalCode !== null;
  }

  async connect() {
    const file = join(this.profile, 'DevToolsActivePort');
    const deadline = Date.now() + START_TIMEOUT_MS;
    for (let address = readPortFile(file); !address; address = readPortFile(file)) {
      if (this.failure) throw this.failure;
      if (this.hasExited()) throw new Error(`the browser exited before it opened its DevTools port\n${this.output}`);
      if (Date.now() > deadline) throw new Error(`the browser did not open its DevTools port within ${START_TIMEOUT_MS} ms\n${this.output}`);
      await delay(50);
    }
    this.connection = new Connection(await openSocket(`ws://127.0.0.1:${address.port}${address.path}`));
  }

  async waitExit(timeout) {
    if (this.hasExited()) return true;
    let timer;
    await Promise.race([this.exited, new Promise((done) => {
      timer = setTimeout(done, timeout);
    })]);
    clearTimeout(timer);
    return this.hasExited();
  }

  async shutdown() {
    if (this.closed) return;
    this.closed = true;
    if (!this.hasExited() && this.connection) {
      this.connection.send('Browser.close').catch(() => {});
      if (!(await this.waitExit(3000))) this.child.kill('SIGKILL');
      await this.waitExit(5000);
    }
    if (this.connection) this.connection.close();
    removeDirectory(this.profile);
  }
}

class Page {
  constructor(browser, connection, sessionId) {
    this.browser = browser;
    this.connection = connection;
    this.sessionId = sessionId;
    this.exceptions = [];
    connection.on((message) => {
      if (message.method === 'Runtime.exceptionThrown' && message.sessionId === sessionId) {
        this.exceptions.push(exceptionText(message.params.exceptionDetails));
      }
    });
  }

  command(method, params = {}) {
    return this.connection.send(method, params, this.sessionId);
  }

  close() {
    return this.browser.shutdown();
  }

  waitEvent(method, timeout = START_TIMEOUT_MS) {
    return new Promise((resolve, reject) => {
      const off = this.connection.on((message) => {
        if (message.method !== method || message.sessionId !== this.sessionId) return;
        clearTimeout(timer);
        off();
        resolve(message.params);
      });
      const timer = setTimeout(() => {
        off();
        reject(new Error(`the page did not fire ${method} within ${timeout} ms`));
      }, timeout);
    });
  }

  async evaluate(expression) {
    const reply = await this.command('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (reply.exceptionDetails) throw new Error(`the page threw in evaluate(${expression}): ${exceptionText(reply.exceptionDetails)}`);
    return reply.result.value;
  }

  async waitFor(expression, { timeout = 5000 } = {}) {
    const deadline = Date.now() + timeout;
    let last = null;
    for (;;) {
      try {
        const value = await this.evaluate(expression);
        if (value) return value;
      } catch (error) {
        last = error;
      }
      if (Date.now() >= deadline) {
        throw new Error(`waitFor gave up after ${timeout} ms on: ${expression}${last ? ` (last error: ${last.message})` : ''}`);
      }
      await delay(50);
    }
  }

  async locate(selector, scroll) {
    const point = await this.evaluate(pointExpression(selector, scroll));
    if (point === 'missing') throw new Error(`nothing matches ${selector}`);
    if (point === 'empty') throw new Error(`${selector} has no box to point at`);
    return point;
  }

  async hover(selector) {
    const point = await this.locate(selector, true);
    await this.mouseMove(point.x, point.y);
  }

  async click(selector) {
    const point = await this.locate(selector, true);
    await this.clickAt(point.x, point.y);
  }

  center(selector) {
    return this.locate(selector, false);
  }

  mouseMove(x, y) {
    return this.command('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y });
  }

  async clickAt(x, y) {
    await this.mouseMove(x, y);
    const press = { x, y, button: 'left', clickCount: 1 };
    await this.command('Input.dispatchMouseEvent', { type: 'mousePressed', ...press });
    await this.command('Input.dispatchMouseEvent', { type: 'mouseReleased', ...press });
  }

  async keyEvent(type, key) {
    const event = { type, key: key.key, code: key.code, windowsVirtualKeyCode: key.keyCode, modifiers: key.modifiers || 0 };
    if (type === 'keyDown' && key.text !== undefined) event.text = key.text;
    await this.command('Input.dispatchKeyEvent', event);
  }

  async press(name) {
    const key = describeKey(name);
    if (!key) throw new Error(`press: unknown key ${name}`);
    await this.keyEvent('keyDown', key);
    await this.keyEvent('keyUp', key);
  }

  async type(text) {
    for (const char of text) {
      const key = char === '\n' ? NAMED_KEYS.Enter : describeKey(char);
      if (!key) {
        await this.command('Input.insertText', { text: char });
      } else {
        await this.keyEvent('keyDown', key);
        await this.keyEvent('keyUp', key);
      }
    }
  }

  setViewport(width, height) {
    return this.command('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false });
  }

  back() {
    return this.evaluate('void history.back()');
  }

  url() {
    return this.evaluate('location.href');
  }

  async screenshot(file, { maxBytes = 150000 } = {}) {
    for (let quality = 90; ; quality -= 10) {
      const { data } = await this.command('Page.captureScreenshot', { format: 'jpeg', quality });
      const bytes = Buffer.from(data, 'base64');
      if (bytes.length <= maxBytes || quality <= 20) {
        mkdirSync(dirname(file), { recursive: true });
        writeFileSync(file, bytes);
        return bytes.length;
      }
    }
  }
}

export async function open(url, { chrome, width = 1440, height = 900, reducedMotion = true } = {}) {
  const browser = new Browser(findChrome(chrome), mkdtempSync(join(tmpdir(), 'lineage-chrome-')), width, height);
  try {
    await browser.connect();
    const connection = browser.connection;
    const { targetId } = await connection.send('Target.createTarget', { url: 'about:blank' });
    const { sessionId } = await connection.send('Target.attachToTarget', { targetId, flatten: true });
    const page = new Page(browser, connection, sessionId);
    await page.setViewport(width, height);
    if (reducedMotion) {
      await page.command('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-reduced-motion', value: 'reduce' }] });
    }
    await page.command('Page.enable');
    await page.command('Runtime.enable');
    const loaded = page.waitEvent('Page.loadEventFired');
    const navigation = await page.command('Page.navigate', { url });
    if (navigation.errorText) throw new Error(`the browser could not open ${url}: ${navigation.errorText}`);
    await loaded;
    return page;
  } catch (error) {
    await browser.shutdown();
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
  const options = { width: 1440, height: 900 };
  const names = ['--eval', '--shot', '--width', '--height'];
  while (argv.length > 0) {
    const argument = argv.shift();
    if (names.includes(argument)) {
      const value = argv.shift();
      if (value === undefined) throw new Error(`${argument} needs a value\n${USAGE}`);
      options[argument.slice(2)] = argument === '--width' || argument === '--height' ? Number(value) : value;
    } else if (argument.startsWith('-') || options.url !== undefined) {
      throw new Error(`unexpected argument ${argument}\n${USAGE}`);
    } else {
      options.url = argument;
    }
  }
  const sized = Number.isInteger(options.width) && options.width > 0 && Number.isInteger(options.height) && options.height > 0;
  if (options.url === undefined || !sized) throw new Error(USAGE);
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
