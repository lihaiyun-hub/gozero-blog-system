# gozero-blog-system

一个基于 go-zero 的博客后端示例，采用 API 网关 + RPC 微服务架构，集成 gRPC、GORM、PostgreSQL、ETCD、JWT 等基础能力。

- API 服务：`api/blog`，提供用户、文章、评论的 HTTP 接口
- 博客服务：`rpc/blog`，文章与评论领域逻辑（gRPC）
- 用户服务：`rpc/user`，用户注册、登录、资料查询（gRPC）
- 配置中心：支持从 ETCD 读取配置，失败时回退本地 YAML

## 技术栈
- `go-zero v1.9.3`（REST、ZRPC）
- `gRPC` + `protobuf`
- `GORM` + `PostgreSQL`
- `ETCD v3`（配置存储与服务发现）
- `JWT`（API 访问鉴权）


## 目录结构
```
api/blog/                  # API 网关服务
  etc/blog-api.yaml        # API 本地配置
  blog.go                  # 启动入口
  internal/                # 配置/依赖/处理器/逻辑/类型
common/config/             # ETCD 配置加载器
rpc/blog/                  # 博客 RPC 服务
  etc/blog.yaml            # 博客服务本地配置
  blog.go                  # 启动入口
  internal/                # 配置/依赖/服务端/逻辑
  blog.proto               # 博客服务 proto
rpc/user/                  # 用户 RPC 服务
  etc/user.yaml            # 用户服务本地配置
  user.go                  # 启动入口
  user.proto               # 用户服务 proto
rpc/model/                 # GORM 模型（User/Post/Comment）
scripts/                   # 启停与测试脚本
```

## 使用 goctl 生成代码
- 生成 API（基于 `api/blog.api`）：
```bash
goctl api go -api api/blog.api -dir api/blog
```

- 生成用户 RPC（基于 `rpc/user/user.proto`）：
```bash
goctl rpc protoc rpc/user/user.proto --go_out=./rpc/user --go-grpc_out=./rpc/user --zrpc_out=./rpc/user --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative
```

- 生成博客 RPC（基于 `rpc/blog/blog.proto`）：
```bash
goctl rpc protoc rpc/blog/blog.proto --go_out=./rpc/blog --go-grpc_out=./rpc/blog --zrpc_out=./rpc/blog --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative
```


## 运行前准备
- 安装 Go 1.24+
- 本地 PostgreSQL，示例 DSN：`postgres://postgres:123456@127.0.0.1:5432/postgres?sslmode=disable`
  - 请根据实际环境修改密码、库名等敏感信息
  - 安装并启动 ETCD，默认地址：`127.0.0.1:2379`
```bash
docker run -d --name etcd -p 2379:2379 -p 2380:2380 -v etcd-data:/etcd-data -e ETCD_DATA_DIR=/etcd-data -e ETCD_NAME=etcd-single -e ETCD_INITIAL_ADVERTISE_PEER_URLS=http://127.0.0.1:2380 -e ETCD_LISTEN_PEER_URLS=http://0.0.0.0:2380 -e ETCD_ADVERTISE_CLIENT_URLS=http://127.0.0.1:2379 -e ETCD_LISTEN_CLIENT_URLS=http://0.0.0.0:2379 -e ETCD_INITIAL_CLUSTER=etcd-single=http://127.0.0.1:2380 -e ETCD_INITIAL_CLUSTER_STATE=new -e ETCD_INITIAL_CLUSTER_TOKEN=etcd-single-token -e ETCD_ENABLE_V2=false quay.io/coreos/etcd:v3.5.13
```

### 1) 使用 ETCD 配置
运行仓库内的初始化程序，向 ETCD 写入示例配置：

```bash
# 写入 RPC 配置（blog.rpc / user.rpc）
go run ./gozero-blog-system/init_rpc_config_lower.go

# 写入 API 配置（/config/blog-api）
go run ./gozero-blog-system/init_etcd_config_lower_api.go
```
写入后的键值：
- `/config/blog-api`：API 配置
- `/config/blog.rpc`：博客 RPC 配置
- `/config/user.rpc`：用户 RPC 配置

## 启动服务

### 一键启动
脚本会编译并以后台进程运行三个服务，同时打印端口与日志路径。

```bash
# 启动全部服务
bash gozero-blog-system/scripts/start-all.sh

# 查看状态
bash gozero-blog-system/scripts/status-all.sh

# 停止全部服务
bash gozero-blog-system/scripts/stop-all.sh

# 重启全部服务
bash gozero-blog-system/scripts/restart-all.sh
```

- 默认端口
  - API：`0.0.0.0:8888`
  - 用户 RPC：`0.0.0.0:8081`
  - 博客 RPC：`0.0.0.0:8082`
- 日志路径：`logs/blog-api-<date>.log`、`logs/user-rpc-<date>.log`、`logs/blog-rpc-<date>.log`


```bash
# 更详细的测试与断言输出
bash gozero-blog-system/scripts/test-api.sh
```

## API 接口
- `POST /user/register` 注册
- `POST /user/login` 登录
- `GET /user/profile/:user_id` 用户资料
- `POST /posts` 创建文章（JWT）
- `PUT /posts/:id` 更新文章（JWT）
- `GET /posts/:id` 查询文章
- `GET /posts` 列表
- `GET /users/:user_id/posts` 某用户文章列表
- `POST /comments` 创建评论（JWT）
- `GET /comments` 评论列表

## 数据模型
```sql
-- 用户表
CREATE TABLE IF NOT EXISTS public.users (
  id BIGSERIAL PRIMARY KEY, -- 主键，自增
  username VARCHAR(50) NOT NULL UNIQUE, -- 用户名，唯一
  email VARCHAR(100) NOT NULL UNIQUE, -- 邮箱，唯一
  password VARCHAR(255) NOT NULL, -- 密码哈希
  first_name VARCHAR(50), -- 名
  last_name VARCHAR(50), -- 姓
  avatar VARCHAR(255), -- 头像 URL
  bio TEXT, -- 个人简介
  post_count INTEGER DEFAULT 0, -- 文章数量计数
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), -- 创建时间
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() -- 更新时间
);

-- 文章表
CREATE TABLE IF NOT EXISTS public.posts (
  id BIGSERIAL PRIMARY KEY, -- 主键，自增
  title VARCHAR(200) NOT NULL, -- 标题
  content TEXT NOT NULL, -- 正文内容
  excerpt VARCHAR(500), -- 摘要
  slug VARCHAR(220) NOT NULL UNIQUE, -- 唯一 slug
  status VARCHAR(20) DEFAULT 'draft', -- 文章状态：draft/published/archived/deleted
  comment_status VARCHAR(20) DEFAULT '无评论', -- 评论状态：开放/无评论
  comment_count INTEGER DEFAULT 0, -- 评论数量统计
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), -- 创建时间
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), -- 更新时间
  published_at TIMESTAMPTZ, -- 发布时间
  deleted_at TIMESTAMPTZ, -- 删除时间（软删除）
  user_id BIGINT NOT NULL, -- 关联用户ID
  CONSTRAINT fk_posts_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE RESTRICT
);

-- 评论表
CREATE TABLE IF NOT EXISTS public.comments (
  id BIGSERIAL PRIMARY KEY, -- 主键，自增
  content TEXT NOT NULL, -- 评论内容
  author_name VARCHAR(100) NOT NULL, -- 作者名称
  author_email VARCHAR(100) NOT NULL, -- 作者邮箱
  author_url VARCHAR(255), -- 作者网址
  status VARCHAR(20) DEFAULT 'pending', -- 评论状态：pending/approved/rejected
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), -- 创建时间
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), -- 更新时间
  post_id BIGINT NOT NULL, -- 关联文章ID
  parent_id BIGINT, -- 父评论ID（支持回复）
  CONSTRAINT fk_comments_post FOREIGN KEY (post_id) REFERENCES public.posts(id) ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT fk_comments_parent FOREIGN KEY (parent_id) REFERENCES public.comments(id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_posts_user_id ON public.posts(user_id);
CREATE INDEX IF NOT EXISTS idx_posts_deleted_at ON public.posts(deleted_at);
CREATE INDEX IF NOT EXISTS idx_comments_post_id ON public.comments(post_id);
CREATE INDEX IF NOT EXISTS idx_comments_parent_id ON public.comments(parent_id);

```
使用 `goctl model pg datasource` 生成模型代码：
```bash
goctl model pg datasource --url="postgres://postgres:123456@127.0.0.1:5432/postgres?sslmode=disable" --table="posts,comments,users" --dir=rpc/model --style gozero --schema public
```



