## 第五周 MySQL 目录

1. [[#一、数据库基础|数据库基础]]
2. [[#二.MySQL 安装与 Docker 部署|MySQL 安装与 Docker 部署]]
3. [[#三.MySQL安装|MySQL安装]]
   - [[#DBeaver 安装与使用|DBeaver 安装与使用]]
4. [[#四.SQL 基础与数据类型|SQL 基础与数据类型]]
5. [[#五.DDL 数据定义语言|DDL 数据定义语言]]
6. [[#六. DML 数据操作语言|DML 数据操作语言]]
7. [[#七.DQL 数据查询语言|DQL 数据查询语言]]
8. [[#八.JOIN 多表查询|JOIN 多表查询]]
9. [[#九.数据库设计范式|数据库设计范式]]
10. [[#十、Go + MySQL：database/sql|Go + MySQL：database/sql]]

# 一、数据库基础

## 一、数据库基本概念

### 1. 什么是数据库（Database）？

数据库是按照一定结构组织、存储和管理数据的集合。

数据库的主要作用：

- 持久化保存数据，程序关闭后数据仍然存在。
    
- 高效地查询、修改和管理数据。
    
- 支持多个业务模块共享数据。
    

**为什么需要数据库？**

之前使用 Go 的 Map 存储用户信息：

```go
var users = make(map[int]User)
```

Map 中的数据存储在程序运行时的内存中，程序结束后数据就会丢失。

数据库可以解决数据持久化问题。

### 2. DB、DBMS、SQL 的区别

|概念|英文|含义|
|---|---|---|
|数据库|Database（DB）|存储的数据集合|
|数据库管理系统|DBMS|管理数据库的软件|
|结构化查询语言|SQL|操作关系型数据库的语言|

例如：

- MySQL：数据库管理系统（DBMS）。
    
- go_platform：在 MySQL 中创建的数据库。
    
- CREATE TABLE：创建数据表的 SQL 语句。
    

**MySQL 严格来说是数据库管理系统，而不是某一个具体的数据库。**

### 3. MySQL 中的数据组织层级

一个 MySQL 服务可以管理多个数据库，一个数据库可以包含多张表。

```
MySQL（数据库管理系统）
│
├── go_platform（数据库）
│   ├── users（用户表）
│   └── games（比赛记录表）
│
├── student_system（数据库）
│   ├── students（学生表）
│   └── courses（课程表）
│
└── shop_system（数据库）
    ├── products（商品表）
    └── orders（订单表）
```

---

## 二、关系型数据库（Relational Database）

### 1. 基本概念

关系型数据库通过二维表格组织数据，并通过表之间的关系管理数据。

核心特点：

- 使用表（Table）存储数据。
    
- 每张表由行和列组成。
    
- 通常具有明确的表结构。
    
- 可以通过键建立不同表之间的关联。
    

### 2. 表的基本组成

以用户表为例：

|id|username|wins|losses|
|---|---|---|---|
|1|zhuzhu|10|3|
|2|tom|8|5|

|术语|英文|含义|
|---|---|---|
|表|Table|一组结构相同的数据|
|行|Row|一条完整的数据记录|
|列|Column|数据的一个属性|
|字段|Field|描述数据的属性|
|模式|Schema|数据库结构的定义|

### 3. 主键和外键

**主键（Primary Key）**

用于唯一标识表中的一条记录。

例如 users 表中的 id：

|id|username|
|---|---|
|1|zhuzhu|
|2|tom|

每个用户都有唯一的 id，可以通过 id 找到对应用户。

**外键（Foreign Key）**

用于建立不同表之间的关联，通常引用另一张表的主键。

例如：

users 表：

|id|username|
|---|---|
|1|zhuzhu|
|2|tom|

games 表：

|game_id|black_id|white_id|
|---|---|---|
|game001|1|2|

其中：

- users.id 是主键。
    
- games.black_id 可以关联 users.id。
    
- games.white_id 可以关联 users.id。
    

这样就能通过比赛记录找到对应的棋手。

---

## 三、非关系型数据库（NoSQL）

### 1. 基本概念

非关系型数据库（NoSQL）不采用传统关系型数据库的二维表格模型来组织所有数据，而是根据不同类型采用不同的数据组织方式。

常见类型：

### 2. 键值数据库（Key-Value）

通过 Key（键）和 Value（值）存储数据。

例如：

```
"user:1001" → "zhuzhu"
"user:1002" → "tom"
```

代表产品：Redis。

常见用途：

- 缓存。
    
- 登录状态管理。
    
- 临时数据存储。
    

### 3. 文档数据库（Document）

以文档形式存储数据，通常使用类似 JSON 的结构。

例如：

```json
{
    "username": "zhuzhu",
    "wins": 10,
    "profile": {
        "age": 18,
        "city": "Wuhan"
    }
}
```

代表产品：MongoDB。

特点：

- 数据可以采用嵌套结构。
    
- 数据结构相对灵活。
    
- 适合文档型数据存储。
    

### 4. 图数据库（Graph Database）

使用节点（Node）和边（Edge）表示数据及其关系。

例如：

```
小朱 —— 好友 —— 小明
  |
  喜欢
  |
  乒乓球
```

代表产品：Neo4j。

常见用途：

- 社交关系分析。
    
- 知识图谱。
    
- 复杂关系查询。
    

---

## 四、关系型数据库与非关系型数据库的区别

|对比维度|关系型数据库|非关系型数据库|
|---|---|---|
|数据组织|表、行、列|键值、文档、图等|
|数据结构|通常有明确的表结构|根据类型而定，通常更灵活|
|查询方式|主要使用 SQL|根据产品提供不同查询方式|
|数据关联|擅长通过表和键关联|根据具体产品和数据模型而定|
|事务支持|通常有成熟的事务支持|视具体产品而定|
|代表产品|MySQL、PostgreSQL|Redis、MongoDB、Neo4j|

**注意：**

1. 非关系型数据库不代表完全没有数据结构。
    
2. 非关系型数据库也不代表不支持事务。
    
3. 两者没有绝对的优劣，应根据业务需求选择。
    

---

## 五、为什么后端开发需要学习 MySQL？

后端系统中存在大量具有明确结构的数据，例如：

- 用户系统：用户、账号、个人资料。
    
- 电商系统：商品、订单、支付记录。
    
- 校园系统：学生、课程、成绩。
    
- 围棋平台：棋手、对局、战绩。
    

MySQL 适合管理这类结构化数据。

数据库的重要能力：

|能力|作用|
|---|---|
|持久化|程序关闭后数据仍然保存|
|查询|根据条件查找需要的数据|
|事务|保证一组相关数据操作符合事务规则|
|约束|限制不合法的数据|
|索引|提高数据查询效率|

---

## 六、本节重点回顾

1. Database 是数据库，DBMS 是数据库管理系统。
    
2. MySQL 是关系型数据库管理系统。
    
3. 一个 MySQL 服务可以管理多个数据库，一个数据库可以包含多张表。
    
4. 关系型数据库使用表、行、列组织数据。
    
5. 主键用于唯一标识一条记录，外键用于建立表之间的关联。
    
6. NoSQL 是非关系型数据库的统称，常见类型有键值、文档、图数据库。
    
7. 关系型和非关系型数据库各有适用场景，没有绝对优劣。
    

## 七、常见术语速查

|英文|中文|
|---|---|
|Database|数据库|
|DBMS|数据库管理系统|
|SQL|结构化查询语言|
|Table|表|
|Row|行|
|Column|列|
|Field|字段|
|Schema|模式|
|Primary Key|主键|
|Foreign Key|外键|
|Relational Database|关系型数据库|
|NoSQL|非关系型数据库|
|Persistence|持久化|

---
# 二.MySQL 安装与 Docker 部署
## 1. 为什么需要 Docker

程序不是孤立运行的，它依赖**运行环境**：

- 操作系统（Windows / Linux / Android）
- 运行时或语言版本（Go 1.21、Python 3.10、Java 17）
- 依赖的软件或库（比如要连 MySQL，就得先有 MySQL）
- 配置（端口、用户名、密码、环境变量）

每个人电脑的环境都不一样，就会出现经典问题：**"我电脑上明明能运行啊！"**

> 手机 App 看起来不需要环境，是因为环境已经**提前统一好了**：同一套 Android/iOS，依赖库也在安装包里。"系统版本过低无法安装"就是环境不满足的例子。

### 2. 镜像（Image）与容器（Container）

- **镜像**：一个打包好的"**软件 + 运行环境**"的安装包（如 MySQL 镜像 = 配置好的 Linux 环境 + MySQL + 默认配置）
- **容器**：镜像**运行起来之后的实例**

|Docker 概念|类比|
|---|---|
|镜像|游戏安装包 / 光盘|
|容器|安装后正在运行的游戏|

同一个镜像可以启动多个容器，每个里面的环境都一模一样。

**一句话**：Docker 把"程序 + 它需要的环境"打包成镜像，别人拿到后一键运行成容器，环境完全一致。

### 3. 用容器的目的

1. **环境一致**：在哪跑都一样，解决"我电脑上能跑"
2. **互不干扰**：项目 A 要 MySQL 5.7、项目 B 要 MySQL 8.0，开两个容器各过各的，不冲突
3. **装得快、删得干净**：一条命令启动，删掉容器不留残余，搞坏了可以重来
4. （次要）比虚拟机省资源，一台机器能跑很多容器

## 三、物理机 / 虚拟机 / 容器

### 1. 三者是什么

- **物理机**：你面前这台真实的电脑（硬件 + 宿主操作系统 Host OS）。"宿主"= 东道主，别的东西住在它上面
- **虚拟机（VM）**：用软件模拟出一台完整的"假电脑"，**自己再装一个完整的操作系统**（如在 Windows 上用 VMware / VirtualBox 装 Ubuntu）
- **Docker 容器**：不模拟整台电脑，**不装新系统**，直接借用宿主机的**内核**，只把应用和环境隔离在小空间里

|对比|虚拟机|Docker 容器|
|---|---|---|
|操作系统|通常有独立客户机 OS|共享内核|
|资源占用|较大|较小|
|启动速度|较慢|较快|
|隔离方式|虚拟化硬件|操作系统级隔离|

**楼房比喻**：物理机 = 一栋楼；虚拟机 = 楼里隔出的**独立整套房子**（各有水电厨卫）；容器 = 楼里隔出的**单间**（共用楼的水电管道）。单间更轻更快，但隔离没整套房子彻底。

### 2. 内核（Kernel）

**操作系统最核心的部分**，负责管理 CPU、内存、硬盘等硬件，是程序和硬件之间的"管家"。Windows 和 Linux 的内核不同。

### 3. 虚拟机的"假硬件"是怎么来的

硬件对操作系统来说本质上是**一套接口**：系统发指令，只要有东西能接住并正确响应，系统就以为自己在和真硬件打交道。这个"东西"就是 **Hypervisor（虚拟机管理程序）**，如 VMware、VirtualBox。

|硬件|虚拟机里怎么实现|
|---|---|
|硬盘|在真实硬盘上建一个很大的**普通文件**（如 `ubuntu.vdi`），当作硬盘读写|
|内存|从物理机真实内存里**划出一块**（如 4GB）给它|
|CPU|指令直接跑在真实 CPU 上（现代 CPU 有虚拟化支持），hypervisor 分配时间和核心数|
|网卡/显卡/声卡|软件模拟出虚拟设备，数据最终还是走真实硬件|

像电影布景：里面的人看到完整的房子，背后其实是道具。

### 4. 容器是怎么被"隔开"的

**核心：没有真的切出一块空间，而是让程序"看不到"别的东西，并"限制它能用多少"。**

办公室比喻（大办公室里很多人在工作，容器里的程序是其中一个人）：

- **蒙上眼镜（只能看到自己的东西）**
    - 看不到别的程序、看不到宿主机文件，只能看到镜像里自带的那套文件
    - 有自己独立的网络（IP、端口）
    - 结果：程序"以为"整台电脑只有它自己
- **定好限额（最多用多少）**：限制内存、CPU，出问题也不会拖垮整台电脑
- **权限收紧**：不能随便改系统核心设置

对应的 Linux 内核功能（了解即可）：

|技术|作用|比喻|
|---|---|---|
|**Namespace（命名空间）**|管"能看到什么"（进程、文件系统、网络、主机名等）|墙和窗帘|
|**Cgroups（控制组）**|管"能用多少"（内存、CPU、磁盘读写）|水电限额|
|内核|整栋楼共用|水电管道|

**镜像的作用**：容器看到的那套独立目录（`/bin`、`/etc`、各种库）就来自镜像。启动容器时 Docker 把镜像内容当作容器的"根目录"，用 namespace 隔离、cgroups 限资源，再运行程序。所以 MySQL 看到的是镜像自带的环境，和你电脑装了什么无关。

> 手机上的**沙箱（Sandbox）**思路类似：所有 App 共用同一个系统，但系统限制每个 App 只能访问自己那部分（微信读不到支付宝的数据，用相机要申请权限）。

## 四、Linux 容器、Windows 容器与 WSL

### 1. 容器用的是"宿主机的内核"

- 为 Linux 写的程序 → 需要 Linux 内核 → **Linux 容器**
- 为 Windows 写的程序 → 需要 Windows 内核 → **Windows 容器**

绝大多数容器是 Linux 容器：MySQL、Redis、Nginx、PostgreSQL、MongoDB 的官方镜像都是；以后 Go 后端项目部署也基本是 Linux 容器。Windows 容器很少见，多用于老的 Windows 专属程序。

### 2. WSL 是什么

**WSL（Windows Subsystem for Linux）**：微软提供的功能，在 Windows 里悄悄跑一个真正的 Linux，主要提供 **Linux 内核**。

- Windows 自己没有 Linux 内核（Namespace、Cgroups 是 Linux 内核特有功能），Docker Desktop 借助 **WSL 2** 提供
- WSL 2 是第 2 代，用真正的 Linux 内核，性能和兼容性更好

||传统虚拟机|WSL 2|
|---|---|---|
|要不要自己装系统|要|不用，命令自动装好|
|图形界面|完整桌面|默认只有命令行|
|资源占用|较大|较小|
|启动速度|慢|几秒|

### 3. 为什么工程上大多用 Linux（服务器）

||个人电脑|服务器|
|---|---|---|
|谁在用|普通人|网站/App 后台、数据库，24 小时运行|
|需要什么|好看、好上手、软件多|稳定、省资源、可远程控制|
|主流系统|Windows、macOS|**Linux**|

服务器偏爱 Linux 的原因：免费开源；稳定省资源（可不装图形界面）；适合远程管理和脚本自动化；可定制；MySQL、Redis、Nginx、Docker 等生态在 Linux 上最成熟。

> Go 支持**跨平台编译**：在 Windows 上就能编译出 Linux 可运行的程序。  
> 建议慢慢熟悉 Linux 基本命令（`cd`、`ls`、`cat` 等），WSL 就是低成本练习环境。

## 五、在 Windows 上安装 Docker Desktop（实操记录）

### 安装前提

- Windows 10/11 受支持版本
- WSL 2.1.5 或更高
- 至少 8GB 内存
- 开启硬件虚拟化（多数新电脑默认已开，报错再进 BIOS 处理）
- C 盘建议留 10GB 以上空间

### 步骤

1. **用管理员身份**打开 PowerShell / 命令提示符（开始菜单搜索 → 右键 → 以管理员身份运行，标题栏应显示"管理员"）
2. 检查 WSL：`wsl --version`
3. 安装 WSL：`wsl --install`
4. 重启电脑
5. 更新 WSL：`wsl --update`，再 `wsl --version` 确认（本次为 WSL 3.0.5，内核 6.18.x，满足要求）
6. 官网下载 Docker Desktop Installer（约 576MB），安装时保持默认：**Per-user installation + WSL 2**
7. 首次打开登录界面点 **Skip**（学习阶段不用账号）
8. 左下角显示 **Engine running** 即启动成功
9. 验证：`docker run hello-world`，看到 `Hello from Docker!` 即成功

### 踩坑记录

|现象|原因|解决|
|---|---|---|
|`wsl --install` 报"请求的操作需要提升"|没用管理员权限|用管理员身份重开终端|
|管理员下仍报 `已禁止(403)`|下载微软组件的请求被拒绝（国内网络常见）|用 `dism.exe` 手动开启功能（见下）、换手机热点、或手动下载 `.msi`|
|`wsl --update` 报"无法与服务器建立连接"|网络没连上|多试几次 / 换热点 / 加 `--web-download`|
|`wsl --update` 光标不动|下载中不显示进度|等几分钟；真卡住按 `Ctrl + C` 重试|

手动开启 WSL 与虚拟机平台功能（需管理员，执行完重启）：

```powershell
dism.exe /online /enable-feature /featurename:Microsoft-Windows-Subsystem-Linux /all /norestart
dism.exe /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart
```

### `docker run hello-world` 做了什么

1. Docker client（你敲的命令）联系 Docker daemon（后台引擎）
2. daemon 从 Docker Hub 拉取镜像（本地没有才下载，第二次运行更快）
3. 用镜像创建容器并运行
4. 把容器输出传回终端；程序打印完就结束，容器随之停止

## 六、Docker Desktop 界面速览

|菜单|作用|
|---|---|
|Containers|查看正在运行/已停止的**容器**|
|Images|查看本地已下载的**镜像**|
|Volumes|存放容器数据的地方（MySQL 数据持久化会用到）|
|Docker Hub|公开的"镜像商店"，MySQL 等镜像从这里下载|

WSL 自带的欢迎/设置窗口（GPU 加速、网络集成等）保持默认即可，直接关掉。

## 七、常用命令速查

```powershell
wsl --version              # 查看 WSL 版本
wsl --update               # 更新 WSL
docker --version           # 查看 Docker 版本
docker run hello-world     # 验证 Docker 是否可用
docker run -it ubuntu bash # 进入 Ubuntu 容器（体验容器里的"小世界"）
```

进入 Ubuntu 容器后可试：

```bash
ls /      # 看到的是镜像提供的 Linux 目录，和 Windows C 盘无关
ps        # 只有很少几个进程，看不到宿主机上的程序（"蒙眼镜"效果）
exit      # 退出，容器随之结束
```

## 八、待学习

- [ ] 用 Docker 跑 MySQL 容器（启动、停止、查看）
- [ ] 使用 DBeaver 连接 MySQL
- [ ] 理解 MySQL 数据如何持久化保存（Volumes）
- [ ] 用 Go 的 `database/sql` 连接 MySQL
- [ ] 熟悉 Linux 基本命令
- [ ] 后续课程：《计算机组成原理》《操作系统》会系统讲虚拟化、内核等底层知识

---
# 三.MySQL安装

## 一、Docker 常用命令

以下命令主要在 Windows PowerShell 中执行。

### 1. 查看版本与验证安装

```bash
docker version
```

作用：查看 Docker Client 和 Server 的版本信息，同时检查能否连接 Docker 引擎。

```bash
docker run hello-world
```

作用：运行测试容器，验证 Docker 是否能够正常下载镜像、创建容器并运行。

### 2. 镜像管理

```bash
docker pull mysql:8.4
```

作用：从镜像仓库下载 MySQL 8.4 镜像。

```bash
docker images
```

作用：查看本地已经下载的镜像。

### 3. 容器管理

```bash
docker ps
```

作用：查看当前正在运行的容器。

```bash
docker ps -a
```

作用：查看所有容器，包括已经停止的容器。

```bash
docker stop mysql-study
```

作用：停止名为 mysql-study 的容器。

```bash
docker start mysql-study
```

作用：启动已经创建过的 mysql-study 容器。

```bash
docker restart mysql-study
```

作用：重启容器。

**注意：**

- `docker run`：创建新容器并运行。
    
- `docker start`：启动已经存在的容器。
    
- `docker stop`：停止容器。
    
- `docker ps`：只查看正在运行的容器。
    
- `docker ps -a`：查看所有容器。
    

### 4. 日志与容器内部操作

```bash
docker logs mysql-study
```

作用：查看容器运行日志，用于了解启动情况和排查错误。

```bash
docker exec -it mysql-study mysql -uroot -p
```

作用：在运行中的 MySQL 容器内执行 MySQL 客户端程序，连接数据库。

参数说明：

|参数|含义|
|---|---|
|`exec`|在运行中的容器内部执行命令|
|`-i`|保持输入通道打开|
|`-t`|分配终端|
|`mysql-study`|容器名称|
|`mysql`|MySQL 客户端程序|
|`-u root`|使用 root 用户|
|`-p`|提示输入密码|

### 5. 数据卷管理

```bash
docker volume ls
```

作用：查看 Docker 管理的数据卷。

数据卷（Volume）用于独立保存容器产生的数据。

**重要：容器和数据卷相互独立。**

- 停止容器：数据保留。
    
- 重启容器：数据保留。
    
- 删除容器：命名数据卷通常仍然保留。
    
- 删除数据卷：其中的数据会被删除。
    

不要随意删除数据库使用的数据卷。

---

## 二、Docker run 重要参数

|参数|作用|示例|
|---|---|---|
|`-d`|后台运行|`-d`|
|`--name`|指定容器名称|`--name mysql-study`|
|`-p`|端口映射|`-p 127.0.0.1:3306:3306`|
|`-e`|设置环境变量|`-e MYSQL_ROOT_PASSWORD=密码`|
|`-v`|挂载数据卷|`-v mysql-study-data:/var/lib/mysql`|

### 1. 端口映射 -p

```bash
-p 127.0.0.1:3306:3306
```

格式：

```bash
-p 主机IP:主机端口:容器端口
```

含义：

- `127.0.0.1`：只允许本机访问。
    
- 第一个 `3306`：Windows 主机端口。
    
- 第二个 `3306`：容器内部端口。
    

MySQL 默认使用 3306 端口。

如果主机的 3306 端口被占用，可以改成：

```bash
-p 127.0.0.1:3307:3306
```

此时 Windows 使用 3307 端口访问，容器内部仍然使用 3306 端口。

### 2. 环境变量 -e

```bash
-e MYSQL_ROOT_PASSWORD=你的密码
```

环境变量（Environment Variable）是一种向程序传递配置信息的方式。

这里用于设置 MySQL root 管理员账户的初始密码。

### 3. 数据卷 -v

```bash
-v mysql-study-data:/var/lib/mysql
```

格式：

```bash
-v 数据卷名称:容器内部目录
```

含义：

- `mysql-study-data`：Docker 管理的数据卷。
    
- `/var/lib/mysql`：容器内部 MySQL 存储数据的目录。
    

作用：让 MySQL 数据独立于容器保存，避免删除容器时丢失数据库数据。

---

## 三、使用 Docker 部署 MySQL

### 1. 下载镜像

```bash
docker pull mysql:8.4
```

### 2. 创建并运行容器

```bash
docker run -d --name mysql-study -p 127.0.0.1:3306:3306 -e MYSQL_ROOT_PASSWORD=你的密码 -v mysql-study-data:/var/lib/mysql mysql:8.4
```

### 3. 检查容器运行状态

```bash
docker ps
```

查看容器是否处于 `Up` 状态，以及端口映射是否正常。

### 4. 查看 MySQL 启动日志

```bash
docker logs mysql-study
```

看到：

```
ready for connections
```

表示 MySQL 已准备好接受连接。

### 5. 连接 MySQL

```bash
docker exec -it mysql-study mysql -uroot -p
```

输入之前设置的 root 密码，成功后进入：

```
mysql>
```

### 6. 查看数据库

```sql
SHOW DATABASES;
```

显示当前 MySQL 服务中的数据库。

### 7. 退出 MySQL

```sql
exit;
```

---

## 四、重要补充

### 1. Docker 和 MySQL 的关系

- Docker：负责运行和管理容器。
    
- MySQL：真正提供数据库服务的程序。
    
- DBeaver：连接 MySQL 并进行可视化管理的客户端工具。
    

### 2. 为什么要使用数据卷？

容器可能被停止、删除或重新创建，但数据库中的数据需要长期保存。

数据卷可以让数据库数据独立于容器的生命周期。
## 五、常用命令速查表

|命令|用途|
|---|---|
|`docker version`|查看版本|
|`docker pull`|下载镜像|
|`docker images`|查看本地镜像|
|`docker run`|创建并运行容器|
|`docker ps`|查看运行中的容器|
|`docker ps -a`|查看所有容器|
|`docker stop`|停止容器|
|`docker start`|启动容器|
|`docker restart`|重启容器|
|`docker logs`|查看日志|
|`docker exec`|在容器内部执行命令|
|`docker volume ls`|查看数据卷|

## DBeaver 安装与使用

# 四.SQL 基础与数据类型
## 一、SQL 是什么？

SQL（Structured Query Language），结构化查询语言，是用于操作关系型数据库的语言。

常见用途：

- 创建数据库和数据表。
    
- 插入、修改、删除数据。
    
- 查询数据。
    

**Go 和 SQL 的关系：**

- Go：处理业务逻辑，例如用户注册、登录。
    
- SQL：操作数据库，例如查询用户、保存用户信息。
    
- MySQL：执行 SQL，管理和存储数据。
    

实际后端开发中，Go 程序通过 SQL 与 MySQL 交互。

## 二、SQL 的常见分类

|分类|全称|主要作用|常见关键字|
|---|---|---|---|
|DDL|数据定义语言|定义数据库和表结构|CREATE、ALTER、DROP|
|DML|数据操作语言|插入、修改、删除数据|INSERT、UPDATE、DELETE|
|DQL|数据查询语言|查询数据|SELECT|
|DCL|数据控制语言|管理数据库权限|GRANT、REVOKE|
|TCL|事务控制语言|管理事务|COMMIT、ROLLBACK|

**重点掌握 DDL、DML、DQL。**

## 三、SQL 基本语法规则

1. SQL 关键字通常不区分大小写，建议关键字大写，表名、字段名小写。
    
2. SQL 语句通常以英文分号 `;` 结束。
    
3. 字符串使用英文单引号，例如 `'zhuzhu'`。
    
4. 数字通常不需要引号。
    

示例：

```sql
SELECT * FROM users;

SELECT * FROM users
WHERE username = 'zhuzhu';
```

注释：

```sql
-- 单行注释

/*
多行注释
*/
```

## 四、MySQL 常用数据类型

数据类型用于规定表中字段可以存储什么类型的数据。

### 1. 整数类型

|类型|占用空间|常见用途|
|---|---|---|
|TINYINT|1 字节|年龄、状态|
|SMALLINT|2 字节|较小整数|
|INT|4 字节|普通整数、数量|
|BIGINT|8 字节|大规模 ID|

- SIGNED：有符号，允许负数。
    
- UNSIGNED：无符号，只允许非负数。
    

选择原则：根据数据可能达到的范围选择，不是越大越好。

### 2. 小数类型

|类型|特点|常见用途|
|---|---|---|
|FLOAT|单精度浮点数|近似小数|
|DOUBLE|双精度浮点数|更高精度的近似小数|
|DECIMAL|精确小数|金额、精确数值|

重点：

```sql
DECIMAL(10, 2)
```

表示总共最多 10 位数字，其中小数部分 2 位。

**金额等需要精确计算的数值，优先使用 DECIMAL，不随意使用 FLOAT。**

### 3. 字符串类型

|类型|特点|常见用途|
|---|---|---|
|CHAR(n)|固定长度|长度固定的数据|
|VARCHAR(n)|可变长度|用户名、昵称、邮箱|
|TEXT|较长文本|文章、个人简介|

重点：VARCHAR 是实际开发中非常常用的字符串类型。

例如：

```sql
username VARCHAR(50)
```

表示用户名最多存储 50 个字符。

### 4. 日期时间类型

|类型|含义|示例|
|---|---|---|
|DATE|日期|2026-12-03|
|TIME|时间|15:30:00|
|DATETIME|日期和时间|2026-12-03 15:30:00|
|TIMESTAMP|时间戳类型|2026-12-03 15:30:00|

常见选择：

- 生日：DATE。
    
- 比赛开始时间：DATETIME。
    
- 需要考虑时区转换的时间：可以考虑 TIMESTAMP。
    

### 5. 布尔类型

表示真假两种逻辑状态：

```sql
BOOLEAN
```

在 MySQL 中，BOOLEAN 实际上是 TINYINT(1) 的别名，通常：

- TRUE = 1
    
- FALSE = 0
    

常用于是否封禁、是否启用等状态。

### 6. NULL

NULL 表示没有值、未知值或缺失值。

注意以下区别：

|内容|含义|
|---|---|
|0|数值零|
|`''`|空字符串|
|`' '`|一个空格|
|NULL|没有值或未知值|

例如，用户没有填写生日，可以使用 NULL 表示。

## 五、实际开发中如何选择数据类型？

以围棋平台的用户表为例：

|字段|数据类型|原因|
|---|---|---|
|id|BIGINT|用户唯一标识|
|username|VARCHAR(50)|用户名长度不固定|
|nickname|VARCHAR(50)|昵称长度不固定|
|age|TINYINT UNSIGNED|年龄为非负小整数|
|wins|INT UNSIGNED|胜场数|
|rating|DECIMAL(7,2)|精确保存等级分|
|birthday|DATE|只需要保存生日|
|created_at|DATETIME|保存注册时间|
|is_banned|BOOLEAN|是否被封禁|

**选择原则：根据字段实际存储的数据性质和范围，选择合适的数据类型。**

## 六、本节重点回顾

1. SQL 是操作关系型数据库的语言。
    
2. DDL 定义数据库和表结构，DML 操作数据，DQL 查询数据。
    
3. 整数常用 INT、BIGINT。
    
4. 金额等精确小数使用 DECIMAL。
    
5. 用户名、昵称等字符串通常使用 VARCHAR。
    
6. DATE 保存日期，DATETIME 保存日期和时间。
    
7. NULL 不等于 0，也不等于空字符串。

# 五.DDL 数据定义语言
## 一、DDL 是什么？

DDL（Data Definition Language），数据定义语言。

主要用于定义和管理数据库结构，例如：

- 创建、删除数据库。
    
- 创建、删除数据表。
    
- 修改数据表结构。
    

常用关键字：

|关键字|作用|
|---|---|
|CREATE|创建|
|ALTER|修改|
|DROP|删除|

---

## 二、数据库操作

### 1. 创建数据库

```sql
CREATE DATABASE go_platform;
```

推荐写法：

```sql
CREATE DATABASE IF NOT EXISTS go_platform
DEFAULT CHARACTER SET utf8mb4;
```

- `IF NOT EXISTS`：数据库不存在时才创建，避免重复创建时报错。
    
- `utf8mb4`：支持完整 Unicode 字符，包括中文和 Emoji。
    

### 2. 查看数据库

```sql
SHOW DATABASES;
```

查看当前 MySQL 服务中的所有数据库。

### 3. 选择数据库

```sql
USE go_platform;
```

选择当前要操作的数据库，后续创建表时默认在该数据库中进行。

### 4. 删除数据库

```sql
DROP DATABASE go_platform;
```

安全写法：

```sql
DROP DATABASE IF EXISTS go_platform;
```

作用：删除整个数据库及其中的所有表和数据。

---

## 三、数据表操作

### 1. 创建数据表

基本语法：

```sql
CREATE TABLE 表名 (
    字段名1 数据类型,
    字段名2 数据类型,
    字段名3 数据类型
);
```

实际示例：

```sql
CREATE TABLE users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL,
    nickname VARCHAR(50) NOT NULL DEFAULT '',
    wins INT UNSIGNED NOT NULL DEFAULT 0,
    losses INT UNSIGNED NOT NULL DEFAULT 0
);
```

字段说明：

|字段|数据类型|含义|
|---|---|---|
|id|BIGINT|用户唯一 ID，自动递增|
|username|VARCHAR(50)|用户名|
|nickname|VARCHAR(50)|用户昵称，默认空字符串|
|wins|INT|胜场数，默认 0|
|losses|INT|败场数，默认 0|

### 2. 创建表时常见约束

|约束/属性|作用|
|---|---|
|PRIMARY KEY|主键，唯一标识一条记录|
|NOT NULL|字段不能为空|
|DEFAULT|设置默认值|
|AUTO_INCREMENT|自动递增|
|UNIQUE|保证字段值唯一|

示例：

```sql
id INT AUTO_INCREMENT PRIMARY KEY,
username VARCHAR(50) NOT NULL UNIQUE,
wins INT DEFAULT 0
```

### 3. 查看数据表

查看当前数据库中的所有表：

```sql
SHOW TABLES;
```

查看表结构：

```sql
DESC users;
```

可以查看字段名称、数据类型、是否允许 NULL、主键和默认值等信息。

查看完整建表语句：

```sql
SHOW CREATE TABLE users;
```

---

## 四、修改数据表：ALTER TABLE

ALTER TABLE 用于修改已经存在的数据表结构。

### 1. 添加字段：ADD

```sql
ALTER TABLE users
ADD COLUMN email VARCHAR(100);
```

给 users 表添加 email 字段。

### 2. 修改字段定义：MODIFY

```sql
ALTER TABLE users
MODIFY COLUMN nickname VARCHAR(100) NOT NULL DEFAULT '';
```

修改 nickname 字段的数据类型定义，将最大长度调整为 100。

### 3. 删除字段：DROP COLUMN

```sql
ALTER TABLE users
DROP COLUMN email;
```

删除 email 字段及其保存的数据。

### 4. 重命名字段：RENAME COLUMN

```sql
ALTER TABLE users
RENAME COLUMN nickname TO display_name;
```

将 nickname 字段重命名为 display_name，原有数据保留。

---

## 五、删除数据表

### 1. 删除表

```sql
DROP TABLE users;
```

删除 users 表，包括表结构和其中的数据。

### 2. 安全删除

```sql
DROP TABLE IF EXISTS users;
```

如果表存在就删除，不存在也不会因为找不到表而报错。

---

## 六、常见易错点（重点）

### <font color="red">1. CREATE 和 IF NOT EXISTS 的区别</font>

```sql
CREATE DATABASE go_platform;
```

重复执行，如果数据库已经存在，会报错。

```sql
CREATE DATABASE IF NOT EXISTS go_platform;
```

重复执行不会因为数据库已存在而报错。

**注意：IF NOT EXISTS 不会自动修改已经存在的数据库或表结构。**

### <font color="red">2. USE 不能忘记</font>

```sql
USE go_platform;
```

如果没有选择数据库，直接创建表，可能出现：

`No database selected`

解决方法：先执行 USE，或者在建表时明确指定数据库名称。

### <font color="red">3. 字段之间用逗号分隔</font>

正确：

```sql
CREATE TABLE students (
    id INT,
    name VARCHAR(50),
    age INT
);
```

易错：

```sql
CREATE TABLE students (
    id INT,
    name VARCHAR(50),
    age INT,
);
```

最后一个字段后面多了逗号，会导致语法错误。

### <font color="red">4. MODIFY 要注意保留原有约束</font>

原字段：

```sql
nickname VARCHAR(50) NOT NULL DEFAULT ''
```

修改时如果只写：

```sql
MODIFY COLUMN nickname VARCHAR(100);
```

原来的 NOT NULL 和 DEFAULT 等属性可能被改变或丢失。

推荐完整写出：

```sql
MODIFY COLUMN nickname VARCHAR(100) NOT NULL DEFAULT '';
```

### <font color="red">5. PRIMARY KEY 和 UNIQUE 不一样</font>

|对比|PRIMARY KEY|UNIQUE|
|---|---|---|
|是否允许重复|不允许|不允许|
|是否允许 NULL|不允许|MySQL 允许 NULL|
|数量|一张表只能有一个主键约束|可以有多个唯一约束|
|作用|唯一标识记录|保证字段值唯一|

### <font color="red">6. DROP 和 ALTER DROP COLUMN 不一样</font>

```sql
DROP TABLE users;
```

删除整张表。

```sql
ALTER TABLE users DROP COLUMN email;
```

只删除表中的 email 字段。

**注意：DROP 操作可能导致数据永久丢失，操作前一定确认对象。**

---

## 七、本节常用 SQL 速查

|操作|SQL|
|---|---|
|创建数据库|`CREATE DATABASE`|
|查看数据库|`SHOW DATABASES`|
|选择数据库|`USE`|
|删除数据库|`DROP DATABASE`|
|创建表|`CREATE TABLE`|
|查看所有表|`SHOW TABLES`|
|查看表结构|`DESC`|
|查看完整建表语句|`SHOW CREATE TABLE`|
|添加字段|`ALTER TABLE ... ADD COLUMN`|
|修改字段|`ALTER TABLE ... MODIFY COLUMN`|
|删除字段|`ALTER TABLE ... DROP COLUMN`|
|重命名字段|`ALTER TABLE ... RENAME COLUMN`|
|删除表|`DROP TABLE`|

---

## 八、本节核心知识回顾

1. DDL 用于定义和管理数据库结构。
    
2. CREATE 创建数据库和表，ALTER 修改表结构，DROP 删除数据库或表。
    
3. PRIMARY KEY 用于唯一标识记录，NOT NULL 限制字段不能为空。
    
4. DEFAULT 设置默认值，AUTO_INCREMENT 自动生成递增数值。
    
5. UNIQUE 保证字段值唯一。
    
6. DESC 查看表结构。
    
7. 修改字段定义时，注意保留原有约束。
    
8. DROP 操作需要谨慎，避免误删数据。
    

**学习进度：** Week5 · 第五课《DDL 数据定义语言》

# 六. DML 数据操作语言
## 一、DML 是什么？

DML（Data Manipulation Language），数据操作语言，用于操作数据表中的记录。

|关键字|作用|使用场景|
|---|---|---|
|INSERT|插入数据|用户注册|
|UPDATE|修改数据|修改用户昵称|
|DELETE|删除数据|删除用户记录|

**区别：DDL 操作表结构，DML 操作表中的数据。**

---

## 二、INSERT：插入数据

### 1. 插入单条数据

基本语法：

```sql
INSERT INTO 表名 (字段1, 字段2)
VALUES (值1, 值2);
```

示例：

```sql
INSERT INTO users (username, nickname, wins, losses)
VALUES ('zhuzhu_demo', '小朱', 10, 3);
```

作用：向 users 表中插入一条用户记录。

### 2. 为什么不需要填写 id？

之前创建 users 表时：

```sql
id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY
```

- AUTO_INCREMENT：自动递增。
    
- PRIMARY KEY：主键，唯一标识一条记录。
    

插入数据时，如果不指定 id，MySQL 会自动生成 ID。

### 3. 插入时使用默认值

如果字段设置了 DEFAULT，插入时可以省略该字段。

例如：

```sql
nickname VARCHAR(50) NOT NULL DEFAULT '',
wins INT UNSIGNED NOT NULL DEFAULT 0
```

插入：

```sql
INSERT INTO users (username)
VALUES ('new_user_demo');
```

MySQL 会自动使用默认值：

- nickname：空字符串。
    
- wins：0。
    

### 4. 一次插入多条数据

```sql
INSERT INTO users (username, nickname, wins, losses)
VALUES
('tom_demo', 'Tom', 8, 5),
('jack_demo', 'Jack', 6, 4),
('alice_demo', 'Alice', 9, 2);
```

一次 SQL 可以插入多条记录。

### ⚠️ INSERT 易错点

1. 字段和值必须一一对应，数量和顺序都要正确。
    
2. 字符串使用英文单引号，例如 `'zhuzhu'`。
    
3. 数字通常不需要引号，例如 `18`。
    
4. 设置了 UNIQUE 的字段不能插入重复值。
    
5. AUTO_INCREMENT 字段通常不需要手动填写。
    
6. 省略字段时，只有在允许 NULL、具有默认值或能够自动生成等情况下，插入才可能成功。
    

---

## 三、UPDATE：修改数据

### 1. 基本语法

```sql
UPDATE 表名
SET 字段名 = 新值
WHERE 条件;
```

- UPDATE：指定要修改的表。
    
- SET：指定要修改的字段和新值。
    
- WHERE：指定需要修改哪些记录。
    

### 2. 修改单个字段

```sql
UPDATE users
SET nickname = '小朱同学'
WHERE username = 'zhuzhu_demo';
```

作用：找到用户名为 zhuzhu_demo 的用户，将昵称修改为小朱同学。

### 3. 同时修改多个字段

```sql
UPDATE users
SET nickname = '小朱同学',
    wins = 11
WHERE username = 'zhuzhu_demo';
```

多个字段之间使用英文逗号分隔。

### ⚠️ UPDATE 易错点

**最重要：不要忘记 WHERE！**

```sql
UPDATE users
SET wins = 0;
```

没有 WHERE 条件，会修改整张表中所有记录的 wins。

```sql
UPDATE users
SET wins = 0
WHERE id = 1;
```

有 WHERE 条件，只修改符合条件的记录。

其他注意事项：

- WHERE 条件可能匹配多条记录，不一定只修改一条。
    
- 如果需要修改单个用户，最好使用唯一标识，例如主键 id。
    
- 修改前可以先用 SELECT 检查 WHERE 条件匹配的记录。
    

---

## 四、DELETE：删除数据

### 1. 基本语法

```sql
DELETE FROM 表名
WHERE 条件;
```

### 2. 删除指定记录

```sql
DELETE FROM users
WHERE username = 'jack_demo';
```

删除 users 表中用户名为 jack_demo 的记录。

### 3. 删除所有记录

```sql
DELETE FROM users;
```

删除 users 表中的所有记录，但保留表结构。

### ⚠️ DELETE 易错点

**DELETE 同样需要特别注意 WHERE！**

```sql
DELETE FROM users;
```

没有 WHERE，会删除整张表中的所有记录。

```sql
DELETE FROM users
WHERE id = 1;
```

只删除 id 为 1 的记录。

删除前建议先执行：

```sql
SELECT * FROM users
WHERE id = 1;
```

确认目标记录正确，再执行 DELETE。

---

## 五、DELETE、DROP、TRUNCATE 的区别

这三个操作容易混淆。

|操作|作用|表结构是否保留|
|---|---|---|
|DELETE|删除记录|保留|
|TRUNCATE TABLE|清空整张表|保留|
|DROP TABLE|删除整张表|不保留|

示例：

```sql
-- 删除指定记录
DELETE FROM users WHERE id = 1;

-- 清空整张表
TRUNCATE TABLE users;

-- 删除整张表
DROP TABLE users;
```

**注意：**

- DELETE 可以使用 WHERE 精确删除记录。
    
- TRUNCATE 不支持 WHERE，会清空整张表。
    
- DROP 删除表结构及其中的数据。
    
- MySQL 中 TRUNCATE 属于 DDL 操作，不是 DML。
    

---

## 六、实际后端开发中的应用

以 Go 用户管理系统为例：

|业务功能|SQL 操作|
|---|---|
|用户注册|INSERT|
|修改用户昵称|UPDATE|
|修改用户密码|UPDATE|
|删除用户账号|DELETE|
|查询用户信息|SELECT（下一课学习）|

之前使用 Go Map：

```go
users["zhuzhu"] = user
```

现在使用 MySQL：

```sql
INSERT INTO users (username, nickname)
VALUES ('zhuzhu', '小朱');
```

两者都是在保存用户数据，但 MySQL 能够持久化保存数据。

---

## 七、本节常用 SQL 速查

|操作|语法|
|---|---|
|插入数据|`INSERT INTO ... VALUES ...`|
|修改数据|`UPDATE ... SET ... WHERE ...`|
|删除数据|`DELETE FROM ... WHERE ...`|
|查询数据|`SELECT ... FROM ...`|

## 八、本节核心知识回顾

1. INSERT 用于插入数据，支持单条和多条插入。
    
2. UPDATE 使用 SET 指定修改内容，使用 WHERE 筛选目标记录。
    
3. DELETE 用于删除记录，WHERE 可以指定删除范围。
    
4. AUTO_INCREMENT 可以自动生成递增 ID。
    
5. DEFAULT 可以在插入时提供默认值。
    
6. DELETE 删除记录，DROP 删除整张表，TRUNCATE 清空整张表。
    

### ⚠️ 必须牢记的三个易错点

1. INSERT：字段和值必须一一对应，顺序不能错。
    
2. UPDATE：忘记 WHERE，可能修改整张表。
    
3. DELETE：忘记 WHERE，可能删除整张表的全部记录。
    

**学习进度：** Week5 · 第六课《DML 数据操作语言》

# 七.DQL 数据查询语言
## 一、DQL 是什么？

DQL（Data Query Language），数据查询语言，主要用于从数据表中查询数据。

核心关键字：`SELECT`

实际应用：

- 用户登录：根据用户名查询用户。
    
- 获取用户信息：根据用户 ID 查询。
    
- 商品搜索：根据商品名称查询。
    
- 排行榜：根据分数排序查询。
    
- 分页展示：限制每次返回的数据数量。
    

---

## 二、SELECT：查询数据

### 1. 查询指定字段

```sql
SELECT username, nickname, wins
FROM users;
```

查询 users 表中的用户名、昵称和胜场数。

### 2. 查询所有字段

```sql
SELECT *
FROM users;
```

`*` 表示所有字段。

**注意：实际开发中，建议明确指定需要的字段，避免查询不必要的数据。**

---

## 三、WHERE：条件查询

WHERE 用于筛选符合条件的记录。

基本语法：

```sql
SELECT 字段名
FROM 表名
WHERE 条件;
```

### 1. 常用比较运算符

|运算符|含义|
|---|---|
|`=`|等于|
|`!=` 或 `<>`|不等于|
|`>`|大于|
|`<`|小于|
|`>=`|大于等于|
|`<=`|小于等于|

示例：

```sql
SELECT *
FROM users
WHERE wins >= 8;
```

查询胜场数大于等于 8 的用户。

### 2. 逻辑运算符

|运算符|含义|
|---|---|
|AND|并且，所有条件都满足|
|OR|或者，满足其中一个条件即可|
|NOT|逻辑取反|

示例：

```sql
-- 胜场数 >= 8，并且败场数 < 5
SELECT *
FROM users
WHERE wins >= 8 AND losses < 5;

-- 胜场数 >= 10，或者败场数 < 5
SELECT *
FROM users
WHERE wins >= 10 OR losses < 5;
```

### ⚠️ 易错点

AND 的优先级高于 OR。

多个逻辑条件混用时，建议使用括号明确执行顺序。

```sql
SELECT *
FROM users
WHERE (wins >= 10 OR losses < 5)
AND id = 1;
```

### 3. IN：判断是否属于某个集合

```sql
SELECT *
FROM users
WHERE id IN (1, 2, 3);
```

查询 ID 为 1、2、3 的用户。

`NOT IN` 表示排除指定集合中的值。

### 4. BETWEEN：范围查询

```sql
SELECT *
FROM users
WHERE wins BETWEEN 5 AND 10;
```

查询胜场数在 5 到 10 之间的用户。

**注意：BETWEEN 包含两端边界，相当于** `**wins >= 5 AND wins <= 10**`**。**

### 5. LIKE：模糊查询

用于按照字符串的部分内容进行匹配。

|写法|含义|
|---|---|
|`'zh%'`|以 zh 开头|
|`'%zh'`|以 zh 结尾|
|`'%zh%'`|包含 zh|
|`'zh___'`|以 zh 开头，后面恰好三个字符|

通配符：

- `%`：任意数量的字符，包括零个字符。
    
- `_`：恰好一个字符。
    

示例：

```sql
SELECT *
FROM users
WHERE username LIKE 'zh%';
```

查询用户名以 zh 开头的用户。

### 6. NULL 查询

NULL 表示没有值、未知值或缺失值。

判断为空：

```sql
SELECT *
FROM users
WHERE email IS NULL;
```

判断不为空：

```sql
SELECT *
FROM users
WHERE email IS NOT NULL;
```

**⚠️ 易错点：不能使用** `**= NULL**` **判断 NULL，必须使用** `**IS NULL**` **或** `**IS NOT NULL**`**。**

---

## 四、ORDER BY：排序

用于按照指定字段对查询结果进行排序。

基本语法：

```sql
SELECT *
FROM users
ORDER BY 字段名 排序方式;
```

|排序方式|含义|
|---|---|
|ASC|升序，从小到大|
|DESC|降序，从大到小|

### 1. 升序

```sql
SELECT *
FROM users
ORDER BY wins ASC;
```

### 2. 降序

```sql
SELECT *
FROM users
ORDER BY wins DESC;
```

例如：查询胜场数排行榜。

### 3. 多字段排序

```sql
SELECT *
FROM users
ORDER BY wins DESC, losses ASC;
```

先按照胜场数降序排列，胜场数相同时，再按照败场数升序排列。

**⚠️ 易错点：ORDER BY 默认升序 ASC，排行榜通常需要使用 DESC。**

---

## 五、LIMIT：限制查询数量

用于限制查询结果返回的记录数量。

### 1. 基本用法

```sql
SELECT *
FROM users
ORDER BY wins DESC
LIMIT 5;
```

按照胜场数降序排列，只返回前 5 条记录。

### 2. 分页查询

语法：

```sql
LIMIT offset, count;
```

- offset：跳过的记录数量。
    
- count：返回的记录数量。
    

示例：

```sql
-- 第一页
SELECT * FROM users LIMIT 0, 10;

-- 第二页
SELECT * FROM users LIMIT 10, 10;

-- 第三页
SELECT * FROM users LIMIT 20, 10;
```

也可以写成：

```sql
SELECT * FROM users
LIMIT 10 OFFSET 10;
```

### 3. Go 后端中的分页计算

假设前端传入页码 page 和每页数量 pageSize：

```go
offset := (page - 1) * pageSize
```

然后将 offset 和 pageSize 作为 SQL 查询参数，实现分页。

**⚠️ 易错点：LIMIT 中的 offset 是跳过的记录数，不是页码。**

---

## 六、组合查询

实际开发中，通常需要组合多个查询条件。

例如：查询胜场数大于等于 5 的用户，按照胜场数从高到低排列，只返回前 10 名。

```sql
SELECT id, username, nickname, wins
FROM users
WHERE wins >= 5
ORDER BY wins DESC
LIMIT 10;
```

各部分作用：

|SQL 部分|作用|
|---|---|
|SELECT|指定查询字段|
|FROM|指定数据表|
|WHERE|筛选条件|
|ORDER BY|排序|
|LIMIT|限制返回数量|

**记住：不是每条 SQL 都必须包含所有部分，根据实际需求选择。**

---

## 七、本节常见易错点汇总

|易错点|正确理解|
|---|---|
|无脑使用 SELECT *|尽量明确指定需要的字段|
|AND、OR 混用|AND 优先级更高，建议加括号|
|LIKE 通配符混淆|`%` 任意数量，`_` 恰好一个|
|使用 = NULL|必须使用 IS NULL|
|排行榜使用默认排序|需要降序时使用 DESC|
|BETWEEN 边界理解错误|包含起始值和结束值|
|LIMIT 把页码当 offset|offset 是跳过的记录数量|

---

## 八、本节核心知识速查

|关键字|作用|
|---|---|
|SELECT|查询字段|
|FROM|指定数据表|
|WHERE|条件筛选|
|AND / OR / NOT|逻辑判断|
|IN|集合匹配|
|BETWEEN|范围查询|
|LIKE|模糊查询|
|IS NULL|判断是否为空|
|ORDER BY|排序|
|LIMIT|限制返回数量|

### 本节必须掌握

1. 能够查询指定字段和全部字段。
    
2. 能够使用 WHERE 进行条件筛选。
    
3. 能够使用 AND、OR 组合条件。
    
4. 理解 IN、BETWEEN、LIKE 的用法。
    
5. 正确判断 NULL。
    
6. 能够使用 ORDER BY 排序。
    
7. 能够使用 LIMIT 实现分页查询。
    

# 八.JOIN 多表查询
## 一、为什么需要多表查询？

实际开发中，不同类型的数据通常存放在不同的数据表中。

例如围棋平台：

**users 用户表**

|id|username|
|---|---|
|1|zhuzhu|
|2|tom|
|3|jack|

**game_records 对局记录表**

|id|user_id|opponent|result|
|---|---|---|---|
|1|1|Tom|win|
|2|1|Jack|loss|
|3|2|Alice|win|

其中：

- `users.id`：用户表的主键。
    
- `game_records.user_id`：记录所属用户的 ID。
    
- 一个用户可以有多条对局记录。
    

这种关系叫作**一对多关系（One-to-Many）**。

**JOIN 的作用：根据不同表之间的关联条件，将多张表的数据组合起来查询。**

---

## 二、INNER JOIN：内连接

### 1. 基本语法

```sql
SELECT 字段
FROM 表1
INNER JOIN 表2
ON 连接条件;
```

关键字说明：

|关键字|作用|
|---|---|
|FROM|指定第一张表|
|INNER JOIN|连接第二张表|
|ON|指定两张表的关联条件|

### 2. 实际示例

查询每场比赛对应的用户名、对手和比赛结果：

```sql
SELECT users.username,
       game_records.opponent,
       game_records.result
FROM users
INNER JOIN game_records
ON users.id = game_records.user_id;
```

其中：

```sql
ON users.id = game_records.user_id
```

表示通过用户 ID 将两张表中的记录匹配起来。

### 3. INNER JOIN 的特点

**只返回两张表中能够匹配成功的记录。**

例如，用户 jack 没有任何对局记录，那么使用 INNER JOIN 查询时，jack 不会出现在结果中。

---

## 三、LEFT JOIN：左连接

### 1. 基本语法

```sql
SELECT 字段
FROM 表1
LEFT JOIN 表2
ON 连接条件;
```

### 2. 实际示例

查询所有用户及其对局记录：

```sql
SELECT users.username,
       game_records.opponent,
       game_records.result
FROM users
LEFT JOIN game_records
ON users.id = game_records.user_id;
```

如果某个用户没有对局记录，也会出现在查询结果中：

|username|opponent|result|
|---|---|---|
|zhuzhu|Tom|win|
|zhuzhu|Jack|loss|
|tom|Alice|win|
|jack|NULL|NULL|

### 3. LEFT JOIN 的特点

**保留左边表的全部记录。**

- 右表存在匹配记录：正常显示。
    
- 右表没有匹配记录：右表对应字段显示 NULL。
    

---

## 四、INNER JOIN 和 LEFT JOIN 的区别

|对比|INNER JOIN|LEFT JOIN|
|---|---|---|
|中文|内连接|左连接|
|左表记录|只保留匹配成功的|全部保留|
|右表无匹配记录|不显示|显示 NULL|
|常见用途|查询有对局记录的用户|查询所有用户及其对局记录|

记忆方法：

- INNER JOIN：只要匹配成功的。
    
- LEFT JOIN：左表全部保留。
    

### RIGHT JOIN：右连接

```sql
SELECT *
FROM users
RIGHT JOIN game_records
ON users.id = game_records.user_id;
```

作用：保留右表中的全部记录，没有匹配的左表字段显示 NULL。

**注意：实际开发中 LEFT JOIN 更常见，很多 RIGHT JOIN 可以通过交换左右表改写为 LEFT JOIN。**

---

## 五、表别名：AS

### 1. 什么是表别名？

给表起一个简短的名字，避免每次都写完整表名。

示例：

```sql
SELECT u.username, g.opponent, g.result
FROM users AS u
INNER JOIN game_records AS g
ON u.id = g.user_id;
```

这里：

- `users AS u`：将 users 简写为 u。
    
- `game_records AS g`：将 game_records 简写为 g。
    

因此：

```sql
u.username
```

等价于：

```sql
users.username
```

### 2. 使用别名的好处

1. SQL 语句更加简洁。
    
2. 不同表存在相同字段名时，可以明确字段所属的表。
    

**⚠️ 易错点：**

多表查询时，建议使用 `表别名.字段名`。

例如：

```sql
u.id
g.id
```

不要直接写 `id`，否则可能出现字段名不明确的问题。

---

## 六、JOIN + WHERE：多表条件查询

JOIN 可以与之前学过的 WHERE 一起使用。

例如：查询小朱的所有对局记录。

```sql
SELECT u.username,
       g.opponent,
       g.result
FROM users AS u
INNER JOIN game_records AS g
ON u.id = g.user_id
WHERE u.username = 'zhuzhu';
```

### ON 和 WHERE 的区别

|关键字|作用|
|---|---|
|ON|指定两张表如何关联|
|WHERE|筛选查询结果|

例如：

```sql
ON u.id = g.user_id
```

负责建立两张表的关联。

```sql
WHERE u.username = 'zhuzhu'
```

负责筛选用户名为 zhuzhu 的记录。

**⚠️ 易错点：**

LEFT JOIN 中，如果在 WHERE 中对右表字段进行条件筛选，可能会过滤掉右表为 NULL 的记录，导致原本需要保留的左表记录消失。

所以要注意 ON 和 WHERE 的使用位置。

---

## 七、外键（Foreign Key）

### 1. 什么是外键？

外键是一种数据库约束，用于建立表之间的引用关系，保证引用数据的有效性。

例如：

- `users.id` 是主键。
    
- `game_records.user_id` 是外键。
    
- `game_records.user_id` 引用 `users.id`。
    

这样可以防止对局记录引用不存在的用户。

### 2. 创建外键

```sql
CREATE TABLE game_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    opponent VARCHAR(50) NOT NULL,
    result VARCHAR(10) NOT NULL,

    CONSTRAINT fk_game_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
);
```

新增部分解释：

|语法|作用|
|---|---|
|CONSTRAINT|定义约束|
|fk_game_user|外键约束名称|
|FOREIGN KEY|指定外键字段|
|REFERENCES|指定引用的表和字段|

### 3. 外键和 JOIN 的区别

|外键|JOIN|
|---|---|
|数据库约束|SQL 查询方式|
|保证引用关系有效|组合多张表的数据|
|主要用于数据完整性|主要用于多表查询|

**⚠️ 易错点：**

外键不等于 JOIN。

即使没有设置外键，只要两张表存在对应字段，也可以使用 JOIN 查询。

外键字段与被引用字段的数据类型必须兼容，整数类型还要注意 UNSIGNED 等属性。

---

## 八、常用 SQL 速查

### 1. 内连接

```sql
SELECT *
FROM users AS u
INNER JOIN game_records AS g
ON u.id = g.user_id;
```

### 2. 左连接

```sql
SELECT *
FROM users AS u
LEFT JOIN game_records AS g
ON u.id = g.user_id;
```

### 3. 右连接

```sql
SELECT *
FROM users AS u
RIGHT JOIN game_records AS g
ON u.id = g.user_id;
```

### 4. 多表条件查询

```sql
SELECT u.username, g.opponent
FROM users AS u
INNER JOIN game_records AS g
ON u.id = g.user_id
WHERE g.result = 'win';
```

---

## 九、本节重点与易错点总结

### 必须掌握的知识

1. JOIN 用于关联多张表的数据。
    
2. INNER JOIN 只返回匹配成功的记录。
    
3. LEFT JOIN 保留左表全部记录，没有匹配时右表显示 NULL。
    
4. RIGHT JOIN 保留右表全部记录。
    
5. AS 用于设置表别名。
    
6. ON 指定连接条件，WHERE 筛选查询结果。
    
7. 外键用于建立引用关系，保证数据完整性。
    

### ⚠️ 高频易错点

|易错点|正确理解|
|---|---|
|INNER JOIN 和 LEFT JOIN 混淆|前者只保留匹配记录，后者保留左表全部记录|
|忘记 ON 连接条件|需要明确两张表如何关联|
|多表查询直接写 id|使用 u.id、g.id 明确字段来源|
|混淆 ON 和 WHERE|ON 负责关联，WHERE 负责筛选|
|认为外键就是 JOIN|外键是约束，JOIN 是查询|
|认为没有外键就不能 JOIN|没有外键也可以进行 JOIN|



# 九.数据库设计范式
## 一、为什么需要数据库范式？

数据库范式（Normal Form）是一系列数据库设计规则，用于规范表结构，减少数据冗余，避免数据异常。

### 1. 数据冗余

相同的信息被重复存储。

例如，一个学生选修多门课程，学生姓名就会在多条记录中重复出现。

### 2. 数据异常

不合理的表结构可能产生三种问题：

|类型|含义|举例|
|---|---|---|
|插入异常|无法单独插入某类数据|没有学生选课，就无法保存新课程|
|更新异常|同一信息需要修改多处|老师改名，需要修改多条记录|
|删除异常|删除一条记录时意外丢失其他信息|删除最后一名选课学生时，课程信息也丢失|

数据库范式就是为了减少这些问题。

---

## 二、第一范式：1NF

### 1. 核心要求

**每个字段中的数据必须具有原子性，即一个字段存储一个独立的数据项。**

不合理的设计：

|学号|姓名|选修课程|
|---|---|---|
|1001|小朱|Go、MySQL、C语言|
|1002|小王|Go、Java|

选修课程字段存储了多个独立的数据项，不符合原子性要求。

修改后：

|学号|姓名|选修课程|
|---|---|---|
|1001|小朱|Go|
|1001|小朱|MySQL|
|1001|小朱|C语言|
|1002|小王|Go|
|1002|小王|Java|

### 2. 实际开发应用

用户和兴趣爱好可以拆成两张表：

**users 表**

|id|username|
|---|---|
|1|zhuzhu|

**user_hobbies 表**

|user_id|hobby|
|---|---|
|1|跑步|
|1|羽毛球|
|1|乒乓球|

这样每个字段都存储独立的数据项。

**记忆：1NF = 原子性，不在一个字段中存储多个独立数据项。**

---

## 三、第二范式：2NF

### 1. 核心要求

1. 首先满足 1NF。
    
2. 每个非主属性都必须完全依赖于候选键，不能只依赖复合候选键的一部分。
    

### 2. 先理解两个概念

- 主属性：属于至少一个候选键的属性。
    
- 非主属性：不属于任何候选键的属性。
    

候选键：能够唯一确定一条记录的最小字段组合。

完全依赖：一个属性必须依赖复合键的全部字段，不能只依赖其中一部分。

### 3. 部分函数依赖

假设有一张选课表：

|学号|课程编号|学生姓名|课程名称|成绩|
|---|---|---|---|---|
|1001|C01|小朱|Go|90|
|1001|C02|小朱|MySQL|95|
|1002|C01|小王|Go|85|

假设一名学生可以选修多门课程，一门课程可以被多名学生选修。

联合主键（候选键）：

`(学号, 课程编号)`

依赖关系：

```
学号 → 学生姓名

课程编号 → 课程名称

(学号, 课程编号) → 成绩
```

问题：

- 学生姓名只依赖学号。
    
- 课程名称只依赖课程编号。
    
- 成绩依赖学号和课程编号的组合。
    

学生姓名和课程名称只依赖联合键的一部分，这叫作**部分函数依赖**。

因此不满足 2NF。

### 4. 解决方法：拆分数据表

**students 学生表**

|学号（主键）|学生姓名|
|---|---|
|1001|小朱|
|1002|小王|

**courses 课程表**

|课程编号（主键）|课程名称|
|---|---|
|C01|Go|
|C02|MySQL|

**student_course 选课表**

|学号|课程编号|成绩|
|---|---|---|
|1001|C01|90|
|1001|C02|95|
|1002|C01|85|

这样就消除了非主属性对候选键的部分依赖。

**记忆：2NF = 消除部分依赖，非主属性必须完全依赖候选键。**

---

## 四、第三范式：3NF

### 1. 核心要求

1. 首先满足 2NF。
    
2. 消除非主属性对候选键的传递依赖。
    

### 2. 什么是传递依赖？

一个属性通过另一个非主属性间接依赖于候选键。

例如：

|学号（主键）|学生姓名|学院编号|学院名称|
|---|---|---|---|
|1001|小朱|A01|计算机学院|
|1002|小王|A01|计算机学院|
|1003|小李|B01|数学学院|

依赖关系：

```
学号 → 学院编号

学院编号 → 学院名称

学号 → 学院名称
```

学院名称通过学院编号间接依赖于学号。

这就是传递依赖。

如果学院改名，就需要修改学生表中的多条记录。

### 3. 解决方法：拆分数据表

**students 学生表**

|学号|学生姓名|学院编号|
|---|---|---|
|1001|小朱|A01|
|1002|小王|A01|
|1003|小李|B01|

**colleges 学院表**

|学院编号|学院名称|
|---|---|
|A01|计算机学院|
|B01|数学学院|

学院名称只保存一份，修改时只需要修改学院表。

**记忆：3NF = 消除非主属性对候选键的传递依赖。**

---

## 五、BCNF：巴斯-科德范式

### 1. 核心要求

对于每一个非平凡函数依赖 X → Y，X 都必须是超键。

通俗理解：

**能够决定其他字段的字段或字段组合，必须能够唯一确定整条记录。**

### 2. 先理解超键

超键：能够唯一确定一条记录的字段或字段组合。

例如：

一张用户表中，id 能唯一确定一名用户。

那么：

- id 是超键。
    
- (id, username) 也是超键。
    
- 但 (id, username) 不是候选键，因为它不是最小的。
    

### 3. 实际例子

假设有一张教师授课表：

|学生|课程|教师|
|---|---|---|
|小朱|Go|张老师|
|小朱|MySQL|李老师|
|小王|Go|张老师|

业务规则：

1. 一个学生可以选修多门课程。
    
2. 每门课程只有一位固定教师。
    
3. 同一名学生同一门课程只能选一次。
    

依赖关系：

```
(学生, 课程) → 教师

课程 → 教师
```

候选键：

`(学生, 课程)`

但是课程不能唯一确定整条记录，因为同一门课程可以被多个学生选修。

所以课程不是超键。

而课程又能够决定教师，因此不满足 BCNF。

### 4. 解决方法：拆分数据表

**student_courses 表**

|学生|课程|
|---|---|
|小朱|Go|
|小朱|MySQL|
|小王|Go|

**course_teachers 表**

|课程|教师|
|---|---|
|Go|张老师|
|MySQL|李老师|

这样课程与教师的对应关系单独存储。

**记忆：BCNF = 每个非平凡函数依赖的决定因素都必须是超键。**

---

## 六、四种范式的核心区别

|范式|核心要求|解决的问题|
|---|---|---|
|1NF|字段具有原子性|一个字段存储多个独立数据项|
|2NF|消除部分依赖|非主属性只依赖联合键的一部分|
|3NF|消除传递依赖|非主属性间接依赖候选键|
|BCNF|决定因素必须是超键|进一步消除函数依赖异常|

记忆口诀：

- 1NF：字段原子化。
    
- 2NF：消除部分依赖。
    
- 3NF：消除传递依赖。
    
- BCNF：决定因素必须是超键。
    

---

## 七、容易混淆的概念对比

### 1. 部分依赖 vs 传递依赖

|对比|部分依赖|传递依赖|
|---|---|---|
|发生场景|复合候选键|属性之间存在间接依赖|
|依赖关系|只依赖复合键的一部分|通过其他属性间接依赖候选键|
|违反范式|2NF|3NF|

部分依赖示例：

```
(学号, 课程编号) → 成绩

学号 → 学生姓名
```

学生姓名只依赖学号，没有依赖完整的复合键。

传递依赖示例：

```
学号 → 学院编号

学院编号 → 学院名称
```

学院名称通过学院编号间接依赖学号。

### 2. 候选键 vs 主键 vs 超键

|概念|含义|
|---|---|
|超键|能够唯一确定一条记录的字段组合|
|候选键|最小的超键|
|主键|从候选键中选出的一个作为主要标识|

关系：

```
候选键 ⊂ 超键

主键是候选键中的一个
```

例如：

|id|username|
|---|---|
|1|zhuzhu|
|2|tom|

假设 id 和 username 都唯一：

- id 是候选键。
    
- username 也是候选键。
    
- id 和 username 组合也是超键，但不是候选键。
    
- 如果选择 id 作为主要标识，那么 id 就是主键。
    

### 3. 3NF vs BCNF

|对比|3NF|BCNF|
|---|---|---|
|严格程度|相对宽松|更严格|
|核心要求|消除非主属性的传递依赖|每个决定因素都必须是超键|
|关系|较低级范式|高于 3NF|

**重要：满足 BCNF 一定满足 3NF，但满足 3NF 不一定满足 BCNF。**

### 4. 外键 vs 主键

|对比|主键 PRIMARY KEY|外键 FOREIGN KEY|
|---|---|---|
|作用|唯一标识记录|建立引用关系|
|是否允许重复|不允许|可以|
|是否允许 NULL|不允许|取决于字段约束|
|主要用途|标识数据|保证引用关系有效|

---

## 八、实际开发中的应用

以 Go 用户管理系统为例：

**users 用户表**

|id|username|nickname|
|---|---|---|
|1|zhuzhu|小朱|
|2|tom|Tom|

**orders 订单表**

|id|user_id|amount|
|---|---|---|
|1|1|99.00|
|2|1|199.00|
|3|2|59.00|

用户信息放在 users 表，订单信息放在 orders 表。

orders 通过 user_id 关联 users。

需要同时查询用户名和订单时：

```sql
SELECT u.username, o.amount
FROM users AS u
INNER JOIN orders AS o
ON u.id = o.user_id;
```

这体现了数据库设计范式和 JOIN 的配合：

1. 合理拆分数据表，减少不必要的冗余。
    
2. 通过主键、外键等建立数据之间的关系。
    
3. 需要联合查询时使用 JOIN。
    

### 注意：实际开发不一定追求最高范式

有时为了业务需求和查询效率，会有意保留部分数据冗余。

例如订单保存下单时的商品名称、价格和收货地址，作为历史快照。

这不应该简单地视为设计错误。

---

## 九、本节核心知识回顾

1. 数据库范式用于规范表结构，减少冗余和数据异常。
    
2. 1NF：每个字段存储一个独立数据项。
    
3. 2NF：消除非主属性对候选键的部分依赖。
    
4. 3NF：消除非主属性对候选键的传递依赖。
    
5. BCNF：每个非平凡函数依赖的决定因素必须是超键。
    
6. 部分依赖与复合候选键有关，传递依赖与间接依赖有关。
    
7. 候选键是最小超键，主键是选定的候选键。
    
8. BCNF 比 3NF 更严格。
    
9. 实际开发需要平衡规范化、查询效率和业务需求。
    

# 十、Go + MySQL：database/sql
