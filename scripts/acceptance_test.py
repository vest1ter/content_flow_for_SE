"""Repeatable FR-1..FR-9 checks against a running DEMO deployment.

Creates two unique demo accounts and removes their businesses on success.
Reads one-time demo codes from Redis; never prints tokens or codes.
Requires only Python's standard library. Run after docker compose up app.
"""
import base64
import json
import os
import socket
import time
import urllib.error
import urllib.request
import uuid
from datetime import datetime, timezone, timedelta
from pathlib import Path

env = dict(os.environ)
if Path('.env').exists():
    env.update(dict(line.split('=', 1) for line in Path('.env').read_text(encoding='utf-8-sig').splitlines()
                    if '=' in line and not line.startswith('#')))
BASE = os.getenv('ACCEPTANCE_URL', f"http://localhost:{env.get('API_GATEWAY_PORT', '8080')}/api/v1")
checks = 0


def check(condition, name):
    global checks
    if not condition:
        raise AssertionError(name)
    checks += 1
    print(f'PASS {name}', flush=True)


def call(method, path, body=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    headers = {'Content-Type': 'application/json'}
    if token:
        headers['Authorization'] = f'Bearer {token}'
    request = urllib.request.Request(BASE + path, data=data, method=method, headers=headers)
    try:
        response = urllib.request.urlopen(request, timeout=60)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        return response.status, json.loads(response.read() or b'{}')


def payload(token):
    value = token.split('.')[1]
    return json.loads(base64.urlsafe_b64decode(value + '=' * (-len(value) % 4)))


def code_for(user_id, prefix='code'):
    # Redis RESP GET; no external Python dependencies.
    key = f'{prefix} {user_id}'.encode()
    with socket.create_connection((os.getenv('ACCEPTANCE_REDIS_HOST', 'localhost'), int(os.getenv('ACCEPTANCE_REDIS_PORT', env.get('REDIS_PORT', 6379)))), timeout=5) as conn:
        conn.sendall(b'*2\r\n$3\r\nGET\r\n$' + str(len(key)).encode() + b'\r\n' + key + b'\r\n')
        with conn.makefile('rb') as stream:
            length = stream.readline().strip()
            if length == b'$-1':
                raise AssertionError('Demo verification code missing in Redis')
            return int(stream.readline().strip())


def account(suffix):
    email = f'lab6-{suffix}-{uuid.uuid4().hex[:10]}@example.com'
    password = 'DemoCoffee2026'
    status, registered = call('POST', '/auth/register', dict(username=email.split('@')[0], email=email, password=password))
    check(status == 201, 'FR-1 register ' + suffix)
    email_token = registered['email_confirm_token']
    user_id = payload(email_token)['id']
    code = code_for(user_id)
    status, _ = call('POST', '/auth/confirm', dict(email_token=email_token, code=(code + 1) % 1000000))
    check(status == 400, 'FR-1 wrong code rejected ' + suffix)
    status, confirmed = call('POST', '/auth/confirm', dict(email_token=email_token, code=code))
    check(status == 200 and confirmed['confirmed'], 'FR-1 confirm ' + suffix)
    return email, password, confirmed, user_id


def main():
    check(env.get('APP_CONFIG__ML__MOCK') == 'true' and env.get('APP_CONFIG__TELEGRAM__MOCK') == 'true', 'demo settings')
    deadline = time.monotonic() + 180
    while True:
        try:
            if call('GET', '/business')[0] == 401:
                break
        except (OSError, ValueError):
            pass
        if time.monotonic() > deadline:
            raise TimeoutError('Gateway did not become ready')
        time.sleep(2)
    email, password, session, user_id = account('owner')
    _, _, foreign, _ = account('other')
    token = session['access_token']
    status, logged = call('POST', '/auth/login', dict(username=email, password=password))
    check(status == 200 and logged.get('access_token'), 'FR-2 login by email')
    status, refreshed = call('POST', '/auth/refresh', dict(refresh_token=session['refresh_token']))
    check(status == 200 and refreshed.get('access_token'), 'FR-2 refresh session')
    check(call('GET', '/business')[0] == 401, 'NFR-3 protected API without token')

    ids = []
    for name in ['Кофейня Acme', 'Пекарня Acme']:
        status, created = call('POST', '/business/create', dict(name=name, industry='Еда', description='Кофе и выпечка', communication_style='friendly'), token)
        check(status in (200, 201) and created.get('business'), 'FR-4 create ' + name)
        ids.append(created['business']['id'])
    status, rejected = call('POST', '/business/create', dict(name='Третий бизнес', industry='Еда', communication_style='friendly'), token)
    check(status == 409 and '2' in rejected.get('error', ''), 'FR-4 third business rejected with limit')
    check(len(call('GET', '/business', token=token)[1]['businesses']) == 2, 'FR-4 rejected creation did not change data')
    status, _ = call('PUT', '/business/update/' + ids[0], {'description':'Новое описание кофейни'}, token)
    check(status == 200 and call('GET', '/business/get/' + ids[0], token=token)[1]['business']['decriprion'] == 'Новое описание кофейни', 'FR-4 update persists')
    check(call('GET', '/business/get/' + ids[0], token=foreign['access_token'])[0] in (403,404), 'FR-8 foreign business hidden')
    check(call('POST', '/content/generate_post/' + ids[0], {'description':'Меню'}, foreign['access_token'])[0] in (403,404), 'FR-8 foreign business cannot generate')
    check(call('PUT', '/business/set/' + ids[1], token=token)[0] == 200, 'FR-5 switch active business')
    check(call('GET', '/business/active', token=token)[1]['business']['id'] == ids[1], 'FR-5 selected profile persists')

    now = datetime.now(timezone.utc)
    start = int((now - timedelta(days=30)).timestamp())
    status, analysis = call('GET', f'/content/telegram_channel?channel_username=@demo&start_date={start}&end_date={int(now.timestamp())}', token=token)
    posts = analysis.get('telegram_post', [])
    check(status == 200 and 0 < len(posts) <= 5, 'FR-6 Telegram demo posts')
    check([p['views'] for p in posts] == sorted((p['views'] for p in posts), reverse=True), 'FR-6 sorted by views')
    status, generated = call('POST', '/content/generate_post_telegram/' + ids[1], {'selected_post':posts[:1]}, token)
    check(status == 200 and generated.get('generated_post'), 'FR-7 generate from Telegram')
    status, generated = call('POST', '/content/generate_post/' + ids[1], {'description':'Осеннее меню','goal':1,'tone':'friendly'}, token)
    check(status == 200 and generated.get('generated_post'), 'FR-8 generate business post')
    status, rejected = call('POST', '/content/generate_post/' + ids[1], {'description':'  '}, token)
    check(status == 400 and rejected.get('error') == 'Описание поста обязательно', 'FR-8 empty description rejected')

    for count, days in [(7,7), (10,3)]:
        status, result = call('POST', '/content/generate_content_plan/' + ids[1], dict(total_posts=count, period_days=days, goal=0), token)
        items = result.get('content_plan_item', [])
        check(status == 200 and len(items) == count and result.get('plan_id'), f'FR-9 generate {count} ideas for {days} days')
        first = datetime.now(timezone.utc).replace(hour=0,minute=0,second=0,microsecond=0) + timedelta(days=1)
        check(all(int(first.timestamp()) <= p['planned_date'] < int((first + timedelta(days=days)).timestamp()) and p['title'] and p['idea'] and p['format'] and p['goal'] == 0 for p in items), 'FR-9 dates fields and goals')
        plan_id = result['plan_id']
        items[0]['title'] = 'Изменённый заголовок'
        items = items[:-1]
        status, _ = call('PUT', '/content/plan/' + plan_id, {'content_plan_item':items}, token)
        check(status == 200, 'FR-9 edit and delete idea')
        stored = call('GET', '/content/plan/' + plan_id, token=token)[1]['content_plan_item']
        check(len(stored) == count-1 and stored[0]['title'] == 'Изменённый заголовок' and stored[0]['goal'] == 0, 'FR-9 edits survive fresh GET')
        new_item = dict(items[0], title='Новая идея', idea='Описание новой идеи')
        items.append(new_item)
        check(call('PUT', '/content/plan/' + plan_id, {'content_plan_item':items}, token)[0] == 200, 'FR-9 add idea and save')
        invalid = [dict(items[0], planned_date=0)]
        check(call('PUT', '/content/plan/' + plan_id, {'content_plan_item':invalid}, token)[0] == 400, 'FR-9 invalid date rejected')
        check(len(call('GET', '/content/plan/' + plan_id, token=token)[1]['content_plan_item']) == count, 'FR-9 invalid update did not change data')
        check(call('GET', '/content/plan/' + plan_id, token=foreign['access_token'])[0] == 404, 'FR-9 foreign plan hidden')
    check(call('POST', '/content/generate_content_plan/' + ids[1], dict(total_posts=0,period_days=7), token)[0] == 400, 'FR-9 zero ideas rejected')

    status, reset = call('POST', '/auth/send-password-reset', {'email':email})
    check(status == 200, 'FR-3 request password reset')
    reset_token = reset['reset_pass_token']
    code = code_for(user_id, 'reset_code')
    check(call('POST', '/auth/confirm-password-reset', dict(reset_pass_token=reset_token,code=code))[0] == 200, 'FR-3 confirm reset code')
    check(call('POST', '/auth/reset-password', dict(reset_pass_token=reset_token,new_password='NewCoffee2026'))[0] == 200, 'FR-3 save new password')
    check(call('POST', '/auth/login', dict(username=email,password=password))[0] == 400, 'FR-3 old password no longer works')
    check(call('POST', '/auth/login', dict(username=email,password='NewCoffee2026'))[0] == 200, 'FR-3 new password works')
    for business_id in ids:
        check(call('DELETE', '/business/delete/' + business_id, token=token)[0] == 200, 'FR-4 delete business')
    check(not call('GET', '/business', token=token)[1]['businesses'], 'FR-4 deleted businesses absent after GET')
    print(f'Acceptance passed: {checks} checks. Demo LLM/Telegram; browser editing and copying require manual verification.')


if __name__ == '__main__':
    main()
