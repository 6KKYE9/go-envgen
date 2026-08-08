# go-envgen

别为了看个文件大小、生成个 uuid 去下 App，一条命令的事。

根据模板生成 `.env` 骨架，或反过来从已有 `.env` 抽取键名清单。

## 安装

```bash
go build -o go-envgen.exe
```

## 用法

```bash
go-envgen -tmpl env.tmpl        # 模板 KEY=注释 -> 输出 KEY=
go-envgen -keys config.env      # 只输出已有 .env 的键名
```

模板示例 `env.tmpl`：

```
DB_HOST=数据库地址
DB_PORT=端口
```

## 说明

零依赖纯 Go。空行和 `#` 注释会被忽略，空键（等号前没内容）不计入键名。
