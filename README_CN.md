# sysknit

**零依赖的系统提示词冲突检测、指令层级与信任边界静态审计器（`SY001`–`SY008`）— 内置 SARIF 2.1.0 与 XML 隔离加固模板脚手架。**

[![CI](https://github.com/zhaizhoux/sysknit/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/sysknit/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/在线体验-提示词冲突检测-8b5cf6)](https://zhaizhoux.github.io/sysknit/)
[![Homebrew](https://img.shields.io/badge/Homebrew-zhaizhoux%2Ftap-FBB040)](https://github.com/zhaizhoux/homebrew-tap)

> **[打开在线交互式体验（纯前端零上传）&rarr;](https://zhaizhoux.github.io/sysknit/)** ｜ English docs: [README.md](README.md)

![sysknit terminal preview](assets/demo.svg)

## 安装

```bash
# Homebrew（macOS & Linux）
brew install zhaizhoux/tap/sysknit

# Go 1.22+
go install github.com/zhaizhoux/sysknit/cmd/sysknit@latest
```

## 快速上手

```bash
# 运行内置离线演示（冲突旧提示词 vs 加固模板对比）
sysknit demo

# 扫描提示词目录并输出 SARIF 2.1.0 接入 CI
sysknit scan ./prompts --fail-on high --format sarif > sysknit.sarif

# 生成 100/100 Grade A 加固系统提示词（rag | json-api | agent）
sysknit init --profile rag --out prompts/rag-system.prompt
```

## GitHub Action 集成

```yaml
- uses: zhaizhoux/sysknit@v0.2.0
  with:
    target: ./prompts
    fail-on: high
    format: md
```

## 开源协议

[MIT](LICENSE)
