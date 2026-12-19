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
	ID       int    `json:"id"`       // 用户 ID
	Username string `json:"username"` // 用户名
	Bio      string `json:"bio"`      // 个人简介
	Wins     int    `json:"wins"`     // 胜场数
	Losses   int    `json:"losses"`   // 败场数
}
type GameRecord struct {
	GameID  string  `json:"game_id"`  // 对局服务提供的唯一对局编号
	BlackID int     `json:"black_id"` // 执黑棋手的用户 ID
	WhiteID int     `json:"white_id"` // 执白棋手的用户 ID
	Result  string  `json:"result"`   // black_win（黑胜）、white_win（白胜）或 draw（和棋）
	Margin  float64 `json:"margin"`   // 目差，胜负局填正数，和棋填 0
}
type Session struct {
	SessionId int       `json:"sessionid"`
	ExpiresAt time.Time `json:"expiresat"`
}
type Change struct {
	Username string `json:"username"` // 用户名
	Bio      string `json:"bio"`      // 个人简介
}

var users = make(map[int]User)
var usernameToInt = make(map[string]int)
var passwords = make(map[int]string)
var gameRecord = make([]GameRecord, 0)
var sessions = make(map[string]Session)
var gamerecord = make(map[string]bool)

const cookiename = "session_id"

var userID = 1

// 注册
func register(c *gin.Context) {
	var req Credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析失败",
		})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || strings.TrimSpace(req.Password) == "" {
		c.JSON(400, gin.H{
			"message": "用户名或密码不能为空",
		})
		return
	}
	if _, exists := usernameToInt[req.Username]; exists {
		c.JSON(409, gin.H{
			"message": "用户名已存在",
		})
		return
	}
	id := userID
	userID++
	usernameToInt[req.Username] = id
	passwords[id] = req.Password
	var user = User{
		ID:       id,
		Username: req.Username,
	}
	users[id] = user
	c.JSON(200, gin.H{
		"message": "注册成功",
		"user":    user,
	})
}

// 生成随机数
func generateid() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// 登录
func login(c *gin.Context) {
	var req Credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析失败",
		})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || strings.TrimSpace(req.Password) == "" {
		c.JSON(400, gin.H{
			"message": "用户名或密码不能为空",
		})
		return
	}
	id, exists := usernameToInt[req.Username]
	if !exists {
		c.JSON(404, gin.H{
			"message": "用户名不存在",
		})
		return
	}
	if passwords[id] != req.Password {
		c.JSON(400, gin.H{
			"message": "密码错误",
		})
		return
	}
	sid, err := generateid()
	if err != nil {
		c.JSON(500, gin.H{
			"message": "生成失败",
		})
		return
	}
	sessions[sid] = Session{
		SessionId: id,
		ExpiresAt: time.Now().Add(2 * time.Hour),
	}
	c.SetCookie(
		cookiename,
		sid,
		7200,
		"/",
		"",
		false,
		true,
	)
	c.JSON(200, gin.H{
		"message": "登录成功",
	})
}

// 退出登录
func logout(c *gin.Context) {
	sid, err := c.Cookie(cookiename)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "请先登录",
		})
		return
	}
	delete(sessions, sid)
	c.SetCookie(
		cookiename,
		"",
		-1,
		"/",
		"",
		false,
		true,
	)
	c.JSON(200, gin.H{
		"message": "退出登录成功",
	})
}

// 登录鉴权中间件
func AuthMiddleware(c *gin.Context) {
	sid, err := c.Cookie(cookiename)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "请先登录",
		})
		c.Abort()
		return
	}
	session, exists := sessions[sid]
	if !exists {
		c.JSON(401, gin.H{
			"message": "sid错误",
		})
		c.Abort()
		return
	}
	if time.Now().After(session.ExpiresAt) {
		c.JSON(401, gin.H{
			"message": "登录状态已失效",
		})
		c.Abort()
		return
	}
	_, exists = users[session.SessionId]
	if !exists {
		c.JSON(404, gin.H{
			"message": "用户不存在",
		})
		c.Abort()
		return
	}
	c.Set("userid", session.SessionId)
	c.Next()
}

// 查询棋手资料
func getPlayer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"message": "查询id失败",
		})
		return
	}
	if id <= 0 {
		c.JSON(400, gin.H{
			"message": "id格式错误",
		})
		return
	}
	user, exists := users[id]
	if !exists {
		c.JSON(404, gin.H{
			"message": "用户不存在",
		})
		return
	}
	c.JSON(200, gin.H{
		"user": user,
	})
}

// 修改棋手资料
func changePlayer(c *gin.Context) {
	var req Change
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"message": "查询id失败",
		})
		return
	}
	if id <= 0 {
		c.JSON(400, gin.H{
			"message": "id格式错误",
		})
		return
	}
	currentid := c.GetInt("userid")
	user, exists := users[currentid]
	if !exists {
		c.JSON(404, gin.H{
			"message": "用户不存在",
		})
		return
	}
	if id != currentid {
		c.JSON(403, gin.H{
			"message": "无权修改他人资料",
		})
		return
	}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析失败",
		})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" {
		c.JSON(400, gin.H{
			"message": "用户名不能为空",
		})
		return
	}
	userid, exists := usernameToInt[req.Username]
	if exists && userid != id {
		c.JSON(409, gin.H{
			"message": "用户名已存在",
		})
		return
	}
	delete(usernameToInt, user.Username)
	user.Bio = req.Bio
	user.Username = req.Username
	users[id] = user
	usernameToInt[req.Username] = id
	c.JSON(200, gin.H{
		"message": "修改成功",
		"user":    user,
	})
}

// 查询棋手历史记录
func history(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"message": "查询id失败",
		})
		return
	}
	if id <= 0 {
		c.JSON(400, gin.H{
			"message": "id格式错误",
		})
		return
	}
	_, exists := users[id]
	if !exists {
		c.JSON(404, gin.H{
			"message": "用户不存在",
		})
		return
	}
	history := make([]GameRecord, 0)
	for _, game := range gameRecord {
		if id == game.WhiteID || id == game.BlackID {
			history = append(history, game)
		}
	}
	c.JSON(200, gin.H{
		"history": history,
	})
}

// 检测密钥中间件
func checkKey(c *gin.Context) {
	expected := os.Getenv("GAME_SERVICE_KEY")
	actual := c.GetHeader("X-Game-Service-Key")
	if expected == "" || expected != actual {
		c.JSON(403, gin.H{
			"message": "密钥错误",
		})
		c.Abort()
		return
	}
	c.Next()
}

// 对局服务上报赛果
func poseRecord(c *gin.Context) {
	var game GameRecord
	err := c.ShouldBindJSON(&game)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}
	if gamerecord[game.GameID] {
		c.JSON(409, gin.H{
			"message": "对局编号已存在",
		})
		return
	}
	black, biackexists := users[game.BlackID]
	white, whiteexists := users[game.WhiteID]
	if !biackexists || !whiteexists {
		c.JSON(404, gin.H{
			"message": "用户不存在",
		})
		return
	}
	switch game.Result {
	case "black_win":
		if game.Margin <= 0 {
			c.JSON(400, gin.H{
				"message": "目差错误",
			})
			return
		}
		black.Wins++
		white.Losses++

	case "white_win":
		if game.Margin <= 0 {
			c.JSON(400, gin.H{
				"message": "目差错误",
			})
			return
		}
		white.Wins++
		black.Losses++

	case "draw":
		if game.Margin != 0 {
			c.JSON(400, gin.H{
				"message": "目差错误",
			})
			return
		}

	default:
		c.JSON(400, gin.H{
			"message": "对局结果错误",
		})
		return
	}
	gamerecord[game.GameID] = true
	gameRecord = append(gameRecord, game)
	c.JSON(200, gin.H{
		"message": "赛果上报成功",
	})

}

//func main() {
// 	r := gin.Default()
// 	r.GET("register", register)
// 	r.POST("login", login)
// 	r.POST("logout", logout)
// 	r.GET("USER/:id", getPlayer)
// 	r.PUT("user/:id", AuthMiddleware, changePlayer)
// 	r.GET("users/:id", history)
// 	r.POST("POSE", checkKey, poseRecord)
// 	r.Run(":8081")
// }
