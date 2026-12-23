#!/usr/bin/env python3
"""Integration checks against actual standalone artifacts. No runtime install."""
import argparse
import json
import pathlib
import shutil
import subprocess
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[2]
EXPERIMENT = ROOT / 'experiments/package-wasi'


def run(command, **kwargs):
    return subprocess.run(command, capture_output=True, text=True, cwd=ROOT,
                          timeout=120, **kwargs)


def ok(result, output, steps=None):
    assert result.returncode == 0 and result.stdout == output, result
    if steps is not None:
        assert result.stderr.strip() == f'steps={steps}', result


def denied(result, code=None):
    assert result.returncode != 0 and result.stdout == '', result
    if code:
        assert json.loads(result.stderr)['code'] == code, result


def main():
    arg = argparse.ArgumentParser()
    arg.add_argument('--builder', required=True, type=lambda p: str(pathlib.Path(p).resolve()))
    arg.add_argument('--wasmtime', required=True, type=lambda p: str(pathlib.Path(p).resolve()))
    opt = arg.parse_args()
    with tempfile.TemporaryDirectory(prefix='nutria-wasi-test-') as tmp:
        temp = pathlib.Path(tmp)
        def build(name, entry):
            out = temp / (name + '.wasm')
            result = run([opt.builder, '-o', str(out), str(entry)])
            assert result.returncode == 0 and out.is_file(), result
            return out
        def wasi(module, launch=(), data=None, host=(), stdin=None):
            cmd = [opt.wasmtime, 'run', *host]
            if data is not None:
                cmd += ['--dir', str(data) + '::/data']
            cmd += [str(module), *launch]
            return run(cmd, input=stdin)
        hello = build('hello', ROOT / 'examples/hello_world')
        ok(wasi(hello, ['--report-steps']), 'Hello, world!\n', 6)
        sales = build('sales', ROOT / 'examples/sales_report')
        data = temp / 'sales-data'; data.mkdir()
        shutil.copy(ROOT / 'examples/sales_report/orders.json', data)
        so = ['--data-root=/data', '--allow-read=settings.json', '--allow-read=orders.json']
        ok(wasi(sales, so + ['--max-steps=104', '--report-steps', '--', 'orders.json'], data), '{"orders":3,"total_cents":1999}\n', 104)
        short = wasi(sales, so + ['--max-steps=103', '--diagnostic-format=json', '--', 'orders.json'], data)
        # The native evaluator has already written JSON before the newline
        # charge fails, so preserve the exact partial-output semantics.
        assert short.returncode != 0 and json.loads(short.stderr)['code'] == 'N0000'
        assert short.stdout == '{"orders":3,"total_cents":1999}' and 'step limit exceeded' in short.stderr
        worker = build('worker', EXPERIMENT / 'worker')
        moved = temp / 'alternate-source-location'; shutil.copytree(EXPERIMENT / 'worker', moved)
        copy = build('worker-copy', moved); assert copy.read_bytes() == worker.read_bytes()
        shutil.rmtree(moved)
        receipts = temp / 'receipts'; shutil.copytree(EXPERIMENT / 'data', receipts)
        (receipts / 'link.json').symlink_to('current.json')
        (receipts / 'linkdir').symlink_to('.')
        (receipts / 'bad.json').write_text('{"version":1,"version":1}')
        wo = ['--data-root=/data', '--diagnostic-format=json']
        ok(wasi(worker, wo + ['--caps=/data/policy.json', '--report-steps', '--', 'current.json'], receipts), 'ready:human_review\n', 61)
        ok(wasi(worker, wo + ['--allow-read=stale.json', '--report-steps', '--', 'stale.json'], receipts), 'hold:stale_test_evidence\n', 41)
        denied(wasi(worker, wo + ['--allow-read=current.json', '--', 'current.json']), 'N3024')
        denied(wasi(worker, wo + ['--', 'current.json'], receipts), 'N3024')
        denied(wasi(worker, wo + ['--allow-read=current.json', '--', 'stale.json'], receipts), 'N3024')
        denied(wasi(worker, wo + ['--allow-read=link.json', '--', 'link.json'], receipts), 'N3024')
        denied(wasi(worker, wo + ['--allow-read=linkdir/current.json', '--', 'linkdir/current.json'], receipts), 'N3024')
        denied(wasi(worker, wo + ['--allow-read=../current.json', '--', '../current.json'], receipts), 'N2010')
        denied(wasi(worker, wo + ['--caps=/data/policy.json', '--allow-read=stale.json', '--', 'current.json'], receipts), 'N2010')
        denied(wasi(worker, wo + ['--caps=/data/bad.json', '--', 'current.json'], receipts), 'N2010')
        denied(wasi(worker, wo + ['--caps=/data/policy.json', '--', 'policy.json'], receipts), 'N3024')
        denied(wasi(worker, wo + ['--allow-clock', '--', 'current.json'], receipts))
        denied(wasi(worker, wo + ['current.json'], receipts))
        args = temp / 'args'; args.mkdir()
        (args / 'main.nutria').write_text('pkg main\nimport (\n io/text\n os/cli\n)\nfun Main() { Println(text.ReadLine())\n Println(cli.Args()[0]) }\n')
        argv = build('args', args)
        ok(wasi(argv, ['--', '--allow-read=secret.json'], stdin='input line\n'), 'input line\n--allow-read=secret.json\n')
        stream = temp / 'stream'; stream.mkdir()
        (stream / 'main.nutria').write_text('pkg main\nimport (\n enc/json\n os/cli\n)\nfun Main() { let sum = 0\n for item := json.TryStdinItems("[]") { match item { ok(value) { sum += value } err(code, message) { cli.Fail(message) } } }\n Println(sum) }\n')
        ok(wasi(build('stream', stream), stdin='[1,2,3]\n'), '6\n')
        busy = temp / 'busy'; busy.mkdir()
        (busy / 'main.nutria').write_text('pkg main\nfun Main() { for true { let x = 1 } }\n')
        interrupted = wasi(build('busy', busy), ['--max-steps=10000000'], host=['-W', 'timeout=1ms'])
        denied(interrupted); assert 'interrupt' in interrupted.stderr
        denied(wasi(hello, host=['-W', 'fuel=1000']))
        denied(wasi(hello, host=['-W', 'max-memory-size=65536']))
        invalid = temp / 'invalid'; invalid.mkdir()
        (invalid / 'main.nutria').write_text('pkg main\nfun Main() { Println(missing) }\n')
        bad = temp / 'invalid.wasm'
        denied(run([opt.builder, '-o', str(bad), str(invalid)])); assert not bad.exists()
        before = hello.read_bytes()
        denied(run([opt.builder, '-o', str(hello), str(ROOT / 'examples/hello_world')])); assert hello.read_bytes() == before
        print('All standalone WASI checks passed')


if __name__ == '__main__':
    main()
