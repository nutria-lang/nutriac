#include "tree_sitter/parser.h"

#if defined(__GNUC__) || defined(__clang__)
#pragma GCC diagnostic ignored "-Wmissing-field-initializers"
#endif

#define LANGUAGE_VERSION 14
#define STATE_COUNT 68
#define LARGE_STATE_COUNT 14
#define SYMBOL_COUNT 40
#define ALIAS_COUNT 0
#define TOKEN_COUNT 23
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
  anon_sym_if = 12,
  anon_sym_else = 13,
  sym_comment = 14,
  sym_string = 15,
  sym_number = 16,
  sym_keyword = 17,
  sym_boolean = 18,
  sym_null = 19,
  sym_operator = 20,
  anon_sym_COMMA = 21,
  anon_sym_COLON = 22,
  sym_source_file = 23,
  sym__piece = 24,
  sym_paren_group = 25,
  sym_list_group = 26,
  sym_brace_group = 27,
  sym_match_statement = 28,
  sym__match_operand = 29,
  sym_value_arm = 30,
  sym__type_guard = 31,
  sym_result_arm = 32,
  sym_fallback_arm = 33,
  sym_delimiter = 34,
  aux_sym_source_file_repeat1 = 35,
  aux_sym_match_statement_repeat1 = 36,
  aux_sym_match_statement_repeat2 = 37,
  aux_sym__match_operand_repeat1 = 38,
  aux_sym__match_operand_repeat2 = 39,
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
  [anon_sym_if] = "keyword",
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
  [sym__type_guard] = "_type_guard",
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
  [anon_sym_if] = sym_keyword,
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
  [sym__type_guard] = sym__type_guard,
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
  [anon_sym_if] = {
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
  [sym__type_guard] = {
    .visible = false,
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
  [9] = 9,
  [10] = 3,
  [11] = 9,
  [12] = 4,
  [13] = 8,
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
  [41] = 41,
  [42] = 42,
  [43] = 43,
  [44] = 44,
  [45] = 45,
  [46] = 46,
  [47] = 22,
  [48] = 48,
  [49] = 18,
  [50] = 50,
  [51] = 51,
  [52] = 52,
  [53] = 53,
  [54] = 54,
  [55] = 55,
  [56] = 56,
  [57] = 57,
  [58] = 58,
  [59] = 59,
  [60] = 20,
  [61] = 16,
  [62] = 62,
  [63] = 63,
  [64] = 64,
  [65] = 65,
  [66] = 66,
  [67] = 67,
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
      if (eof) ADVANCE(16);
      ADVANCE_MAP(
        '!', 74,
        '"', 29,
        '%', 74,
        '&', 76,
        '(', 17,
        ')', 18,
        '*', 74,
        '+', 74,
        ',', 78,
        '-', 74,
        '.', 24,
        '/', 72,
        ':', 79,
        ';', 23,
        '<', 73,
        '=', 74,
        '>', 75,
        '[', 19,
        ']', 20,
        '^', 74,
        'a', 63,
        'b', 62,
        'c', 52,
        'e', 53,
        'f', 57,
        'i', 46,
        'l', 42,
        'p', 51,
        'r', 42,
        '{', 21,
        '|', 77,
        '}', 22,
        '~', 71,
      );
      if (('\t' <= lookahead && lookahead <= '\r') ||
          lookahead == ' ' ||
          lookahead == 0xfeff) SKIP(0);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(32);
      if (set_contains(sym_identifier_character_set_1, 430, lookahead)) ADVANCE(70);
      END_STATE();
    case 1:
      if (lookahead == '\n') ADVANCE(28);
      END_STATE();
    case 2:
      if (lookahead == '\n') ADVANCE(28);
      if (lookahead == '\r') ADVANCE(1);
      if (lookahead == '"') ADVANCE(27);
      if (lookahead != 0) ADVANCE(6);
      END_STATE();
    case 3:
      if (lookahead == '\n') ADVANCE(28);
      if (lookahead == '\r') ADVANCE(1);
      if (lookahead == '"') ADVANCE(4);
      if (lookahead == '\t' ||
          lookahead == ' ') ADVANCE(3);
      if (lookahead != 0) ADVANCE(6);
      END_STATE();
    case 4:
      if (lookahead == '\n') ADVANCE(28);
      if (lookahead == '\r') ADVANCE(1);
      if (lookahead == '"') ADVANCE(2);
      if (lookahead != 0) ADVANCE(6);
      END_STATE();
    case 5:
      if (lookahead == '\n') ADVANCE(28);
      if (lookahead == '\r') ADVANCE(1);
      if (lookahead == '\t' ||
          lookahead == ' ') ADVANCE(5);
      END_STATE();
    case 6:
      if (lookahead == '\n') ADVANCE(28);
      if (lookahead == '\r') ADVANCE(1);
      if (lookahead != 0) ADVANCE(6);
      END_STATE();
    case 7:
      ADVANCE_MAP(
        '!', 74,
        '"', 29,
        '%', 74,
        '&', 76,
        '(', 17,
        '*', 74,
        '+', 74,
        '-', 74,
        '.', 10,
        '/', 72,
        ':', 11,
        ';', 23,
        '<', 73,
        '=', 74,
        '>', 75,
        '[', 19,
        '^', 74,
        '{', 21,
        '|', 77,
        '}', 22,
        '~', 71,
      );
      if (('\t' <= lookahead && lookahead <= '\r') ||
          lookahead == ' ' ||
          lookahead == 0xfeff) SKIP(7);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(32);
      if (set_contains(sym_identifier_character_set_1, 430, lookahead)) ADVANCE(70);
      END_STATE();
    case 8:
      if (lookahead == '*') ADVANCE(8);
      if (lookahead == '/') ADVANCE(25);
      if (lookahead != 0) ADVANCE(9);
      END_STATE();
    case 9:
      if (lookahead == '*') ADVANCE(8);
      if (lookahead != 0) ADVANCE(9);
      END_STATE();
    case 10:
      if (lookahead == '.') ADVANCE(71);
      END_STATE();
    case 11:
      if (lookahead == '=') ADVANCE(71);
      END_STATE();
    case 12:
      if (lookahead == '+' ||
          lookahead == '-') ADVANCE(14);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(34);
      END_STATE();
    case 13:
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(33);
      END_STATE();
    case 14:
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(34);
      END_STATE();
    case 15:
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(31);
      END_STATE();
    case 16:
      ACCEPT_TOKEN(ts_builtin_sym_end);
      END_STATE();
    case 17:
      ACCEPT_TOKEN(anon_sym_LPAREN);
      END_STATE();
    case 18:
      ACCEPT_TOKEN(anon_sym_RPAREN);
      END_STATE();
    case 19:
      ACCEPT_TOKEN(anon_sym_LBRACK);
      END_STATE();
    case 20:
      ACCEPT_TOKEN(anon_sym_RBRACK);
      END_STATE();
    case 21:
      ACCEPT_TOKEN(anon_sym_LBRACE);
      END_STATE();
    case 22:
      ACCEPT_TOKEN(anon_sym_RBRACE);
      END_STATE();
    case 23:
      ACCEPT_TOKEN(anon_sym_SEMI);
      END_STATE();
    case 24:
      ACCEPT_TOKEN(anon_sym_DOT);
      if (lookahead == '.') ADVANCE(71);
      END_STATE();
    case 25:
      ACCEPT_TOKEN(sym_comment);
      END_STATE();
    case 26:
      ACCEPT_TOKEN(sym_comment);
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(26);
      END_STATE();
    case 27:
      ACCEPT_TOKEN(sym_string);
      END_STATE();
    case 28:
      ACCEPT_TOKEN(sym_string);
      if (lookahead == '\n') ADVANCE(28);
      if (lookahead == '\r') ADVANCE(1);
      if (lookahead == '"') ADVANCE(4);
      if (lookahead == '\t' ||
          lookahead == ' ') ADVANCE(3);
      if (lookahead != 0) ADVANCE(6);
      END_STATE();
    case 29:
      ACCEPT_TOKEN(sym_string);
      if (lookahead == '"') ADVANCE(30);
      if (lookahead == '\\') ADVANCE(15);
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(31);
      END_STATE();
    case 30:
      ACCEPT_TOKEN(sym_string);
      if (lookahead == '"') ADVANCE(5);
      END_STATE();
    case 31:
      ACCEPT_TOKEN(sym_string);
      if (lookahead == '"') ADVANCE(27);
      if (lookahead == '\\') ADVANCE(15);
      if (lookahead != 0 &&
          lookahead != '\n' &&
          lookahead != '\r') ADVANCE(31);
      END_STATE();
    case 32:
      ACCEPT_TOKEN(sym_number);
      if (lookahead == '.') ADVANCE(13);
      if (lookahead == 'E' ||
          lookahead == 'e') ADVANCE(12);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(32);
      END_STATE();
    case 33:
      ACCEPT_TOKEN(sym_number);
      if (lookahead == 'E' ||
          lookahead == 'e') ADVANCE(12);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(33);
      END_STATE();
    case 34:
      ACCEPT_TOKEN(sym_number);
      if (('0' <= lookahead && lookahead <= '9')) ADVANCE(34);
      END_STATE();
    case 35:
      ACCEPT_TOKEN(sym_keyword);
      if (lookahead == 'i') ADVANCE(47);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 36:
      ACCEPT_TOKEN(sym_keyword);
      if (lookahead == 's') ADVANCE(45);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 37:
      ACCEPT_TOKEN(sym_keyword);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 38:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'a') ADVANCE(50);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 39:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'a') ADVANCE(65);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 40:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'b') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 41:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 42:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(67);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 43:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(35);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 44:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(38);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 45:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'e') ADVANCE(61);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 46:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'f') ADVANCE(37);
      if (lookahead == 'm') ADVANCE(59);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 47:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'f') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 48:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'g') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 49:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'i') ADVANCE(55);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 50:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'k') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 51:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'k') ADVANCE(48);
      if (lookahead == 'u') ADVANCE(40);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 52:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'l') ADVANCE(39);
      if (lookahead == 'o') ADVANCE(56);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 53:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'l') ADVANCE(66);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 54:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'n') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 55:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'n') ADVANCE(69);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 56:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'n') ADVANCE(68);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 57:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'o') ADVANCE(60);
      if (lookahead == 'u') ADVANCE(54);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 58:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'o') ADVANCE(61);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 59:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'p') ADVANCE(58);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 60:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'r') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 61:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'r') ADVANCE(67);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 62:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'r') ADVANCE(44);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 63:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(36);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 64:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 65:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(64);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 66:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 's') ADVANCE(43);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 67:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 't') ADVANCE(37);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 68:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 't') ADVANCE(49);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 69:
      ACCEPT_TOKEN(sym_identifier);
      if (lookahead == 'u') ADVANCE(41);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 70:
      ACCEPT_TOKEN(sym_identifier);
      if (set_contains(sym_identifier_character_set_2, 452, lookahead)) ADVANCE(70);
      END_STATE();
    case 71:
      ACCEPT_TOKEN(sym_operator);
      END_STATE();
    case 72:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '*') ADVANCE(9);
      if (lookahead == '/') ADVANCE(26);
      if (lookahead == '=') ADVANCE(71);
      END_STATE();
    case 73:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '<') ADVANCE(74);
      if (lookahead == '=') ADVANCE(71);
      END_STATE();
    case 74:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '=') ADVANCE(71);
      END_STATE();
    case 75:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '=') ADVANCE(71);
      if (lookahead == '>') ADVANCE(74);
      END_STATE();
    case 76:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '&' ||
          lookahead == '=') ADVANCE(71);
      END_STATE();
    case 77:
      ACCEPT_TOKEN(sym_operator);
      if (lookahead == '=' ||
          lookahead == '|') ADVANCE(71);
      END_STATE();
    case 78:
      ACCEPT_TOKEN(anon_sym_COMMA);
      END_STATE();
    case 79:
      ACCEPT_TOKEN(anon_sym_COLON);
      if (lookahead == '=') ADVANCE(71);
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
      if (lookahead == 'i') ADVANCE(4);
      if (lookahead == 'm') ADVANCE(5);
      if (lookahead == 'n') ADVANCE(6);
      if (lookahead == 't') ADVANCE(7);
      if (('\t' <= lookahead && lookahead <= '\r') ||
          lookahead == ' ' ||
          lookahead == 0xfeff) SKIP(0);
      END_STATE();
    case 1:
      if (lookahead == 'a') ADVANCE(8);
      END_STATE();
    case 2:
      if (lookahead == 'l') ADVANCE(9);
      END_STATE();
    case 3:
      if (lookahead == 'a') ADVANCE(10);
      END_STATE();
    case 4:
      if (lookahead == 'f') ADVANCE(11);
      END_STATE();
    case 5:
      if (lookahead == 'a') ADVANCE(12);
      END_STATE();
    case 6:
      if (lookahead == 'u') ADVANCE(13);
      END_STATE();
    case 7:
      if (lookahead == 'r') ADVANCE(14);
      END_STATE();
    case 8:
      if (lookahead == 's') ADVANCE(15);
      END_STATE();
    case 9:
      if (lookahead == 's') ADVANCE(16);
      END_STATE();
    case 10:
      if (lookahead == 'l') ADVANCE(17);
      END_STATE();
    case 11:
      ACCEPT_TOKEN(anon_sym_if);
      END_STATE();
    case 12:
      if (lookahead == 't') ADVANCE(18);
      END_STATE();
    case 13:
      if (lookahead == 'l') ADVANCE(19);
      END_STATE();
    case 14:
      if (lookahead == 'u') ADVANCE(20);
      END_STATE();
    case 15:
      if (lookahead == 'e') ADVANCE(21);
      END_STATE();
    case 16:
      if (lookahead == 'e') ADVANCE(22);
      END_STATE();
    case 17:
      if (lookahead == 's') ADVANCE(23);
      END_STATE();
    case 18:
      if (lookahead == 'c') ADVANCE(24);
      END_STATE();
    case 19:
      if (lookahead == 'l') ADVANCE(25);
      END_STATE();
    case 20:
      if (lookahead == 'e') ADVANCE(26);
      END_STATE();
    case 21:
      ACCEPT_TOKEN(anon_sym_case);
      END_STATE();
    case 22:
      ACCEPT_TOKEN(anon_sym_else);
      END_STATE();
    case 23:
      if (lookahead == 'e') ADVANCE(26);
      END_STATE();
    case 24:
      if (lookahead == 'h') ADVANCE(27);
      END_STATE();
    case 25:
      ACCEPT_TOKEN(sym_null);
      END_STATE();
    case 26:
      ACCEPT_TOKEN(sym_boolean);
      END_STATE();
    case 27:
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
  [22] = {.lex_state = 0},
  [23] = {.lex_state = 0},
  [24] = {.lex_state = 7},
  [25] = {.lex_state = 7},
  [26] = {.lex_state = 7},
  [27] = {.lex_state = 7},
  [28] = {.lex_state = 7},
  [29] = {.lex_state = 7},
  [30] = {.lex_state = 7},
  [31] = {.lex_state = 7},
  [32] = {.lex_state = 7},
  [33] = {.lex_state = 7},
  [34] = {.lex_state = 0},
  [35] = {.lex_state = 0},
  [36] = {.lex_state = 0},
  [37] = {.lex_state = 0},
  [38] = {.lex_state = 0},
  [39] = {.lex_state = 7},
  [40] = {.lex_state = 7},
  [41] = {.lex_state = 7},
  [42] = {.lex_state = 7},
  [43] = {.lex_state = 7},
  [44] = {.lex_state = 7},
  [45] = {.lex_state = 7},
  [46] = {.lex_state = 7},
  [47] = {.lex_state = 7},
  [48] = {.lex_state = 0},
  [49] = {.lex_state = 7},
  [50] = {.lex_state = 7},
  [51] = {.lex_state = 0},
  [52] = {.lex_state = 0},
  [53] = {.lex_state = 0},
  [54] = {.lex_state = 0},
  [55] = {.lex_state = 0},
  [56] = {.lex_state = 0},
  [57] = {.lex_state = 0},
  [58] = {.lex_state = 0},
  [59] = {.lex_state = 0},
  [60] = {.lex_state = 7},
  [61] = {.lex_state = 7},
  [62] = {.lex_state = 0},
  [63] = {.lex_state = 0},
  [64] = {.lex_state = 0},
  [65] = {.lex_state = 0},
  [66] = {.lex_state = 0},
  [67] = {.lex_state = 7},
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
    [anon_sym_if] = ACTIONS(1),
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
    [sym_source_file] = STATE(66),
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
    [sym__piece] = STATE(4),
    [sym_paren_group] = STATE(4),
    [sym_list_group] = STATE(4),
    [sym_brace_group] = STATE(4),
    [sym_match_statement] = STATE(4),
    [sym_delimiter] = STATE(4),
    [aux_sym_source_file_repeat1] = STATE(4),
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
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_RPAREN] = ACTIONS(57),
    [anon_sym_LBRACK] = ACTIONS(11),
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
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_RBRACK] = ACTIONS(61),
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
  [6] = {
    [sym__piece] = STATE(5),
    [sym_paren_group] = STATE(5),
    [sym_list_group] = STATE(5),
    [sym_brace_group] = STATE(5),
    [sym_match_statement] = STATE(5),
    [sym_delimiter] = STATE(5),
    [aux_sym_source_file_repeat1] = STATE(5),
    [sym_identifier] = ACTIONS(63),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_RBRACK] = ACTIONS(65),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(67),
    [sym_number] = ACTIONS(67),
    [sym_keyword] = ACTIONS(63),
    [sym_boolean] = ACTIONS(63),
    [sym_null] = ACTIONS(63),
    [sym_operator] = ACTIONS(63),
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
    [ts_builtin_sym_end] = ACTIONS(69),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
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
  [8] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(71),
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
  [9] = {
    [sym__piece] = STATE(8),
    [sym_paren_group] = STATE(8),
    [sym_list_group] = STATE(8),
    [sym_brace_group] = STATE(8),
    [sym_match_statement] = STATE(8),
    [sym_delimiter] = STATE(8),
    [aux_sym_source_file_repeat1] = STATE(8),
    [sym_identifier] = ACTIONS(73),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(75),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(77),
    [sym_number] = ACTIONS(77),
    [sym_keyword] = ACTIONS(73),
    [sym_boolean] = ACTIONS(73),
    [sym_null] = ACTIONS(73),
    [sym_operator] = ACTIONS(73),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [10] = {
    [sym__piece] = STATE(12),
    [sym_paren_group] = STATE(12),
    [sym_list_group] = STATE(12),
    [sym_brace_group] = STATE(12),
    [sym_match_statement] = STATE(12),
    [sym_delimiter] = STATE(12),
    [aux_sym_source_file_repeat1] = STATE(12),
    [sym_identifier] = ACTIONS(79),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_RPAREN] = ACTIONS(81),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(83),
    [sym_number] = ACTIONS(83),
    [sym_keyword] = ACTIONS(79),
    [sym_boolean] = ACTIONS(79),
    [sym_null] = ACTIONS(79),
    [sym_operator] = ACTIONS(79),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [11] = {
    [sym__piece] = STATE(13),
    [sym_paren_group] = STATE(13),
    [sym_list_group] = STATE(13),
    [sym_brace_group] = STATE(13),
    [sym_match_statement] = STATE(13),
    [sym_delimiter] = STATE(13),
    [aux_sym_source_file_repeat1] = STATE(13),
    [sym_identifier] = ACTIONS(85),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(87),
    [anon_sym_match] = ACTIONS(15),
    [anon_sym_SEMI] = ACTIONS(17),
    [anon_sym_DOT] = ACTIONS(19),
    [sym_comment] = ACTIONS(3),
    [sym_string] = ACTIONS(89),
    [sym_number] = ACTIONS(89),
    [sym_keyword] = ACTIONS(85),
    [sym_boolean] = ACTIONS(85),
    [sym_null] = ACTIONS(85),
    [sym_operator] = ACTIONS(85),
    [anon_sym_COMMA] = ACTIONS(17),
    [anon_sym_COLON] = ACTIONS(19),
  },
  [12] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_RPAREN] = ACTIONS(91),
    [anon_sym_LBRACK] = ACTIONS(11),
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
  [13] = {
    [sym__piece] = STATE(2),
    [sym_paren_group] = STATE(2),
    [sym_list_group] = STATE(2),
    [sym_brace_group] = STATE(2),
    [sym_match_statement] = STATE(2),
    [sym_delimiter] = STATE(2),
    [aux_sym_source_file_repeat1] = STATE(2),
    [sym_identifier] = ACTIONS(55),
    [anon_sym_LPAREN] = ACTIONS(9),
    [anon_sym_LBRACK] = ACTIONS(11),
    [anon_sym_LBRACE] = ACTIONS(13),
    [anon_sym_RBRACE] = ACTIONS(93),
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
};

static const uint16_t ts_small_parse_table[] = {
  [0] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(97), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(95), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [27] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(101), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(99), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [54] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(105), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(103), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [81] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(109), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(107), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [108] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(113), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(111), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [135] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(117), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(115), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [162] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(121), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(119), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [189] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(125), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(123), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [216] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(129), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(127), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [243] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(133), 8,
      anon_sym_match,
      anon_sym_DOT,
      sym_keyword,
      sym_boolean,
      sym_null,
      sym_identifier,
      sym_operator,
      anon_sym_COLON,
    ACTIONS(131), 11,
      ts_builtin_sym_end,
      anon_sym_LPAREN,
      anon_sym_RPAREN,
      anon_sym_LBRACK,
      anon_sym_RBRACK,
      anon_sym_LBRACE,
      anon_sym_RBRACE,
      anon_sym_SEMI,
      sym_string,
      sym_number,
      anon_sym_COMMA,
  [270] = 10,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(139), 1,
      sym_operator,
    STATE(27), 1,
      aux_sym__match_operand_repeat1,
    STATE(63), 1,
      sym__match_operand,
    ACTIONS(137), 2,
      sym_string,
      sym_number,
    ACTIONS(135), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(38), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [306] = 10,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(139), 1,
      sym_operator,
    STATE(27), 1,
      aux_sym__match_operand_repeat1,
    STATE(55), 1,
      sym__match_operand,
    ACTIONS(137), 2,
      sym_string,
      sym_number,
    ACTIONS(135), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(38), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [342] = 10,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(139), 1,
      sym_operator,
    STATE(27), 1,
      aux_sym__match_operand_repeat1,
    STATE(52), 1,
      sym__match_operand,
    ACTIONS(137), 2,
      sym_string,
      sym_number,
    ACTIONS(135), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(38), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [378] = 9,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(13), 1,
      anon_sym_LBRACE,
    ACTIONS(145), 1,
      sym_operator,
    STATE(28), 1,
      aux_sym__match_operand_repeat1,
    ACTIONS(143), 2,
      sym_string,
      sym_number,
    ACTIONS(141), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    STATE(36), 3,
      sym_paren_group,
      sym_list_group,
      sym_brace_group,
  [411] = 5,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(151), 1,
      sym_operator,
    STATE(28), 1,
      aux_sym__match_operand_repeat1,
    ACTIONS(147), 3,
      sym_boolean,
      sym_null,
      sym_identifier,
    ACTIONS(149), 5,
      anon_sym_LPAREN,
      anon_sym_LBRACK,
      anon_sym_LBRACE,
      sym_string,
      sym_number,
  [433] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(154), 1,
      sym_identifier,
    ACTIONS(156), 1,
      anon_sym_RBRACE,
    ACTIONS(158), 1,
      anon_sym_SEMI,
    ACTIONS(160), 1,
      anon_sym_case,
    ACTIONS(162), 1,
      anon_sym_else,
    STATE(30), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [458] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(154), 1,
      sym_identifier,
    ACTIONS(158), 1,
      anon_sym_SEMI,
    ACTIONS(160), 1,
      anon_sym_case,
    ACTIONS(162), 1,
      anon_sym_else,
    ACTIONS(164), 1,
      anon_sym_RBRACE,
    STATE(32), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [483] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(154), 1,
      sym_identifier,
    ACTIONS(158), 1,
      anon_sym_SEMI,
    ACTIONS(160), 1,
      anon_sym_case,
    ACTIONS(162), 1,
      anon_sym_else,
    ACTIONS(166), 1,
      anon_sym_RBRACE,
    STATE(32), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [508] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(168), 1,
      sym_identifier,
    ACTIONS(171), 1,
      anon_sym_RBRACE,
    ACTIONS(173), 1,
      anon_sym_SEMI,
    ACTIONS(176), 1,
      anon_sym_case,
    ACTIONS(179), 1,
      anon_sym_else,
    STATE(32), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [533] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(154), 1,
      sym_identifier,
    ACTIONS(158), 1,
      anon_sym_SEMI,
    ACTIONS(160), 1,
      anon_sym_case,
    ACTIONS(162), 1,
      anon_sym_else,
    ACTIONS(164), 1,
      anon_sym_RBRACE,
    STATE(31), 4,
      sym_value_arm,
      sym_result_arm,
      sym_fallback_arm,
      aux_sym_match_statement_repeat2,
  [558] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(182), 1,
      anon_sym_LBRACE,
    ACTIONS(184), 1,
      anon_sym_DOT,
    ACTIONS(186), 1,
      sym_operator,
    STATE(35), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [582] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(188), 1,
      anon_sym_LPAREN,
    ACTIONS(191), 1,
      anon_sym_LBRACK,
    ACTIONS(194), 1,
      anon_sym_LBRACE,
    ACTIONS(196), 1,
      anon_sym_DOT,
    ACTIONS(199), 1,
      sym_operator,
    STATE(35), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [606] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(182), 1,
      anon_sym_LBRACE,
    ACTIONS(184), 1,
      anon_sym_DOT,
    ACTIONS(186), 1,
      sym_operator,
    STATE(37), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [630] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(184), 1,
      anon_sym_DOT,
    ACTIONS(201), 1,
      anon_sym_LBRACE,
    ACTIONS(203), 1,
      sym_operator,
    STATE(35), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [654] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    ACTIONS(11), 1,
      anon_sym_LBRACK,
    ACTIONS(184), 1,
      anon_sym_DOT,
    ACTIONS(205), 1,
      anon_sym_LBRACE,
    ACTIONS(207), 1,
      sym_operator,
    STATE(34), 3,
      sym_paren_group,
      sym_list_group,
      aux_sym__match_operand_repeat2,
  [678] = 5,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(209), 1,
      sym_identifier,
    ACTIONS(215), 1,
      sym_operator,
    ACTIONS(211), 2,
      sym_string,
      sym_number,
    ACTIONS(213), 2,
      sym_boolean,
      sym_null,
  [696] = 7,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(217), 1,
      anon_sym_LPAREN,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    ACTIONS(221), 1,
      anon_sym_if,
    STATE(45), 1,
      sym_brace_group,
    STATE(50), 1,
      sym_paren_group,
    STATE(56), 1,
      sym__type_guard,
  [718] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(225), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(223), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [731] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(229), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(227), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [744] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(233), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(231), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [757] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(237), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(235), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [770] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(241), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(239), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [783] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(245), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(243), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [796] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(127), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(129), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [809] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(249), 2,
      anon_sym_DOT,
      sym_operator,
    ACTIONS(247), 3,
      anon_sym_LPAREN,
      anon_sym_LBRACK,
      anon_sym_LBRACE,
  [822] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(111), 2,
      anon_sym_RBRACE,
      anon_sym_SEMI,
    ACTIONS(113), 3,
      anon_sym_case,
      anon_sym_else,
      sym_identifier,
  [835] = 5,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    ACTIONS(221), 1,
      anon_sym_if,
    STATE(41), 1,
      sym_brace_group,
    STATE(62), 1,
      sym__type_guard,
  [851] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(251), 1,
      anon_sym_LBRACE,
    ACTIONS(253), 1,
      sym_operator,
    STATE(54), 1,
      aux_sym_match_statement_repeat1,
  [864] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(253), 1,
      sym_operator,
    ACTIONS(255), 1,
      anon_sym_LBRACE,
    STATE(51), 1,
      aux_sym_match_statement_repeat1,
  [877] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(253), 1,
      sym_operator,
    ACTIONS(257), 1,
      anon_sym_LBRACE,
    STATE(54), 1,
      aux_sym_match_statement_repeat1,
  [890] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(259), 1,
      anon_sym_LBRACE,
    ACTIONS(261), 1,
      sym_operator,
    STATE(54), 1,
      aux_sym_match_statement_repeat1,
  [903] = 4,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(253), 1,
      sym_operator,
    ACTIONS(264), 1,
      anon_sym_LBRACE,
    STATE(53), 1,
      aux_sym_match_statement_repeat1,
  [916] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    STATE(41), 1,
      sym_brace_group,
  [926] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    STATE(43), 1,
      sym_brace_group,
  [936] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    STATE(44), 1,
      sym_brace_group,
  [946] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(9), 1,
      anon_sym_LPAREN,
    STATE(58), 1,
      sym_paren_group,
  [956] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(119), 2,
      anon_sym_LBRACE,
      anon_sym_if,
  [964] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(103), 2,
      anon_sym_LBRACE,
      anon_sym_if,
  [972] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    STATE(46), 1,
      sym_brace_group,
  [982] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(259), 1,
      anon_sym_LBRACE,
    ACTIONS(266), 1,
      sym_operator,
  [992] = 3,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(219), 1,
      anon_sym_LBRACE,
    STATE(45), 1,
      sym_brace_group,
  [1002] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(268), 1,
      sym_number,
  [1009] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(270), 1,
      ts_builtin_sym_end,
  [1016] = 2,
    ACTIONS(3), 1,
      sym_comment,
    ACTIONS(272), 1,
      sym_identifier,
};

static const uint32_t ts_small_parse_table_map[] = {
  [SMALL_STATE(14)] = 0,
  [SMALL_STATE(15)] = 27,
  [SMALL_STATE(16)] = 54,
  [SMALL_STATE(17)] = 81,
  [SMALL_STATE(18)] = 108,
  [SMALL_STATE(19)] = 135,
  [SMALL_STATE(20)] = 162,
  [SMALL_STATE(21)] = 189,
  [SMALL_STATE(22)] = 216,
  [SMALL_STATE(23)] = 243,
  [SMALL_STATE(24)] = 270,
  [SMALL_STATE(25)] = 306,
  [SMALL_STATE(26)] = 342,
  [SMALL_STATE(27)] = 378,
  [SMALL_STATE(28)] = 411,
  [SMALL_STATE(29)] = 433,
  [SMALL_STATE(30)] = 458,
  [SMALL_STATE(31)] = 483,
  [SMALL_STATE(32)] = 508,
  [SMALL_STATE(33)] = 533,
  [SMALL_STATE(34)] = 558,
  [SMALL_STATE(35)] = 582,
  [SMALL_STATE(36)] = 606,
  [SMALL_STATE(37)] = 630,
  [SMALL_STATE(38)] = 654,
  [SMALL_STATE(39)] = 678,
  [SMALL_STATE(40)] = 696,
  [SMALL_STATE(41)] = 718,
  [SMALL_STATE(42)] = 731,
  [SMALL_STATE(43)] = 744,
  [SMALL_STATE(44)] = 757,
  [SMALL_STATE(45)] = 770,
  [SMALL_STATE(46)] = 783,
  [SMALL_STATE(47)] = 796,
  [SMALL_STATE(48)] = 809,
  [SMALL_STATE(49)] = 822,
  [SMALL_STATE(50)] = 835,
  [SMALL_STATE(51)] = 851,
  [SMALL_STATE(52)] = 864,
  [SMALL_STATE(53)] = 877,
  [SMALL_STATE(54)] = 890,
  [SMALL_STATE(55)] = 903,
  [SMALL_STATE(56)] = 916,
  [SMALL_STATE(57)] = 926,
  [SMALL_STATE(58)] = 936,
  [SMALL_STATE(59)] = 946,
  [SMALL_STATE(60)] = 956,
  [SMALL_STATE(61)] = 964,
  [SMALL_STATE(62)] = 972,
  [SMALL_STATE(63)] = 982,
  [SMALL_STATE(64)] = 992,
  [SMALL_STATE(65)] = 1002,
  [SMALL_STATE(66)] = 1009,
  [SMALL_STATE(67)] = 1016,
};

static const TSParseActionEntry ts_parse_actions[] = {
  [0] = {.entry = {.count = 0, .reusable = false}},
  [1] = {.entry = {.count = 1, .reusable = false}}, RECOVER(),
  [3] = {.entry = {.count = 1, .reusable = true}}, SHIFT_EXTRA(),
  [5] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_source_file, 0, 0, 0),
  [7] = {.entry = {.count = 1, .reusable = false}}, SHIFT(7),
  [9] = {.entry = {.count = 1, .reusable = true}}, SHIFT(3),
  [11] = {.entry = {.count = 1, .reusable = true}}, SHIFT(6),
  [13] = {.entry = {.count = 1, .reusable = true}}, SHIFT(9),
  [15] = {.entry = {.count = 1, .reusable = false}}, SHIFT(26),
  [17] = {.entry = {.count = 1, .reusable = true}}, SHIFT(15),
  [19] = {.entry = {.count = 1, .reusable = false}}, SHIFT(15),
  [21] = {.entry = {.count = 1, .reusable = true}}, SHIFT(7),
  [23] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0),
  [25] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(2),
  [28] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(3),
  [31] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(6),
  [34] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(9),
  [37] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(26),
  [40] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(15),
  [43] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(15),
  [46] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_source_file_repeat1, 2, 0, 0), SHIFT_REPEAT(2),
  [49] = {.entry = {.count = 1, .reusable = false}}, SHIFT(4),
  [51] = {.entry = {.count = 1, .reusable = true}}, SHIFT(20),
  [53] = {.entry = {.count = 1, .reusable = true}}, SHIFT(4),
  [55] = {.entry = {.count = 1, .reusable = false}}, SHIFT(2),
  [57] = {.entry = {.count = 1, .reusable = true}}, SHIFT(16),
  [59] = {.entry = {.count = 1, .reusable = true}}, SHIFT(2),
  [61] = {.entry = {.count = 1, .reusable = true}}, SHIFT(17),
  [63] = {.entry = {.count = 1, .reusable = false}}, SHIFT(5),
  [65] = {.entry = {.count = 1, .reusable = true}}, SHIFT(23),
  [67] = {.entry = {.count = 1, .reusable = true}}, SHIFT(5),
  [69] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_source_file, 1, 0, 0),
  [71] = {.entry = {.count = 1, .reusable = true}}, SHIFT(18),
  [73] = {.entry = {.count = 1, .reusable = false}}, SHIFT(8),
  [75] = {.entry = {.count = 1, .reusable = true}}, SHIFT(22),
  [77] = {.entry = {.count = 1, .reusable = true}}, SHIFT(8),
  [79] = {.entry = {.count = 1, .reusable = false}}, SHIFT(12),
  [81] = {.entry = {.count = 1, .reusable = true}}, SHIFT(60),
  [83] = {.entry = {.count = 1, .reusable = true}}, SHIFT(12),
  [85] = {.entry = {.count = 1, .reusable = false}}, SHIFT(13),
  [87] = {.entry = {.count = 1, .reusable = true}}, SHIFT(47),
  [89] = {.entry = {.count = 1, .reusable = true}}, SHIFT(13),
  [91] = {.entry = {.count = 1, .reusable = true}}, SHIFT(61),
  [93] = {.entry = {.count = 1, .reusable = true}}, SHIFT(49),
  [95] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_match_statement, 6, 0, 0),
  [97] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_match_statement, 6, 0, 0),
  [99] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_delimiter, 1, 0, 0),
  [101] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_delimiter, 1, 0, 0),
  [103] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_paren_group, 3, 0, 0),
  [105] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_paren_group, 3, 0, 0),
  [107] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_list_group, 3, 0, 0),
  [109] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_list_group, 3, 0, 0),
  [111] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_brace_group, 3, 0, 0),
  [113] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_brace_group, 3, 0, 0),
  [115] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_match_statement, 4, 0, 0),
  [117] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_match_statement, 4, 0, 0),
  [119] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_paren_group, 2, 0, 0),
  [121] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_paren_group, 2, 0, 0),
  [123] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_match_statement, 5, 0, 0),
  [125] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_match_statement, 5, 0, 0),
  [127] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_brace_group, 2, 0, 0),
  [129] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_brace_group, 2, 0, 0),
  [131] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_list_group, 2, 0, 0),
  [133] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_list_group, 2, 0, 0),
  [135] = {.entry = {.count = 1, .reusable = false}}, SHIFT(38),
  [137] = {.entry = {.count = 1, .reusable = true}}, SHIFT(38),
  [139] = {.entry = {.count = 1, .reusable = false}}, SHIFT(27),
  [141] = {.entry = {.count = 1, .reusable = false}}, SHIFT(36),
  [143] = {.entry = {.count = 1, .reusable = true}}, SHIFT(36),
  [145] = {.entry = {.count = 1, .reusable = false}}, SHIFT(28),
  [147] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat1, 2, 0, 0),
  [149] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat1, 2, 0, 0),
  [151] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat1, 2, 0, 0), SHIFT_REPEAT(28),
  [154] = {.entry = {.count = 1, .reusable = false}}, SHIFT(59),
  [156] = {.entry = {.count = 1, .reusable = true}}, SHIFT(19),
  [158] = {.entry = {.count = 1, .reusable = true}}, SHIFT(42),
  [160] = {.entry = {.count = 1, .reusable = false}}, SHIFT(39),
  [162] = {.entry = {.count = 1, .reusable = false}}, SHIFT(57),
  [164] = {.entry = {.count = 1, .reusable = true}}, SHIFT(21),
  [166] = {.entry = {.count = 1, .reusable = true}}, SHIFT(14),
  [168] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(59),
  [171] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0),
  [173] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(42),
  [176] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(39),
  [179] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 2, 0, 0), SHIFT_REPEAT(57),
  [182] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__match_operand, 2, 0, 0),
  [184] = {.entry = {.count = 1, .reusable = false}}, SHIFT(67),
  [186] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym__match_operand, 2, 0, 0),
  [188] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0), SHIFT_REPEAT(3),
  [191] = {.entry = {.count = 2, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0), SHIFT_REPEAT(6),
  [194] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0),
  [196] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0), SHIFT_REPEAT(67),
  [199] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 0),
  [201] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__match_operand, 3, 0, 0),
  [203] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym__match_operand, 3, 0, 0),
  [205] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__match_operand, 1, 0, 0),
  [207] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym__match_operand, 1, 0, 0),
  [209] = {.entry = {.count = 1, .reusable = false}}, SHIFT(40),
  [211] = {.entry = {.count = 1, .reusable = true}}, SHIFT(64),
  [213] = {.entry = {.count = 1, .reusable = false}}, SHIFT(64),
  [215] = {.entry = {.count = 1, .reusable = false}}, SHIFT(65),
  [217] = {.entry = {.count = 1, .reusable = true}}, SHIFT(10),
  [219] = {.entry = {.count = 1, .reusable = true}}, SHIFT(11),
  [221] = {.entry = {.count = 1, .reusable = true}}, SHIFT(25),
  [223] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_value_arm, 4, 0, 0),
  [225] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_value_arm, 4, 0, 0),
  [227] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat2, 1, 0, 1),
  [229] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat2, 1, 0, 1),
  [231] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_fallback_arm, 2, 0, 0),
  [233] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_fallback_arm, 2, 0, 0),
  [235] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_result_arm, 3, 0, 0),
  [237] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_result_arm, 3, 0, 0),
  [239] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_value_arm, 3, 0, 0),
  [241] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_value_arm, 3, 0, 0),
  [243] = {.entry = {.count = 1, .reusable = false}}, REDUCE(sym_value_arm, 5, 0, 0),
  [245] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_value_arm, 5, 0, 0),
  [247] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 1),
  [249] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym__match_operand_repeat2, 2, 0, 1),
  [251] = {.entry = {.count = 1, .reusable = true}}, SHIFT(33),
  [253] = {.entry = {.count = 1, .reusable = false}}, SHIFT(24),
  [255] = {.entry = {.count = 1, .reusable = true}}, SHIFT(29),
  [257] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__type_guard, 3, 0, 0),
  [259] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_match_statement_repeat1, 2, 0, 0),
  [261] = {.entry = {.count = 2, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat1, 2, 0, 0), SHIFT_REPEAT(24),
  [264] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym__type_guard, 2, 0, 0),
  [266] = {.entry = {.count = 1, .reusable = false}}, REDUCE(aux_sym_match_statement_repeat1, 2, 0, 0),
  [268] = {.entry = {.count = 1, .reusable = true}}, SHIFT(56),
  [270] = {.entry = {.count = 1, .reusable = true}},  ACCEPT_INPUT(),
  [272] = {.entry = {.count = 1, .reusable = true}}, SHIFT(48),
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
