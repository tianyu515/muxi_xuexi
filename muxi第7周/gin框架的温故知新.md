## 函数前的准备工作
```go
package main

import (
    "crypto/rand"
    "encoding/hex"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
)

type Credentials struct {
    Username string `json:"username"` // 用户名
    Password string `json:"password"` // 密码
}
type User struct {
    ID       int    `json:"id"`       // 用户 ID
    Username string `json:"username"` // 用户名
    Bio      string `json:"bio"`      // 个人简介
    Wins     int    `json:"wins"`     // 胜场数
    Losses   int    `json:"losses"`   // 败场数
}
type GameRecord struct {
    GameID  string  `json:"game_id"`  // 对局服务提供的唯一对局编号
    BlackID int     `json:"black_id"` // 执黑棋手的用户 ID
    WhiteID int     `json:"white_id"` // 执白棋手的用户 ID
    Result  string  `json:"result"`   // black_win（黑胜）、white_win（白胜）或 draw（和棋）
    Margin  float64 `json:"margin"`   // 目差，胜负局填正数，和棋填 0
}
type Session struct {
    SessionId int       `json:"sessionid"`
    ExpiresAt time.Time `json:"expiresat"`
}
type Change struct {
    Username string `json:"username"` // 用户名
    Bio      string `json:"bio"`      // 个人简介
}

var users = make(map[int]User)
var usernameToInt = make(map[string]int)
var passwords = make(map[int]string)
var gameRecord = make([]GameRecord, 0)
var sessions = make(map[string]Session)
var gamerecord = make(map[string]bool)

const cookiename = "session_id"

var userID = 1
```
## 注册
1. 用户名与密码由用户本身决定，那id呢？就按照注册的顺序，从1往后排，通过`id++`实现
2. 在系统中要讲密码与用户信息进行物理隔离，所以对于注册时的密码要单独翟出来，`passwords[int]string`来实现
3. 一套较好的数据设计结构
  ```go
  var users = make(map[int]User)
var usernameToID = make(map[string]int)
var passwords = make(map[int]string)
var sessions = make(map[string]Session)
var gameRecords = make([]GameRecord, 0)
var gameIDs = make(map[string]bool)
  ```
  从用户名到id ，id到结构体，id到密码，进而串联起整个用户的信息
  4. c.JSON(状态码，参数2)第二个参数转成JSON的形式。gin.H就是一个名叫H的map[string]any的缩写。参数2可以是any，结构体，map，字符串，数字等，如果只是单纯返回结构体这些的，而不用把几个零散信息拼在一起，完全不用用gin.H
  5. 在实际后端设计中，是需要使用到strings.TrimSpace()来去除用户名和密码首尾字符串的空格，换行符，指标符的。对于用户名，要返回清理后的用户名，以防有空格；对于密码，只需判断清除后是否为空字符串，无需返回，否则用户下次登不上账号。
  
  ## 登录
  ```go
  func Login(c *gin.Context) {
    var req Credentials
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{
            "message": "JSON解析错误",
        })
        return
    }
    req.Username = strings.TrimSpace(req.Username)
    userID, exists := usernameToID[req.Username]
    if !exists || passwords[userID] != req.Password {
        c.JSON(401, gin.H{
            "message": "用户名或密码错误",
        })
        return
    }
    // 生成随机SessionID
    sid, err := generateSessionID()
    if err != nil {
        c.JSON(500, gin.H{
            "message": "Session生成失败",
        })
        return
    }
    // 保存Session
    sessions[sid] = Session{
        UserID:    userID,
        ExpiresAt: time.Now().Add(2 * time.Hour),
    }
    // 设置Cookie
    c.SetCookie(
        cookieName,
        sid,
        7200,
        "/",
        "",
        false,
        true,
    )
    c.JSON(200, gin.H{
        "message": "登录成功",
        "user":    users[userID],
    })
}
  ```
1. 在真实的实际场景中，用户名是在外部给人看的，而在内部系统都是以id来流转的
    原因：用户名是可以变的，id永不变；用户名可能还有其他字符，用来链接其他很不方便；用户名可能带来安全与歧义
2. `crypto/rand`是用来生成安全随机数的标准库，用法`b := make([]byte,32)  _,err := rand.Read(b)`,`encoding/hex`用来进行16进制字符串与字节间的转换。将32位字节转换成64位字符串`hex.EncodeToString(b)`
3. 在cookie里放sesison来作为登录鉴权，c.SetCookie()包含7个参数。time.Time是time包里的一个表示时间的类型。每次登录浏览器都会带上cookie,从cookie的value到Session,到ID，到用户名和session的时间
4. 最后返回给客户端的是user结构体，而不是简单的用户名。用户可能需要id去做下一步的事，返回用户名造成了信息的重复
## 退出登录
```go
func logout(c *gin.Context){
    sid,err := c.Cookie(cookiename)
    if err == nil {
        delete(sessions,sid)
    }
    c.SetCookie(
        cookiename,
        "",
        -1,
        "/",
        "",
        false,
        true,
    )
    c.JSON(200,gin.H{
        "message" : "退出成功",
    })
}
```
退出登录的关键在于删掉session和cookie,删掉session即删掉sid,删掉cookie即把生效时间改成负数

## 鉴权中间件
```go
func AuthMiddleware() gin.HandlerFunc{
    return func(c *gin.Context) {
    sid,err := c.Cookie(cookiename)
    if err != nil {
    c.JSON(401,gin.H{
            "message" : "请先登录",
    })
    c.Abort()
    return
    }
    session,exists := sessions[sid]
    if !exists {
        c.JSON(401,gin.H{
            "message" : "登录状态失效",
        })
        c.Abort()
        return
    }
    if time.Now().After(session.ExpiresAt) {
        c.JSON(401,gin.H{
            "message" : "session已过期,请重新登录",
        })
        c.Abort()
        return
    }
    _,exists = users[session.UserId]
    if !exists {
        c.JSON(401,gin.H{
            "message" : "用户不存在",
        })
        c.Abort()
        return
    }
    c.Set("userid",session.UserId)
    c.Next()
}
}
```
  1. gin.HandleFunc本身就是后面那个函数
  2. 客户端浏览器携带cookie,服务端先访问这个请求有没有cookie,有cookie的话这个sid是否真的存在，再得到session看是否过期，最后再看没过期的这段时间里，用户是否删掉账号
  3. c.Abort()和return均得留，前者让程序再执行后面的函数
  4. c.Set()是userid写入之后储存在context即c中，方便后面直接读取，免得在进行一大堆核验cookie的操作

## 查询棋手资料
```go
func GetPlayer(c *gin.Context) {
    id,err := strconv.Atoi(c.Param("id"))
    if err != nil || id <= 0 {
        c.JSON(400,gin.H{
            "message" : "请输入正确id",
        })
        return
    }
    user,exists := users[id]
    if !exists {
        c.JSON(400,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    c.JSON(200,gin.H{
        "message" : "查询成功",
        "user" : user,
    })
}
```
1. strconv是一个关于类型转换的标准包，其中Atoi表示从字符串转到int
2. 路径参数和查询参数都是字符串

## 修改资料

![常见 HTTP 状态码及使用场景](assets/Pasted%20image%2020261214204154.png)

```go
func update(c *gin.Context) {
    id,err := strconv.Atoi(c.Param("id"))
    if err != nil || id <= 0 {
        c.JSON(400,gin.H{
            "message" : "请输入正确id",
        })
        return
    }
    currentID := c.GetInt("userid")
    if currentID != id {
        c.JSON(403,gin.H{
            "message" : "无权限修改其他用户",
        })
        return
    }
    user,exists := users[currentID]
    if !exists {
            c.JSON(404,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    var req UpdateProfileRequest
    err = c.ShouldBindJSON(&req)
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "JSON解析错误",
        })
        return
    }
    req.Username = strings.TrimSpace(req.Username)
    if req.Username == "" || usernameToID[req.Username] == id {
        c.JSON(409,gin.H{
            "message" : "用户名重复或不能为空",
        })
        return
    }
    delete(usernameToID,user.Username)
    user.Username = req.Username
    user.Bio = req.Bio
    usernameToID[req.Username] = id
    users[id] = user
    c.JSON(200,gin.H{
        "message" : "修改成功",
        "user" : user,
    })
}
```

## 查看对局记录
```go
func gethistory(c *gin.Context) {
    id,err := strconv.Atoi(c.Param("id"))
    if err != nil || id <= 0 {
        c.JSON(400,gin.H{
            "message" : "请输入正确id",
        })
        return
    }
    _,exists := users[id]
    if !exists {
            c.JSON(404,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    history := make([]GameRecord,0)
    for _,game := range gamerecord {
        if game.BlackID == id || game.WhiteID == id {
            history = append(history,game)
        }
    }
    c.JSON(200,gin.H{
        "id" : id,
        "history" : history,
    })
}
```
1. 后面有对局记录函数，所以每进行一轮对局，都会被写进gamerecord里，进而遍历它来找到对应id的对局记录

## 对局服务上传对局赛果
```go
func GameServiceAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 获取本地设置的密钥
        expected := os.Getenv("GAME_SERVICE_KEY")
        // 没有设置环境变量时，使用本地测试密钥
        if expected == "" {
            expected = "<本地测试密钥>"
        }
        // 获取对局服务请求头携带的密钥
        actual := c.GetHeader("X-Game-Service-Key")
        if actual != expected {
            c.JSON(401, gin.H{
                "message": "密钥错误，无权上报赛果",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}
```
```go
func ReportGame(c *gin.Context) {
    var game GameRecord
    if err := c.ShouldBindJSON(&game); err != nil {
        c.JSON(400, gin.H{
            "message": "JSON解析错误",
        })
        return
    }
    game.GameID = strings.TrimSpace(game.GameID)
    if game.GameID == "" {
        c.JSON(400, gin.H{
            "message": "对局ID不能为空",
        })
        return
    }
    if game.BlackID <= 0 || game.WhiteID <= 0 || game.BlackID == game.WhiteID {
        c.JSON(400, gin.H{
            "message": "棋手ID不合法",
        })
        return
    }
    // 检查双方棋手是否存在
    black, blackExists := users[game.BlackID]
    white, whiteExists := users[game.WhiteID]
    if !blackExists || !whiteExists {
        c.JSON(404, gin.H{
            "message": "棋手不存在",
        })
        return
    }
    // 防止同一局比赛重复上报
    if gameIDs[game.GameID] {
        c.JSON(409, gin.H{
            "message": "该对局已经记录",
        })
        return
    }
    // 根据比赛结果更新胜负场次
    switch game.Result {
    case "black_win":
        if game.Margin <= 0 {
            c.JSON(400, gin.H{
                "message": "胜负局目差必须为正数",
            })
            return
        }
        black.Wins++
        white.Losses++
    case "white_win":
        if game.Margin <= 0 {
            c.JSON(400, gin.H{
                "message": "胜负局目差必须为正数",
            })
            return
        }
        white.Wins++
        black.Losses++
    case "draw":
        if game.Margin != 0 {
            c.JSON(400, gin.H{
                "message": "和棋目差必须为0",
            })
            return
        }
    default:
        c.JSON(400, gin.H{
            "message": "比赛结果不合法",
        })
        return
    }
    // 保存更新后的用户信息
    users[black.ID] = black
    users[white.ID] = white
    // 保存比赛记录
    gameRecords = append(gameRecords, game)
    gameIDs[game.GameID] = true
    c.JSON(201, gin.H{
        "message": "赛果记录成功",
        "game":    game,
        "black":   black,
        "white":   white,
    })
}
```
1. 环境变量并不是写在代码里面，而是在操作系统层面
 ```
 # Windows PowerShell
$env:GAME_SERVICE_KEY="<你的服务密钥>"
go run .
 ```
 2. 在这个功能中，对局服务是一个程序，也是一个客户端，来向用户系统发请求上传对局记录。在用户系统接受之前，先要去验证对于服务发送的密钥和本地密钥是否一致
 3. 在go的语法中，case后面是可以跟字符串的

## 主函数
```go
func main() {
    r := gin.Default()
    r.GET("register", register)
    r.POST("login", login)
    r.POST("logout", logout)
    r.GET("USER/:id", getPlayer)
    r.PUT("user/:id", AuthMiddleware, changePlayer)
    r.GET("users/:id", history)
    r.POST("POSE", checkKey, poseRecord)
    r.Run(":8081")
}
```

## 注意事项
用全局 map 存数据，密码是明文，也没有并发保护。Gin 会并发处理多个请求，真在线上运行时同时写 map 有崩溃风险。

## gin与mysql的简单结合（注册）
```go
package main

import (
    "database/sql"
    //"errors"
    "log"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
    _ "github.com/go-sql-driver/mysql"
)
type Credential struct {
    Username string `json:"username"` // 用户名
    Password string `json:"password"` // 密码
}
var db *sql.DB

func register1(c *gin.Context) {
    var req Credential
    err := c.ShouldBindJSON(&req)
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "JSON解析失败",
        })
        return
    }
    req.Username = strings.TrimSpace(req.Username)
    if req.Username == "" || strings.TrimSpace(req.Password) == "" {
        c.JSON(400,gin.H{
            "message" : "用户名或密码不能为空",
        })
        return
    }
    result,err := db.Exec(
        "INSERT INTO user_ (username,password,wins,loses) VALUES(?,?,?,?)",
        req.Username,
        req.Password,
        0,
        0,
    )
    if err != nil {
        log.Println("写入数据失败",err)
        c.JSON(500,gin.H{
            "message" : "写入失败",
        })
        return
    }
    row,err := result.LastInsertId()
    if err != nil {
        log.Println(err)
        c.JSON(500,gin.H{
            "message" : "查询失败",
        })
        return
    }
    log.Println(row)
    c.JSON(200,gin.H{
        "message" : "注册成功",
    })
}

func main() {
    var err error
    dsn := os.Getenv("mysql_dsn")
    db,err = sql.Open("mysql",dsn)
    if err != nil {
        log.Println(err)
        return
    }
    err = db.Ping()
    if err != nil {
        log.Fatal("连接失败",err)
    }
    defer db.Close()
    r := gin.Default()
    r.POST("/register",register1)
    r.Run(":8081")
}
```
**注意事项**：
- 在后端中一个程序只会开一个连接池db,而大多数的功能函数都需要用到，所以得在函数体外面去声明一个`*sql.DB`类型的全局变量。在main函数中去初始化db,且要单独定义err变量，防止在main中又定义了一个局部db
- 对于dsn中的密码，不能明文写在代码里，可以保存在环境变量里。通过`$env:mysql_dsn=""`来定义的环境变量不是永久的，关了终端就没了。在同一个终端去定义，去使用