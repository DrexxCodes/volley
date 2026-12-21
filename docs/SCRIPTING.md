# Scripting

Scripts are JavaScript (ES2015+, run by goja). Each request has a **Pre-request** script (runs before the request is built) and a **Post-response** script (runs after the response arrived). Scripts get 5 seconds, then they are stopped.

Pre-request scripts see the request as written: `{{variables}}` in the URL, headers and body are not expanded yet. Variables you set with `volley.env.set` are available to the expansion that follows.

## volley.env

```js
volley.env.get('token')          // value, or null when it does not exist
volley.env.set('token', 'abc')   // saved to the active environment (or globals)
volley.env.unset('token')        // removed for the current request only
```

Values are stored as strings. Objects are saved as JSON.

## volley.request

Readable everywhere, writable in pre-request scripts.

```js
volley.request.url
volley.request.method
volley.request.headers    // plain object, add or delete keys
volley.request.body       // string
```

```js
// sign the request
volley.request.headers['X-Signature'] =
  volley.crypto.hmacSha256(volley.env.get('secret'), volley.request.url)
```

## volley.response (post-response only)

```js
volley.response.status       // 200
volley.response.statusText   // "OK"
volley.response.headers      // lowercased names: headers['content-type']
volley.response.time         // total time in ms
volley.response.size         // bytes
volley.response.text()       // body as string
volley.response.json()       // parsed body, throws if it is not JSON
```

## Tests

```js
volley.test('returns the user', () => {
  const user = volley.response.json()
  volley.expect(volley.response.status).toBe(200)
  volley.expect(user.id).toBeGreaterThan(0)
  volley.expect(user).toHaveProperty('profile.email')
})
```

A test passes when its function returns without throwing. Results show in the response Tests tab and in the runner.

Matchers: `toBe`, `toEqual` (deep), `toContain` (string or array), `toMatch` (regex), `toBeGreaterThan`, `toBeGreaterThanOrEqual`, `toBeLessThan`, `toBeLessThanOrEqual`, `toBeTruthy`, `toBeFalsy`, `toBeNull`, `toBeDefined`, `toHaveLength`, `toHaveProperty(path, value?)`. Put `.not` in front to negate: `volley.expect(x).not.toBe(1)`.

## volley.crypto

```js
volley.crypto.sha256('text')            // hex
volley.crypto.md5('text')               // hex
volley.crypto.hmacSha256('key', 'text') // hex
volley.crypto.base64Encode('text')
volley.crypto.base64Decode('dGV4dA==')
```

## console

`console.log`, `info`, `warn`, `error` and `debug` write to the Console tab of the response.

## Without scripts

Most checks need no code: use the **Tests** tab (assertion builder) and the **Extract** tab (copy a value from the response into a variable).
