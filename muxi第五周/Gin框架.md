# 1.Gin框架基础

```go
package main

import(
    "github.com/gin-gonic/gin"
)

func hello(c *gin.Context) {
    c.String(200,"Hello,World")
}

func main() {
    r := gin.Default()//创建一个 Gin 路由引擎。你可以暂时理解成：创建一个负责接收请求、分配路由的服务器对象。
    r.GET("/hello",hello)
    r.POST("/hello",hello)
    r.Run(":8080")//启动服务器，在某个端口监听
}
```

- 首先gin框架是一个第三方包，所以需要先通过`go mod init 文件名`, 去创建并初始化go mod文件，再通过`go get github.com/gin-gonic/gin` 来引入这个gin框架
- 这个 `c` 就是 Gin 提供的请求上下文。它把处理一次 HTTP 请求时经常用到的东西封装在了一起。
- c.String("200","")就是原生的w.WriteHeader(),可以直接写入状态码
- c.GET(),c.POST(),gin可以直接通过请求方法来设置路由
- c.Default()可以直接


# 2.Gin 接收和处理 HTTP 请求

```go
type User struct{
    Username string `json:"username"`
    Password string `json:"password"`
}

func register(c *gin.Context) {
    var user User
    err := c.ShouldBindJSON(&user)
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "JSON解析错误",
        })
    }
    c.JSON(200,gin.H{
        "message" : "注册成功",
        "username" : user.Username,
    })
}

func getUser(c *gin.Context) {
    id := c.Param("id")//获得路径参数
    page := c.Query("page")//获得查询参数
    c.JSON(200,gin.H{
        "id" : id,
        "page" : page,
    })
}

func main() {
    r := gin.Default()
    r.POST("/user/:id",getUser)
    r.POST("/register",register)
    r.Run(":8080")
}
```

- c.ShouldBindJSON把客户端发来的信息从JSON解析为结构体并传到变量地址里
- c.GetHeader()从请求头中获取信息

# 3.Gin 中间件（Middleware）与登录鉴权
**中间件**：在请求到达真正的业务处理函数之前，先执行的一段公共代码（复用公共逻辑）

```go
package main

import(
    "encoding/hex"
    "time"
    "crypto/rand"
    "github.com/gin-gonic/gin"
    "strconv"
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

type Session struct{
    UserID int `json:"userid"`
    ExpiresAt time.Time  `json:"expiresat"`
}

type  ChangeDetail struct{
    Username string    `json:"string"`
    Bio      string `json:"bio"`
}

var users = make(map[int]User)

var usernameToint = make(map[string]int)

var passwords = make(map[int]string)

var sessions = make(map[string]Session)

var gameRecords = make([]GameRecord,0)

var nextuserID = 1
//生成安全的sessionID

func generateSessionID() (string,error) {
    b := make([]byte,32)
    _,err := rand.Read(b)
    if err != nil {
        return  "",err
    }
    return hex.EncodeToString(b),nil
}
//注册

func Register(c *gin.Context) {
    var rep Credentials
    err := c.ShouldBindJSON(&rep)
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "JSON解析失败",
        })
        return
    }
    //用户名是否重复
    if _,exists := usernameToint[rep.Username];exists {
    c.JSON(400,gin.H{
            "message" : "用户名存在",
        })
        return
    }
    id := nextuserID
    nextuserID++
    user := User{
        Username: rep.Username,
        ID : id,
    }
    users[id] = user
    usernameToint[rep.Username] = id
    passwords[id] = rep.Password
    c.JSON(200,gin.H{
            "message" : "注册成功",
            "username" : rep,
        })
}
//登录

func Login(c *gin.Context) {
   var rep Credentials
    err := c.ShouldBindJSON(&rep)
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "JSON解析失败",
        })
        return
    }
    userid,exists := usernameToint[rep.Username]
    if !exists || rep.Password != passwords[userid] {
        c.JSON(400,gin.H{
            "message" : "用户名或密码错误",
        })
        return
    }
    sessionID,err := generateSessionID()
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "session生成失败",
        })
        return
    }
    sessions[sessionID] = Session{
        UserID: userid,
        ExpiresAt: time.Now().Add(10 * time.Minute),
    }
    c.SetCookie("session_id",sessionID,600,"/","",false,true)
    c.JSON(200,gin.H{
            "message" : "登录成功",
        })
}
//退出登录

func Logout(c *gin.Context) {
    cookie,err := c.Cookie("session_id")
    if err == nil {
        delete(sessions,cookie)
        c.SetCookie("session_id","",-1,"/","",false,true)
    }
    c.JSON(200,gin.H{
            "message" : "退出登录成功",
        })
}
//中间件

func MyMiddleware(c *gin.Context) {
    cookie,err := c.Cookie("session_id")
    if err != nil {
        c.JSON(400,gin.H{
            "message" : "用户未登录",
        })
        return
    }
    session,exists := sessions[cookie]
    if !exists {
        c.JSON(400,gin.H{
            "message" : "登录状态已失效",
        })
        return
    }
    if time.Now().After(session.ExpiresAt) {
        delete(sessions,cookie)
        c.SetCookie("session_id","",-1,"/","",false,true)
        c.Abort()
        return
    }
    if _,exists := users[session.UserID];!exists {
        c.JSON(400,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    c.Set("userid",session.UserID)
    c.Next()
}
//查询棋手资料

func GetPlayer(c *gin.Context) {
    currentID,err := strconv.Atoi(c.Param("id"))
    if err != nil || currentID <= 0{
        c.JSON(400,gin.H{
            "message" : "读取用户失败",
        })
        return
    }
    user,exists := users[currentID];
    if !exists {
        c.JSON(400,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    c.JSON(200,gin.H{
            "message" : user,
        })
        return
}
//修改棋手资料

func UpdatePlayer(c *gin.Context) {
    var rep ChangeDetail
    currentID,err := strconv.Atoi(c.Param("id"))
    if err != nil || currentID <= 0{
        c.JSON(400,gin.H{
            "message" : "读取用户失败",
        })
        return
    }
    id := c.GetInt("userid")
    if id != currentID {
        c.JSON(400,gin.H{
            "message" : "不能修改他人资料",
        })
        return
    }
    user,exists := users[currentID];
    if !exists {
        c.JSON(400,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    ownerID,exists := usernameToint[rep.Username]
    if exists && ownerID != id {
        c.JSON(400,gin.H{
            "message" : "用户名已存在",
        })
        return
    }
    delete(usernameToint,user.Username)
    user.Username = rep.Username
    user.Bio = rep.Bio
    users[id] = user
    usernameToint[user.Username] = id
    c.JSON(200,gin.H{
            "message" : "修改成功",
        })
        return
}
//查询棋手对局历史

func GetGameHistory(c *gin.Context) {
    id,err := strconv.Atoi(c.Param("id"))
    if err != nil || id <= 0{
        c.JSON(400,gin.H{
            "message" : "读取用户失败",
        })
        return
    }
    _,exists := users[id];
    if !exists {
        c.JSON(400,gin.H{
            "message" : "用户不存在",
        })
        return
    }
    history := make([]GameRecord,0)
    for _,game := range gameRecords {
        if id == game.BlackID || id == game.WhiteID {
            history = append(history,game)
            return
        }
    }
    c.JSON(200,gin.H{
            "message" : history,
        })
        return
}
```
