// Fails when UI source has user-visible text written as a literal instead of a message from
// `@i18n` (see src/i18n/en.ts). It finds letters in:
//   - JSX text, and string literals placed directly in JSX ({'Fat'});
//   - text attributes and props (placeholder, title, aria-label, label, ...);
//   - object properties with those names ({label: 'Edit'});
//   - confirm(), alert() and prompt() arguments.
// Other strings (template text built in plain functions, error messages) are not checked; review
// those by hand.
//
// Usage: node scripts/check_i18n.mjs   (from src/ui; exits 1 on findings)

import fs from 'node:fs';
import path from 'node:path';
import ts from 'typescript';

const SRC = 'src';
const SKIP_DIRS = new Set(['src/i18n']);

// Attribute, prop and property names whose string value is shown to the user.
const TEXT_NAMES = new Set([
    'placeholder',
    'title',
    'alt',
    'label',
    'aria-label',
    'aria-description',
    'aria-valuetext',
    'aria-roledescription',
    'ariaLabel',
    'saveLabel',
    'itemsName',
    'subtitle',
    'message',
]);

const DIALOG_CALLS = new Set(['confirm', 'alert', 'prompt']);

// Text that is the same in every language: units and symbols.
const ALLOWED = new Set(['g', 'kg', 'km', 'mg', 'kcal', 'ml', 'cm', 'kg/m2', 'mmol/L', 'mg/dL', 'Karopon']);

const HAS_LETTER = /\p{L}/u;

// HTML entities such as &nbsp; in JSX text are not words.
const ENTITY = /&(?:[a-zA-Z]+|#\d+|#x[0-9a-fA-F]+);/g;

const findings = [];

function main() {
    for (const file of listFiles(SRC)) {
        checkFile(file);
    }
    for (const f of findings) {
        console.log(f);
    }
    if (findings.length > 0) {
        console.log(`${findings.length} literal UI strings; move them to src/i18n/en.ts (and every other language file).`);
        process.exit(1);
    }
}

function listFiles(dir) {
    const out = [];
    for (const entry of fs.readdirSync(dir, {withFileTypes: true})) {
        const p = path.posix.join(dir, entry.name);
        if (entry.isDirectory()) {
            if (!SKIP_DIRS.has(p)) {
                out.push(...listFiles(p));
            }
        } else if (/\.tsx?$/.test(entry.name) && !entry.name.endsWith('.d.ts')) {
            out.push(p);
        }
    }
    return out.sort();
}

function isText(s) {
    const t = s.replace(ENTITY, '').trim();
    return t !== '' && HAS_LETTER.test(t) && !ALLOWED.has(t);
}

// stringValue returns the text of a string literal or a template without substitutions.
function stringValue(node) {
    if (node && (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node))) {
        return node.text;
    }
    if (node && ts.isTemplateExpression(node)) {
        let text = node.head.text;
        for (const span of node.templateSpans) {
            text += ` ${span.literal.text}`;
        }
        return text;
    }
    return null;
}

// innerValue unwraps {'x'} in JSX and `cond ? 'a' : 'b'` so both branches are checked.
function innerValues(node) {
    if (!node) {
        return [];
    }
    if (ts.isJsxExpression(node)) {
        return innerValues(node.expression);
    }
    if (ts.isParenthesizedExpression(node)) {
        return innerValues(node.expression);
    }
    if (ts.isConditionalExpression(node)) {
        return [...innerValues(node.whenTrue), ...innerValues(node.whenFalse)];
    }
    if (ts.isBinaryExpression(node) && node.operatorToken.kind === ts.SyntaxKind.BarBarToken) {
        return [...innerValues(node.left), ...innerValues(node.right)];
    }
    const v = stringValue(node);
    return v === null ? [] : [v];
}

function checkFile(file) {
    const text = fs.readFileSync(file, 'utf8');
    const kind = file.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS;
    const sf = ts.createSourceFile(file, text, ts.ScriptTarget.Latest, true, kind);

    const report = (node, what, value) => {
        const {line} = sf.getLineAndCharacterOfPosition(node.getStart(sf));
        findings.push(`${file}:${line + 1}: ${what}: ${JSON.stringify(value.trim())}`);
    };

    const visit = (node) => {
        if (ts.isJsxText(node) && isText(node.text)) {
            report(node, 'JSX text', node.text);
        } else if (ts.isJsxExpression(node) && node.parent && (ts.isJsxElement(node.parent) || ts.isJsxFragment(node.parent))) {
            for (const v of innerValues(node)) {
                if (isText(v)) {
                    report(node, 'JSX string', v);
                }
            }
        } else if (ts.isJsxAttribute(node) && TEXT_NAMES.has(node.name.getText(sf))) {
            for (const v of innerValues(node.initializer)) {
                if (isText(v)) {
                    report(node, `${node.name.getText(sf)}=`, v);
                }
            }
        } else if (ts.isPropertyAssignment(node) && TEXT_NAMES.has(node.name.getText(sf).replace(/['"]/g, ''))) {
            for (const v of innerValues(node.initializer)) {
                if (isText(v)) {
                    report(node, `${node.name.getText(sf)}:`, v);
                }
            }
        } else if (ts.isCallExpression(node) && DIALOG_CALLS.has(node.expression.getText(sf).replace(/^window\./, ''))) {
            for (const arg of node.arguments) {
                for (const v of innerValues(arg)) {
                    if (isText(v)) {
                        report(node, `${node.expression.getText(sf)}()`, v);
                    }
                }
            }
        }
        ts.forEachChild(node, visit);
    };
    visit(sf);
}

main();
