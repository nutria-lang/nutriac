#include "tree_sitter/parser.h"

#if defined(__GNUC__) || defined(__clang__)
#pragma GCC diagnostic ignored "-Wmissing-field-initializers"
#endif

#define LANGUAGE_VERSION 14
#define STATE_COUNT 58
#define LARGE_STATE_COUNT 22
#define SYMBOL_COUNT 38
#define ALIAS_COUNT 0
#define TOKEN_COUNT 22
#define EXTERNAL_TOKEN_COUNT 0
#define FIELD_COUNT 0
#define MAX_ALIAS_SEQUENCE_LENGTH 6
#define PRODUCTION_ID_COUNT 2

enum ts_symbol_identifiers {
  sym_identifier = 1,
  anon_sym_LPAREN = 2,
  anon_sym_RPAREN = 3,
  anon_sym_LBRACK = 4,
  anon_sym_RBRACK = 5,
  anon_sym_LBRACE = 6,
  anon_sym_RBRACE = 7,
  anon_sym_match = 8,
  anon_sym_SEMI = 9,
  anon_sym_DOT = 10,
  anon_sym_case = 11,
  anon_sym_else = 12,
  sym_comment = 13,
  sym_string = 14,
  sym_number = 15,
  sym_keyword = 16,
  sym_boolean = 17,
  sym_null = 18,
  sym_operator = 19,
  anon_sym_COMMA = 20,
  anon_sym_COLON = 21,
  sym_source_file = 22,
  sym__piece = 23,
  sym_paren_group = 24,
  sym_list_group = 25,
  sym_brace_group = 26,
  sym_match_statement = 27,
  sym__match_operand = 28,
  sym_value_arm = 29,
  sym_result_arm = 30,
  sym_fallback_arm = 31,
  sym_delimiter = 32,
  aux_sym_source_file_repeat1 = 33,
  aux_sym_match_statement_repeat1 = 34,
  aux_sym_match_statement_repeat2 = 35,
  aux_sym__match_operand_repeat1 = 36,
  aux_sym__match_operand_repeat2 = 37,
};

static const char * const ts_symbol_names[] = {
  [ts_builtin_sym_end] = "end",
  [sym_identifier] = "identifier",
  [anon_sym_LPAREN] = "bracket",
  [anon_sym_RPAREN] = "bracket",
  [anon_sym_LBRACK] = "bracket",
  [anon_sym_RBRACK] = "bracket",
  [anon_sym_LBRACE] = "bracket",
  [anon_sym_RBRACE] = "bracket",
  [anon_sym_match] = "keyword",
  [anon_sym_SEMI] = ";",
  [anon_sym_DOT] = ".",
  [anon_sym_case] = "case_keyword",
  [anon_sym_else] = "keyword",
  [sym_comment] = "comment",
  [sym_string] = "string",
  [sym_number] = "number",
  [sym_keyword] = "keyword",
  [sym_boolean] = "boolean",
  [sym_null] = "null",
  [sym_operator] = "operator",
  [anon_sym_COMMA] = ",",
  [anon_sym_COLON] = ":",
  [sym_source_file] = "source_file",
  [sym__piece] = "_piece",
  [sym_paren_group] = "paren_group",
  [sym_list_group] = "list_group",
  [sym_brace_group] = "brace_group",
  [sym_match_statement] = "match_statement",
  [sym__match_operand] = "_match_operand",
  [sym_value_arm] = "value_arm",
  [sym_result_arm] = "result_arm",
  [sym_fallback_arm] = "fallback_arm",
  [sym_delimiter] = "delimiter",
  [aux_sym_source_file_repeat1] = "source_file_repeat1",
  [aux_sym_match_statement_repeat1] = "match_statement_repeat1",
  [aux_sym_match_statement_repeat2] = "match_statement_repeat2",
  [aux_sym__match_operand_repeat1] = "_match_operand_repeat1",
  [aux_sym__match_operand_repeat2] = "_match_operand_repeat2",
};

static const TSSymbol ts_symbol_map[] = {
  [ts_builtin_sym_end] = ts_builtin_sym_end,
  [sym_identifier] = sym_identifier,
  [anon_sym_LPAREN] = anon_sym_LPAREN,
  [anon_sym_RPAREN] = anon_sym_LPAREN,
  [anon_sym_LBRACK] = anon_sym_LPAREN,
  [anon_sym_RBRACK] = anon_sym_LPAREN,
  [anon_sym_LBRACE] = anon_sym_LPAREN,
  [anon_sym_RBRACE] = anon_sym_LPAREN,
  [anon_sym_match] = sym_keyword,
  [anon_sym_SEMI] = anon_sym_SEMI,
  [anon_sym_DOT] = anon_sym_DOT,
  [anon_sym_case] = anon_sym_case,
  [anon_sym_else] = sym_keyword,
  [sym_comment] = sym_comment,
  [sym_string] = sym_string,
  [sym_number] = sym_number,
  [sym_keyword] = sym_keyword,
  [sym_boolean] = sym_boolean,
  [sym_null] = sym_null,
  [sym_operator] = sym_operator,
  [anon_sym_COMMA] = anon_sym_COMMA,
  [anon_sym_COLON] = anon_sym_COLON,
  [sym_source_file] = sym_source_file,
  [sym__piece] = sym__piece,
  [sym_paren_group] = sym_paren_group,
  [sym_list_group] = sym_list_group,
  [sym_brace_group] = sym_brace_group,
  [sym_match_statement] = sym_match_statement,
  [sym__match_operand] = sym__match_operand,
  [sym_value_arm] = sym_value_arm,
  [sym_result_arm] = sym_result_arm,
  [sym_fallback_arm] = sym_fallback_arm,
  [sym_delimiter] = sym_delimiter,
  [aux_sym_source_file_repeat1] = aux_sym_source_file_repeat1,
  [aux_sym_match_statement_repeat1] = aux_sym_match_statement_repeat1,
  [aux_sym_match_statement_repeat2] = aux_sym_match_statement_repeat2,
  [aux_sym__match_operand_repeat1] = aux_sym__match_operand_repeat1,
  [aux_sym__match_operand_repeat2] = aux_sym__match_operand_repeat2,
};

static const TSSymbolMetadata ts_symbol_metadata[] = {
  [ts_builtin_sym_end] = {
    .visible = false,
    .named = true,
  },
  [sym_identifier] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_LPAREN] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_RPAREN] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_LBRACK] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_RBRACK] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_LBRACE] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_RBRACE] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_match] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_SEMI] = {
    .visible = true,
    .named = false,
  },
  [anon_sym_DOT] = {
    .visible = true,
    .named = false,
  },
  [anon_sym_case] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_else] = {
    .visible = true,
    .named = true,
  },
  [sym_comment] = {
    .visible = true,
    .named = true,
  },
  [sym_string] = {
    .visible = true,
    .named = true,
  },
  [sym_number] = {
    .visible = true,
    .named = true,
  },
  [sym_keyword] = {
    .visible = true,
    .named = true,
  },
  [sym_boolean] = {
    .visible = true,
    .named = true,
  },
  [sym_null] = {
    .visible = true,
    .named = true,
  },
  [sym_operator] = {
    .visible = true,
    .named = true,
  },
  [anon_sym_COMMA] = {
    .visible = true,
    .named = false,
  },
  [anon_sym_COLON] = {
    .visible = true,
    .named = false,
  },
  [sym_source_file] = {
    .visible = true,
    .named = true,
  },
  [sym__piece] = {
    .visible = false,
    .named = true,
  },
  [sym_paren_group] = {
    .visible = true,
    .named = true,
  },
  [sym_list_group] = {
    .visible = true,
    .named = true,
  },
  [sym_brace_group] = {
    .visible = true,
    .named = true,
  },
  [sym_match_statement] = {
    .visible = true,
    .named = true,
  },
  [sym__match_operand] = {
    .visible = false,
    .named = true,
  },
  [sym_value_arm] = {
    .visible = true,
    .named = true,
  },
  [sym_result_arm] = {
    .visible = true,
    .named = true,
  },
  [sym_fallback_arm] = {
    .visible = true,
    .named = true,
  },
  [sym_delimiter] = {
    .visible = true,
    .named = true,
  },
  [aux_sym_source_file_repeat1] = {
    .visible = false,
    .named = false,
  },
  [aux_sym_match_statement_repeat1] = {
    .visible = false,
    .named = false,
  },
  [aux_sym_match_statement_repeat2] = {
    .visible = false,
    .named = false,
  },
  [aux_sym__match_operand_repeat1] = {
    .visible = false,
    .named = false,
  },
  [aux_sym__match_operand_repeat2] = {
    .visible = false,
    .named = false,
  },
};

static const TSSymbol ts_alias_sequences[PRODUCTION_ID_COUNT][MAX_ALIAS_SEQUENCE_LENGTH] = {
  [0] = {0},
  [1] = {
    [0] = sym_delimiter,
  },
};

static const uint16_t ts_non_terminal_alias_map[] = {
  0,
};

static const TSStateId ts_primary_state_ids[STATE_COUNT] = {
  [0] = 0,
  [1] = 1,
  [2] = 2,
  [3] = 3,
  [4] = 4,
  [5] = 5,
  [6] = 6,
  [7] = 7,
  [8] = 8,
  [9] = 5,
  [10] = 10,
  [11] = 10,
  [12] = 12,
  [13] = 13,
  [14] = 14,
  [15] = 15,
  [16] = 16,
  [17] = 17,
  [18] = 18,
  [19] = 19,
  [20] = 20,
  [21] = 21,
  [22] = 22,
  [23] = 23,
  [24] = 24,
  [25] = 25,
  [26] = 26,
  [27] = 27,
  [28] = 28,
  [29] = 29,
  [30] = 30,
  [31] = 31,
  [32] = 32,
  [33] = 33,
  [34] = 34,
  [35] = 35,
  [36] = 36,
  [37] = 37,
  [38] = 38,
  [39] = 39,
  [40] = 40,
  [41] = 15,
  [42] = 42,
  [43] = 43,
  [44] = 21,
  [45] = 45,
  [46] = 46,
  [47] = 47,
  [48] = 48,
  [49] = 49,
  [50] = 50,
  [51] = 51,
  [52] = 52,
  [53] = 53,
  [54] = 54,
  [55] = 55,
  [56] = 56,
  [57] = 57,
};

static TSCharacterRange sym_identifier_character_set_1[] = {
  {'A', 'Z'}, {'_', '_'}, {'a', 'z'}, {0xaa, 0xaa}, {0xb5, 0xb5}, {0xba, 0xba}, {0xc0, 0xd6}, {0xd8, 0xf6},
  {0xf8, 0x2c1}, {0x2c6, 0x2d1}, {0x2e0, 0x2e4}, {0x2ec, 0x2ec}, {0x2ee, 0x2ee}, {0x370, 0x374}, {0x376, 0x377}, {0x37a, 0x37d},
  {0x37f, 0x37f}, {0x386, 0x386}, {0x388, 0x38a}, {0x38c, 0x38c}, {0x38e, 0x3a1}, {0x3a3, 0x3f5}, {0x3f7, 0x481}, {0x48a, 0x52f},
  {0x531, 0x556}, {0x559, 0x559}, {0x560, 0x588}, {0x5d0, 0x5ea}, {0x5ef, 0x5f2}, {0x620, 0x64a}, {0x66e, 0x66f}, {0x671, 0x6d3},
  {0x6d5, 0x6d5}, {0x6e5, 0x6e6}, {0x6ee, 0x6ef}, {0x6fa, 0x6fc}, {0x6ff, 0x6ff}, {0x710, 0x710}, {0x712, 0x72f}, {0x74d, 0x7a5},
  {0x7b1, 0x7b1}, {0x7ca, 0x7ea}, {0x7f4, 0x7f5}, {0x7fa, 0x7fa}, {0x800, 0x815}, {0x81a, 0x81a}, {0x824, 0x824}, {0x828, 0x828},
  {0x840, 0x858}, {0x860, 0x86a}, {0x870, 0x887}, {0x889, 0x88e}, {0x8a0, 0x8c9}, {0x904, 0x939}, {0x93d, 0x93d}, {0x950, 0x950},
  {0x958, 0x961}, {0x971, 0x980}, {0x985, 0x98c}, {0x98f, 0x990}, {0x993, 0x9a8}, {0x9aa, 0x9b0}, {0x9b2, 0x9b2}, {0x9b6, 0x9b9},
  {0x9bd, 0x9bd}, {0x9ce, 0x9ce}, {0x9dc, 0x9dd}, {0x9df, 0x9e1}, {0x9f0, 0x9f1}, {0x9fc, 0x9fc}, {0xa05, 0xa0a}, {0xa0f, 0xa10},
  {0xa13, 0xa28}, {0xa2a, 0xa30}, {0xa32, 0xa33}, {0xa35, 0xa36}, {0xa38, 0xa39}, {0xa59, 0xa5c}, {0xa5e, 0xa5e}, {0xa72, 0xa74},
  {0xa85, 0xa8d}, {0xa8f, 0xa91}, {0xa93, 0xaa8}, {0xaaa, 0xab0}, {0xab2, 0xab3}, {0xab5, 0xab9}, {0xabd, 0xabd}, {0xad0, 0xad0},
  {0xae0, 0xae1}, {0xaf9, 0xaf9}, {0xb05, 0xb0c}, {0xb0f, 0xb10}, {0xb13, 0xb28}, {0xb2a, 0xb30}, {0xb32, 0xb33}, {0xb35, 0xb39},
  {0xb3d, 0xb3d}, {0xb5c, 0xb5d}, {0xb5f, 0xb61}, {0xb71, 0xb71}, {0xb83, 0xb83}, {0xb85, 0xb8a}, {0xb8e, 0xb90}, {0xb92, 0xb95},
  {0xb99, 0xb9a}, {0xb9c, 0xb9c}, {0xb9e, 0xb9f}, {0xba3, 0xba4}, {0xba8, 0xbaa}, {0xbae, 0xbb9}, {0xbd0, 0xbd0}, {0xc05, 0xc0c},
  {0xc0e, 0xc10}, {0xc12, 0xc28}, {0xc2a, 0xc39}, {0xc3d, 0xc3d}, {0xc58, 0xc5a}, {0xc5d, 0xc5d}, {0xc60, 0xc61}, {0xc80, 0xc80},
  {0xc85, 0xc8c}, {0xc8e, 0xc90}, {0xc92, 0xca8}, {0xcaa, 0xcb3}, {0xcb5, 0xcb9}, {0xcbd, 0xcbd}, {0xcdd, 0xcde}, {0xce0, 0xce1},
  {0xcf1, 0xcf2}, {0xd04, 0xd0c}, {0xd0e, 0xd10}, {0xd12, 0xd3a}, {0xd3d, 0xd3d}, {0xd4e, 0xd4e}, {0xd54, 0xd56}, {0xd5f, 0xd61},
  {0xd7a, 0xd7f}, {0xd85, 0xd96}, {0xd9a, 0xdb1}, {0xdb3, 0xdbb}, {0xdbd, 0xdbd}, {0xdc0, 0xdc6}, {0xe01, 0xe30}, {0xe32, 0xe33},
  {0xe40, 0xe46}, {0xe81, 0xe82}, {0xe84, 0xe84}, {0xe86, 0xe8a}, {0xe8c, 0xea3}, {0xea5, 0xea5}, {0xea7, 0xeb0}, {0xeb2, 0xeb3},
  {0xebd, 0xebd}, {0xec0, 0xec4}, {0xec6, 0xec6}, {0xedc, 0xedf}, {0xf00, 0xf00}, {0xf40, 0xf47}, {0xf49, 0xf6c}, {0xf88, 0xf8c},
  {0x1000, 0x102a}, {0x103f, 0x103f}, {0x1050, 0x1055}, {0x105a, 0x105d}, {0x1061, 0x1061}, {0x1065, 0x1066}, {0x106e, 0x1070}, {0x1075, 0x1081},
  {0x108e, 0x108e}, {0x10a0, 0x10c5}, {0x10c7, 0x10c7}, {0x10cd, 0x10cd}, {0x10d0, 0x10fa}, {0x10fc, 0x1248}, {0x124a, 0x124d}, {0x1250, 0x1256},
  {0x1258, 0x1258}, {0x125a, 0x125d}, {0x1260, 0x1288}, {0x128a, 0x128d}, {0x1290, 0x12b0}, {0x12b2, 0x12b5}, {0x12b8, 0x12be}, {0x12c0, 0x12c0},
  {0x12c2, 0x12c5}, {0x12c8, 0x12d6}, {0x12d8, 0x1310}, {0x1312, 0x1315}, {0x1318, 0x135a}, {0x1380, 0x138f}, {0x13a0, 0x13f5}, {0x13f8, 0x13fd},
  {0x1401, 0x166c}, {0x166f, 0x167f}, {0x1681, 0x169a}, {0x16a0, 0x16ea}, {0x16f1, 0x16f8}, {0x1700, 0x1711}, {0x171f, 0x1731}, {0x1740, 0x1751},
  {0x1760, 0x176c}, {0x176e, 0x1770}, {0x1780, 0x17b3}, {0x17d7, 0x17d7}, {0x17dc, 0x17dc}, {0x1820, 0x1878}, {0x1880, 0x1884}, {0x1887, 0x18a8},
  {0x18aa, 0x18aa}, {0x18b0, 0x18f5}, {0x1900, 0x191e}, {0x1950, 0x196d}, {0x1970, 0x1974}, {0x1980, 0x19ab}, {0x19b0, 0x19c9}, {0x1a00, 0x1a16},
  {0x1a20, 0x1a54}, {0x1aa7, 0x1aa7}, {0x1b05, 0x1b33}, {0x1b45, 0x1b4c}, {0x1b83, 0x1ba0}, {0x1bae, 0x1baf}, {0x1bba, 0x1be5}, {0x1c00, 0x1c23},
  {0x1c4d, 0x1c4f}, {0x1c5a, 0x1c7d}, {0x1c80, 0x1c88}, {0x1c90, 0x1cba}, {0x1cbd, 0x1cbf}, {0x1ce9, 0x1cec}, {0x1cee, 0x1cf3}, {0x1cf5, 0x1cf6},
  {0x1cfa, 0x1cfa}, {0x1d00, 0x1dbf}, {0x1e00, 0x1f15}, {0x1f18, 0x1f1d}, {0x1f20, 0x1f45}, {0x1f48, 0x1f4d}, {0x1f50, 0x1f57}, {0x1f59, 0x1f59},
  {0x1f5b, 0x1f5b}, {0x1f5d, 0x1f5d}, {0x1f5f, 0x1f7d}, {0x1f80, 0x1fb4}, {0x1fb6, 0x1fbc}, {0x1fbe, 0x1fbe}, {0x1fc2, 0x1fc4}, {0x1fc6, 0x1fcc},
  {0x1fd0, 0x1fd3}, {0x1fd6, 0x1fdb}, {0x1fe0, 0x1fec}, {0x1ff2, 0x1ff4}, {0x1ff6, 0x1ffc}, {0x2071, 0x2071}, {0x207f, 0x207f}, {0x2090, 0x209c},
  {0x2102, 0x2102}, {0x2107, 0x2107}, {0x210a, 0x2113}, {0x2115, 0x2115}, {0x2119, 0x211d}, {0x2124, 0x2124}, {0x2126, 0x2126}, {0x2128, 0x2128},
  {0x212a, 0x212d}, {0x212f, 0x2139}, {0x213c, 0x213f}, {0x2145, 0x2149}, {0x214e, 0x214e}, {0x2183, 0x2184}, {0x2c00, 0x2ce4}, {0x2ceb, 0x2cee},
  {0x2cf2, 0x2cf3}, {0x2d00, 0x2d25}, {0x2d27, 0x2d27}, {0x2d2d, 0x2d2d}, {0x2d30, 0x2d67}, {0x2d6f, 0x2d6f}, {0x2d80, 0x2d96}, {0x2da0, 0x2da6},
  {0x2da8, 0x2dae}, {0x2db0, 0x2db6}, {0x2db8, 0x2dbe}, {0x2dc0, 0x2dc6}, {0x2dc8, 0x2dce}, {0x2dd0, 0x2dd6}, {0x2dd8, 0x2dde}, {0x2e2f, 0x2e2f},
  {0x3005, 0x3006}, {0x3031, 0x3035}, {0x303b, 0x303c}, {0x3041, 0x3096}, {0x309d, 0x309f}, {0x30a1, 0x30fa}, {0x30fc, 0x30ff}, {0x3105, 0x312f},
  {0x3131, 0x318e}, {0x31a0, 0x31bf}, {0x31f0, 0x31ff}, {0x3400, 0x3400}, {0x4dbf, 0x4dbf}, {0x4e00, 0x4e00}, {0x9fff, 0xa48c}, {0xa4d0, 0xa4fd},
  {0xa500, 0xa60c}, {0xa610, 0xa61f}, {0xa62a, 0xa62b}, {0xa640, 0xa66e}, {0xa67f, 0xa69d}, {0xa6a0, 0xa6e5}, {0xa717, 0xa71f}, {0xa722, 0xa788},
  {0xa78b, 0xa7ca}, {0xa7d0, 0xa7d1}, {0xa7d3, 0xa7d3}, {0xa7d5, 0xa7d9}, {0xa7f2, 0xa801}, {0xa803, 0xa805}, {0xa807, 0xa80a}, {0xa80c, 0xa822},
  {0xa840, 0xa873}, {0xa882, 0xa8b3}, {0xa8f2, 0xa8f7}, {0xa8fb, 0xa8fb}, {0xa8fd, 0xa8fe}, {0xa90a, 0xa925}, {0xa930, 0xa946}, {0xa960, 0xa97c},
  {0xa984, 0xa9b2}, {0xa9cf, 0xa9cf}, {0xa9e0, 0xa9e4}, {0xa9e6, 0xa9ef}, {0xa9fa, 0xa9fe}, {0xaa00, 0xaa28}, {0xaa40, 0xaa42}, {0xaa44, 0xaa4b},
  {0xaa60, 0xaa76}, {0xaa7a, 0xaa7a}, {0xaa7e, 0xaaaf}, {0xaab1, 0xaab1}, {0xaab5, 0xaab6}, {0xaab9, 0xaabd}, {0xaac0, 0xaac0}, {0xaac2, 0xaac2},
  {0xaadb, 0xaadd}, {0xaae0, 0xaaea}, {0xaaf2, 0xaaf4}, {0xab01, 0xab06}, {0xab09, 0xab0e}, {0xab11, 0xab16}, {0xab20, 0xab26}, {0xab28, 0xab2e},
  {0xab30, 0xab5a}, {0xab5c, 0xab69}, {0xab70, 0xabe2}, {0xac00, 0xac00}, {0xd7a3, 0xd7a3}, {0xd7b0, 0xd7c6}, {0xd7cb, 0xd7fb}, {0xf900, 0xfa6d},
  {0xfa70, 0xfad9}, {0xfb00, 0xfb06}, {0xfb13, 0xfb17}, {0xfb1d, 0xfb1d}, {0xfb1f, 0xfb28}, {0xfb2a, 0xfb36}, {0xfb38, 0xfb3c}, {0xfb3e, 0xfb3e},
  {0xfb40, 0xfb41}, {0xfb43, 0xfb44}, {0xfb46, 0xfbb1}, {0xfbd3, 0xfd3d}, {0xfd50, 0xfd8f}, {0xfd92, 0xfdc7}, {0xfdf0, 0xfdfb}, {0xfe70, 0xfe74},
  {0xfe76, 0xfefc}, {0xff21, 0xff3a}, {0xff41, 0xff5a}, {0xff66, 0xffbe}, {0xffc2, 0xffc7}, {0xffca, 0xffcf}, {0xffd2, 0xffd7}, {0xffda, 0xffdc},
  {0x10000, 0x1000b}, {0x1000d, 0x10026}, {0x10028, 0x1003a}, {0x1003c, 0x1003d}, {0x1003f, 0x1004d}, {0x10050, 0x1005d}, {0x10080, 0x100fa}, {0x10280, 0x1029c},
  {0x102a0, 0x102d0}, {0x10300, 0x1031f}, {0x1032d, 0x10340}, {0x10342, 0x10349}, {0x10350, 0x10375}, {0x10380, 0x1039d}, {0x103a0, 0x103c3}, {0x103c8, 0x103cf},
  {0x10400, 0x1049d}, {0x104b0, 0x104d3}, {0x104d8, 0x104fb}, {0x10500, 0x10527}, {0x10530, 0x10563}, {0x10570, 0x1057a}, {0x1057c, 0x1058a}, {0x1058c, 0x10592},
  {0x10594, 0x10595}, {0x10597, 0x105a1}, {0x105a3, 0x105b1}, {0x105b3, 0x105b9}, {0x105bb, 0x105bc}, {0x10600, 0x10736}, {0x10740, 0x10755}, {0x10760, 0x10767},
  {0x10780, 0x10785}, {0x10787, 0x107b0}, {0x107b2, 0x107ba}, {0x10800, 0x10805}, {0x10808, 0x10808}, {0x1080a, 0x10835}, {0x10837, 0x10838}, {0x1083c, 0x1083c},
  {0x1083f, 0x10855}, {0x10860, 0x10876}, {0x10880, 0x1089e}, {0x108e0, 0x108f2}, {0x108f4, 0x108f5}, {0x10900, 0x10915},
};

static TSCharacterRange sym_identifier_character_set_2[] = {
  {'0', '9'}, {'A', 'Z'}, {'_', '_'}, {'a', 'z'}, {0xaa, 0xaa}, {0xb5, 0xb5}, {0xba, 0xba}, {0xc0, 0xd6},
  {0xd8, 0xf6}, {0xf8, 0x2c1}, {0x2c6, 0x2d1}, {0x2e0, 0x2e4}, {0x2ec, 0x2ec}, {0x2ee, 0x2ee}, {0x370, 0x374}, {0x376, 0x377},
  {0x37a, 0x37d}, {0x37f, 0x37f}, {0x386, 0x386}, {0x388, 0x38a}, {0x38c, 0x38c}, {0x38e, 0x3a1}, {0x3a3, 0x3f5}, {0x3f7, 0x481},
  {0x48a, 0x52f}, {0x531, 0x556}, {0x559, 0x559}, {0x560, 0x588}, {0x5d0, 0x5ea}, {0x5ef, 0x5f2}, {0x620, 0x64a}, {0x660, 0x669},
  {0x66e, 0x66f}, {0x671, 0x6d3}, {0x6d5, 0x6d5}, {0x6e5, 0x6e6}, {0x6ee, 0x6fc}, {0x6ff, 0x6ff}, {0x710, 0x710}, {0x712, 0x72f},
  {0x74d, 0x7a5}, {0x7b1, 0x7b1}, {0x7c0, 0x7ea}, {0x7f4, 0x7f5}, {0x7fa, 0x7fa}, {0x800, 0x815}, {0x81a, 0x81a}, {0x824, 0x824},
  {0x828, 0x828}, {0x840, 0x858}, {0x860, 0x86a}, {0x870, 0x887}, {0x889, 0x88e}, {0x8a0, 0x8c9}, {0x904, 0x939}, {0x93d, 0x93d},
  {0x950, 0x950}, {0x958, 0x961}, {0x966, 0x96f}, {0x971, 0x980}, {0x985, 0x98c}, {0x98f, 0x990}, {0x993, 0x9a8}, {0x9aa, 0x9b0},
  {0x9b2, 0x9b2}, {0x9b6, 0x9b9}, {0x9bd, 0x9bd}, {0x9ce, 0x9ce}, {0x9dc, 0x9dd}, {0x9df, 0x9e1}, {0x9e6, 0x9f1}, {0x9fc, 0x9fc},
  {0xa05, 0xa0a}, {0xa0f, 0xa10}, {0xa13, 0xa28}, {0xa2a, 0xa30}, {0xa32, 0xa33}, {0xa35, 0xa36}, {0xa38, 0xa39}, {0xa59, 0xa5c},
  {0xa5e, 0xa5e}, {0xa66, 0xa6f}, {0xa72, 0xa74}, {0xa85, 0xa8d}, {0xa8f, 0xa91}, {0xa93, 0xaa8}, {0xaaa, 0xab0}, {0xab2, 0xab3},
  {0xab5, 0xab9}, {0xabd, 0xabd}, {0xad0, 0xad0}, {0xae0, 0xae1}, {0xae6, 0xaef}, {0xaf9, 0xaf9}, {0xb05, 0xb0c}, {0xb0f, 0xb10},
  {0xb13, 0xb28}, {0xb2a, 0xb30}, {0xb32, 0xb33}, {0xb35, 0xb39}, {0xb3d, 0xb3d}, {0xb5c, 0xb5d}, {0xb5f, 0xb61}, {0xb66, 0xb6f},
  {0xb71, 0xb71}, {0xb83, 0xb83}, {0xb85, 0xb8a}, {0xb8e, 0xb90}, {0xb92, 0xb95}, {0xb99, 0xb9a}, {0xb9c, 0xb9c}, {0xb9e, 0xb9f},
  {0xba3, 0xba4}, {0xba8, 0xbaa}, {0xbae, 0xbb9}, {0xbd0, 0xbd0}, {0xbe6, 0xbef}, {0xc05, 0xc0c}, {0xc0e, 0xc10}, {0xc12, 0xc28},
  {0xc2a, 0xc39}, {0xc3d, 0xc3d}, {0xc58, 0xc5a}, {0xc5d, 0xc5d}, {0xc60, 0xc61}, {0xc66, 0xc6f}, {0xc80, 0xc80}, {0xc85, 0xc8c},
  {0xc8e, 0xc90}, {0xc92, 0xca8}, {0xcaa, 0xcb3}, {0xcb5, 0xcb9}, {0xcbd, 0xcbd}, {0xcdd, 0xcde}, {0xce0, 0xce1}, {0xce6, 0xcef},
  {0xcf1, 0xcf2}, {0xd04, 0xd0c}, {0xd0e, 0xd10}, {0xd12, 0xd3a}, {0xd3d, 0xd3d}, {0xd4e, 0xd4e}, {0xd54, 0xd56}, {0xd5f, 0xd61},
  {0xd66, 0xd6f}, {0xd7a, 0xd7f}, {0xd85, 0xd96}, {0xd9a, 0xdb1}, {0xdb3, 0xdbb}, {0xdbd, 0xdbd}, {0xdc0, 0xdc6}, {0xde6, 0xdef},
  {0xe01, 0xe30}, {0xe32, 0xe33}, {0xe40, 0xe46}, {0xe50, 0xe59}, {0xe81, 0xe82}, {0xe84, 0xe84}, {0xe86, 0xe8a}, {0xe8c, 0xea3},
  {0xea5, 0xea5}, {0xea7, 0xeb0}, {0xeb2, 0xeb3}, {0xebd, 0xebd}, {0xec0, 0xec4}, {0xec6, 0xec6}, {0xed0, 0xed9}, {0xedc, 0xedf},
  {0xf00, 0xf00}, {0xf20, 0xf29}, {0xf40, 0xf47}, {0xf49, 0xf6c}, {0xf88, 0xf8c}, {0x1000, 0x102a}, {0x103f, 0x1049}, {0x1050, 0x1055},
  {0x105a, 0x105d}, {0x1061, 0x1061}, {0x1065, 0x1066}, {0x106e, 0x1070}, {0x1075, 0x1081}, {0x108e, 0x108e}, {0x1090, 0x1099}, {0x10a0, 0x10c5},
  {0x10c7, 0x10c7}, {0x10cd, 0x10cd}, {0x10d0, 0x10fa}, {0x10fc, 0x1248}, {0x124a, 0x124d}, {0x1250, 0x1256}, {0x1258, 0x1258}, {0x125a, 0x125d},
  {0x1260, 0x1288}, {0x128a, 0x128d}, {0x1290, 0x12b0}, {0x12b2, 0x12b5}, {0x12b8, 0x12be}, {0x12c0, 0x12c0}, {0x12c2, 0x12c5}, {0x12c8, 0x12d6},
  {0x12d8, 0x1310}, {0x1312, 0x1315}, {0x1318, 0x135a}, {0x1380, 0x138f}, {0x13a0, 0x13f5}, {0x13f8, 0x13fd}, {0x1401, 0x166c}, {0x166f, 0x167f},
  {0x1681, 0x169a}, {0x16a0, 0x16ea}, {0x16f1, 0x16f8}, {0x1700, 0x1711}, {0x171f, 0x1731}, {0x1740, 0x1751}, {0x1760, 0x176c}, {0x176e, 0x1770},
  {0x1780, 0x17b3}, {0x17d7, 0x17d7}, {0x17dc, 0x17dc}, {0x17e0, 0x17e9}, {0x1810, 0x1819}, {0x1820, 0x1878}, {0x1880, 0x1884}, {0x1887, 0x18a8},
  {0x18aa, 0x18aa}, {0x18b0, 0x18f5}, {0x1900, 0x191e}, {0x1946, 0x196d}, {0x1970, 0x1974}, {0x1980, 0x19ab}, {0x19b0, 0x19c9}, {0x19d0, 0x19d9},
  {0x1a00, 0x1a16}, {0x1a20, 0x1a54}, {0x1a80, 0x1a89}, {0x1a90, 0x1a99}, {0x1aa7, 0x1aa7}, {0x1b05, 0x1b33}, {0x1b45, 0x1b4c}, {0x1b50, 0x1b59},
  {0x1b83, 0x1ba0}, {0x1bae, 0x1be5}, {0x1c00, 0x1c23}, {0x1c40, 0x1c49}, {0x1c4d, 0x1c7d}, {0x1c80, 0x1c88}, {0x1c90, 0x1cba}, {0x1cbd, 0x1cbf},
  {0x1ce9, 0x1cec}, {0x1cee, 0x1cf3}, {0x1cf5, 0x1cf6}, {0x1cfa, 0x1cfa}, {0x1d00, 0x1dbf}, {0x1e00, 0x1f15}, {0x1f18, 0x1f1d}, {0x1f20, 0x1f45},
  {0x1f48, 0x1f4d}, {0x1f50, 0x1f57}, {0x1f59, 0x1f59}, {0x1f5b, 0x1f5b}, {0x1f5d, 0x1f5d}, {0x1f5f, 0x1f7d}, {0x1f80, 0x1fb4}, {0x1fb6, 0x1fbc},
  {0x1fbe, 0x1fbe}, {0x1fc2, 0x1fc4}, {0x1fc6, 0x1fcc}, {0x1fd0, 0x1fd3}, {0x1fd6, 0x1fdb}, {0x1fe0, 0x1fec}, {0x1ff2, 0x1ff4}, {0x1ff6, 0x1ffc},
  {0x2071, 0x2071}, {0x207f, 0x207f}, {0x2090, 0x209c}, {0x2102, 0x2102}, {0x2107, 0x2107}, {0x210a, 0x2113}, {0x2115, 0x2115}, {0x2119, 0x211d},
  {0x2124, 0x2124}, {0x2126, 0x2126}, {0x2128, 0x2128}, {0x212a, 0x212d}, {0x212f, 0x2139}, {0x213c, 0x213f}, {0x2145, 0x2149}, {0x214e, 0x214e},
  {0x2183, 0x2184}, {0x2c00, 0x2ce4}, {0x2ceb, 0x2cee}, {0x2cf2, 0x2cf3}, {0x2d00, 0x2d25}, {0x2d27, 0x2d27}, {0x2d2d, 0x2d2d}, {0x2d30, 0x2d67},
  {0x2d6f, 0x2d6f}, {0x2d80, 0x2d96}, {0x2da0, 0x2da6}, {0x2da8, 0x2dae}, {0x2db0, 0x2db6}, {0x2db8, 0x2dbe}, {0x2dc0, 0x2dc6}, {0x2dc8, 0x2dce},
  {0x2dd0, 0x2dd6}, {0x2dd8, 0x2dde}, {0x2e2f, 0x2e2f}, {0x3005, 0x3006}, {0x3031, 0x3035}, {0x303b, 0x303c}, {0x3041, 0x3096}, {0x309d, 0x309f},
  {0x30a1, 0x30fa}, {0x30fc, 0x30ff}, {0x3105, 0x312f}, {0x3131, 0x318e}, {0x31a0, 0x31bf}, {0x31f0, 0x31ff}, {0x3400, 0x3400}, {0x4dbf, 0x4dbf},
  {0x4e00, 0x4e00}, {0x9fff, 0xa48c}, {0xa4d0, 0xa4fd}, {0xa500, 0xa60c}, {0xa610, 0xa62b}, {0xa640, 0xa66e}, {0xa67f, 0xa69d}, {0xa6a0, 0xa6e5},
  {0xa717, 0xa71f}, {0xa722, 0xa788}, {0xa78b, 0xa7ca}, {0xa7d0, 0xa7d1}, {0xa7d3, 0xa7d3}, {0xa7d5, 0xa7d9}, {0xa7f2, 0xa801}, {0xa803, 0xa805},
  {0xa807, 0xa80a}, {0xa80c, 0xa822}, {0xa840, 0xa873}, {0xa882, 0xa8b3}, {0xa8d0, 0xa8d9}, {0xa8f2, 0xa8f7}, {0xa8fb, 0xa8fb}, {0xa8fd, 0xa8fe},
  {0xa900, 0xa925}, {0xa930, 0xa946}, {0xa960, 0xa97c}, {0xa984, 0xa9b2}, {0xa9cf, 0xa9d9}, {0xa9e0, 0xa9e4}, {0xa9e6, 0xa9fe}, {0xaa00, 0xaa28},
  {0xaa40, 0xaa42}, {0xaa44, 0xaa4b}, {0xaa50, 0xaa59}, {0xaa60, 0xaa76}, {0xaa7a, 0xaa7a}, {0xaa7e, 0xaaaf}, {0xaab1, 0xaab1}, {0xaab5, 0xaab6},
  {0xaab9, 0xaabd}, {0xaac0, 0xaac0}, {0xaac2, 0xaac2}, {0xaadb, 0xaadd}, {0xaae0, 0xaaea}, {0xaaf2, 0xaaf4}, {0xab01, 0xab06}, {0xab09, 0xab0e},
  {0xab11, 0xab16}, {0xab20, 0xab26}, {0xab28, 0xab2e}, {0xab30, 0xab5a}, {0xab5c, 0xab69}, {0xab70, 0xabe2}, {0xabf0, 0xabf9}, {0xac00, 0xac00},
  {0xd7a3, 0xd7a3}, {0xd7b0, 0xd7c6}, {0xd7cb, 0xd7fb}, {0xf900, 0xfa6d}, {0xfa70, 0xfad9}, {0xfb00, 0xfb06}, {0xfb13, 0xfb17}, {0xfb1d, 0xfb1d},
  {0xfb1f, 0xfb28}, {0xfb2a, 0xfb36}, {0xfb38, 0xfb3c}, {0xfb3e, 0xfb3e}, {0xfb40, 0xfb41}, {0xfb43, 0xfb44}, {0xfb46, 0xfbb1}, {0xfbd3, 0xfd3d},
  {0xfd50, 0xfd8f}, {0xfd92, 0xfdc7}, {0xfdf0, 0xfdfb}, {0xfe70, 0xfe74}, {0xfe76, 0xfefc}, {0xff10, 0xff19}, {0xff21, 0xff3a}, {0xff41, 0xff5a},
  {0xff66, 0xffbe}, {0xffc2, 0xffc7}, {0xffca, 0xffcf}, {0xffd2, 0xffd7}, {0xffda, 0xffdc}, {0x10000, 0x1000b}, {0x1000d, 0x10026}, {0x10028, 0x1003a},
  {0x1003c, 0x1003d}, {0x1003f, 0x1004d}, {0x10050, 0x1005d}, {0x10080, 0x100fa}, {0x10280, 0x1029c}, {0x102a0, 0x102d0}, {0x10300, 0x1031f}, {0x1032d, 0x10340},
  {0x10342, 0x10349}, {0x10350, 0x10375}, {0x10380, 0x1039d}, {0x103a0, 0x103c3}, {0x103c8, 0x103cf}, {0x10400, 0x1049d}, {0x104a0, 0x104a9}, {0x104b0, 0x104d3},
  {0x104d8, 0x104fb}, {0x10500, 0x10527}, {0x10530, 0x10563}, {0x10570, 0x1057a}, {0x1057c, 0x1058a}, {0x1058c, 0x10592}, {0x10594, 0x10595}, {0x10597, 0x105a1},
  {0x105a3, 0x105b1}, {0x105b3, 0x105b9}, {0x105bb, 0x105bc}, {0x10600, 0x10736}, {0x10740, 0x10755}, {0x10760, 0x10767}, {0x10780, 0x10785}, {0x10787, 0x107b0},
  {0x107b2, 0x107ba}, {0x10800, 0x10805}, {0x10808, 0x10808}, {0x1080a, 0x10835}, {0x10837, 0x10838}, {0x1083c, 0x1083c}, {0x1083f, 0x10855}, {0x10860, 0x10876},
  {0x10880, 0x1089e}, {0x108e0, 0x108f2}, {0x108f4, 0x108f5}, {0x10900, 0x10915},
};

static bool ts_lex(TSLexer *lexer, TSStateId state) {
  START_LEXER();
  eof = lexer->eof(lexer);
  switch (state) {
    case 0:
      if (eof) ADVANCE(10);
      ADVANCE_MAP(
        '!', 65,
        '"', 22,
        '%', 65,
        '&', 67,
        '(', 11,
        ')', 12,
        '*', 65,
        '+', 65,
        ',', 69,
        '-', 65,
        '.', 18,
        '/', 63,
        ':', 70,
        ';', 17,
        '<', 64,
        '=', 65,
        '>', 66,
        '[', 13,
        ']', 14,
        '^', 65,
        'a', 54,
        'b', 53,
        'c', 43,
        'e', 44,
        'f', 48,
        'i', 37,
        'l', 33,
        'p', 42,
        'r', 33,
        '{', 15,
        '|', 68,
        '}', 16,
        '~', 62,
      );
      if (('\t' <= lookahead && lookahead <= '\r') ||
          lookahead == ' ' ||
          lookahead == 0xfeff) SKIP(0);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(23);
      if (set_contains(sym_identifier_character_set_1, 430, lookahead)) ADVANCE(61);
      END_STATE();
    case 1:
      ADVANCE_MAP(
        '!', 65,
        '"', 22,
        '%', 65,
        '&', 67,
        '(', 11,
        '*', 65,
        '+', 65,
        '-', 65,
        '.', 4,
        '/', 63,
        ':', 5,
        ';', 17,
        '<', 64,
        '=', 65,
        '>', 66,
        '[', 13,
        '^', 65,
        '{', 15,
        '|', 68,
        '}', 16,
        '~', 62,
      );
      if (('\t' <= lookahead && lookahead <= '\r') ||
          lookahead == ' ' ||
          lookahead == 0xfeff) SKIP(1);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(23);
      if (set_contains(sym_identifier_character_set_1, 430, lookahead)) ADVANCE(61);
      END_STATE();
    case 2:
      if (lookahead == '*') ADVANCE(2);
      if (lookahead == '/') ADVANCE(19);
      if (lookahead != 0) ADVANCE(3);
      END_STATE();
    case 3:
      if (lookahead == '*') ADVANCE(2);
      if (lookahead != 0) ADVANCE(3);
      END_STATE();
    case 4:
      if (lookahead == '.') ADVANCE(62);
      END_STATE();
    case 5:
      if (lookahead == '=') ADVANCE(62);
      END_STATE();
    case 6:
      if (lookahead == '+' ||
          lookahead == '-') ADVANCE(8);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(25);
      END_STATE();
    case 7:
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(24);
      END_STATE();
    case 8:
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(25);
      END_STATE();
    case 9:
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(22);
      END_STATE();
    case 10:
      ACCEPT_TOKEN(ts_builtin_sym_end);
      END_STATE();
    case 11:
      ACCEPT_TOKEN(anon_sym_LPAREN);
      END_STATE();
    case 12:
      ACCEPT_TOKEN(anon_sym_RPAREN);
      END_STATE();
    case 13:
      ACCEPT_TOKEN(anon_sym_LBRACK);
      END_STATE();
    case 14:
      ACCEPT_TOKEN(anon_sym_RBRACK);
      END_STATE();
    case 15:
      ACCEPT_TOKEN(anon_sym_LBRACE);
      END_STATE();
    case 16:
      ACCEPT_TOKEN(anon_sym_RBRACE);
      END_STATE();
    case 17:
      ACCEPT_TOKEN(anon_sym_SEMI);
      END_STATE();
    case 18:
      ACCEPT_TOKEN(anon_sym_DOT);
      if (lookahead == '.') ADVANCE(62);
      END_STATE();
    case 19:
      ACCEPT_TOKEN(sym_comment);
      END_STATE();
    case 20:
      ACCEPT_TOKEN(sym_comment);
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(20);
      END_STATE();
    case 21:
      ACCEPT_TOKEN(sym_string);
      END_STATE();
    case 22:
      ACCEPT_TOKEN(sym_string);
      if (lookahead == '"') ADVANCE(21);
      if (lookahead == '\\') ADVANCE(9);
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(22);
      END_STATE();
    case 23:
      ACCEPT_TOKEN(sym_number);
      if (lookahead == '.') ADVANCE(7);
      if (lookahead == 'E' ||
          lookahead == 'e') ADVANCE(6);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(23);
      END_STATE();
    case 24:
      ACCEPT_TOKEN(sym_number);
      if (lookahead == 'E' ||
          lookahead == 'e') ADVANCE(6);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(24);
      END_STATE();
    case 25:
      ACCEPT_TOKEN(sym_number);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(25);
      END_STATE();
    case 26:
      ACCEPT_TOKEN(sym_keyword);
      if (lookahead == 'i') ADVANCE(38);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 27:
      ACCEPT_TOKEN(sym_keyword);
      if (lookahead == 's') ADVANCE(36);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 28:
      ACCEPT_TOKEN(sym_keyword);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 29:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'a') ADVANCE(41);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 30:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'a') ADVANCE(56);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 31:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'b') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 32:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 33:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(58);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 34:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(26);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 35:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(29);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 36:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(52);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 37:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'f') ADVANCE(28);
      if (lookahead == 'm') ADVANCE(50);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 38:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'f') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 39:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'g') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 40:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'i') ADVANCE(46);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 41:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'k') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 42:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'k') ADVANCE(39);
      if (lookahead == 'u') ADVANCE(31);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 43:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'l') ADVANCE(30);
      if (lookahead == 'o') ADVANCE(47);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 44:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'l') ADVANCE(57);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 45:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'n') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 46:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'n') ADVANCE(60);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 47:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'n') ADVANCE(59);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 48:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'o') ADVANCE(51);
      if (lookahead == 'u') ADVANCE(45);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 49:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'o') ADVANCE(52);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 50:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'p') ADVANCE(49);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 51:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'r') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 52:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'r') ADVANCE(58);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 53:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'r') ADVANCE(35);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 54:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(27);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 55:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 56:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(55);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 57:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(34);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 58:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 't') ADVANCE(28);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 59:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 't') ADVANCE(40);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 60:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'u') ADVANCE(32);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 61:
      ACCEPT_TOKEN(sym_identifier);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(61);
      END_STATE();
    case 62:
      ACCEPT_TOKEN(sym_operator);
      END_STATE();
    case 63:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '*') ADVANCE(3);
      if (lookahead == '/') ADVANCE(20);
      if (lookahead == '=') ADVANCE(62);
      END_STATE();
    case 64:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '<') ADVANCE(65);
      if (lookahead == '=') ADVANCE(62);
      END_STATE();
    case 65:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '=') ADVANCE(62);
      END_STATE();
    case 66:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '=') ADVANCE(62);
      if (lookahead == '>') ADVANCE(65);
      END_STATE();
    case 67:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '&' ||
          lookahead == '=') ADVANCE(62);
      END_STATE();
    case 68:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '=' ||
          lookahead == '|') ADVANCE(62);
      END_STATE();
    case 69:
      ACCEPT_TOKEN(anon_sym_COMMA);
      END_STATE();
    case 70:
      ACCEPT_TOKEN(anon_sym_COLON);
      if (lookahead == '=') ADVANCE(62);
      END_STATE();
    default:
      return false;
  }
}

static bool ts_lex_keywords(TSLexer *lexer, TSStateId state) {
  START_LEXER();
  eof = lexer->eof(lexer);
  switch (state) {
    case 0:
      if (lookahead == 'c') ADVANCE(1);
      if (lookahead == 'e') ADVANCE(2);
      if (lookahead == 'f') ADVANCE(3);
      if (lookahead == 'm') ADVANCE(4);
      if (lookahead == 'n') ADVANCE(5);
      if (lookahead == 't') ADVANCE(6);
      if (('\t' <= lookahead && lookahead <= '\r') ||
          lookahead == ' ' ||
          lookahead == 0xfeff) SKIP(0);
      END_STATE();
    case 1:
      if (lookahead == 'a') ADVANCE(7);
      END_STATE();
    case 2:
      if (lookahead == 'l') ADVANCE(8);
      END_STATE();
    case 3:
      if (lookahead == 'a') ADVANCE(9);
      END_STATE();
    case 4:
      if (lookahead == 'a') ADVANCE(10);
      END_STATE();
    case 5:
      if (lookahead == 'u') ADVANCE(11);
      END_STATE();
    case 6:
      if (lookahead == 'r') ADVANCE(12);
      END_STATE();
    case 7:
      if (lookahead == 's') ADVANCE(13);
      END_STATE();
    case 8:
      if (lookahead == 's') ADVANCE(14);
      END_STATE();
    case 9:
      if (lookahead == 'l') ADVANCE(15);
      END_STATE();
    case 10:
      if (lookahead == 't') ADVANCE(16);
      END_STATE();
    case 11:
      if (lookahead == 'l') ADVANCE(17);
      END_STATE();
    case 12:
      if (lookahead == 'u') ADVANCE(18);
      END_STATE();
    case 13:
      if (lookahead == 'e') ADVANCE(19);
      END_STATE();
    case 14:
      if (lookahead == 'e') ADVANCE(20);
      END_STATE();
    case 15:
      if (lookahead == 's') ADVANCE(21);
      END_STATE();
    case 16:
      if (lookahead == 'c') ADVANCE(22);
      END_STATE();
    case 17:
      if (lookahead == 'l') ADVANCE(23);
      END_STATE();
    case 18:
      if (lookahead == 'e') ADVANCE(24);
      END_STATE();
    case 19:
      ACCEPT_TOKEN(anon_sym_case);
      END_STATE();
    case 20:
      ACCEPT_TOKEN(anon_sym_else);
      END_STATE();
    case 21:
      if (lookahead == 'e') ADVANCE(24);
      END_STATE();
    case 22:
      if (lookahead == 'h') ADVANCE(25);
      END_STATE();
    case 23:
      ACCEPT_TOKEN(sym_null);
      END_STATE();
    case 24:
      ACCEPT_TOKEN(sym_boolean);
      END_STATE();
    case 25:
      ACCEPT_TOKEN(anon_sym_match);
      END_STATE();
    default:
      return false;
  }
}

static const TSLexMode ts_lex_modes[STATE_COUNT] = {
  [0] = {.lex_state = 0},
  [1] = {.lex_state = 0},
  [2] = {.lex_state = 0},
  [3] = {.lex_state = 0},
  [4] = {.lex_state = 0},
  [5] = {.lex_state = 0},
  [6] = {.lex_state = 0},
  [7] = {.lex_state = 0},
  [8] = {.lex_state = 0},
  [9] = {.lex_state = 0},
  [10] = {.lex_state = 0},
  [11] = {.lex_state = 0},
  [12] = {.lex_state = 0},
  [13] = {.lex_state = 0},
  [14] = {.lex_state = 0},
  [15] = {.lex_state = 0},
  [16] = {.lex_state = 0},
  [17] = {.lex_state = 0},
  [18] = {.lex_state = 0},
  [19] = {.lex_state = 0},
  [20] = {.lex_state = 0},
  [21] = {.lex_state = 0},
  [22] = {.lex_state = 1},
  [23] = {.lex_state = 1},
  [24] = {.lex_state = 1},
  [25] = {.lex_state = 1},
  [26] = {.lex_state = 1},
  [27] = {.lex_state = 1},
  [28] = {.lex_state = 1},
  [29] = {.lex_state = 1},
  [30] = {.lex_state = 1},
  [31] = {.lex_state = 0},
  [32] = {.lex_state = 0},
  [33] = {.lex_state = 0},
  [34] = {.lex_state = 0},
  [35] = {.lex_state = 0},
  [36] = {.lex_state = 1},
  [37] = {.lex_state = 1},
  [38] = {.lex_state = 0},
  [39] = {.lex_state = 1},
  [40] = {.lex_state = 1},
  [41] = {.lex_state = 1},
  [42] = {.lex_state = 1},
  [43] = {.lex_state = 1},
  [44] = {.lex_state = 1},
  [45] = {.lex_state = 0},
  [46] = {.lex_state = 0},
  [47] = {.lex_state = 0},
  [48] = {.lex_state = 0},
  [49] = {.lex_state = 0},
  [50] = {.lex_state = 0},
  [51] = {.lex_state = 0},
  [52] = {.lex_state = 0},
  [53] = {.lex_state = 0},
  [54] = {.lex_state = 0},
  [55] = {.lex_state = 0},
  [56] = {.lex_state = 0},
  [57] = {.lex_state = 1},
};

static const uint16_t ts_parse_table[LARGE_STATE_COUNT][SYMBOL_COUNT] = {
  [0] = {
    [ts_builtin_sym_end] = ACTIONS(1),
    [sym_identifier] = ACTIONS(1),
    [anon_sym_LPAREN] = ACTIONS(1),
    [anon_sym_RPAREN] = ACTIONS(1),
    [anon_sym_LBRACK] = ACTIONS(1),
    [anon_sym_RBRACK] = ACTIONS(1),
    [anon_sym_LBRACE] = ACTIONS(1),
    [anon_sym_RBRACE] = ACTIONS(1),
    [anon_sym_match] = ACTIONS(1),
    [anon_sym_SEMI] = ACTIONS(1),
    [anon_sym_DOT] = ACTIONS(1),
    [anon_sym_case] = ACTIONS(1),
    [anon_sym_else] = ACTIONS(1),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(1),
    [sym_number] = ACTIONS(1),
    [sym_keyword] = ACTIONS(1),
    [sym_boolean] = ACTIONS(1),
    [sym_null] = ACTIONS(1),
    [sym_operator] = ACTIONS(1),
    [anon_sym_COMMA] = ACTIONS(1),
    [anon_sym_COLON] = ACTIONS(1),
  },
  [1] = {
    [sym_source_file] = STATE(55),
    [sym__piece] = STATE(7),
    [sym_paren_group] = STATE(7),
    [sym_list_group] = STATE(7),
    [sym_brace_group] = STATE(7),
    [sym_match_statement] = STATE(7),
    [sym_delimiter] = STATE(7),
    [aux_sym_source_file_repeat1] = STATE(7),
    [ts_builtin_sym_end] = ACTIONS(5),
    [sym_identifier] = ACTIONS(7),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(21),
    [sym_number] = ACTIONS(21),
    [sym_keyword] = ACTIONS(7),
    [sym_boolean] = ACTIONS(7),
    [sym_null] = ACTIONS(7),
    [sym_operator] = ACTIONS(7),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [2] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [ts_builtin_sym_end] = ACTIONS(23),
    [sym_identifier] = ACTIONS(25),
    [anon_sym_LPAREN] = ACTIONS(28),
    [anon_sym_RPAREN] = ACTIONS(23),
    [anon_sym_LBRACK] = ACTIONS(31),
    [anon_sym_RBRACK] = ACTIONS(23),
    [anon_sym_LBRACE] = ACTIONS(34),
    [anon_sym_RBRACE] = ACTIONS(23),
    [anon_sym_match] = ACTIONS(37),
    [anon_sym_SEMI] = ACTIONS(40),
    [anon_sym_DOT] = ACTIONS(43),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(46),
    [sym_number] = ACTIONS(46),
    [sym_keyword] = ACTIONS(25),
    [sym_boolean] = ACTIONS(25),
    [sym_null] = ACTIONS(25),
    [sym_operator] = ACTIONS(25),
    [anon_sym_COMMA] = ACTIONS(40),
    [anon_sym_COLON] = ACTIONS(43),
  },
  [3] = {
    [sym__piece] = STATE(6),
    [sym_paren_group] = STATE(6),
    [sym_list_group] = STATE(6),
    [sym_brace_group] = STATE(6),
    [sym_match_statement] = STATE(6),
    [sym_delimiter] = STATE(6),
    [aux_sym_source_file_repeat1] = STATE(6),
    [sym_identifier] = ACTIONS(49),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_RPAREN] = ACTIONS(51),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(53),
    [sym_number] = ACTIONS(53),
    [sym_keyword] = ACTIONS(49),
    [sym_boolean] = ACTIONS(49),
    [sym_null] = ACTIONS(49),
    [sym_operator] = ACTIONS(49),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [4] = {
    [sym__piece] = STATE(8),
    [sym_paren_group] = STATE(8),
    [sym_list_group] = STATE(8),
    [sym_brace_group] = STATE(8),
    [sym_match_statement] = STATE(8),
    [sym_delimiter] = STATE(8),
    [aux_sym_source_file_repeat1] = STATE(8),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_RBRACK] = ACTIONS(57),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(59),
    [sym_number] = ACTIONS(59),
    [sym_keyword] = ACTIONS(55),
    [sym_boolean] = ACTIONS(55),
    [sym_null] = ACTIONS(55),
    [sym_operator] = ACTIONS(55),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [5] = {
    [sym__piece] = STATE(10),
    [sym_paren_group] = STATE(10),
    [sym_list_group] = STATE(10),
    [sym_brace_group] = STATE(10),
    [sym_match_statement] = STATE(10),
    [sym_delimiter] = STATE(10),
    [aux_sym_source_file_repeat1] = STATE(10),
    [sym_identifier] = ACTIONS(61),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(63),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(65),
    [sym_number] = ACTIONS(65),
    [sym_keyword] = ACTIONS(61),
    [sym_boolean] = ACTIONS(61),
    [sym_null] = ACTIONS(61),
    [sym_operator] = ACTIONS(61),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [6] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(67),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_RPAREN] = ACTIONS(69),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(71),
    [sym_number] = ACTIONS(71),
    [sym_keyword] = ACTIONS(67),
    [sym_boolean] = ACTIONS(67),
    [sym_null] = ACTIONS(67),
    [sym_operator] = ACTIONS(67),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [7] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [ts_builtin_sym_end] = ACTIONS(73),
    [sym_identifier] = ACTIONS(67),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(71),
    [sym_number] = ACTIONS(71),
    [sym_keyword] = ACTIONS(67),
    [sym_boolean] = ACTIONS(67),
    [sym_null] = ACTIONS(67),
    [sym_operator] = ACTIONS(67),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [8] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(67),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_RBRACK] = ACTIONS(75),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(71),
    [sym_number] = ACTIONS(71),
    [sym_keyword] = ACTIONS(67),
    [sym_boolean] = ACTIONS(67),
    [sym_null] = ACTIONS(67),
    [sym_operator] = ACTIONS(67),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [9] = {
    [sym__piece] = STATE(11),
    [sym_paren_group] = STATE(11),
    [sym_list_group] = STATE(11),
    [sym_brace_group] = STATE(11),
    [sym_match_statement] = STATE(11),
    [sym_delimiter] = STATE(11),
    [aux_sym_source_file_repeat1] = STATE(11),
    [sym_identifier] = ACTIONS(77),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(79),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(81),
    [sym_number] = ACTIONS(81),
    [sym_keyword] = ACTIONS(77),
    [sym_boolean] = ACTIONS(77),
    [sym_null] = ACTIONS(77),
    [sym_operator] = ACTIONS(77),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [10] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(67),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(83),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(71),
    [sym_number] = ACTIONS(71),
    [sym_keyword] = ACTIONS(67),
    [sym_boolean] = ACTIONS(67),
    [sym_null] = ACTIONS(67),
    [sym_operator] = ACTIONS(67),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [11] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(67),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(85),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(71),
    [sym_number] = ACTIONS(71),
    [sym_keyword] = ACTIONS(67),
    [sym_boolean] = ACTIONS(67),
    [sym_null] = ACTIONS(67),
    [sym_operator] = ACTIONS(67),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [12] = {
    [ts_builtin_sym_end] = ACTIONS(87),
    [sym_identifier] = ACTIONS(89),
    [anon_sym_LPAREN] = ACTIONS(87),
    [anon_sym_RPAREN] = ACTIONS(87),
    [anon_sym_LBRACK] = ACTIONS(87),
    [anon_sym_RBRACK] = ACTIONS(87),
    [anon_sym_LBRACE] = ACTIONS(87),
    [anon_sym_RBRACE] = ACTIONS(87),
    [anon_sym_match] = ACTIONS(89),
    [anon_sym_SEMI] = ACTIONS(87),
    [anon_sym_DOT] = ACTIONS(89),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(87),
    [sym_number] = ACTIONS(87),
    [sym_keyword] = ACTIONS(89),
    [sym_boolean] = ACTIONS(89),
    [sym_null] = ACTIONS(89),
    [sym_operator] = ACTIONS(89),
    [anon_sym_COMMA] = ACTIONS(87),
    [anon_sym_COLON] = ACTIONS(89),
  },
  [13] = {
    [ts_builtin_sym_end] = ACTIONS(91),
    [sym_identifier] = ACTIONS(93),
    [anon_sym_LPAREN] = ACTIONS(91),
    [anon_sym_RPAREN] = ACTIONS(91),
    [anon_sym_LBRACK] = ACTIONS(91),
    [anon_sym_RBRACK] = ACTIONS(91),
    [anon_sym_LBRACE] = ACTIONS(91),
    [anon_sym_RBRACE] = ACTIONS(91),
    [anon_sym_match] = ACTIONS(93),
    [anon_sym_SEMI] = ACTIONS(91),
    [anon_sym_DOT] = ACTIONS(93),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(91),
    [sym_number] = ACTIONS(91),
    [sym_keyword] = ACTIONS(93),
    [sym_boolean] = ACTIONS(93),
    [sym_null] = ACTIONS(93),
    [sym_operator] = ACTIONS(93),
    [anon_sym_COMMA] = ACTIONS(91),
    [anon_sym_COLON] = ACTIONS(93),
  },
  [14] = {
    [ts_builtin_sym_end] = ACTIONS(95),
    [sym_identifier] = ACTIONS(97),
    [anon_sym_LPAREN] = ACTIONS(95),
    [anon_sym_RPAREN] = ACTIONS(95),
    [anon_sym_LBRACK] = ACTIONS(95),
    [anon_sym_RBRACK] = ACTIONS(95),
    [anon_sym_LBRACE] = ACTIONS(95),
    [anon_sym_RBRACE] = ACTIONS(95),
    [anon_sym_match] = ACTIONS(97),
    [anon_sym_SEMI] = ACTIONS(95),
    [anon_sym_DOT] = ACTIONS(97),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(95),
    [sym_number] = ACTIONS(95),
    [sym_keyword] = ACTIONS(97),
    [sym_boolean] = ACTIONS(97),
    [sym_null] = ACTIONS(97),
    [sym_operator] = ACTIONS(97),
    [anon_sym_COMMA] = ACTIONS(95),
    [anon_sym_COLON] = ACTIONS(97),
  },
  [15] = {
    [ts_builtin_sym_end] = ACTIONS(99),
    [sym_identifier] = ACTIONS(101),
    [anon_sym_LPAREN] = ACTIONS(99),
    [anon_sym_RPAREN] = ACTIONS(99),
    [anon_sym_LBRACK] = ACTIONS(99),
    [anon_sym_RBRACK] = ACTIONS(99),
    [anon_sym_LBRACE] = ACTIONS(99),
    [anon_sym_RBRACE] = ACTIONS(99),
    [anon_sym_match] = ACTIONS(101),
    [anon_sym_SEMI] = ACTIONS(99),
    [anon_sym_DOT] = ACTIONS(101),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(99),
    [sym_number] = ACTIONS(99),
    [sym_keyword] = ACTIONS(101),
    [sym_boolean] = ACTIONS(101),
    [sym_null] = ACTIONS(101),
    [sym_operator] = ACTIONS(101),
    [anon_sym_COMMA] = ACTIONS(99),
    [anon_sym_COLON] = ACTIONS(101),
  },
  [16] = {
    [ts_builtin_sym_end] = ACTIONS(103),
    [sym_identifier] = ACTIONS(105),
    [anon_sym_LPAREN] = ACTIONS(103),
    [anon_sym_RPAREN] = ACTIONS(103),
    [anon_sym_LBRACK] = ACTIONS(103),
    [anon_sym_RBRACK] = ACTIONS(103),
    [anon_sym_LBRACE] = ACTIONS(103),
    [anon_sym_RBRACE] = ACTIONS(103),
    [anon_sym_match] = ACTIONS(105),
    [anon_sym_SEMI] = ACTIONS(103),
    [anon_sym_DOT] = ACTIONS(105),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(103),
    [sym_number] = ACTIONS(103),
    [sym_keyword] = ACTIONS(105),
    [sym_boolean] = ACTIONS(105),
    [sym_null] = ACTIONS(105),
    [sym_operator] = ACTIONS(105),
    [anon_sym_COMMA] = ACTIONS(103),
    [anon_sym_COLON] = ACTIONS(105),
  },
  [17] = {
    [ts_builtin_sym_end] = ACTIONS(107),
    [sym_identifier] = ACTIONS(109),
    [anon_sym_LPAREN] = ACTIONS(107),
    [anon_sym_RPAREN] = ACTIONS(107),
    [anon_sym_LBRACK] = ACTIONS(107),
    [anon_sym_RBRACK] = ACTIONS(107),
    [anon_sym_LBRACE] = ACTIONS(107),
    [anon_sym_RBRACE] = ACTIONS(107),
    [anon_sym_match] = ACTIONS(109),
    [anon_sym_SEMI] = ACTIONS(107),
    [anon_sym_DOT] = ACTIONS(109),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(107),
    [sym_number] = ACTIONS(107),
    [sym_keyword] = ACTIONS(109),
    [sym_boolean] = ACTIONS(109),
    [sym_null] = ACTIONS(109),
    [sym_operator] = ACTIONS(109),
    [anon_sym_COMMA] = ACTIONS(107),
    [anon_sym_COLON] = ACTIONS(109),
  },
  [18] = {
    [ts_builtin_sym_end] = ACTIONS(111),
    [sym_identifier] = ACTIONS(113),
    [anon_sym_LPAREN] = ACTIONS(111),
    [anon_sym_RPAREN] = ACTIONS(111),
    [anon_sym_LBRACK] = ACTIONS(111),
    [anon_sym_RBRACK] = ACTIONS(111),
    [anon_sym_LBRACE] = ACTIONS(111),
    [anon_sym_RBRACE] = ACTIONS(111),
    [anon_sym_match] = ACTIONS(113),
    [anon_sym_SEMI] = ACTIONS(111),
    [anon_sym_DOT] = ACTIONS(113),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(111),
    [sym_number] = ACTIONS(111),
    [sym_keyword] = ACTIONS(113),
    [sym_boolean] = ACTIONS(113),
    [sym_null] = ACTIONS(113),
    [sym_operator] = ACTIONS(113),
    [anon_sym_COMMA] = ACTIONS(111),
    [anon_sym_COLON] = ACTIONS(113),
  },
  [19] = {
    [ts_builtin_sym_end] = ACTIONS(115),
    [sym_identifier] = ACTIONS(117),
    [anon_sym_LPAREN] = ACTIONS(115),
    [anon_sym_RPAREN] = ACTIONS(115),
    [anon_sym_LBRACK] = ACTIONS(115),
    [anon_sym_RBRACK] = ACTIONS(115),
    [anon_sym_LBRACE] = ACTIONS(115),
    [anon_sym_RBRACE] = ACTIONS(115),
    [anon_sym_match] = ACTIONS(117),
    [anon_sym_SEMI] = ACTIONS(115),
    [anon_sym_DOT] = ACTIONS(117),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(115),
    [sym_number] = ACTIONS(115),
    [sym_keyword] = ACTIONS(117),
    [sym_boolean] = ACTIONS(117),
    [sym_null] = ACTIONS(117),
    [sym_operator] = ACTIONS(117),
    [anon_sym_COMMA] = ACTIONS(115),
    [anon_sym_COLON] = ACTIONS(117),
  },
  [20] = {
    [ts_builtin_sym_end] = ACTIONS(119),
    [sym_identifier] = ACTIONS(121),
    [anon_sym_LPAREN] = ACTIONS(119),
    [anon_sym_RPAREN] = ACTIONS(119),
    [anon_sym_LBRACK] = ACTIONS(119),
    [anon_sym_RBRACK] = ACTIONS(119),
    [anon_sym_LBRACE] = ACTIONS(119),
    [anon_sym_RBRACE] = ACTIONS(119),
    [anon_sym_match] = ACTIONS(121),
    [anon_sym_SEMI] = ACTIONS(119),
    [anon_sym_DOT] = ACTIONS(121),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(119),
    [sym_number] = ACTIONS(119),
    [sym_keyword] = ACTIONS(121),
    [sym_boolean] = ACTIONS(121),
    [sym_null] = ACTIONS(121),
    [sym_operator] = ACTIONS(121),
    [anon_sym_COMMA] = ACTIONS(119),
    [anon_sym_COLON] = ACTIONS(121),
  },
  [21] = {
    [ts_builtin_sym_end] = ACTIONS(123),
    [sym_identifier] = ACTIONS(125),
    [anon_sym_LPAREN] = ACTIONS(123),
    [anon_sym_RPAREN] = ACTIONS(123),
    [anon_sym_LBRACK] = ACTIONS(123),
    [anon_sym_RBRACK] = ACTIONS(123),
    [anon_sym_LBRACE] = ACTIONS(123),
    [anon_sym_RBRACE] = ACTIONS(123),
    [anon_sym_match] = ACTIONS(125),
    [anon_sym_SEMI] = ACTIONS(123),
    [anon_sym_DOT] = ACTIONS(125),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(123),
    [sym_number] = ACTIONS(123),
    [sym_keyword] = ACTIONS(125),
    [sym_boolean] = ACTIONS(125),
    [sym_null] = ACTIONS(125),
    [sym_operator] = ACTIONS(125),
    [anon_sym_COMMA] = ACTIONS(123),
    [anon_sym_COLON] = ACTIONS(125),
  },
};

static const uint16_t ts_small_parse_table[] = {
  [0] = 10,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(131), 1,
      sym_operator,
    STATE(24), 1,
      aux_sym__match_operand_repeat1,
    STATE(48), 1,
      sym__match_operand,
    ACTIONS(129), 2,
      sym_string,
      sym_number,
    ACTIONS(127), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(31), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [36] = 10,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(131), 1,
      sym_operator,
    STATE(24), 1,
      aux_sym__match_operand_repeat1,
    STATE(50), 1,
      sym__match_operand,
    ACTIONS(129), 2,
      sym_string,
      sym_number,
    ACTIONS(127), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(31), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [72] = 9,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(137), 1,
      sym_operator,
    STATE(25), 1,
      aux_sym__match_operand_repeat1,
    ACTIONS(135), 2,
      sym_string,
      sym_number,
    ACTIONS(133), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(33), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [105] = 5,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(143), 1,
      sym_operator,
    STATE(25), 1,
      aux_sym__match_operand_repeat1,
    ACTIONS(139), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    ACTIONS(141), 5,
      anon_sym_LPAREN,
      anon_sym_LBRACK,
      anon_sym_LBRACE,
      sym_string,
      sym_number,
  [127] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(146), 1,
      sym_identifier,
    ACTIONS(148), 1,
      anon_sym_RBRACE,
    ACTIONS(150), 1,
      anon_sym_SEMI,
    ACTIONS(152), 1,
      anon_sym_case,
    ACTIONS(154), 1,
      anon_sym_else,
    STATE(29), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [152] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(146), 1,
      sym_identifier,
    ACTIONS(148), 1,
      anon_sym_RBRACE,
    ACTIONS(150), 1,
      anon_sym_SEMI,
    ACTIONS(152), 1,
      anon_sym_case,
    ACTIONS(154), 1,
      anon_sym_else,
    STATE(28), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [177] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(156), 1,
      sym_identifier,
    ACTIONS(159), 1,
      anon_sym_RBRACE,
    ACTIONS(161), 1,
      anon_sym_SEMI,
    ACTIONS(164), 1,
      anon_sym_case,
    ACTIONS(167), 1,
      anon_sym_else,
    STATE(28), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [202] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(146), 1,
      sym_identifier,
    ACTIONS(150), 1,
      anon_sym_SEMI,
    ACTIONS(152), 1,
      anon_sym_case,
    ACTIONS(154), 1,
      anon_sym_else,
    ACTIONS(170), 1,
      anon_sym_RBRACE,
    STATE(28), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [227] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(146), 1,
      sym_identifier,
    ACTIONS(150), 1,
      anon_sym_SEMI,
    ACTIONS(152), 1,
      anon_sym_case,
    ACTIONS(154), 1,
      anon_sym_else,
    ACTIONS(172), 1,
      anon_sym_RBRACE,
    STATE(27), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [252] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(174), 1,
      anon_sym_LBRACE,
    ACTIONS(176), 1,
      anon_sym_DOT,
    ACTIONS(178), 1,
      sym_operator,
    STATE(35), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [276] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(180), 1,
      anon_sym_LPAREN,
    ACTIONS(183), 1,
      anon_sym_LBRACK,
    ACTIONS(186), 1,
      anon_sym_LBRACE,
    ACTIONS(188), 1,
      anon_sym_DOT,
    ACTIONS(191), 1,
      sym_operator,
    STATE(32), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [300] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(176), 1,
      anon_sym_DOT,
    ACTIONS(193), 1,
      anon_sym_LBRACE,
    ACTIONS(195), 1,
      sym_operator,
    STATE(34), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [324] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(176), 1,
      anon_sym_DOT,
    ACTIONS(197), 1,
      anon_sym_LBRACE,
    ACTIONS(199), 1,
      sym_operator,
    STATE(32), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [348] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(176), 1,
      anon_sym_DOT,
    ACTIONS(193), 1,
      anon_sym_LBRACE,
    ACTIONS(195), 1,
      sym_operator,
    STATE(32), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [372] = 5,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(201), 1,
      sym_identifier,
    ACTIONS(207), 1,
      sym_operator,
    ACTIONS(203), 2,
      sym_string,
      sym_number,
    ACTIONS(205), 2,
      sym_boolean,
      sym_null,
  [390] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(211), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(209), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [403] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(215), 2,
      anon_sym_DOT,
      sym_operator,
    ACTIONS(213), 3,
      anon_sym_LPAREN,
      anon_sym_LBRACK,
      anon_sym_LBRACE,
  [416] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(217), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [429] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(223), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(221), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [442] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(99), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(101), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [455] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(227), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(225), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [468] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(231), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(229), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [481] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(123), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(125), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [494] = 5,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(233), 1,
      anon_sym_LBRACE,
    STATE(42), 1,
      sym_brace_group,
    STATE(54), 1,
      sym_paren_group,
  [510] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(235), 1,
      anon_sym_LBRACE,
    ACTIONS(237), 1,
      sym_operator,
    STATE(47), 1,
      aux_sym_match_statement_repeat1,
  [523] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(239), 1,
      anon_sym_LBRACE,
    ACTIONS(241), 1,
      sym_operator,
    STATE(47), 1,
      aux_sym_match_statement_repeat1,
  [536] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(237), 1,
      sym_operator,
    ACTIONS(244), 1,
      anon_sym_LBRACE,
    STATE(46), 1,
      aux_sym_match_statement_repeat1,
  [549] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(233), 1,
      anon_sym_LBRACE,
    STATE(39), 1,
      sym_brace_group,
  [559] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(239), 1,
      anon_sym_LBRACE,
    ACTIONS(246), 1,
      sym_operator,
  [569] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    STATE(53), 1,
      sym_paren_group,
  [579] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(233), 1,
      anon_sym_LBRACE,
    STATE(42), 1,
      sym_brace_group,
  [589] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(233), 1,
      anon_sym_LBRACE,
    STATE(43), 1,
      sym_brace_group,
  [599] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(233), 1,
      anon_sym_LBRACE,
    STATE(40), 1,
      sym_brace_group,
  [609] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(248), 1,
      ts_builtin_sym_end,
  [616] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(250), 1,
      sym_number,
  [623] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(252), 1,
      sym_identifier,
};

static const uint32_t ts_small_parse_table_map[] = {
  [SMALL_STATE(22)] = 0,
  [SMALL_STATE(23)] = 36,
  [SMALL_STATE(24)] = 72,
  [SMALL_STATE(25)] = 105,
  [SMALL_STATE(26)] = 127,
  [SMALL_STATE(27)] = 152,
  [SMALL_STATE(28)] = 177,
  [SMALL_STATE(29)] = 202,
  [SMALL_STATE(30)] = 227,
  [SMALL_STATE(31)] = 252,
  [SMALL_STATE(32)] = 276,
  [SMALL_STATE(33)] = 300,
  [SMALL_STATE(34)] = 324,
  [SMALL_STATE(35)] = 348,
  [SMALL_STATE(36)] = 372,
  [SMALL_STATE(37)] = 390,
  [SMALL_STATE(38)] = 403,
  [SMALL_STATE(39)] = 416,
  [SMALL_STATE(40)] = 429,
  [SMALL_STATE(41)] = 442,
  [SMALL_STATE(42)] = 455,
  [SMALL_STATE(43)] = 468,
  [SMALL_STATE(44)] = 481,
  [SMALL_STATE(45)] = 494,
  [SMALL_STATE(46)] = 510,
  [SMALL_STATE(47)] = 523,
  [SMALL_STATE(48)] = 536,
  [SMALL_STATE(49)] = 549,
  [SMALL_STATE(50)] = 559,
  [SMALL_STATE(51)] = 569,
  [SMALL_STATE(52)] = 579,
  [SMALL_STATE(53)] = 589,
  [SMALL_STATE(54)] = 599,
  [SMALL_STATE(55)] = 609,
  [SMALL_STATE(56)] = 616,
  [SMALL_STATE(57)] = 623,
};

static const TSParseActionEntry ts_parse_actions[] = {
  [0] = {.entry = {.count = 0, .reusable = false}},
  [1] = {.entry = {.count = 1, .reusable = false}}, RECOVER(),
  [3] = {.entry = {.count = 1, .reusable = true}}, SHIFT_EXTRA(),
  [5] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_source_file, 0, 0, 0),
  [7] = {.entry = {.count = 1, .reusable = false}}, SHIFT(7),
  [9] = {.entry = {.count = 1, .reusable = true}}, SHIFT(3),
  [11] = {.entry = {.count = 1, .reusable = true}}, SHIFT(4),
  [13] = {.entry = {.count = 1, .reusable = true}}, SHIFT(5),
  [15] = {.entry = {.count = 1, .reusable = false}}, SHIFT(22),
  [17] = {.entry = {.count = 1, .reusable = true}}, SHIFT(12),
  [19] = {.entry = {.count = 1, .reusable = false}}, SHIFT(12),
  [21] = {.entry = {.count = 1, .reusable = true}}, SHIFT(7),
  [23] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0),
  [25] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(2),
  [28] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(3),
  [31] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(4),
  [34] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(5),
  [37] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(22),
  [40] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(12),
  [43] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(12),
  [46] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(2),
  [49] = {.entry = {.count = 1, .reusable = false}}, SHIFT(6),
  [51] = {.entry = {.count = 1, .reusable = true}}, SHIFT(13),
  [53] = {.entry = {.count = 1, .reusable = true}}, SHIFT(6),
  [55] = {.entry = {.count = 1, .reusable = false}}, SHIFT(8),
  [57] = {.entry = {.count = 1, .reusable = true}}, SHIFT(14),
  [59] = {.entry = {.count = 1, .reusable = true}}, SHIFT(8),
  [61] = {.entry = {.count = 1, .reusable = false}}, SHIFT(10),
  [63] = {.entry = {.count = 1, .reusable = true}}, SHIFT(15),
  [65] = {.entry = {.count = 1, .reusable = true}}, SHIFT(10),
  [67] = {.entry = {.count = 1, .reusable = false}}, SHIFT(2),
  [69] = {.entry = {.count = 1, .reusable = true}}, SHIFT(19),
  [71] = {.entry = {.count = 1, .reusable = true}}, SHIFT(2),
  [73] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_source_file, 1, 0, 0),
  [75] = {.entry = {.count = 1, .reusable = true}}, SHIFT(16),
  [77] = {.entry = {.count = 1, .reusable = false}}, SHIFT(11),
  [79] = {.entry = {.count = 1, .reusable = true}}, SHIFT(41),
  [81] = {.entry = {.count = 1, .reusable = true}}, SHIFT(11),
  [83] = {.entry = {.count = 1, .reusable = true}}, SHIFT(21),
  [85] = {.entry = {.count = 1, .reusable = true}}, SHIFT(44),
  [87] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_delimiter, 1, 0, 0),
  [89] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_delimiter, 1, 0, 0),
  [91] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_paren_group, 2, 0, 0),
  [93] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_paren_group, 2, 0, 0),
  [95] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_list_group, 2, 0, 0),
  [97] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_list_group, 2, 0, 0),
  [99] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_brace_group, 2, 0, 0),
  [101] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_brace_group, 2, 0, 0),
  [103] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_list_group, 3, 0, 0),
  [105] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_list_group, 3, 0, 0),
  [107] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_match_statement, 4, 0, 0),
  [109] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_match_statement, 4, 0, 0),
  [111] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_match_statement, 6, 0, 0),
  [113] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_match_statement, 6, 0, 0),
  [115] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_paren_group, 3, 0, 0),
  [117] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_paren_group, 3, 0, 0),
  [119] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_match_statement, 5, 0, 0),
  [121] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_match_statement, 5, 0, 0),
  [123] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_brace_group, 3, 0, 0),
  [125] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_brace_group, 3, 0, 0),
  [127] = {.entry = {.count = 1, .reusable = false}}, SHIFT(31),
  [129] = {.entry = {.count = 1, .reusable = true}}, SHIFT(31),
  [131] = {.entry = {.count = 1, .reusable = false}}, SHIFT(24),
  [133] = {.entry = {.count = 1, .reusable = false}}, SHIFT(33),
  [135] = {.entry = {.count = 1, .reusable = true}}, SHIFT(33),
  [137] = {.entry = {.count = 1, .reusable = false}}, SHIFT(25),
  [139] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat1, 2, 0, 0),
  [141] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat1, 2, 0, 0),
  [143] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat1, 2, 0, 0), SHIFT_REPEAT(25),
  [146] = {.entry = {.count = 1, .reusable = false}}, SHIFT(51),
  [148] = {.entry = {.count = 1, .reusable = true}}, SHIFT(20),
  [150] = {.entry = {.count = 1, .reusable = true}}, SHIFT(37),
  [152] = {.entry = {.count = 1, .reusable = false}}, SHIFT(36),
  [154] = {.entry = {.count = 1, .reusable = false}}, SHIFT(49),
  [156] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(51),
  [159] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0),
  [161] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(37),
  [164] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(36),
  [167] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(49),
  [170] = {.entry = {.count = 1, .reusable = true}}, SHIFT(18),
  [172] = {.entry = {.count = 1, .reusable = true}}, SHIFT(17),
  [174] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__match_operand, 1, 0, 0),
  [176] = {.entry = {.count = 1, .reusable = false}}, SHIFT(57),
  [178] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym__match_operand, 1, 0, 0),
  [180] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0), SHIFT_REPEAT(3),
  [183] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0), SHIFT_REPEAT(4),
  [186] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0),
  [188] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0), SHIFT_REPEAT(57),
  [191] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0),
  [193] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__match_operand, 2, 0, 0),
  [195] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym__match_operand, 2, 0, 0),
  [197] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__match_operand, 3, 0, 0),
  [199] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym__match_operand, 3, 0, 0),
  [201] = {.entry = {.count = 1, .reusable = false}}, SHIFT(45),
  [203] = {.entry = {.count = 1, .reusable = true}}, SHIFT(52),
  [205] = {.entry = {.count = 1, .reusable = false}}, SHIFT(52),
  [207] = {.entry = {.count = 1, .reusable = false}}, SHIFT(56),
  [209] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 1, 0, 1),
  [211] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat2, 1, 0, 1),
  [213] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 1),
  [215] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 1),
  [217] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_fallback_arm, 2, 0, 0),
  [219] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_fallback_arm, 2, 0, 0),
  [221] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_value_arm, 4, 0, 0),
  [223] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_value_arm, 4, 0, 0),
  [225] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_value_arm, 3, 0, 0),
  [227] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_value_arm, 3, 0, 0),
  [229] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_result_arm, 3, 0, 0),
  [231] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_result_arm, 3, 0, 0),
  [233] = {.entry = {.count = 1, .reusable = true}}, SHIFT(9),
  [235] = {.entry = {.count = 1, .reusable = true}}, SHIFT(26),
  [237] = {.entry = {.count = 1, .reusable = false}}, SHIFT(23),
  [239] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat1, 2, 0, 0),
  [241] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat1, 2, 0, 0), SHIFT_REPEAT(23),
  [244] = {.entry = {.count = 1, .reusable = true}}, SHIFT(30),
  [246] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat1, 2, 0, 0),
  [248] = {.entry = {.count = 1, .reusable = true}},  ACCEPT_INPUT(),
  [250] = {.entry = {.count = 1, .reusable = true}}, SHIFT(54),
  [252] = {.entry = {.count = 1, .reusable = true}}, SHIFT(38),
};

#ifdef __cplusplus
extern "C" {
#endif
#ifdef TREE_SITTER_HIDE_SYMBOLS
#define TS_PUBLIC
#elif defined(_WIN32)
#define TS_PUBLIC __declspec(dllexport)
#else
#define TS_PUBLIC __attribute__((visibility("default")))
#endif

TS_PUBLIC const TSLanguage *tree_sitter_nutria(void) {
  static const TSLanguage language = {
    .version = LANGUAGE_VERSION,
    .symbol_count = SYMBOL_COUNT,
    .alias_count = ALIAS_COUNT,
    .token_count = TOKEN_COUNT,
    .external_token_count = EXTERNAL_TOKEN_COUNT,
    .state_count = STATE_COUNT,
    .large_state_count = LARGE_STATE_COUNT,
    .production_id_count = PRODUCTION_ID_COUNT,
    .field_count = FIELD_COUNT,
    .max_alias_sequence_length = MAX_ALIAS_SEQUENCE_LENGTH,
    .parse_table = &ts_parse_table[0][0],
    .small_parse_table = ts_small_parse_table,
    .small_parse_table_map = ts_small_parse_table_map,
    .parse_actions = ts_parse_actions,
    .symbol_names = ts_symbol_names,
    .symbol_metadata = ts_symbol_metadata,
    .public_symbol_map = ts_symbol_map,
    .alias_map = ts_non_terminal_alias_map,
    .alias_sequences = &ts_alias_sequences[0][0],
    .lex_modes = ts_lex_modes,
    .lex_fn = ts_lex,
    .keyword_lex_fn = ts_lex_keywords,
    .keyword_capture_token = sym_identifier,
    .primary_state_ids = ts_primary_state_ids,
  };
  return &language;
}
#ifdef __cplusplus
}
#endif
