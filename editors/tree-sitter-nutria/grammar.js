// A lexical grammar for highlighting, not Nutria's validating parser.
// Keep colors usable while the source is incomplete.
module.exports = grammar({
  name: 'nutria',
  extras: _ => [/\s/, /\uFEFF/],
  rules: {
    source_file: $ => repeat(choice(
      $.comment, $.string, $.number, $.keyword, $.boolean, $.null,
      $.identifier, $.operator, $.bracket, $.delimiter,
    )),
    comment: _ => token(choice(/\/\/[^\r\n]*/, /\/\*[^*]*\*+([^/*][^*]*\*+)*\//)),
    string: _ => token(seq('"', repeat(choice(/[^"\\\r\n]+/, /\\[^\r\n]/)), optional('"'))),
    number: _ => token(/[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?/),
    keyword: _ => token(choice(
      'pkg', 'fun', 'import', 'as', 'let', 'if', 'elseif', 'else',
      'for', 'break', 'continue', 'ret', 'match', 'pub', 'class', 'assert',
    )),
    boolean: _ => token(choice('true', 'false')),
    null: _ => token('null'),
    identifier: _ => /[_\p{L}][_\p{L}\p{Nd}]*/,
    operator: _ => token(choice(':=', '..', '==', '!=', '<=', '>=', '&&', '||', '+=', '-=', '*=', '/=', '%=', '=', '+', '-', '!', '/', '%', '*', '<', '>')),
    bracket: _ => choice('{', '}', '[', ']', '(', ')'),
    delimiter: _ => choice(',', ';', ':', '.'),
  },
});
