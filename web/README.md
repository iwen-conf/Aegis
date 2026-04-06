# Aegis Web Workspace

`web/` 是 Aegis 的前端工作台，基于以下组合搭建：

- Vue 3
- Vite
- Axios
- 本地轻量组件与 SVG 图标
- Tailwind CSS

## 本地启动

先启动后端服务：

```bash
make run
```

再启动前端：

```bash
cd web
npm install
npm run dev
```

默认会通过 Vite 代理访问本地 `http://127.0.0.1:8080`。

## 可选环境变量

你也可以通过环境变量预设连接信息：

```bash
VITE_AEGIS_BASE_URL=http://127.0.0.1:8080
VITE_AEGIS_ACCESS_TOKEN=replace-with-access-token
VITE_AEGIS_SCOPE_ID=legal-north
```

兼容说明：

- 旧变量 `VITE_AEGIS_ADMIN_TOKEN` 仍可继续使用
- 如果不提供访问口令，页面仍可按本地演示模式提交合同并查看最近任务
- 如果服务端启用了 Bearer Token，页面会在填写访问口令后自动同时访问受保护的主接口与后台接口
- 如果当前账号可处理多个业务范围，请同时填写业务范围标识，前端会自动附带 `X-Aegis-Scope-ID`

## 生产构建

```bash
cd web
npm run build
```

## 浏览器回归

这套前端现在带了一组 Playwright 冒烟用例，覆盖系统设置页面里的模型配置关键路径：

- 读取外部模型列表并保存模型设置
- 在内置审查模式下清除已保存的外部访问密钥

运行方式：

```bash
cd web
npm run e2e
```

如果你更习惯从仓库根目录执行，也可以直接运行：

```bash
make web-e2e
```

如果你要一次完成后端测试、前端构建和浏览器冒烟验证，可以直接在仓库根目录运行：

```bash
make verify
```
