"""Container test entry point: retain failures and report actual Go case count."""
import json
import subprocess
import sys

process = subprocess.Popen(
    ['go', 'test', '-count=1', '-json', './...'],
    stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
)
passed = set()
for line in process.stdout:
    try:
        event = json.loads(line)
    except json.JSONDecodeError:
        print(line, end='', flush=True)
        continue
    if 'Output' in event:
        print(event['Output'], end='', flush=True)
    if event.get('Action') == 'pass' and event.get('Test'):
        passed.add((event.get('Package', ''), event['Test']))
exit_code = process.wait()
if exit_code:
    sys.exit(exit_code)
leaves = [name for package, name in passed if not any(
    other_package == package and other.startswith(name + '/') for other_package, other in passed
)]
print(f'Go test cases passed: {len(leaves)}', flush=True)
sys.exit(subprocess.call(['node', '--test', '../../tests/auth_refresh.test.mjs']))
