# Aegis Web Workspace

`web/` 是 Aegis 的前端工作台，基于以下组合搭建：

- Vue 3
- Vite
- Element Plus
- Element Plus Icons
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
VITE_AEGIS_ADMIN_TOKEN=replace-with-admin-token
```

如果不提供后台访问口令，页面仍可提交合同并查看公开任务列表，但不会显示待人工确认列表和知识库。

## 生产构建

```bash
cd web
npm run build
```
