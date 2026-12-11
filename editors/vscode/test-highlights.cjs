const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { INITIAL, Registry, parseRawGrammar } = require("vscode-textmate");
const onig = require("vscode-oniguruma");

const grammarPath = path.join(__dirname, "syntaxes/nutria.tmLanguage.json");
const manifest = require("./package.json");
const language = manifest.contributes.languages[0];
const contribution = manifest.contributes.grammars[0];
const operators = ["~", "<<=", ">>=", "&=", "^=", "|=", "&", "^", "|", "<<", ">>"];
const scope = "source.nutria";

async function main() {
    assert.deepEqual(language.extensions, [".nutria"]);
    assert.equal(contribution.language, language.id);
    assert.equal(contribution.scopeName, scope);
    assert.equal(path.resolve(__dirname, contribution.path), grammarPath);
    assert.equal(manifest.main, undefined);
    assert.equal(manifest.browser, undefined);
    const wasm = fs.readFileSync(require.resolve("vscode-oniguruma/release/onig.wasm"));
    await onig.loadWASM(wasm.buffer.slice(wasm.byteOffset, wasm.byteOffset + wasm.byteLength));

    const registry = new Registry({
        onigLib: Promise.resolve({
            createOnigScanner: patterns => new onig.OnigScanner(patterns),
            createOnigString: value => new onig.OnigString(value),
        }),
        loadGrammar: async name => name === scope
            ? parseRawGrammar(fs.readFileSync(grammarPath, "utf8"), grammarPath)
            : null,
    });
    const grammar = await registry.loadGrammar(scope);
    const tokens = src => {
        const result = [];
        let stack = INITIAL;
        for (const [row, line] of src.split(/\r?\n/).entries()) {
            const scanned = grammar.tokenizeLine(line, stack, 500);
            assert.equal(scanned.stoppedEarly, false, "tokenization stopped on line " + (row + 1));
            stack = scanned.ruleStack;
            for (const t of scanned.tokens) {
                result.push({ row: row + 1, col: t.startIndex, text: line.slice(t.startIndex, t.endIndex), scopes: t.scopes });
            }
        }
        return result;
    };

    const shared = tokens(fs.readFileSync(path.join(__dirname, "../fixtures/highlights.nutria"), "utf8"));
    const byScope = (list, wanted) => list.filter(t => t.scopes.includes(wanted));
    const cases = list => byScope(list, "keyword.control.case.nutria").map(x => [x.row, x.col, x.text]);
    assert.deepEqual(cases(shared), [[15, 8, "case"], [16, 8, "case"], [20, 8, "case"], [20, 33, "case"]],
        "only ordinary arm heads should receive the case keyword scope");
    for (const op of operators) {
        assert(byScope(shared, "keyword.operator.nutria").some(t => t.text === op), "missing operator span: " + op);
    }
    assert(byScope(shared, "string.quoted.double.nutria").some(t => t.text === "😃"));
    assert.deepEqual(byScope(shared, "keyword.control.result.nutria").map(t => t.text), ["ok", "err"]);
    assert(!byScope(shared, "comment.line.double-slash.nutria").some(t => t.scopes.includes("keyword.control.case.nutria")));

    const extra = tokens(fs.readFileSync(path.join(__dirname, "fixtures/editor-edges.nutria"), "utf8"));
    assert.deepEqual(cases(extra), [[11, 8, "case"], [12, 8, "case"], [16, 8, "case"], [21, 8, "case"]]);
    assert.deepEqual(byScope(extra, "storage.type.function.nutria").map(t => t.text), ["fun", "fun"]);
    assert.deepEqual(byScope(extra, "keyword.declaration.test.nutria").map(t => t.text), ["test"]);
    assert(byScope(extra, "constant.character.escape.nutria").some(t => t.text === '\\"'));
    assert(byScope(extra, "constant.numeric.nutria").some(t => t.text === "1.25e-2"));
    assert(byScope(extra, "identifier.nutria").some(t => t.text === "éclair"));
    assert(byScope(extra, "identifier.nutria").some(t => t.text === "case"));
    assert(byScope(extra, "identifier.nutria").some(t => t.text === "ok"));
    const partial = tokens('pkg main\nfun Main() {\n let incomplete = "oops\n let recovery = 42\n}');
    assert(byScope(partial, "keyword.control.nutria").some(t => t.row === 4 && t.text === "let"));
    const multiline = tokens([
        'pkg main',
        'fun Main() {',
        '    Println("""',
        '    case Int(n) // still raw \\n',
        '    Uses """ inside the line.',
        '    """)',
        '    let recovery = 42',
        '}',
    ].join("\n"));
    const raw = byScope(multiline, "string.quoted.triple.nutria");
    assert(raw.some(t => t.row === 4 && t.text.includes("still raw")));
    assert(raw.some(t => t.row === 5 && t.text.includes('""" inside')));
    assert(!raw.some(t => t.scopes.includes("constant.character.escape.nutria")));
    assert(byScope(multiline, "keyword.control.nutria").some(t => t.row === 7 && t.text === "let"));
    console.log("PASS: contextual scopes, 11 bitwise operators, multiline strings, and edit recovery");
}

main().catch(err => {
    console.error(err);
    process.exitCode = 1;
});
