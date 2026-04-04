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
```

兼容说明：

- 旧变量 `VITE_AEGIS_ADMIN_TOKEN` 仍可继续使用
- 如果不提供访问口令，页面仍可按本地演示模式提交合同并查看最近任务
- 如果服务端启用了 Bearer Token，页面会在填写访问口令后自动同时访问受保护的主接口与后台接口

## 生产构建

```bash
cd web
npm run build
```
