# SayRel 网站

SayRel macOS 语音输入应用的中文产品网站，使用 Next.js 静态导出。首页展示口述、翻译、随心问和热词学习等产品流程；`/log` 记录开发历程。

## 环境要求

- Node.js 20 或更高版本
- npm

## 本地运行

```bash
npm install
npm run dev
```

开发服务器默认地址：<http://localhost:3000>。

## 构建与预览

```bash
npm run build
npm run serve:out
```

Next.js 将静态文件导出到 `out/`；构建完成后，预览地址为 <http://localhost:3300>。

## 项目结构

| 路径 | 用途 |
| --- | --- |
| `app/` | 首页路由、全局布局与样式；`app/log/` 是开发日志页面。 |
| `components/` | 页面区块、产品演示和共享组件；`components/stageshow-kit/` 提供交互演示舞台。 |
| `lib/` | 共享静态内容与数据。 |
| `public/` | 网站图片、视频、品牌标识和产品界面截图。 |
| `scripts/` | 静态导出后处理脚本。 |
| `PRODUCT.md` | 产品定位、功能边界与内容事实依据。 |

`shots/` 保存本地演示与视觉检查截图；截图属于验证产物，不参与网站构建。`.next/`、`out/`、依赖目录及本机设计工具缓存由本地工具生成。

## 常用脚本

- `npm run dev`：启动 Next.js 开发服务器。
- `npm run build`：检查并构建静态网站，随后为导出页面生成目录索引。
- `npm run serve:out`：在 3300 端口预览 `out/` 中的静态站点。

## 内容与资源维护

- 所有面向访客的产品文案使用中文；共享首页文案位于 `lib/content.ts`。
- 首页演示由 `components/` 下对应的演示组件驱动；请保持演示中的产品名称、快捷键和产品行为与 SayRel 实际实现一致。
- `/log` 使用的应用截图在 `public/log/`。更新截图时应从 SayRel 当前版本重新截取，不要把旧截图描述为当前界面。
