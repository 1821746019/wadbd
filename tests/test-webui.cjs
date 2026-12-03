const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../webroot/assets/index.min.js'), 'utf8');
const cli = '/system/bin/sh /data/adb/modules/wadbd/system/bin/wadbd';

function createWebUI(commandResults) {
    const calls = [];
    const elements = new Map();
    const document = {
        addEventListener() {},
        getElementById(id) {
            if (!elements.has(id)) {
                const listeners = {};
                elements.set(id, {
                    addEventListener(event, callback) { listeners[event] = callback; },
                    async change(checked) { return listeners.change({ target: { checked } }); }
                });
            }
            return elements.get(id);
        }
    };
    const window = { addEventListener() {} };
    const context = vm.createContext({
        document, window, URLSearchParams, console,
        localStorage: { getItem: () => null },
        setInterval() {},
        ksu: {
            exec(command, _options, callback) {
                calls.push(command);
                const result = commandResults[command];
                window[callback](...(result ?? [1, '', `Unexpected command: ${command}`]));
            }
        }
    });
    vm.runInContext(source, context);
    return { calls, get: id => document.getElementById(id), refresh: () => vm.runInContext('updateStatus()', context) };
}

const status = [0, 'tls_port=42016\nlegacy_port=7777\nboot=off\nendpoint=192.168.1.8:5555', ''];

test('status labels the dynamic TLS and legacy ports separately', async () => {
    const ui = createWebUI({ 'settings get global adb_enabled': [0, '1', ''], [`${cli} status --machine`]: status });
    await ui.refresh();
    assert.equal(ui.get('wirelessToggle').checked, true);
    assert.equal(ui.get('bootToggle').checked, false);
    assert.match(ui.get('statusOutput').textContent, /TLS listener: port 42016/);
    assert.match(ui.get('statusOutput').textContent, /adb connect 192\.168\.1\.8:5555/);
    assert.match(ui.get('statusOutput').textContent, /plaintext TCP ADB is configured on port 7777/);
});

test('wireless switch uses native CLI and exposes an Android rejection', async () => {
    const ui = createWebUI({
        'settings get global adb_enabled': [0, '1', ''],
        [`${cli} status --machine`]: [0, 'tls_port=\nlegacy_port=\nboot=off', ''],
        [`${cli} on`]: [1, '', 'Approve this Wi-Fi network']
    });
    await ui.get('wirelessToggle').change(true);
    assert.equal(ui.get('operationResult').textContent, 'Approve this Wi-Fi network');
    assert.equal(ui.get('wirelessToggle').checked, false);
    assert.deepEqual(ui.calls, [`${cli} on`, 'settings get global adb_enabled', `${cli} status --machine`]);
});

test('boot switch saves TLS policy without enabling live ADB', async () => {
    const ui = createWebUI({
        'settings get global adb_enabled': [0, '0', ''],
        [`${cli} status --machine`]: [0, 'tls_port=\nlegacy_port=\nboot=on', ''],
        [`${cli} enable-on-boot`]: [0, 'Boot policy saved', '']
    });
    await ui.get('bootToggle').change(true);
    assert.equal(ui.get('bootToggle').checked, true);
    assert.equal(ui.get('wirelessToggle').checked, false);
    assert.deepEqual(ui.calls, [`${cli} enable-on-boot`, 'settings get global adb_enabled', `${cli} status --machine`]);
});
