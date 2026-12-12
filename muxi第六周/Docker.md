# Docker 基础学习总结

## 一、Docker 基本概念

### 1. Docker 是什么？

Docker 是一个容器化平台，可以将应用程序及其运行所需的环境打包，使应用在不同机器上拥有相对一致的运行环境。

**后端开发中的作用：**

- 统一开发、测试、生产环境。
    
- 快速部署 MySQL、Redis、Nginx 等服务。
    
- 将 Go 后端项目及其依赖放入容器运行。
    
- 减少环境配置和依赖冲突问题。
    

### 2. 三个核心概念

|概念|含义|工程应用|
|---|---|---|
|Image（镜像）|应用运行的模板，包含程序及所需环境|MySQL、Redis、Go 项目镜像|
|Container（容器）|镜像运行起来后的实例|实际运行 MySQL、Redis 服务|
|Registry（镜像仓库）|存放和分发镜像的地方|从 Docker Hub 拉取 MySQL 镜像|

**三者关系：**

镜像仓库 → 拉取镜像 → 创建并启动容器。

- 一个镜像可以创建多个容器。
    
- 镜像通常是只读的，容器运行时会产生自己的可写层。
    
- 容器删除后，其可写层中的数据也会丢失，因此重要数据需要使用数据卷持久化。
    

### 3. Volume（数据卷）

数据卷用于持久化保存容器产生的数据，使数据独立于容器的生命周期。

例如 MySQL 容器的数据目录：

`/var/lib/mysql`

将 Docker 数据卷挂载到这个目录，即使删除 MySQL 容器，数据卷中的数据仍然可以保留。

两种常见挂载方式：

|类型|含义|常见用途|
|---|---|---|
|Volume|Docker 管理的数据卷|MySQL、Redis 数据持久化|
|Bind Mount|将宿主机指定目录挂载到容器|配置文件、开发代码|

### 4. Docker Network（容器网络）

Docker 网络用于实现容器之间的通信。

常用的是自定义 Bridge（桥接）网络。

同一个自定义网络中的容器可以通过容器名称互相访问。

例如：

- Gin 容器连接 MySQL：`mysql-db:3306`
    
- Gin 容器连接 Redis：`redis:6379`
    

**注意两个访问场景：**

|访问方|连接地址|
|---|---|
|Windows 宿主机访问 MySQL|`localhost:3307`（假设映射为 3307:3306）|
|Gin 容器访问 MySQL|`mysql-db:3306`|

容器内部的 `localhost` 指向容器自身，而不是其他容器或 Windows 宿主机。

### 5. Docker Compose

Docker Compose 是 Docker 提供的多容器管理工具。

通过一个 `compose.yaml` 配置文件定义多个服务，并统一创建、启动和管理。

**工程应用：**

一个 Go 后端项目可能同时需要：

- Gin：处理 HTTP 请求。
    
- MySQL：存储业务数据。
    
- Redis：缓存数据。
    
- Nginx：反向代理。
    

使用 Compose 可以统一管理这些服务，不必分别执行多条 `docker run` 命令。

---

## 二、Docker 镜像常用命令

|命令|作用|常见工程用途|
|---|---|---|
|`docker pull nginx`|拉取镜像|下载 Nginx、MySQL、Redis|
|`docker images`|查看本地镜像|检查镜像是否下载成功|
|`docker rmi 镜像名`|删除镜像|清理不再使用的镜像|
|`docker image inspect 镜像名`|查看镜像详细信息|检查镜像配置|

### 常见参数

- `nginx:latest`：指定镜像名称及标签。
    
- `mysql:8.0`：指定 MySQL 8.0 版本。
    
- 不指定标签时，通常默认使用 `latest`。
    

实际工程中建议明确指定镜像版本，避免版本变化造成环境不一致。

---

## 三、Docker 容器常用命令

### 1. 创建和运行容器

```
docker run -d --name my-nginx -p 8080:80 nginx
```

作用：根据 nginx 镜像创建并启动容器。

常用参数：

|参数|作用|工程用途|
|---|---|---|
|`-d`|后台运行|让服务在后台持续运行|
|`--name`|指定容器名称|方便后续管理和访问|
|`-p`|端口映射|让宿主机能够访问容器服务|
|`-v`|挂载数据卷或宿主机目录|持久化数据、挂载配置|
|`-e`|设置环境变量|设置数据库密码、数据库名称等|
|`--network`|指定容器网络|让多个容器加入同一个网络|
|`--restart`|设置重启策略|服务异常退出后自动尝试重启|

### 2. 容器生命周期管理

|命令|作用|工程用途|
|---|---|---|
|`docker ps`|查看运行中的容器|检查服务是否正常运行|
|`docker ps -a`|查看所有容器|查看已经停止的容器|
|`docker stop 容器名`|停止容器|暂停服务|
|`docker start 容器名`|启动已有容器|恢复已停止的服务|
|`docker restart 容器名`|重启容器|重启异常或需要重新加载的服务|
|`docker rm 容器名`|删除已停止的容器|清理无用容器|
|`docker rm -f 容器名`|强制删除容器|紧急清理容器，谨慎使用|

**注意：**

- `stop` 只是停止，不会删除容器。
    
- `rm` 删除容器，不等于删除镜像。
    
- `rmi` 删除镜像，不等于删除数据卷。
    

### 3. 容器日志与内部操作

|命令|作用|工程用途|
|---|---|---|
|`docker logs 容器名`|查看容器日志|排查 Go 服务启动失败|
|`docker logs -f 容器名`|持续跟踪日志|实时观察服务运行情况|
|`docker exec -it 容器名 sh`|进入容器内部|检查配置、文件和运行环境|
|`docker exec -it 容器名 bash`|使用 Bash 进入容器|容器安装了 Bash 时使用|

常见参数：

- `-i`：保持标准输入打开。
    
- `-t`：分配一个终端。
    
- `-f`：持续跟踪日志。
    

进入容器后使用 `exit` 退出，不会停止容器。

---

## 四、端口映射（Port Mapping）

### 1. 基本格式

```
-p 宿主机端口:容器内部端口
```

例如：

```
docker run -d --name nginx-test -p 8080:80 nginx
```

含义：

- 宿主机的 8080 端口。
    
- 映射到容器内部的 80 端口。
    
- 浏览器访问 `http://localhost:8080` 即可访问 Nginx。
    

### 2. 后端常见端口

|服务|默认容器端口|常见用途|
|---|---|---|
|Gin|8080|提供 HTTP API|
|MySQL|3306|关系型数据库|
|Redis|6379|缓存服务|
|Nginx|80|HTTP 服务|
|HTTPS|443|HTTPS 服务|

实际端口可以根据项目配置调整。

**工程注意：** 数据库端口不应随意暴露到公网，生产环境应限制访问来源。

---

## 五、Volume 数据卷常用命令

|命令|作用|工程用途|
|---|---|---|
|`docker volume create mysql_data`|创建数据卷|保存 MySQL 数据|
|`docker volume ls`|查看数据卷|检查数据卷是否存在|
|`docker volume inspect mysql_data`|查看数据卷详情|查看存储位置等信息|
|`docker volume rm mysql_data`|删除数据卷|清理不再使用的数据卷|

### 重要挂载参数

```
-v mysql_data:/var/lib/mysql
```

格式：

`-v 数据卷名称:容器内部目录`

作用：将 Docker 数据卷挂载到容器的数据目录。

### MySQL 工程示例

```
docker run -d \
  --name mysql-test \
  -e MYSQL_ROOT_PASSWORD=MyPassword \
  -p 3307:3306 \
  -v mysql_data:/var/lib/mysql \
  mysql:8.0
```

这样 MySQL 数据会保存在 `mysql_data` 数据卷中，而不是只保存在容器可写层。

**注意：删除容器不会自动删除命名数据卷；删除数据卷则可能造成数据库数据永久丢失。**

---

## 六、Docker Network 常用命令

|命令|作用|工程用途|
|---|---|---|
|`docker network ls`|查看网络|检查容器网络|
|`docker network create backend-net`|创建网络|创建后端项目专用网络|
|`docker network inspect backend-net`|查看网络详情|检查哪些容器加入网络|
|`docker network rm backend-net`|删除网络|清理不再使用的网络|

### 工程示例

创建网络：

```
docker network create backend-net
```

运行 MySQL：

```
docker run -d \
  --name mysql-db \
  --network backend-net \
  -e MYSQL_ROOT_PASSWORD=MyPassword \
  mysql:8.0
```

其他加入 `backend-net` 的容器，就可以通过：

`mysql-db:3306`

访问 MySQL。

**注意：** 容器之间通过同一网络通信时，通常使用容器内部端口，不需要依赖宿主机端口映射。

---

## 七、Docker Compose 常用命令

|命令|作用|工程用途|
|---|---|---|
|`docker compose up -d`|创建并后台启动服务|启动整个后端项目|
|`docker compose down`|删除容器和网络|关闭项目|
|`docker compose ps`|查看服务状态|检查各容器是否运行|
|`docker compose logs`|查看日志|排查服务错误|
|`docker compose logs -f`|持续查看日志|实时观察运行状态|
|`docker compose exec 服务名 命令`|在指定服务容器中执行命令|进入 MySQL、执行检查|
|`docker compose stop`|停止服务|暂时关闭项目|
|`docker compose start`|启动已有服务|恢复项目|
|`docker compose restart`|重启服务|重启指定服务或全部服务|
|`docker compose pull`|拉取配置中使用的镜像|获取镜像更新|

### 1. compose.yaml 基本结构

```
services:
  mysql:
    image: mysql:8.0
    container_name: muxi-mysql
    environment:
      MYSQL_ROOT_PASSWORD: MyPassword
      MYSQL_DATABASE: app
    ports:
      - "3307:3306"
    volumes:
      - mysql_data:/var/lib/mysql
    restart: unless-stopped

  redis:
    image: redis:7
    container_name: muxi-redis
    ports:
      - "6380:6379"
    restart: unless-stopped

volumes:
  mysql_data:
```

重要配置：

|配置项|作用|
|---|---|
|`services`|定义需要运行的服务|
|`image`|指定使用的镜像|
|`container_name`|指定容器名称|
|`environment`|设置环境变量|
|`ports`|配置端口映射|
|`volumes`|配置数据挂载|
|`restart`|配置容器重启策略|

### 2. Compose 中几个重要知识点

- Compose 默认会为项目创建网络。
    
- 同一 Compose 网络中的服务可以通过服务名称互相访问。
    
- Compose 可以自动创建声明的命名数据卷。
    
- `docker compose up -d` 可以统一启动多个服务。
    
- `docker compose down` 默认不会删除命名数据卷。
    

### 3. 特别注意 down 和 down -v

```
docker compose down
```

删除容器和网络，保留命名数据卷。

```
docker compose down -v
```

删除容器、网络以及 Compose 管理的命名数据卷。

**生产环境不要随意使用** `**down -v**`**，否则可能删除 MySQL 等服务的重要数据。**

---

## 八、后端工程中的 Docker 工作流程

以 Go + Gin + MySQL + Redis 项目为例：

1. 编写 Go 后端代码。
    
2. 将 Go 项目构建为 Docker 镜像。
    
3. 使用 Docker Compose 定义 Gin、MySQL、Redis 服务。
    
4. 使用 Volume 持久化 MySQL 数据。
    
5. 使用 Docker 网络实现容器间通信。
    
6. 使用 `docker compose up -d` 启动整个项目。
    
7. 使用 `docker compose ps` 检查服务状态。
    
8. 使用 `docker compose logs -f` 查看运行日志。
    

容器之间的连接：

|服务|连接地址|
|---|---|
|Gin → MySQL|`mysql:3306`|
|Gin → Redis|`redis:6379`|

这就是 Docker 在 Go 后端工程中的典型应用。

---

## 九、本阶段暂时不深入的内容

|知识点|后续学习安排|
|---|---|
|Dockerfile|部署 Go 项目时学习|
|多阶段构建|Go 项目镜像优化时学习|
|Docker 网络高级配置|后续工程实践|
|私有镜像仓库|团队协作与部署时学习|
|容器底层原理|有需要时再深入|
|Kubernetes|后续进阶学习|

## 十、本阶段最重要的知识

1. **Image 和 Container：** 镜像是模板，容器是运行实例。
    
2. **Volume：** 保证重要数据不随容器删除而丢失。
    
3. **Network：** 让不同容器之间通过网络通信。
    
4. **Port Mapping：** 将宿主机端口映射到容器端口。
    
5. **Docker Compose：** 使用一个配置文件统一管理多个容器。
    
6. **工程实践：** Go 服务、MySQL、Redis 可以通过 Compose 组合部署。
    
