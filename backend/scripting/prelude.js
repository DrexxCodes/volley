// Volley script prelude. It runs before every user script and builds the
// `volley` object and `console` out of a handful of native functions that the
// Go side provides (all prefixed with __):
//
//   __input                 JSON string: { request, response }
//   __envGet(k) / __envSet(k, v) / __envUnset(k)
//   __log(text)
//   __testResult(name, passed, message)
//   __sha256(s) / __md5(s) / __hmacSha256(key, s)   hex digests
//   __b64enc(s) / __b64dec(s)
//
// After the user script ran, the Go side calls __output() to read back the
// (possibly modified) request as JSON.
(function (global) {
  'use strict';

  var input = JSON.parse(global.__input);

  function fmt(v) {
    if (typeof v === 'string') return JSON.stringify(v);
    if (typeof v === 'undefined') return 'undefined';
    try {
      var s = JSON.stringify(v);
      return typeof s === 'undefined' ? String(v) : s;
    } catch (e) {
      return String(v);
    }
  }

  function deepEqual(a, b) {
    if (a === b) return true;
    if (typeof a !== typeof b || a === null || b === null || typeof a !== 'object') return false;
    if (Array.isArray(a) !== Array.isArray(b)) return false;
    var ka = Object.keys(a);
    var kb = Object.keys(b);
    if (ka.length !== kb.length) return false;
    for (var i = 0; i < ka.length; i++) {
      if (!Object.prototype.hasOwnProperty.call(b, ka[i])) return false;
      if (!deepEqual(a[ka[i]], b[ka[i]])) return false;
    }
    return true;
  }

  function fail(message) {
    var e = new Error(message);
    e.name = 'AssertionError';
    throw e;
  }

  function getPath(obj, path) {
    var parts = String(path)
      .replace(/\[(\d+)\]/g, '.$1')
      .split('.')
      .filter(function (p) {
        return p !== '';
      });
    var cur = obj;
    for (var i = 0; i < parts.length; i++) {
      if (cur === null || typeof cur === 'undefined' || !(parts[i] in Object(cur))) {
        return { found: false };
      }
      cur = cur[parts[i]];
    }
    return { found: true, value: cur };
  }

  function matchers(actual, negate) {
    function check(ok, message) {
      if (negate ? ok : !ok) fail((negate ? 'expected NOT: ' : '') + message);
    }
    return {
      toBe: function (e) {
        check(actual === e, 'expected ' + fmt(actual) + ' to be ' + fmt(e));
      },
      toEqual: function (e) {
        check(deepEqual(actual, e), 'expected ' + fmt(actual) + ' to equal ' + fmt(e));
      },
      toContain: function (e) {
        var ok = false;
        if (typeof actual === 'string') ok = actual.indexOf(String(e)) >= 0;
        else if (Array.isArray(actual)) ok = actual.some(function (x) { return deepEqual(x, e); });
        check(ok, 'expected ' + fmt(actual) + ' to contain ' + fmt(e));
      },
      toMatch: function (re) {
        var rx = re instanceof RegExp ? re : new RegExp(String(re));
        check(rx.test(String(actual)), 'expected ' + fmt(actual) + ' to match ' + String(rx));
      },
      toBeGreaterThan: function (n) {
        check(actual > n, 'expected ' + fmt(actual) + ' to be greater than ' + fmt(n));
      },
      toBeGreaterThanOrEqual: function (n) {
        check(actual >= n, 'expected ' + fmt(actual) + ' to be at least ' + fmt(n));
      },
      toBeLessThan: function (n) {
        check(actual < n, 'expected ' + fmt(actual) + ' to be less than ' + fmt(n));
      },
      toBeLessThanOrEqual: function (n) {
        check(actual <= n, 'expected ' + fmt(actual) + ' to be at most ' + fmt(n));
      },
      toBeTruthy: function () {
        check(!!actual, 'expected ' + fmt(actual) + ' to be truthy');
      },
      toBeFalsy: function () {
        check(!actual, 'expected ' + fmt(actual) + ' to be falsy');
      },
      toBeNull: function () {
        check(actual === null, 'expected ' + fmt(actual) + ' to be null');
      },
      toBeDefined: function () {
        check(typeof actual !== 'undefined', 'expected a defined value');
      },
      toHaveLength: function (n) {
        check(actual != null && actual.length === n, 'expected length ' + fmt(n) + ' but got ' + fmt(actual == null ? actual : actual.length));
      },
      toHaveProperty: function (path, value) {
        var r = getPath(actual, path);
        var ok = r.found;
        if (ok && arguments.length > 1) ok = deepEqual(r.value, value);
        check(ok, 'expected ' + fmt(actual) + ' to have property ' + fmt(path) + (arguments.length > 1 ? ' equal to ' + fmt(value) : ''));
      },
    };
  }

  function expect(actual) {
    var m = matchers(actual, false);
    m.not = matchers(actual, true);
    return m;
  }

  var envApi = {
    get: function (k) {
      return global.__envGet(String(k));
    },
    set: function (k, v) {
      global.__envSet(String(k), v === null || typeof v === 'undefined' ? '' : typeof v === 'object' ? JSON.stringify(v) : String(v));
    },
    unset: function (k) {
      global.__envUnset(String(k));
    },
  };

  var response = null;
  if (input.response) {
    var r = input.response;
    var parsed;
    var parsedDone = false;
    response = {
      status: r.status,
      statusText: r.statusText,
      headers: r.headers || {},
      time: r.time,
      size: r.size,
      text: function () {
        return r.body;
      },
      json: function () {
        if (!parsedDone) {
          parsed = JSON.parse(r.body);
          parsedDone = true;
        }
        return parsed;
      },
    };
  }

  var volley = {
    env: envApi,
    request: input.request,
    response: response,
    test: function (name, fn) {
      try {
        fn();
        global.__testResult(String(name), true, '');
      } catch (e) {
        global.__testResult(String(name), false, e && e.message ? String(e.message) : String(e));
      }
    },
    expect: expect,
    crypto: {
      sha256: function (s) {
        return global.__sha256(String(s));
      },
      md5: function (s) {
        return global.__md5(String(s));
      },
      hmacSha256: function (key, s) {
        return global.__hmacSha256(String(key), String(s));
      },
      base64Encode: function (s) {
        return global.__b64enc(String(s));
      },
      base64Decode: function (s) {
        return global.__b64dec(String(s));
      },
    },
  };

  function logger(level) {
    return function () {
      var parts = [];
      for (var i = 0; i < arguments.length; i++) {
        var a = arguments[i];
        parts.push(typeof a === 'string' ? a : fmt(a));
      }
      global.__log((level ? '[' + level + '] ' : '') + parts.join(' '));
    };
  }

  global.volley = volley;
  global.console = {
    log: logger(''),
    info: logger(''),
    debug: logger('debug'),
    warn: logger('warn'),
    error: logger('error'),
  };
  global.__output = function () {
    var q = volley.request || {};
    return JSON.stringify({
      url: q.url == null ? '' : String(q.url),
      method: q.method == null ? '' : String(q.method),
      headers: q.headers || {},
      body: q.body == null ? '' : String(q.body),
    });
  };
})(this);
