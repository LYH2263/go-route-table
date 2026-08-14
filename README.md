# 前缀路由表

CLI → HTTP Mux → Route Table；空表查找不应 panic。

## 测试

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
```
