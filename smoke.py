"""End-to-end check with a local model fixture. Stop Ollama before running."""
import json
import os
import subprocess
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright


class Provider(BaseHTTPRequestHandler):
    def answer(self, data):
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.end_headers()
        self.wfile.write(json.dumps(data).encode())

    def do_GET(self):
        assert self.path == '/v1/models'
        self.answer({'data': [{'id': 'demo-model (test fixture)'}]})

    def do_POST(self):
        assert self.path == '/v1/chat/completions'
        payload = json.loads(self.rfile.read(int(self.headers['Content-Length'])))
        task = json.loads(payload['messages'][1]['content'])
        assert len(task['files']) == 1
        doc = task['files'][0]
        if 'JSON object' in payload['messages'][0]['content']:
            message = json.dumps({
                'message': 'Clamp the percentage before formatting so the progress bar stays between 0 and 100.',
                'changes': [{'path': doc['Path'], 'text': doc['Text'].replace('return value', 'return Math.max(0, Math.min(100, value))')}]
            })
        else:
            message = 'Test response'
        self.answer({'choices': [{'message': {'content': message}, 'finish_reason':'stop'}]})


def run(folder, binary):
    code = 'export function progress(value) {\n  return value;\n}\n'
    path = folder / 'progress.js'
    path.write_text(code)
    (folder / 'README.md').write_text('# Sample app')
    (folder / 'theme.css').write_text('body { margin: 0 }')
    process = subprocess.Popen([binary], env={**os.environ,'FORGEDESK_HEADLESS':'1'},
                               stdout=subprocess.PIPE, text=True)
    try:
        process.stdout.readline()
        url = process.stdout.readline().strip()
        with sync_playwright() as pw:
            browser = pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
            page = browser.new_page(viewport={'width':1360,'height':840})
            page.set_default_timeout(7000)
            errors = []
            page.on('pageerror', lambda e: errors.append(str(e)))
            page.goto(url)
            page.emulate_media(reduced_motion='reduce')
            page.screenshot(path='welcome.png')
            page.click('#theme')
            assert page.locator('html.dark').count() == 1
            page.set_viewport_size({'width':390,'height':844})
            assert page.evaluate('document.body.scrollWidth <= innerWidth')
            page.click('#panel')
            page.wait_for_selector('#open')
            page.keyboard.press('Escape')
            page.click('#tests')
            assert 'edge cases' in page.input_value('#prompt')
            page.set_viewport_size({'width':1360,'height':840})
            page.keyboard.press('Control+k')
            page.fill('#query','switch')
            page.keyboard.press('Enter')
            page.wait_for_selector('#settings[open]')
            page.click('#detect')
            page.click('#save')
            page.click('#open')
            page.fill('#path', str(folder))
            page.click('#load')
            page.fill('#filter','progress')
            assert page.locator('.file:visible').count() == 1
            page.fill('#filter','')
            page.click('[aria-label="Preview progress.js"]')
            page.wait_for_function('document.querySelector("#source").textContent.includes("return value")')
            page.keyboard.press('Escape')
            assert page.inner_text('#count') == '0 / 8'
            page.locator('#files').get_by_text('progress.js', exact=True).click()
            page.click('#chips button')
            assert page.inner_text('#count') == '0 / 8'
            page.locator('#files').get_by_text('progress.js', exact=True).click()
            assert page.evaluate('''() => {
                const {box} = comparison("a\\nb\\nc\\nd", "A\\nb\\nc\\nD")
                return box.querySelectorAll(".add").length === 2 &&
                       box.querySelectorAll(".del").length === 2 &&
                       !box.querySelector(".add").textContent.includes("b") &&
                       align(Array(2500).fill("a"),Array(2500).fill("b")) === null
            }''')
            page.fill('#prompt', 'Explain progress.')
            page.click('#send')
            page.get_by_text('Test response').wait_for()
            page.click('#clear')
            page.click('#edit')
            page.fill('#prompt','Keep progress between 0 and 100, even when the input is out of range.')
            page.click('#send')
            page.wait_for_selector('.pending')
            assert path.read_text() == code
            assert page.inner_text('.insertions') == '+1'
            assert page.inner_text('.removals') == '−1'
            page.screenshot(path='preview.png')
            page.get_by_text('Unified view',exact=True).click()
            assert page.locator('.unified .add').count() == 1
            page.get_by_text('Split view',exact=True).click()
            page.click('.pending')
            page.get_by_text('Undo',exact=True).wait_for()
            assert 'Math.max' in path.read_text()
            page.get_by_text('Undo',exact=True).click()
            page.get_by_text('progress.js · reverted').wait_for()
            assert path.read_text() == code
            page.click('#quit')
            process.wait(timeout=4)
            assert not errors, errors
            browser.close()
    finally:
        if process.poll() is None:
            process.terminate()
            process.wait()


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as tmp, HTTPServer(('127.0.0.1',11434), Provider) as server:
        threading.Thread(target=server.serve_forever,daemon=True).start()
        binary = Path(tmp) / 'ForgeDesk.exe'
        subprocess.run(['go','build','-buildvcs=false','-o',str(binary),'.'],check=True)
        project = Path(tmp) / 'example'
        project.mkdir()
        run(project,binary)
        server.shutdown()
    print('Browser smoke test passed.')
