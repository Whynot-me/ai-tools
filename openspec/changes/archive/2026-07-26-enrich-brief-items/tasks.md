## 1. Prompt 格式改造

- [x] 1.1 修改 `buildPrompt()`，在每条数据中嵌入 `URL` 字段
- [x] 1.2 在 prompt 中加入序号输出指令和链接格式要求
- [x] 1.3 验证 prompt 输出符合预期格式

## 2. 测试更新

- [x] 2.1 更新 `TestBuildPrompt_FourCategories` 断言检查新格式
- [x] 2.2 更新 `TestBuildPrompt_SummaryTruncated150Chars` 适配新格式
- [x] 2.3 运行 `go test ./...` 确保全部通过

## 3. 前端 Mock 数据同步

- [x] 3.1 更新 `useMockData.ts` 中的 mock brief 内容示例

## 4. 验证

- [x] 4.1 编译后端 `go build ./...` 通过
- [x] 4.2 后端测试 `go test ./...` 全部通过
- [x] 4.3 前端测试 `vitest run` 全部通过（29/29）
