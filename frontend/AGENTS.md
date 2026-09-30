# AGENTS.md — OpenWrt Monitor Frontend

此项目是一个Vue 3 SPA前端项目，用于展示和查询 OpenWrt 系统指标（CPU/内存/网络/磁盘IO），含 PWA。

> [!IMPORTANT]
> 目前项目还未进入正式版，仍需添加众多功能和修改不成熟的设计，所以允许大批量代码重构且不考虑接口兼容性，优先以最优性能和维护性的方式进行迭代。

> [!IMPORTANT]
> 在遇到需求时，如果用户提供的需求不够详细,且与目前最佳的性能和维护性代码实践差距过大且缺少必要关键的预期，必须立刻先反问用户，确定好方案和预期效果后，才进行开发，绝对不允许需求和预期模糊的情况下强制进行项目迭代。

> [!IMPORTANT]
> 若扫描代码或者实现需求中发现了健壮性和可维护性很差的代码,例如逻辑重复,性能差,变量名不规范且不够简洁优雅,代码风格不统一和设计模式不规范不适合需求等情况,请在实现需求和回答问题后立刻报告并体现在回复中以告知用户此类问题,并询问是否要解决

> [!IMPORTANT]
> 项目cli依赖的是`VitePlus`, 也就是`vp`命令, 此命令是替代了`npm`/`pnpm`, 所以只用`vp`命令即可进行开发和脚本的运行(`vp run xxx`)

> [!IMPORTANT]
> 除非必要而且是反模式和非常见用法, 尽量减少注释, 请倾向于项目用代码表意而不是注释, 最好顺便在编码过程移除看起来完全没必要的注释, 以减少维护负担

## 构建 & 开发

```bash
vp run dev
vp run build
vp run preview
```

## 运行检查

```bash
vp run lint
```

## 技术栈 & 代码风格

- **Vue 3** Composition API
- **TypeScript**：`tsconfig.json`
- **Tailwind CSS v4**：`@import "tailwindcss"` 语法（非 v3 的 `@tailwind` 指令）

### 部分重要依赖说明

| 包                        | 用途                                            |
| ------------------------- | ----------------------------------------------- |
| `vue-echarts` + `echarts` | MonitoringCharts 图表                           |
| `@tanstack/vue-table`     | NetworkConnectionTable 表格                     |
| `dexie`                   | 浏览器 IndexedDB，`src/utils/db.ts` 定义 schema |
| `dayjs`                   | 时间格式化                                      |
| `vite-plugin-pwa`         | PWA manifest / service worker                   |

## 后端接口数据说明

- 后端的接口格式,凡是涉及到具体数值指标的,都会带有类似`{"value": 123.34 "unit": "KB/S"}`的格式,单位的字符串值都是大写,所以要在页面中直接展示指标数据时,对`value`进行取小数点位数后,直接展示`value``unit`字段值即可,具体的接口数据类型请参考`src/model.ts`的数据类定义

<!--VITE PLUS START-->

# Using Vite+, the Unified Toolchain for the Web

This project is using Vite+, a unified toolchain built on top of Vite, Rolldown, Vitest, tsdown, Oxlint, Oxfmt, and Vite Task. Vite+ wraps runtime management, package management, and frontend tooling in a single global CLI called `vp`. Vite+ is distinct from Vite, and it invokes Vite through `vp dev` and `vp build`. Run `vp help` to print a list of commands and `vp <command> --help` for information about a specific command.

Docs are local at `node_modules/vite-plus/docs` or online at https://viteplus.dev/guide/.

## Review Checklist

- [ ] Run `vp install` after pulling remote changes and before getting started.
- [ ] Run `vp check` and `vp test` to format, lint, type check and test changes.
- [ ] Check if there are `vite.config.ts` tasks or `package.json` scripts necessary for validation, run via `vp run <script>`.
- [ ] If setup, runtime, or package-manager behavior looks wrong, run `vp env doctor` and include its output when asking for help.

<!--VITE PLUS END-->
