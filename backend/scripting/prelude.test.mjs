// Tests the JavaScript prelude on its own with Node, using fake natives.
// Run with:  node --test backend/scripting/prelude.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import vm from 'node:vm'
import crypto from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const prelude = fs.readFileSync(path.join(here, 'prelude.js'), 'utf8')

function run(code, input) {
  const state = { env: { ...(input.env || {}) }, set: {}, unset: [], logs: [], tests: [] }
  const sandbox = {
    __input: JSON.stringify({ request: input.request, response: input.response || null }),
    __envGet: (k) => (k in state.env ? state.env[k] : null),
    __envSet: (k, v) => { state.env[k] = v; state.set[k] = v },
    __envUnset: (k) => { delete state.env[k]; state.unset.push(k) },
    __log: (s) => state.logs.push(s),
    __testResult: (name, passed, message) => state.tests.push({ name, passed, message }),
    __sha256: (s) => crypto.createHash('sha256').update(s).digest('hex'),
    __md5: (s) => crypto.createHash('md5').update(s).digest('hex'),
    __hmacSha256: (k, s) => crypto.createHmac('sha256', k).update(s).digest('hex'),
    __b64enc: (s) => Buffer.from(s).toString('base64'),
    __b64dec: (s) => Buffer.from(s, 'base64').toString(),
  }
  vm.createContext(sandbox)
  vm.runInContext(prelude, sandbox)
  let error = null
  try { vm.runInContext(code, sandbox) } catch (e) { error = String(e.message) }
  state.output = JSON.parse(vm.runInContext('__output()', sandbox))
  state.error = error
  return state
}

const req = { url: 'https://x.test/a', method: 'GET', headers: { Accept: '*/*' }, body: '' }

test('pre-request script mutates the request and env', () => {
  const s = run(`
    volley.request.headers['X-Sig'] = volley.crypto.hmacSha256('k', volley.request.url);
    volley.request.method = 'POST';
    volley.request.body = JSON.stringify({ n: 1 });
    volley.env.set('token', 'abc');
    volley.env.set('obj', { a: 1 });
    console.log('hi', 5, { a: 1 });
  `, { request: req })
  assert.equal(s.error, null)
  assert.equal(s.output.method, 'POST')
  assert.equal(s.output.body, '{"n":1}')
  assert.equal(s.output.headers['X-Sig'], crypto.createHmac('sha256', 'k').update('https://x.test/a').digest('hex'))
  assert.deepEqual(s.set, { token: 'abc', obj: '{"a":1}' })
  assert.deepEqual(s.logs, ['hi 5 {"a":1}'])
})

test('post-response tests and expect matchers', () => {
  const response = { status: 200, statusText: 'OK', headers: { 'content-type': 'application/json' }, time: 12.5, size: 40, body: '{"user":{"id":7,"tags":["a","b"]}}' }
  const s = run(`
    volley.test('status is 200', () => volley.expect(volley.response.status).toBe(200));
    volley.test('json shape', () => {
      const j = volley.response.json();
      volley.expect(j.user.id).toBeGreaterThan(5);
      volley.expect(j.user.tags).toContain('b');
      volley.expect(j).toHaveProperty('user.tags[1]', 'b');
      volley.expect(j.user).toEqual({ id: 7, tags: ['a', 'b'] });
      volley.expect(volley.response.headers['content-type']).toMatch(/json/);
      volley.expect(volley.response.time).toBeLessThan(100);
      volley.expect(5).not.toBe(6);
    });
    volley.test('this fails', () => volley.expect(volley.response.status).toBe(404));
    volley.test('negated fails', () => volley.expect(1).not.toBe(1));
    volley.test('throws', () => { throw new Error('boom') });
    volley.env.set('userId', volley.response.json().user.id);
  `, { request: req, response })
  assert.equal(s.error, null)
  assert.deepEqual(s.tests.map((t) => t.passed), [true, true, false, false, false])
  assert.match(s.tests[2].message, /expected 200 to be 404/)
  assert.match(s.tests[3].message, /NOT/)
  assert.equal(s.tests[4].message, 'boom')
  assert.equal(s.set.userId, '7')
})

test('env get returns what was set, unset removes it', () => {
  const s = run(`
    volley.env.set('a', 1);
    console.log(volley.env.get('a'), volley.env.get('missing'));
    volley.env.unset('a');
    console.log(volley.env.get('a'));
    console.log(volley.crypto.sha256('abc'), volley.crypto.md5('abc'), volley.crypto.base64Encode('hi'), volley.crypto.base64Decode('aGk='));
  `, { request: req, env: { existing: 'yes' } })
  assert.equal(s.logs[0], '1 null')
  assert.equal(s.logs[1], 'null')
  assert.match(s.logs[2], /^ba7816bf.* 900150983cd24fb0d6963f7d28e17f72 aGk= hi$/)
  assert.deepEqual(s.unset, ['a'])
})

test('a throwing script reports the error', () => {
  const s = run(`throw new Error('nope')`, { request: req })
  assert.equal(s.error, 'nope')
})
