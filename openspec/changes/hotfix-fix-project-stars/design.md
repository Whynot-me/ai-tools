## Context

`parseNumber` 函数无法解析包含 `k`/`K`/`m`/`M` 后缀的数字字符串。

## Decisions

为 `parseNumber` 增加后缀处理。将 `strconv.Atoi` 改为使用 `strconv.ParseFloat` 结合后缀乘法，更健壮。

| 后缀 | 乘法 |
|:----|:----:|
| k / K | × 1000 |
| m / M | × 1000000 |

无后缀、有 `,` 或 `+` 时维持现有行为不变。
