# sysknit

**零依赖的系统提示词冲突检测、指令层级与信任边界静态审计器（`SY001`–`SY008`）— 内置 SARIF 2.1.0 与 XML 隔离加固模板脚手架。**

> English documentation: [README.md](README.md)

## 解决什么痛点？

生产环境系统提示词经过多轮紧急修补后，极易出现自我打架与安全漏洞：第 1 行写“仅输出纯 JSON”，第 7 行又写“用 Markdown 标题分步解释”；第 2 行要求“2 句以内”，第 8 行又要求“详尽阐述”；RAG 上下文 `{{rag_docs}}` 裸拼进提示词且没有任何 XML 信任隔离边界。

`sysknit` 无需调用大模型即可毫秒级定位精确冲突行号对（如 `1<->7`、`3<->9`）、拦截软弱安全措辞与重复冗余指令，并支持 `sysknit init` 一键生成自检 100/100 的加固提示词模板。

## 快速上手

```bash
go install github.com/zhaizhoux/sysknit/cmd/sysknit@latest

# 运行内置离线演示（冲突旧提示词 vs 加固模板对比）
sysknit demo

# 扫描提示词目录并输出 SARIF 2.1.0 接入 CI
sysknit scan ./prompts --fail-on high --format sarif > sysknit.sarif

# 生成 100/100 Grade A 加固系统提示词（rag | json-api | agent）
sysknit init --profile rag --out prompts/rag-system.prompt
```

## 开源协议

[MIT](LICENSE)
