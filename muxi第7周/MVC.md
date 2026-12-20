## 第七周 MVC 和 GORM 目录

1. [MVC 的概念与作用](#lesson-1)
2. [MVC 职责划分与 Go 项目结构](#lesson-2)
3. [ORM、GORM 与 MySQL 连接](#lesson-3)
4. [GORM Model 与数据表映射](#lesson-4)
5. [GORM CRUD（一）数据查询](#lesson-5)
6. [GORM CRUD（二）新增、修改与删除](#lesson-6)
7. [GORM 关联关系（一）一对多与 Belongs To](#lesson-7)
8. [GORM 关联关系（二）一对一与多对多](#lesson-8)
9. [GORM 关联操作 Association Mode](#lesson-9)
10. [需求分析、ER 图、UML 与 MVC 项目设计](#lesson-10)


<a name="lesson-1"></a>

## 第 1 课：MVC 是什么？为什么后端项目需要 MVC？
### 一句话
model+controller+view,将一整个后端功能拆成几个部分，即职责分开
### 解决什么问题
所有的代码都堆在一个函数里，改一个功能，可能要改很多代码，而且还不好定位。方便共同开发与维护，将功能分开，需要修改的只改那一部分就行。
### 用自己的话讲
在实际开发中，并不只是这三层。由于web的存在，还加上有router层,再分出service层。router层即处理请求，指明需要什么函数去处理；controller要去处理请求，与http和gin框架相关的都交由它；service即业务处理，通俗一点就是要求：如果什么，就怎么做，所以涉及到if语句都交由service。简单讲就是一个系统为了实现具体业务目标，需要遵循的规则和处理流程;model即数据模型，只负责数据的拿取，修改，等与数据相关的内容（之前说的“Model / 数据访问层”是合并式说法。引入 Repository 后：Model 只描述数据结构，Repository 负责数据库访问，MySQL 负责真正存储。）


围棋系统的上报赛果功能：

|层|负责什么|
|---|---|
|Router|`r.POST("/pose", checkKey, ctrl.PoseRecord)`|
|Middleware|`checkKey` 校验内部服务密钥（不变）|
|Controller|解析 JSON，调用 Service，返回状态码|
|Service|去重、用户存在性、结果/目差规则、更新战绩、保存记录|
|Model / 数据访问|`GameExists`、`GetUserByID`、`SaveUser`、`SaveGame`|

**Controller：**
```go
func PoseRecord(c *gin.Context) {
    var game GameRecord
    if err := c.ShouldBindJSON(&game); err != nil {
        c.JSON(400, gin.H{"message": "JSON解析错误"})
        return
    }

    if err := service.ReportGame(game); err != nil {
        c.JSON(statusOf(err), gin.H{"message": err.Error()})
        return
    }
    c.JSON(200, gin.H{"message": "赛果上报成功"})
}
```
**Service：**
```go
func ReportGame(game GameRecord) error {
    if GameExists(game.GameID) {
        return ErrGameExists
    }

    black, ok := GetUserByID(game.BlackID)
    if !ok {
        return ErrUserNotFound
    }
    white, ok := GetUserByID(game.WhiteID)
    if !ok {
        return ErrUserNotFound
    }

    switch game.Result {
    case "black_win":
        if game.Margin <= 0 {
            return ErrMargin
        }
        black.Wins++
        white.Losses++
    case "white_win":
        if game.Margin <= 0 {
            return ErrMargin
        }
        white.Wins++
        black.Losses++
    case "draw":
        if game.Margin != 0 {
            return ErrMargin
        }
    default:
        return ErrInvalidResult
    }

    SaveUser(black)
    SaveUser(white)
    SaveGame(game)
    return nil
}
```
**数据访问层：**
```go
func GameExists(gameID string) bool {
    return gameIDs[gameID]
}

func SaveUser(u User) {
    users[u.ID] = u
}

func SaveGame(game GameRecord) {
    gameIDs[game.GameID] = true
    gameRecords = append(gameRecords, game)
}
```
router层就是最后的`r.POST("/pose",poseRecord)`
### 易错点
- 每一层之间并不是属于关系，而是调用关系
- 结构并不是一层不变的，要随实际开发情况及时调整
- 业务逻辑层尽量不要直接依赖gin的(c *gin.Context), 以后有的调用可能不经过gin框架和http请求，方便复用
- 在传统的MVC中，view负责生成HTML;但在前后端分离项目中，无需管view,只要返回JSON就好，所以后端文件夹里无需一定有view文件



<a name="lesson-2"></a>

## 第二课：MVC 的职责划分与 Go 项目结构
### 一句话
又引入了Repository和DAO,但在一个项目里，二者的职责其实有重叠，在不用的项目中，应该根据约定去使用相应的结构
### 解决什么问题
依旧是把职责拆的更细，防止随着功能地增多，项目的变大，让一个职责的代码变得过于冗长
### 用自己的话讲
1. model,repository,mysql的关系：在一个具体的业务中，model只负责go程序中的数据模型;repository封装了数据访问操作,它从mysql中拿出数据，然后转成结构体（也可是别的类型）的model,通过go程序修改后，再用SQL将改后的数据放回mysql
2. repository和DAO的区别：前者更接近业务层，后者更接近数据层（负责数据库的增删查改），如果一个项目中，两者均存在，前者调用后者
3. 有的service层包含了repository的功能，即数据访问，拆分过后，service就不负责数据访问的具体操作，需要用到数据库时，将请求发给repository，再等待响应
### 例子

![Go 后端项目各层的名称与职责](assets/Pasted%20image%2020261216100214.png)

本周图书管理系统的目录：

```text
book-management/
│
├── main.go
│
├── router/
│   └── router.go
│
├── controller/
│   ├── user.go
│   ├── book.go
│   └── borrow.go
│
├── service/
│   ├── user.go
│   ├── book.go
│   └── borrow.go
│
├── repository/
│   ├── user.go
│   ├── book.go
│   └── borrow.go
│
├── model/
│   ├── user.go
│   ├── book.go
│   └── borrow.go
│
├── middleware/
│   └── auth.go
│
└── database/
    └── mysql.go
```

### 易错点



<a name="lesson-3"></a>

# 第 3 课：ORM 是什么？GORM 是什么？如何连接 MySQL？
## 一、ORM 是什么？

ORM 全称 **Object Relational Mapping（对象关系映射）**。

它是一种技术思想，核心是建立程序中的对象与关系型数据库之间的映射关系。

在 Go 中，主要通过结构体实现这种映射。

例如：

```
type Book struct {
    ID     uint
    Name   string
    Author string
    Stock  int
}
```

对应关系：

|Go|MySQL|
|---|---|
|Book 结构体|books 数据表|
|ID|id 字段|
|Name|name 字段|
|Author|author 字段|
|Stock|stock 字段|
|一个 Book 实例|一条图书记录|

### ORM 的作用

1. 简化 SQL 编写。
    
2. 自动完成数据库记录与 Go 结构体之间的数据映射。
    
3. 封装常见数据库操作。
    
4. 减少重复代码，提高开发效率。
    

**注意：**

- ORM 不是数据库。
    
- ORM 不会让 SQL 消失。
    
- 复杂查询仍然可能需要使用原生 SQL。
    
- ORM 是提高开发效率的工具，不是 SQL 的替代品。
    

## 二、GORM 是什么？

GORM 是 Go 语言中常用的 ORM 框架。

主要功能：

- 连接数据库。
    
- 定义数据模型。
    
- 创建数据表。
    
- 增删改查。
    
- 表关联操作。
    
- 事务处理。
    

### GORM 与 MySQL 的关系

|名称|作用|
|---|---|
|Go|编写后端程序的语言|
|GORM|Go 操作数据库的 ORM 框架|
|MySQL|真正存储数据的数据库|
|SQL|与关系型数据库交互的语言|

工作流程：

```
Go 后端程序
     ↓
   GORM
     ↓
database/sql
     ↓
MySQL Driver
     ↓
   MySQL
```

GORM 底层仍然使用 Go 标准库 `database/sql` 管理数据库连接。

因此，之前学习的 `database/sql` 并没有失去作用。

## 三、GORM 的安装

需要安装两个依赖：

```
go get gorm.io/gorm
go get gorm.io/driver/mysql
```

| 依赖                   | 作用               |
| -------------------- | ---------------- |
| gorm.io/gorm         | GORM 核心库         |
| gorm.io/driver/mysql | GORM 的 MySQL 适配器 |

两者配合使用，让 GORM 能够操作 MySQL。

## 四、DSN 数据库连接字符串

DSN 全称 **Data Source Name（数据源名称）**。

它是一段描述数据库连接信息的字符串。

例如：

```
dsn := "<DB_USER>:<DB_PASSWORD>@tcp(127.0.0.1:3306)/go_platform?charset=utf8mb4&parseTime=True&loc=Local"
```

各部分含义：

|内容|含义|
|---|---|
|`<DB_USER>`|MySQL 用户名|
|`<DB_PASSWORD>`|MySQL 密码|
|127.0.0.1|数据库地址|
|3306|数据库端口|
|go_platform|数据库名称|
|charset=utf8mb4|字符集|
|parseTime=True|将数据库时间类型解析为 Go 时间类型|
|loc=Local|使用本地时区解析时间|

不需要死记整条 DSN，但要能看懂各部分的作用。

## 五、GORM 连接 MySQL

### 1. 初始化 GORM

核心代码：

```
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
```

涉及两个函数：

**mysql.Open(dsn)**

负责创建 GORM 所需的 MySQL 方言配置。

**gorm.Open()**

负责初始化 GORM 数据库操作对象。

返回值：

|返回值|类型|作用|
|---|---|---|
|db|*gorm.DB|GORM 数据库操作对象|
|err|error|错误信息|

其中 `*gorm.DB` 是后续使用 GORM 操作数据库的核心对象。

### 2. 获取底层数据库连接池

```
sqlDB, err := db.DB()
```

这里涉及两个不同的类型：

|对象|类型|作用|
|---|---|---|
|db|*gorm.DB|GORM 数据库操作对象|
|sqlDB|*sql.DB|Go 标准库提供的数据库连接池对象|

GORM 底层依赖 `database/sql`，因此可以通过 `db.DB()` 获取底层连接池。

### 3. 检查数据库连接

```
err = sqlDB.Ping()
if err != nil {
    log.Fatal(err)
}
```

`Ping()` 用于检查数据库连接是否可用。

GORM 默认会在初始化时进行自动 Ping（除非关闭自动检查），也可以通过 `sqlDB.Ping()` 主动检查。

### 4. 关闭连接池

```
defer sqlDB.Close()
```

`defer` 是 Go 的延迟执行机制。

表示在当前函数即将结束时执行 `sqlDB.Close()`。

实际后端服务中，应在服务生命周期结束时关闭连接池，而不是每次 HTTP 请求结束时关闭。

## 六、完整连接示例

```
package main

import (
    "log"

    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

func main() {
    dsn := "<DB_USER>:<DB_PASSWORD>@tcp(127.0.0.1:3306)/go_platform?charset=utf8mb4&parseTime=True&loc=Local"

    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("数据库初始化失败：", err)
    }

    sqlDB, err := db.DB()
    if err != nil {
        log.Fatal("获取数据库连接池失败：", err)
    }

    defer sqlDB.Close()

    if err := sqlDB.Ping(); err != nil {
        log.Fatal("数据库连接测试失败：", err)
    }

    log.Println("MySQL 连接成功！")
}
```

注意：实际使用时需要将 DSN 中的密码替换为自己的 MySQL 密码。

## 七、本节核心知识点

|知识点|掌握要求|
|---|---|
|ORM|理解对象关系映射思想|
|GORM|理解框架作用及定位|
|GORM 依赖|能独立安装两个依赖|
|DSN|能看懂连接参数|
|mysql.Open()|知道其作用|
|gorm.Open()|理解初始化过程|
|*gorm.DB|知道其用途|
|db.DB()|能获取底层连接池|
|Ping()|能检查数据库连接|
|defer Close()|理解连接池关闭方式|

**易错点**：
- GORM的两个包已经包含了mysql的底层依赖，所以其实完全没必要去再引入另外两个包。在已经可以实现原来的功能的基础上，又可以实现新的功能
- 在关闭连接池那一步，不能关闭db,而是关闭sqlDB,后者才是真正的底层连接池



<a name="lesson-4"></a>

# Week7 · 第4课：GORM Model 与数据表映射

## 一、GORM Model

GORM Model 是能够被 GORM 识别并映射到数据库表的数据模型，通常使用 Go 结构体定义。

例如：

```
type Book struct {
    ID     uint
    Name   string
    Author string
    Stock  int
}
```

对应关系：

- Book 结构体 → books 数据表。
    
- ID → id 字段。
    
- Name → name 字段。
    
- Author → author 字段。
    
- Stock → stock 字段。
    
- 一个 Book 实例 → 一条图书记录。
    

注意：

- MVC 中的 Model 是架构层面的概念。
    
- GORM Model 通常特指映射数据库表的数据结构。
    

## 二、GORM 默认映射规则

### 1. 结构体名称映射表名

|Go 结构体|MySQL 表名|
|---|---|
|User|users|
|Book|books|
|BorrowRecord|borrow_records|

默认规则：

- 转换为小写。
    
- 多个单词使用下划线连接。
    
- 表名默认采用复数形式。
    

### 2. 字段名称映射

|Go 字段|MySQL 字段|
|---|---|
|ID|id|
|Name|name|
|UserID|user_id|
|BookName|book_name|
|CreatedAt|created_at|

Go 使用大驼峰，MySQL 默认使用 snake_case。

### 3. 默认主键

GORM 默认将名为 `ID` 的字段识别为主键。

如果使用其他字段作为主键，需要通过 Tag 指定。

## 三、GORM Tag

Tag 是附加在 Go 结构体字段上的元数据信息，GORM 可以读取这些配置来控制数据库映射。

基本格式：

```
字段类型 `gorm:"配置1;配置2"`
```

常用配置：

|Tag|作用|
|---|---|
|column|自定义数据库字段名|
|type|指定数据库字段类型|
|primaryKey|指定主键|
|autoIncrement|设置自增|
|not null|字段不能为空|
|default|设置默认值|
|uniqueIndex|创建唯一索引|

### 1. column

```
Name string `gorm:"column:book_name"`
```

将 Go 的 Name 映射到 MySQL 的 book_name 字段。

### 2. type

```
Name string `gorm:"type:varchar(100)"`
```

指定数据库字段类型为 VARCHAR(100)。

### 3. not null

```
Name string `gorm:"not null"`
```

表示数据库字段不允许为 NULL。

### 4. default

```
Stock int `gorm:"default:0"`
```

设置默认值为 0。

### 5. primaryKey

```
BookID uint `gorm:"primaryKey;autoIncrement"`
```

将 BookID 指定为主键，并设置自增。

### 6. uniqueIndex

```
Username string `gorm:"uniqueIndex"`
```

为用户名创建唯一索引，防止重复数据。

## 四、gorm Tag 与 json Tag

两者负责不同的映射工作。

```
type Book struct {
    Name string `json:"name" gorm:"column:book_name"`
}
```

|Tag|作用|
|---|---|
|json|Go 结构体与 JSON 数据映射|
|gorm|Go 结构体与数据库映射|

返回 JSON 时字段名为 name。

存入 MySQL 时字段名为 book_name。

## 五、gorm.Model

GORM 内置的通用模型结构体。

其字段可以简化理解为：

```
type Model struct {
    ID        uint           `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

|字段|作用|
|---|---|
|ID|主键|
|CreatedAt|创建时间|
|UpdatedAt|最后修改时间|
|DeletedAt|删除时间|

使用方式：

```
import "gorm.io/gorm"

type Book struct {
    gorm.Model

    Name   string `gorm:"type:varchar(100);not null"`
    Author string `gorm:"type:varchar(50);not null"`
    Stock  int    `gorm:"default:0"`
}
```

gorm.Model 是通过 Go 结构体匿名嵌入的方式使用的。

GORM 会将其中的字段一并映射到 books 表中。

注意：使用 gorm.Model 后，不需要重复定义 ID、CreatedAt、UpdatedAt 和 DeletedAt。

### 软删除

软删除不真正删除数据库记录，而是通过 DeletedAt 字段标记删除状态。

普通删除：

```
DELETE FROM books WHERE id = 1;
```

软删除：

将对应记录的 deleted_at 更新为删除时间。

GORM 中：

- Model 包含 gorm.DeletedAt 时，Delete() 默认执行软删除。
    
- 普通查询默认不会返回已经软删除的记录。
    

## 六、AutoMigrate 自动迁移

AutoMigrate 根据 GORM Model 自动创建或调整数据库表结构。

基本用法：

```
db.AutoMigrate(&Book{})
```

主要作用：

1. 创建不存在的数据表。
    
2. 添加缺失的字段。
    
3. 创建模型中声明的索引。
    
4. 创建模型中声明的约束。
    
5. 在需要时调整部分已有字段定义。
    

注意：

- AutoMigrate 不负责创建 MySQL 数据库本身。
    
- 数据库需要提前存在。
    
- AutoMigrate 不会自动删除 Model 中已经移除的字段。
    
- AutoMigrate 负责表结构迁移，不负责插入业务数据。
    

### 实际示例

```
package model

import "gorm.io/gorm"

type Book struct {
    gorm.Model

    Name   string `gorm:"type:varchar(100);not null"`
    Author string `gorm:"type:varchar(50);not null"`
    Stock  int    `gorm:"default:0"`
}
```

在 main.go 中：

```
err := db.AutoMigrate(&model.Book{})
if err != nil {
    log.Fatal("数据表迁移失败：", err)
}
```

执行成功后，GORM 会在指定数据库中创建 books 表。

可以使用以下 SQL 查看表结构：

```
DESC books;
```

## 自己的点：
- 在实际后端工程中要将代码拆分，如前几课所学
- 一个目录通常就是一个包，主函数所在文件命名为main.go,像model层，就单拎一个一个目录叫作model,下面的文件都要`package model`,而不再是main
- 一个包里的文件可以互用其他文件的函数和定义的变量，结构体等等
- 同一个模块下，想用另一个包的函数或变量，需要`import"模块名/包名"`，被引用的函数名或变量名要大写


<a name="lesson-5"></a>

#  第5课：GORM CRUD（一）数据查询

## 一、本节学习目标

掌握 GORM 的基础查询操作，能够独立完成：

- 查询单条记录。
    
- 查询多条记录。
    
- 根据条件筛选数据。
    
- 处理查询不到数据的情况。
    

## 二、核心知识点

### 1. GORM 查询的基本流程

```
Go 程序
   ↓
调用 GORM 方法
   ↓
GORM 生成 SQL
   ↓
MySQL 执行查询
   ↓
返回查询结果
   ↓
GORM 映射到 Go 结构体
```

GORM 查询的结果通常会被填充到传入的结构体或切片中。

例如：

```
var book Book
db.First(&book, 1)
```

其中：

- `book`：接收查询结果。
    
- `&book`：传入结构体指针，允许 GORM 填充原变量。
    
- `db`：GORM 数据库操作对象。
    

### 2. First()：查询第一条记录

基本用法：

```
var book Book

db.First(&book)
```

默认按照主键升序查询第一条记录。

近似 SQL：

```
SELECT * FROM books
ORDER BY id ASC
LIMIT 1;
```

指定主键：

```
db.First(&book, 1)
```

表示查询主键 ID 为 1 的记录。

注意：`First(&book, 1)` 中的 1 是主键值，不是查询结果的排列序号。

### 3. Take()：查询任意一条记录

基本用法：

```
var book Book

db.Take(&book)
```

不指定默认排序，获取一条符合条件的记录。

近似 SQL：

```
SELECT * FROM books
LIMIT 1;
```

适用场景：只需要获取一条符合条件的数据，不关心其顺序。

### 4. Last()：查询最后一条记录

基本用法：

```
var book Book

db.Last(&book)
```

默认按照主键降序查询第一条记录。

近似 SQL：

```
SELECT * FROM books
ORDER BY id DESC
LIMIT 1;
```

注意：Last() 默认按照主键排序，不是按照 CreatedAt 创建时间排序。

### 5. First、Take、Last 对比

|方法|查询数量|默认排序|
|---|---|---|
|First()|一条|主键升序|
|Take()|一条|不指定排序|
|Last()|一条|主键降序|

这三个方法没有查询到记录时，都会返回 `gorm.ErrRecordNotFound`。

### 6. Find()：查询多条记录

基本用法：

```
var books []Book

result := db.Find(&books)
```

Find() 用于查询符合条件的记录集合，通常使用切片接收结果。

近似 SQL：

```
SELECT * FROM books;
```

遍历查询结果：

```
for _, book := range books {
    fmt.Println(book.Name)
}
```

Find() 查询不到数据时：

- `result.Error` 通常为 nil。
    
- `result.RowsAffected` 为 0。
    
- 接收结果的切片为空。
    

### 7. Where()：条件查询

Where() 用于添加数据库查询条件。

基本语法：

```
db.Where("条件表达式", 参数)
```

查询作者为张三的图书：

```
var books []Book

db.Where("author = ?", "张三").Find(&books)
```

近似 SQL：

```
SELECT * FROM books
WHERE author = '张三';
```

查询库存大于 5 的图书：

```
db.Where("stock > ?", 5).Find(&books)
```

### 8. 多条件查询

可以连续调用 Where()：

```
var books []Book

db.Where("author = ?", "张三").
    Where("stock > ?", 5).
    Find(&books)
```

多个 Where 条件默认使用 AND 连接。

近似 SQL：

```
SELECT * FROM books
WHERE author = '张三'
AND stock > 5;
```

### 9. GORM 链式调用

GORM 支持方法链式调用。

常见方法：

|方法|作用|
|---|---|
|Where()|添加查询条件|
|Order()|添加排序条件|
|Limit()|限制查询数量|
|First()|执行查询，获取一条记录|
|Find()|执行查询，获取多条记录|

例如：

```
db.Where("stock > ?", 5).Find(&books)
```

Where() 负责构建查询条件，Find() 最终执行查询。

### 10. errors.Is() 与 ErrRecordNotFound

`gorm.ErrRecordNotFound` 是 GORM 提供的特殊错误，表示单条记录查询没有找到符合条件的数据。

需要导入：

```
import "errors"
```

错误处理：

```
var book Book

result := db.First(&book, 100)

if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    fmt.Println("图书不存在")
} else if result.Error != nil {
    fmt.Println("数据库查询发生错误：", result.Error)
} else {
    fmt.Println("查询成功：", book.Name)
}
```

`errors.Is()` 用于判断错误是否匹配指定的错误值。

### 11. RowsAffected

RowsAffected 是 GORM 操作结果对象中的字段，表示本次操作影响的记录数量。

例如：

```
var books []Book

result := db.Find(&books)

fmt.Println(result.RowsAffected)
```

查询到 5 条记录，RowsAffected 就为 5。

查询不到记录，RowsAffected 就为 0。

### 12. Where() 的结构体条件与 Map 条件

GORM 支持使用结构体构建查询条件：

```
db.Where(&Book{
    Author: "张三",
    Stock:  0,
}).Find(&books)
```

但是：

**结构体条件默认忽略零值字段。**

Go 常见零值：

|类型|零值|
|---|---|
|int|0|
|string|""|
|bool|false|
|指针|nil|

因此，上面的查询可能只使用 Author 条件，忽略 Stock = 0。

如果需要查询库存等于 0 的图书，可以使用：

**方式一：SQL 条件**

```
db.Where("stock = ?", 0).Find(&books)
```

**方式二：Map 条件**

```
db.Where(map[string]interface{}{
    "author": "张三",
    "stock":  0,
}).Find(&books)
```

Map 条件会保留零值字段。

## 三、关键代码

### 1. 单条记录查询

```
var book Book

result := db.First(&book, 1)

if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    fmt.Println("图书不存在")
} else if result.Error != nil {
    fmt.Println("查询失败：", result.Error)
} else {
    fmt.Println(book.Name)
}
```

### 2. 多条记录查询

```
var books []Book

result := db.Find(&books)

if result.Error != nil {
    fmt.Println("查询失败：", result.Error)
} else {
    for _, book := range books {
        fmt.Println(book.Name)
    }
}
```

### 3. 条件查询

```
var books []Book

result := db.Where("author = ?", "张三").Find(&books)
```

### 4. 多条件查询

```
var books []Book

result := db.Where("author = ?", "张三").
    Where("stock > ?", 5).
    Find(&books)
```

## 四、实际应用

|图书管理系统需求|GORM 实现|
|---|---|
|根据 ID 查询图书详情|First()|
|获取一条符合条件的记录|Take()|
|获取主键最大的记录|Last()|
|查询图书列表|Find()|
|根据作者筛选图书|Where() + Find()|
|查询库存大于 5 的图书|Where() + Find()|
|查询指定 ID 的图书|First() + 主键参数|

这些查询方法将用于后续图书管理系统的接口开发。

## 五、易错点

### 1. 忘记传入指针

错误：

```
db.First(book)
```

正确：

```
db.First(&book)
```

原因：GORM 需要通过指针填充查询结果。

### 2. 混淆 First() 与 Take()

First() 默认按照主键升序。

Take() 不指定排序。

不能认为 Take() 一定返回主键最小的记录。

### 3. 认为 Last() 就是最新创建的记录

Last() 默认按照主键降序。

它不等于按照 CreatedAt 降序。

### 4. 认为 Find() 查询不到数据一定会报错

Find() 查询不到数据时，通常不会返回 ErrRecordNotFound。

需要通过 RowsAffected 判断是否查到记录。

### 5. 结构体条件忽略零值

```
db.Where(&Book{Stock: 0}).Find(&books)
```

Stock = 0 默认会被忽略。

需要查询零值时，优先使用 SQL 占位符或 Map 条件。

### 6. 直接拼接用户输入

不推荐：

```
db.Where("name = '" + name + "'")
```

推荐：

```
db.Where("name = ?", name)
```

避免不安全的 SQL 拼接。

## 六、易混淆知识点

|对比|区别|
|---|---|
|First() / Take()|First 按主键升序，Take 不指定排序|
|First() / Last()|First 按主键升序，Last 按主键降序|
|Last() / 最新创建|Last 看主键，不直接看创建时间|
|First() / Find()|First 查询一条，Find 查询记录集合|
|ErrRecordNotFound / 空结果集|单条查询找不到返回特殊错误，Find 通常返回空切片且无错误|
|结构体条件 / Map 条件|结构体条件忽略零值，Map 条件保留零值|
|Where() / First()|Where 添加条件，First 执行单条查询|
|db / result|db 是 GORM 操作对象，result 是本次操作返回的结果对象|

## 七、本节知识总结

### 必须掌握

1. First()：按主键升序查询一条记录。
    
2. Take()：不指定排序，查询一条记录。
    
3. Last()：按主键降序查询一条记录。
    
4. Find()：查询多条记录，通常使用切片接收。
    
5. Where()：添加查询条件。
    
6. errors.Is()：判断是否为指定错误。
    
7. RowsAffected：查看本次操作影响的记录数量。
    

### 必须理解的底层逻辑

- GORM 通过结构体和指针接收查询结果。
    
- GORM 查询方法会构建并执行对应 SQL。
    
- 查询方法返回的 `*gorm.DB` 对象包含操作结果。
    
- 查询不到数据不一定意味着数据库操作失败。
    
- SQL 参数化查询比直接拼接字符串更加安全。


<a name="lesson-6"></a>

# 第6课：GORM CRUD（二）新增、修改与删除

## 一、本节学习目标

掌握 GORM 的数据写入操作，能够独立完成：

- 新增一条或多条记录。
    
- 修改单个字段。
    
- 修改多个字段。
    
- 处理零值更新。
    
- 理解 Save() 的特殊行为。
    
- 删除单条或多条记录。
    
- 区分软删除与物理删除。
    

## 二、核心知识点

### 1. Create()：新增记录

Create() 用于将 Go 结构体中的数据插入数据库。

基本语法：

```
db.Create(&book)
```

示例：

```
book := Book{
    Name:   "Go并发编程",
    Author: "王五",
    Stock:  20,
}

result := db.Create(&book)
```

执行过程：

1. GORM 读取 Book 结构体。
    
2. 根据 Model 确定数据库表。
    
3. 获取字段和值。
    
4. 生成 INSERT SQL。
    
5. 执行插入操作。
    
6. 将数据库生成的主键回填到结构体。
    

注意：

- Create() 通常需要传入结构体指针。
    
- 自增主键会在插入成功后回填。
    
- 如果 Model 包含 gorm.Model，创建时间和修改时间通常会自动填充。
    

操作结果：

|字段|含义|
|---|---|
|Error|操作错误|
|RowsAffected|影响的记录数量|

错误处理：

```
result := db.Create(&book)

if result.Error != nil {
    fmt.Println("新增失败：", result.Error)
}
```

### 2. 批量新增

可以传入切片：

```
books := []Book{
    {Name: "Go语言编程", Author: "张三", Stock: 10},
    {Name: "Java核心技术", Author: "李四", Stock: 5},
}

result := db.Create(&books)
```

适用场景：

- 批量导入用户。
    
- 批量导入商品。
    
- 初始化数据。
    

### 3. Model()：指定操作模型

Model() 用于指定当前数据库操作所针对的模型。

例如：

```
db.Model(&book).Update("stock", 20)
```

其中：

- Model(&book)：指定操作 Book 对应的数据表。
    
- book 中的主键可以用于定位具体记录。
    

如果使用空结构体：

```
db.Model(&Book{})
```

通常需要额外通过 Where() 指定操作条件。

### 4. Update()：修改单个字段

基本语法：

```
db.Model(&book).Update("字段名", 新值)
```

示例：

```
result := db.Model(&Book{}).
    Where("id = ?", 1).
    Update("stock", 20)
```

对应 SQL：

```
UPDATE books
SET stock = 20
WHERE id = 1;
```

适用场景：只需要修改某一个字段。

### 5. Updates()：修改多个字段

Updates() 用于一次修改多个字段。

支持结构体和 Map 两种方式。

**方式一：结构体更新**

```
db.Model(&Book{}).
    Where("id = ?", 1).
    Updates(Book{
        Author: "王五",
        Stock:  20,
    })
```

注意：

使用结构体更新时，GORM 默认忽略零值字段。

例如：

```
Updates(Book{
    Stock: 0,
})
```

默认不会将 stock 更新为 0。

**方式二：Map 更新**

```
db.Model(&Book{}).
    Where("id = ?", 1).
    Updates(map[string]interface{}{
        "author": "王五",
        "stock":  0,
    })
```

Map 更新会保留零值字段。

因此 stock = 0 会真正参与更新。

### 6. Select()：指定更新字段

如果希望使用结构体更新零值，可以通过 Select() 指定字段。

```
db.Model(&Book{}).
    Where("id = ?", 1).
    Select("Stock").
    Updates(Book{
        Stock: 0,
    })
```

Select("Stock") 明确指定 Stock 字段参与更新。

### 7. Save()：保存全部字段

Save() 具有 Upsert 行为，即根据情况执行新增或更新。

主要规则：

1. 结构体没有主键：执行 Create。
    
2. 结构体有主键：尝试更新全部字段。
    
3. 更新影响行数为 0：传统 API 会回退尝试 Create。
    

Save() 会保存全部字段，包括零值。

因此：

- Save()：保存完整对象。
    
- Updates()：修改指定字段。
    

Save() 可能在没有匹配记录时尝试插入新记录，因此不适合直接用于严格的局部更新业务。

### 8. Delete()：删除记录

基本语法：

```
db.Delete(&book)
```

GORM 根据结构体中的主键定位记录。

如果 Model 包含 gorm.DeletedAt，默认执行软删除。

### 9. 软删除

软删除不会真正删除数据库记录，而是将 DeletedAt 设置为当前时间。

例如：

原记录：

|id|name|deleted_at|
|---|---|---|
|1|Go语言编程|NULL|

软删除后：

|id|name|deleted_at|
|---|---|---|
|1|Go语言编程|删除时间|

对应 SQL：

```
UPDATE books
SET deleted_at = ...
WHERE id = 1;
```

普通 GORM 查询会自动排除已经软删除的数据。

### 10. Unscoped()：取消软删除过滤

查询包含已删除的数据：

```
db.Unscoped().Find(&books)
```

物理删除：

```
db.Unscoped().Delete(&book)
```

物理删除会真正移除数据库记录。

### 11. 批量删除

可以结合 Where()：

```
db.Where("stock = ?", 0).
    Delete(&Book{})
```

如果 Book 包含 gorm.Model，这里执行的是批量软删除。

### 12. 防止全局更新和删除

GORM 默认阻止没有任何条件的批量更新和删除。

例如：

```
db.Delete(&Book{})
```

会返回：

`gorm.ErrMissingWhereClause`

同样：

```
db.Model(&Book{}).Update("stock", 10)
```

在没有主键和其他有效条件时，也会被阻止。

正确做法：

```
db.Where("stock = ?", 0).
    Delete(&Book{})
```

不要随意开启允许全局更新或删除的配置。

## 三、关键代码

### 1. 新增

```
book := Book{
    Name:   "Go并发编程",
    Author: "王五",
    Stock:  20,
}

result := db.Create(&book)

if result.Error != nil {
    fmt.Println("新增失败：", result.Error)
}
```

### 2. 修改单个字段

```
result := db.Model(&Book{}).
    Where("id = ?", 1).
    Update("stock", 20)
```

### 3. 修改多个字段

```
result := db.Model(&Book{}).
    Where("id = ?", 1).
    Updates(map[string]interface{}{
        "author": "王五",
        "stock":  20,
    })
```

### 4. 将字段修改为零值

```
result := db.Model(&Book{}).
    Where("id = ?", 1).
    Updates(map[string]interface{}{
        "stock": 0,
    })
```

### 5. 软删除

```
var book Book

db.First(&book, 1)

result := db.Delete(&book)
```

### 6. 物理删除

```
result := db.Unscoped().Delete(&book)
```

## 四、实际应用

|实际业务|GORM 方法|
|---|---|
|管理员新增图书|Create()|
|批量导入图书|Create() + 切片|
|修改图书库存|Update()|
|修改图书作者和库存|Updates()|
|将库存修改为 0|Updates(Map)|
|保存完整对象|Save()|
|删除图书|Delete()|
|永久删除图书|Unscoped().Delete()|

这些方法构成图书管理系统的数据写入基础。

## 五、易错点

### 1. Create() 忘记传指针

错误：

```
db.Create(book)
```

正确：

```
db.Create(&book)
```

### 2. Updates() 使用结构体时忽略零值

```
db.Model(&Book{}).
    Where("id = ?", 1).
    Updates(Book{Stock: 0})
```

默认会忽略 Stock = 0。

需要更新零值时使用 Map 或 Select()。

### 3. 混淆 Update() 和 Updates()

Update() 修改单个字段。

Updates() 修改多个字段。

### 4. 认为 Save() 只会更新

Save() 是 Upsert 操作。

没有主键时会新增；有主键时先尝试更新，更新影响行数为 0 时可能回退新增。

### 5. 认为 Delete() 一定会真正删除

如果 Model 包含 gorm.DeletedAt，默认执行软删除。

物理删除需要使用 Unscoped()。

### 6. 忘记添加更新或删除条件

GORM 默认阻止无条件的全局更新和删除。

应当使用主键或 Where() 明确指定操作范围。

### 7. 不检查操作错误

推荐：

```
result := db.Create(&book)

if result.Error != nil {
    fmt.Println(result.Error)
}
```

不能因为调用了 Create、Update 或 Delete，就认为数据库操作一定成功。

## 六、易混淆知识点

|对比|区别|
|---|---|
|Create() / Save()|Create 专门新增；Save 根据主键执行新增或更新|
|Update() / Updates()|Update 修改单个字段；Updates 修改多个字段|
|Updates(结构体) / Updates(Map)|结构体默认忽略零值；Map 保留零值|
|Save() / Updates()|Save 保存全部字段且可能回退新增；Updates 修改指定字段|
|Delete() / Unscoped().Delete()|前者在支持软删除时标记删除；后者物理删除|
|软删除 / 物理删除|软删除保留记录；物理删除移除记录|
|Model(&Book{}) / Model(&book)|前者指定模型类型；后者还可以利用 book 中的主键定位记录|

## 七、本节知识总结

### 必须掌握的五个方法

|方法|作用|
|---|---|
|Create()|新增记录|
|Update()|修改单个字段|
|Updates()|修改多个字段|
|Save()|保存完整对象，具有 Upsert 行为|
|Delete()|删除记录或执行软删除|

### 必须理解的三个核心机制

1. Create() 可以将数据库生成的主键回填到 Go 结构体。
    
2. Updates() 使用结构体默认忽略零值，使用 Map 可以更新零值。
    
3. Delete() 是否真正删除数据，取决于 Model 是否包含软删除字段以及是否使用 Unscoped()。



<a name="lesson-7"></a>

# 第7课：GORM 关联关系（一）一对多与 Belongs To

## 一、本节学习目标

理解数据库一对多关系，掌握 GORM 中 Has Many 和 Belongs To 的使用。

能够：

- 通过 Go 结构体描述关联关系。
    
- 理解外键在关联关系中的作用。
    
- 使用 GORM 定义一对多关系。
    
- 使用 Preload() 查询关联数据。
    

## 二、核心知识点

### 1. 一对多关系（One-to-Many）

一个实体可以关联多个另一个实体，但每个关联实体只属于一个前者。

例如：

- 一个用户可以拥有多条借阅记录。
    
- 一条借阅记录只能属于一个用户。
    

数据库结构：

users：

|id|username|
|---|---|
|1|zhuzhu|
|2|xiaoming|

orders：

|id|user_id|book_name|
|---|---|---|
|1|1|Go语言编程|
|2|1|MySQL必知必会|
|3|2|Java核心技术|

### 2. 外键与关联关系

一对多关系中，外键通常位于多的一方。

例如：

```
orders.user_id → users.id
```

- users.id：用户表主键。
    
- orders.user_id：借阅记录表中的外键字段。
    
- user_id 用于确定借阅记录属于哪个用户。
    

### 3. Has Many：一对多关联

从一方观察多方。

例如，一个用户拥有多个借阅记录：

```
type User struct {
    gorm.Model

    Username string
    Orders   []Order
}
```

其中：

```
Orders []Order
```

表示一个 User 可以关联多个 Order。

[]Order 是 Order 类型的切片，可以保存多条借阅记录。

### 4. Belongs To：属于关联

从多方观察一方。

例如，一条借阅记录属于一个用户：

```
type Order struct {
    gorm.Model

    UserID   uint
    BookName string

    User User
}
```

其中：

- UserID：外键字段。
    
- User：关联的用户对象。
    

### 5. Has Many 与 Belongs To 的区别

|对比|Has Many|Belongs To|
|---|---|---|
|观察角度|从一方看多方|从多方看一方|
|中文|一对多关联|属于关联|
|结构体字段|[]Order|User|
|例子|一个用户拥有多条记录|一条记录属于一个用户|

两者可以描述同一个一对多关系。

### 6. GORM 默认外键命名规则

GORM 默认根据关联模型名称和 ID 推断外键。

例如：

|关联模型|默认外键|
|---|---|
|User|UserID|
|Book|BookID|
|Order|OrderID|

例如：

```
type User struct {
    gorm.Model
    Orders []Order
}

type Order struct {
    gorm.Model
    UserID uint
}
```

GORM 可以推断：

```
Order.UserID → User.ID
```

### 7. foreignKey：自定义外键

当外键名称不符合默认规则时，可以使用 Tag。

```
type User struct {
    gorm.Model
    Orders []Order `gorm:"foreignKey:OwnerID"`
}

type Order struct {
    gorm.Model
    OwnerID uint
}
```

表示 Order 中的 OwnerID 是关联 User 的外键。

注意：foreignKey 中填写 Go 结构体字段名，而不是数据库字段名。

### 8. Preload()：关联预加载

Preload() 用于查询主模型时，同时加载指定的关联数据。

基本语法：

```
db.Preload("关联字段名").First(&对象, 主键)
```

例如：

```
var user User

db.Preload("Orders").First(&user, 1)
```

表示：

查询 ID 为 1 的用户，并同时查询该用户的借阅记录。

Preload() 默认执行独立的关联查询，而不是直接使用 SQL JOIN。

大致执行两条 SQL：

```
SELECT * FROM users WHERE id = 1;

SELECT * FROM orders WHERE user_id IN (1);
```

最终 GORM 将关联记录填充到：

```
user.Orders
```

中。

查询 Order 及其所属 User：

```
var order Order

db.Preload("User").First(&order, 1)
```

### 9. Preload() 的使用注意

不使用 Preload：

```
db.First(&user, 1)
```

只查询用户本身，不会自动加载 Orders。

使用 Preload：

```
db.Preload("Orders").First(&user, 1)
```

才会同时加载关联记录。

Preload 中的字符串需要使用 Go 结构体中的关联字段名称，注意大小写。

## 三、关键代码

### 1. 定义关联模型

```
type User struct {
    gorm.Model

    Username string
    Orders   []Order `gorm:"foreignKey:UserID"`
}

type Order struct {
    gorm.Model

    UserID   uint
    BookName string

    User User `gorm:"foreignKey:UserID"`
}
```

### 2. 自动迁移

```
db.AutoMigrate(&User{}, &Order{})
```

迁移 User 和 Order 两个模型，并根据关联关系建立对应的外键约束（默认启用外键约束迁移时）。

### 3. 创建用户

```
user := User{
    Username: "zhuzhu",
}

db.Create(&user)
```

创建成功后，数据库生成的主键会回填到 user.ID。

### 4. 创建关联记录

```
order := Order{
    UserID:   user.ID,
    BookName: "Go语言编程",
}

db.Create(&order)
```

通过 UserID 将借阅记录与用户关联。

### 5. 查询用户及其借阅记录

```
var userInfo User

result := db.Preload("Orders").First(&userInfo, 1)
```

查询完成后，可以访问：

```
userInfo.Username
userInfo.Orders
```

### 6. 查询借阅记录及其所属用户

```
var order Order

result := db.Preload("User").First(&order, 1)
```

可以访问：

```
order.BookName
order.User.Username
```

## 四、实际应用

图书管理系统中的关联设计：

|实际业务|关联关系|
|---|---|
|一个用户有多条借阅记录|User Has Many BorrowRecords|
|一条借阅记录属于一个用户|BorrowRecord Belongs To User|
|一本书有多条借阅记录|Book Has Many BorrowRecords|
|一条借阅记录对应一本书|BorrowRecord Belongs To Book|

通过关联关系，可以实现：

- 查询用户及其借阅历史。
    
- 查询图书及其借阅记录。
    
- 查询某条借阅记录所属的用户和图书。
    

## 五、易错点

### 1. 把关联字段当成数据库普通字段

```
Orders []Order
```

不是 users 表中的普通列。

它用于描述关联关系。

真正保存外键的是 orders 表中的 UserID。

### 2. 忘记定义外键字段

User 中定义：

```
Orders []Order
```

但 Order 中没有能够对应的外键字段，GORM 就无法按照默认规则建立关联。

### 3. foreignKey 写成数据库字段名

错误：

```
gorm:"foreignKey:user_id"
```

正确：

```
gorm:"foreignKey:UserID"
```

foreignKey 使用 Go 结构体字段名。

### 4. 查询用户时忘记 Preload

```
db.First(&user, 1)
```

不会自动加载 Orders。

需要：

```
db.Preload("Orders").First(&user, 1)
```

### 5. Preload 字段名称大小写错误

如果结构体字段是：

```
Orders []Order
```

应该使用：

```
Preload("Orders")
```

而不是随意改成数据库表名 orders。

### 6. 忘记建立关联数据

即使定义了关联关系，也不代表数据库中已经有对应的关联记录。

创建 Order 时，需要正确填写 UserID。

## 六、易混淆知识点

|对比|区别|
|---|---|
|Has Many / Belongs To|分别从一方和多方描述同一个一对多关系|
|UserID / User|UserID 保存外键值，User 表示关联的用户对象|
|Orders / Order|Orders 是多个 Order 组成的切片|
|关联字段 / 数据库字段|Orders 是关联描述，UserID 才是实际存储的字段|
|Preload / First|Preload 加载关联数据，First 查询主模型|
|Preload / JOIN|Preload 默认使用独立 SQL 查询关联数据，不等同于 JOIN|
|外键字段 / 外键约束|外键字段保存关联 ID，外键约束由数据库保证引用关系|

## 七、本节知识总结

### 必须掌握

1. 一对多关系：一个实体对应多个另一个实体。
    
2. Has Many：从一方看多方。
    
3. Belongs To：从多方看一方。
    
4. UserID：保存所属用户的主键 ID。
    
5. foreignKey：指定关联所使用的外键字段。
    
6. Preload()：查询主模型时，同时加载关联数据。

**一些点**：
- AutoMigrate迁移数据表的时候并不会因为Orders创建字段，GORM根据对应关系知道这是关联字段，所以不创建
- 通过Preload()关联查询的时候，GORM通过"Orders"找到Order切片，再通过元素Order找到orders表，进而找到数据，再把找到的数据放进user结构体
- 

<a name="lesson-8"></a>

# 第8课：GORM 关联关系（二）一对一与多对多

## 一、本节学习目标

掌握 GORM 中的一对一和多对多关联。

能够：

- 使用 Has One 定义一对一关系。
    
- 理解一对一中的外键与唯一约束。
    
- 使用 Many To Many 定义多对多关系。
    
- 理解中间表的作用。
    
- 使用 Preload() 查询一对一和多对多关联数据。
    

## 二、核心知识点

### 1. Has One：一对一关联

Has One 表示一个模型拥有一个关联模型。

例如：

一个学生拥有一份个人档案。

```
type Student struct {
    gorm.Model

    Name    string
    Profile Profile
}

type Profile struct {
    gorm.Model

    StudentID uint
    Bio       string
}
```

其中：

- Profile Profile：Student 拥有一个 Profile。
    
- StudentID：保存所属学生的主键 ID。
    

默认外键关系：

```
profiles.student_id → students.id
```

### 2. uniqueIndex：唯一索引

为了保证一个学生最多对应一份档案，需要对 StudentID 设置唯一约束。

```
StudentID uint `gorm:"uniqueIndex"`
```

uniqueIndex 用于创建唯一索引。

区别：

- 外键约束：保证 StudentID 引用存在的学生。
    
- 唯一约束：保证 StudentID 不重复。
    

注意：Has One 关联定义本身不等于数据库已经强制保证一对一，必须考虑唯一约束。

### 3. Preload() 查询一对一关系

```
var student Student

db.Preload("Profile").First(&student, 1)
```

表示查询 ID 为 1 的学生，同时加载对应档案。

可以通过：

```
student.Profile.Bio
```

访问档案内容。

Preload() 默认使用独立 SQL 查询关联数据，而不是直接使用 JOIN。

### 4. Many To Many：多对多关联

多对多表示两个模型之间相互关联多个对象。

例如：

- 一个学生可以选择多门课程。
    
- 一门课程可以被多个学生选择。
    

GORM 使用中间表保存双方的关联关系。

### 5. 中间表（Join Table）

例如：

students：

|id|name|
|---|---|
|1|小朱|
|2|小明|

courses：

|id|name|
|---|---|
|1|Go|
|2|MySQL|
|3|Java|

student_courses：

|student_id|course_id|
|---|---|
|1|1|
|1|2|
|1|3|
|2|1|
|2|3|

中间表只保存两个实体的关联 ID。

作用：

- 记录学生与课程之间的关系。
    
- 避免在主表中无限增加字段。
    
- 方便增加、删除关联关系。
    
- 减少重复存储。
    

### 6. GORM 定义多对多关系

Student：

```
type Student struct {
    gorm.Model

    Name    string
    Courses []Course `gorm:"many2many:student_courses;"`
}
```

Course：

```
type Course struct {
    gorm.Model

    Name     string
    Students []Student `gorm:"many2many:student_courses;"`
}
```

其中：

```
gorm:"many2many:student_courses;"
```

表示使用 student_courses 作为中间表。

两边使用相同的中间表名称。

### 7. 自动创建中间表

```
err := db.AutoMigrate(&Student{}, &Course{})
```

GORM 根据关联定义创建：

- students
    
- courses
    
- student_courses
    

默认中间表包含 student_id 和 course_id 等关联字段。

### 8. 创建多对多关联数据

```
student := Student{
    Name: "小朱",
    Courses: []Course{
        {Name: "Go后端开发"},
        {Name: "MySQL数据库"},
    },
}

result := db.Create(&student)
```

GORM 会自动保存关联数据，并建立中间表中的关联记录。

注意：上面演示的是创建全新的关联课程。如果关联的是已经存在的课程，需要使用关联操作建立联系，不能简单地重复创建课程。

### 9. Preload() 查询多对多关系

查询学生及其选择的课程：

```
var student Student

db.Preload("Courses").First(&student, 1)
```

查询课程及其选课学生：

```
var course Course

db.Preload("Students").First(&course, 1)
```

多对多关联查询通常需要：

1. 查询主模型。
    
2. 查询中间表。
    
3. 根据中间表中的 ID 查询关联模型。
    

GORM 最后将关联数据填充到对应的切片中。

## 三、关键代码

### 1. 一对一模型

```
type Student struct {
    gorm.Model
    Name    string
    Profile Profile
}

type Profile struct {
    gorm.Model
    StudentID uint `gorm:"uniqueIndex"`
    Bio       string
}
```

查询：

```
var student Student

db.Preload("Profile").First(&student, 1)
```

### 2. 多对多模型

```
type Student struct {
    gorm.Model
    Name    string
    Courses []Course `gorm:"many2many:student_courses;"`
}

type Course struct {
    gorm.Model
    Name     string
    Students []Student `gorm:"many2many:student_courses;"`
}
```

迁移：

```
db.AutoMigrate(&Student{}, &Course{})
```

创建关联：

```
student := Student{
    Name: "小朱",
    Courses: []Course{
        {Name: "Go后端开发"},
        {Name: "MySQL数据库"},
    },
}

db.Create(&student)
```

查询学生的课程：

```
var studentInfo Student

db.Preload("Courses").First(&studentInfo, 1)
```

查询课程的学生：

```
var course Course

db.Preload("Students").First(&course, 1)
```

## 四、实际应用

|业务场景|关联关系|
|---|---|
|学生与个人档案|一对一|
|用户与借阅记录|一对多|
|学生与课程|多对多|
|用户与角色|多对多|
|文章与标签|多对多|
|商品与分类|根据业务设计，可能是一对多或多对多|

这些关系是实际后端数据库建模的重要基础。

## 五、易错点

### 1. 认为 Has One 自动保证数据库一对一

仅定义：

```
Profile Profile
```

不代表数据库一定阻止一个学生出现多份档案。

需要通过唯一约束保证：

```
StudentID uint `gorm:"uniqueIndex"`
```

### 2. 混淆外键约束与唯一约束

外键约束保证引用关系正确。

唯一约束保证字段值不重复。

两者不能互相替代。

### 3. 多对多忘记定义中间表

多对多不能简单地将多个 ID 塞进一个普通字段。

应该使用中间表保存关联关系。

### 4. 两边的中间表名称不一致

错误：

```
Courses []Course `gorm:"many2many:student_courses;"`
```

```
Students []Student `gorm:"many2many:student_student;"`
```

正确：

```
Courses []Course `gorm:"many2many:student_courses;"`
```

```
Students []Student `gorm:"many2many:student_courses;"`
```

### 5. 把关联定义当成关联数据

定义：

```
Courses []Course
```

只是描述关联关系。

并不意味着数据库中已经存在学生与课程的关联记录。

还需要通过创建关联或其他关联操作真正建立关系。

### 6. 忘记 Preload()

```
db.First(&student, 1)
```

不会自动加载关联的课程。

需要：

```
db.Preload("Courses").First(&student, 1)
```

## 六、易混淆知识点

|对比|区别|
|---|---|
|Has One / Has Many|分别表示拥有一个和拥有多个|
|Has One / Belongs To|从关系两端观察同一个一对一关系|
|Has Many / Many To Many|一对多中关联对象只属于一个上级；多对多中双方都可以关联多个对象|
|外键 / 唯一约束|外键保证引用有效，唯一约束保证不重复|
|多对多关联 / 中间表|多对多是业务关系，中间表是数据库实现方式|
|关联定义 / 关联数据|定义结构体关系不代表已经创建关联记录|
|Preload / JOIN|Preload 默认通过独立 SQL 查询关联数据，不等同于 JOIN|

## 七、本节知识总结

### 必须掌握的三种关系

|关系|GORM 表现|数据库实现|
|---|---|---|
|一对一|Has One / Belongs To|外键 + 唯一约束|
|一对多|Has Many / Belongs To|多的一方保存外键|
|多对多|Many To Many|中间表|

### 核心代码

一对一：

```
Profile Profile
```

多对多：

```
Courses []Course `gorm:"many2many:student_courses;"`
```

关联查询：

```
db.Preload("Profile").First(&student, 1)

db.Preload("Courses").First(&student, 1)

db.Preload("Students").First(&course, 1)
```

### 核心思想

1. 一对一：一个对象最多对应一个关联对象，需要考虑唯一约束。
    
2. 一对多：一个对象对应多个关联对象，外键位于多的一方。
    
3. 多对多：双方都可以对应多个对象，需要中间表。
    
4. GORM 通过结构体和 Tag 描述关联关系。
    
5. Preload() 用于查询主模型及其关联数据。

---

<a name="lesson-9"></a>

#  第9课：GORM 关联操作 Association Mode

## 一、本节学习目标

掌握 GORM 的关联模式，能够动态管理模型之间的关联关系。

主要内容：

- Association()：进入关联操作模式。
    
- Append()：添加关联。
    
- Delete()：删除指定关联。
    
- Clear()：清空关联。
    
- Replace()：替换关联。
    
- Find()：查询关联。
    
- Count()：统计关联数量。
    

## 二、核心知识点

### 1. Association()：关联操作入口

Association() 是 GORM 提供的关联操作入口。

基本语法：

```
db.Model(&对象).Association("关联字段")
```

例如：

```
db.Model(&student).Association("Courses")
```

含义：

- Model(&student)：指定当前操作的学生。
    
- Association("Courses")：指定要操作的关联字段。
    

注意：

1. 源模型必须具有有效主键。
    
2. Association 中填写 Go 结构体的关联字段名称。
    
3. 不能直接填写数据库表名或中间表名。
    

### 2. Append()：添加关联

用于向当前模型添加关联对象。

```
db.Model(&student).
    Association("Courses").
    Append(&java)
```

多对多关系中，Append 会建立新的中间表关联记录。

例如：

```
student_id = 1
course_id = 3
```

一对多关系中，通常通过设置关联模型的外键来建立关联。

### 3. Delete()：删除指定关联

用于删除源模型与指定关联对象之间的关系。

```
db.Model(&student).
    Association("Courses").
    Delete(&mysql)
```

多对多关系中，删除对应的中间表记录。

不会删除 Course 表中的课程记录。

### 4. Clear()：清空全部关联

用于清除当前模型与所有关联对象之间的关系。

```
db.Model(&student).
    Association("Courses").
    Clear()
```

对于多对多关系，会清除当前学生对应的中间表关联记录。

不会删除 Course 表中的课程。

### 5. Replace()：替换关联

用新的关联对象替换当前所有关联。

```
db.Model(&student).
    Association("Courses").
    Replace(&java)
```

执行后，student 只关联指定的新课程。

原有关联被移除，但原来的课程记录仍然存在。

### 6. Find()：查询关联对象

查询当前模型所关联的对象。

```
var courses []Course

err := db.Model(&student).
    Association("Courses").
    Find(&courses)
```

最终查询结果保存在 courses 切片中。

### 7. Count()：统计关联数量

统计当前模型关联对象的数量。

```
count := db.Model(&student).
    Association("Courses").
    Count()
```

返回 int64 类型的整数。

统计的是当前模型的关联数量，而不是关联表中的全部记录数量。

### 8. Association 的错误处理

Association() 返回 `*gorm.Association`。

它包含 Error 字段。

```
association := db.Model(&student).
    Association("Courses")

if association.Error != nil {
    log.Fatal(association.Error)
}
```

Append、Delete、Clear、Replace、Find 等操作返回 error，需要检查。

Count() 返回 int64，关联操作中的错误可以通过 Association 的 Error 字段检查。

## 三、关键代码

### 1. 添加关联

```
err := db.Model(&student).
    Association("Courses").
    Append(&java)
```

### 2. 删除指定关联

```
err := db.Model(&student).
    Association("Courses").
    Delete(&mysql)
```

### 3. 清空关联

```
err := db.Model(&student).
    Association("Courses").
    Clear()
```

### 4. 替换关联

```
err := db.Model(&student).
    Association("Courses").
    Replace(&java)
```

### 5. 查询关联

```
var courses []Course

err := db.Model(&student).
    Association("Courses").
    Find(&courses)
```

### 6. 统计关联数量

```
count := db.Model(&student).
    Association("Courses").
    Count()
```

## 四、实际应用

|业务场景|使用方法|
|---|---|
|学生增加选修课程|Append()|
|学生取消某门课程|Delete()|
|学生取消全部选课|Clear()|
|学生重新选择课程|Replace()|
|查询学生选课列表|Find()|
|统计学生选课数量|Count()|

这些操作可以用于：

- 学生选课系统。
    
- 用户角色管理。
    
- 文章标签管理。
    
- 商品分类管理。
    
- 用户权限管理。
    

## 五、易错点

### 1. 源模型没有有效主键

Association Mode 需要通过源模型的主键确定操作对象。

不能直接使用一个 ID 为 0 的空结构体进行关联操作。

### 2. Association 字段名称写错

结构体字段：

```
Courses []Course
```

正确：

```
Association("Courses")
```

### 3. Delete() 删除关联不等于删除记录

```
db.Model(&student).
    Association("Courses").
    Delete(&course)
```

删除关系。

```
db.Delete(&course)
```

删除课程记录，若支持软删除则默认执行软删除。

### 4. Clear() 不会删除关联对象

Clear() 只清除当前模型与关联对象之间的关系。

不会删除所有关联模型。

### 5. Replace() 不会重新创建所有关联对象

Replace() 主要调整关联关系。

原有课程记录仍然保留。

### 6. 忘记检查错误

关联操作可能因为主键、外键、数据库约束等原因失败。

应该检查 Association.Error 和具体操作返回的 error。

## 六、易混淆知识点

|对比|区别|
|---|---|
|Append / Replace|Append 添加关联；Replace 用新关联替换原有关联|
|Delete / Clear|Delete 删除指定关联；Clear 清除全部关联|
|Delete / db.Delete|前者删除关系；后者删除数据库记录|
|Clear / Replace|前者清空；后者清空旧关系并建立新关系|
|Preload / Association.Find|前者查询主模型并预加载关联；后者直接查询关联对象|
|Association / Model|Model 指定操作模型；Association 指定关联字段|
|Count / db.Count|Association.Count 统计关联数量；db.Count 根据指定查询统计记录数量|

## 七、本节知识总结

### 必须掌握的六个方法

|方法|功能|
|---|---|
|Append()|添加关联|
|Delete()|删除指定关联|
|Clear()|清空全部关联|
|Replace()|替换关联|
|Find()|查询关联|
|Count()|统计关联数量|

### 核心代码

```
// 添加关联
db.Model(&student).Association("Courses").Append(&java)

// 删除关联
db.Model(&student).Association("Courses").Delete(&mysql)

// 清空关联
db.Model(&student).Association("Courses").Clear()

// 替换关联
db.Model(&student).Association("Courses").Replace(&java)

// 查询关联
db.Model(&student).Association("Courses").Find(&courses)

// 统计关联
db.Model(&student).Association("Courses").Count()
```

### 核心思想

GORM 的 CRUD 主要负责数据库记录本身的增删改查。

Association Mode 主要负责模型之间关联关系的管理。

必须明确区分：

**删除两个模型之间的关系，不代表删除这两个模型对应的数据库记录。**



<a name="lesson-10"></a>

# 第10课：需求分析、ER图、UML与MVC项目设计

## 一、本节学习目标

掌握从业务需求到后端项目架构设计的基本流程。

主要内容：

- 需求分析与业务规则。
    
- UML 用例图。
    
- ER 图与数据库设计。
    
- UML 类图。
    
- UML 时序图。
    
- 数据流图。
    
- MVC 与项目分层。
    
- Handler、Service、Repository 的职责。
    

## 二、核心知识点

### 1. 需求分析

需求分析的目的是明确系统需要实现什么功能。

图书管理系统主要角色：

- 普通用户。
    
- 管理员。
    

主要功能：

|模块|功能|
|---|---|
|用户模块|注册、登录、个人信息|
|图书模块|新增、删除、修改、查询|
|借阅模块|借书、还书、借阅记录|
|权限模块|普通用户与管理员权限区分|

业务规则比功能列表更具体。

例如：

- 用户必须登录才能借书。
    
- 图书库存必须大于 0。
    
- 借书成功后库存减少。
    
- 归还图书后库存增加。
    
- 不能重复归还。
    
- 只能归还自己的借阅记录。
    

### 2. UML 用例图

UML：Unified Modeling Language，统一建模语言。

用例图主要描述：

谁使用系统，以及他们可以使用什么功能。

核心元素：

- Actor：参与者。
    
- Use Case：用例。
    
- System Boundary：系统边界。
    
- Association：参与者与用例之间的关联。
    

注意：

用例图描述系统功能，不描述数据库表结构。

### 3. ER 图

ER：Entity Relationship，实体关系图。

主要描述：

- Entity：实体。
    
- Attribute：属性。
    
- Relationship：关系。
    

图书管理系统包含三个核心实体：

User：

|字段|含义|
|---|---|
|id|用户 ID|
|username|用户名|
|password_hash|密码哈希|
|role|用户角色|

Book：

|字段|含义|
|---|---|
|id|图书 ID|
|isbn|ISBN|
|title|书名|
|author|作者|
|total_stock|总库存|
|available_stock|可借库存|

BorrowRecord：

|字段|含义|
|---|---|
|id|借阅记录 ID|
|user_id|用户 ID|
|book_id|图书 ID|
|borrowed_at|借阅时间|
|due_at|应归还时间|
|returned_at|实际归还时间|
|status|借阅状态|

实体关系：

- User 与 BorrowRecord：一对多。
    
- Book 与 BorrowRecord：一对多。
    
- User 与 Book：业务上存在多对多关系，通过 BorrowRecord 这个关联实体实现。
    

重要：

当两个实体之间的关系具有额外业务属性时，通常应该将这段关系设计为独立实体。

例如借阅关系具有借阅时间、归还时间和状态。

### 4. UML 类图

类图主要描述软件中的类及其关系。

在 Go 中，可以使用结构体及其关联关系进行建模。

例如：

```
type User struct {
    ID       uint
    Username string
    Role     string
}

type Book struct {
    ID             uint
    Title          string
    AvailableStock int
}

type BorrowRecord struct {
    ID     uint
    UserID uint
    BookID uint
    Status string
}
```

类图可以描述：

- 属性。
    
- 方法。
    
- 类之间的关系。
    

### 5. UML 时序图

时序图描述不同对象或组件之间的交互顺序。

例如借书：

```
用户
 ↓
Router
 ↓
Handler
 ↓
Service
 ↓
Repository
 ↓
MySQL
```

它主要回答：

一个业务请求从发起到完成，系统内部发生了什么？

### 6. 数据流图 DFD

DFD：Data Flow Diagram。

用于描述数据从外部进入系统、经过处理、存储并返回结果的过程。

核心元素：

- 外部实体。
    
- 处理过程。
    
- 数据存储。
    
- 数据流。
    

注意：DFD 不是 UML 图。

### 7. MVC

MVC：

- Model：模型。
    
- View：视图。
    
- Controller：控制器。
    

在 Go 后端 API 中：

|MVC|对应职责|
|---|---|
|Model|数据及业务模型|
|View|JSON 等响应表达|
|Controller|HTTP 请求处理|

实际工程中经常增加 Service 和 Repository。

### 8. 三层业务架构

Handler：

负责 HTTP 请求和响应。

Service：

负责业务逻辑和规则。

Repository：

负责数据库访问。

基本调用关系：

```
Handler
   ↓
Service
   ↓
Repository
   ↓
MySQL
```

Model 提供各层使用的数据结构。

## 三、关键代码

### 1. User 模型

```
type User struct {
    gorm.Model

    Username      string `gorm:"size:50;not null;uniqueIndex"`
    PasswordHash  string `gorm:"not null"`
    Role          string `gorm:"size:20;not null;default:user"`

    BorrowRecords []BorrowRecord
}
```

### 2. Book 模型

```
type Book struct {
    gorm.Model

    ISBN           string `gorm:"size:20;not null;uniqueIndex"`
    Title          string `gorm:"not null"`
    Author         string
    TotalStock     int
    AvailableStock int

    BorrowRecords []BorrowRecord
}
```

### 3. BorrowRecord 模型

```
type BorrowRecord struct {
    gorm.Model

    UserID     uint
    BookID     uint
    BorrowedAt time.Time
    DueAt      time.Time
    ReturnedAt *time.Time
    Status     string

    User User
    Book Book
}
```

说明：

- UserID、BookID 是外键字段。
    
- User、Book 是关联字段。
    
- ReturnedAt 使用指针，可以用 nil 表示尚未归还。
    
- gorm.Model 会引入 ID、CreatedAt、UpdatedAt、DeletedAt 等字段。
    

注意：这些模型是新项目的设计示例，不能不经检查就直接套到已有数据库表中。

## 四、实际应用

图书管理系统目录：

```
library-system/
│
├── main.go
├── config/
├── database/
├── model/
├── repository/
├── service/
├── handler/
└── router/
```

各层职责：

|层|作用|
|---|---|
|Router|注册路由|
|Handler|处理 HTTP 请求|
|Service|处理业务|
|Repository|操作数据库|
|Model|定义数据结构|
|Database|初始化数据库连接|
|Config|管理配置|

实际借书请求：

```
POST /books/3/borrow
```

处理过程：

1. Router 匹配路由。
    
2. Handler 接收请求。
    
3. Handler 调用 Service。
    
4. Service 检查业务规则。
    
5. Service 调用 Repository。
    
6. Repository 使用 GORM 操作 MySQL。
    
7. 结果返回 Handler。
    
8. Handler 返回 JSON。
    

## 五、易错点

### 1. 用例图不等于 ER 图

用例图描述用户能做什么。

ER 图描述数据库存储什么。

### 2. ER 图不等于 UML 类图

ER 图关注数据库实体及其关系。

类图关注软件类、属性、方法及其关系。

### 3. 用户与图书不能简单地只用多对多中间表

如果借阅关系还需要记录借阅时间、归还时间、状态等信息，就应该设计独立的 BorrowRecord 实体。

### 4. Handler 不应该承担全部业务逻辑

Handler 主要处理 HTTP 请求和响应。

复杂业务规则应该放在 Service 中。

### 5. 不要把数据库操作全部写进 Service

可以使用 Repository 封装数据库访问，避免业务逻辑与数据访问紧密耦合。

### 6. gorm.Model 不一定适合所有已有数据库表

gorm.Model 会带来 deleted_at 等字段。

如果已有表没有这些字段，需要根据实际表结构决定是否嵌入 gorm.Model。

## 六、易混淆知识点

|对比|区别|
|---|---|
|UML / ER|UML 是统一建模语言；ER 是实体关系建模|
|用例图 / 类图|前者描述功能；后者描述软件结构|
|类图 / 时序图|前者描述静态结构；后者描述动态交互|
|ER 图 / MySQL 表|前者是概念设计；后者是实际数据库结构|
|MVC Model / GORM Model|前者是架构职责；后者通常指数据库映射模型|
|Handler / Service|前者处理 HTTP；后者处理业务|
|Service / Repository|前者负责业务；后者负责数据访问|
|DFD / 时序图|前者关注数据流动；后者关注对象交互顺序|

## 七、本节知识总结

今天建立了一个完整的系统设计思路：

```
需求分析
   ↓
用例图
   ↓
ER图
   ↓
UML类图、时序图
   ↓
项目目录设计
   ↓
MVC分层
   ↓
开始开发
```

最重要的思想：

**不要拿到需求就直接写代码。先搞清楚业务，再设计数据和系统结构，最后才进入具体实现。**

