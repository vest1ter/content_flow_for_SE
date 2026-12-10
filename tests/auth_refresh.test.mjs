import { readFile } from 'node:fs/promises';
import { test } from 'node:test';
import assert from 'node:assert/strict';

const source = await readFile(new URL('../src/frontend/src/api/config.js', import.meta.url), 'utf8');

async function setup(fetchImplementation) {
  const entries = new Map([['access_token', 'expired'], ['refresh_token', 'refresh']]);
  globalThis.localStorage = {
    getItem: key => entries.get(key) ?? null,
    setItem: (key, value) => entries.set(key, value),
    removeItem: key => entries.delete(key)
  };
  globalThis.fetch = fetchImplementation;
  const module = await import(`data:text/javascript;base64,${Buffer.from(source + `\n// ${Math.random()}`).toString('base64')}`);
  return { ...module, entries };
}

test('FR-2 retries a protected request after refresh', async () => {
  const calls = [];
  const { authFetch, entries } = await setup(async (url, options) => {
    calls.push({url, options});
    if (url.endsWith('/auth/refresh')) return {ok:true, json:async () => ({access_token:'new-access'})};
    return {status: options.headers.Authorization === 'Bearer new-access' ? 200 : 401};
  });
  const response = await authFetch('/business', {headers:{Authorization:'Bearer expired'}});
  assert.equal(response.status, 200);
  assert.equal(calls.length, 3);
  assert.equal(entries.get('refresh_token'), 'refresh');
  assert.equal(calls[2].options.headers.Authorization, 'Bearer new-access');
});

test('FR-2 concurrent failures share one refresh', async () => {
  let refreshCalls = 0;
  const { authFetch } = await setup(async (url, options) => {
    if (url.endsWith('/auth/refresh')) {
      refreshCalls++;
      await new Promise(resolve => setTimeout(resolve, 5));
      return {ok:true, json:async () => ({access_token:'new-access'})};
    }
    return {status: options.headers.Authorization === 'Bearer new-access' ? 200 : 401};
  });
  const responses = await Promise.all([1, 2].map(() => authFetch('/business', {headers:{Authorization:'Bearer expired'}})));
  assert.deepEqual(responses.map(r => r.status), [200,200]);
  assert.equal(refreshCalls, 1);
});

test('FR-2 invalid refresh clears the session and does not retry', async () => {
  let calls = 0;
  const { authFetch, entries } = await setup(async url => {
    calls++;
    return url.endsWith('/auth/refresh') ? {ok:false,status:401} : {status:401};
  });
  await assert.rejects(() => authFetch('/business'), /Сессия истекла/);
  assert.equal(entries.has('access_token'), false);
  assert.equal(entries.has('refresh_token'), false);
  assert.equal(calls, 2);
});

test('FR-1 unconfirmed login opens email confirmation without creating a session', async () => {
  const { entries } = await setup(async () => ({status:403, ok:false, json:async () => ({confirmed:false,email_confirm_token:'email-only'})}));
  const configUrl = `data:text/javascript;base64,${Buffer.from(source).toString('base64')}`;
  const authSource = (await readFile(new URL('../src/frontend/src/api/authService.js', import.meta.url), 'utf8')).replace("from './config'", `from '${configUrl}'`);
  const { authService } = await import(`data:text/javascript;base64,${Buffer.from(authSource).toString('base64')}`);
  entries.delete('access_token');
  const result = await authService.login('owner@example.com','Coffee2026');
  assert.equal(result.data.requiresEmailConfirmation, true);
  assert.equal(entries.get('email_confirm_token'),'email-only');
  assert.equal(entries.has('access_token'),false);
});
