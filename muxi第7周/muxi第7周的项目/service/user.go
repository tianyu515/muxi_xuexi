package service

import (
	"errors"
	"log"
	"strings"
    "library_system/repository"
	"github.com/alexedwards/argon2id"
	"library_system/model"
	//"fmt"
	"time"
)

type RegisterRecord struct{
	Username string `json:"username"`
	Password string `json:"password"`
}

//注册
func Register(req RegisterRecord) (string,error) {
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || strings.TrimSpace(req.Password) == "" {
		err := errors.New("用户名或密码不能为空")
		return "",err
	}
	hash,err :=  argon2id.CreateHash(req.Password,argon2id.DefaultParams)
	if err != nil {
		log.Fatal("哈希算法处理失败",err)
	}
    user := model.User{
		UserName : req.Username,
        Role : "user",
		PasswordHash: hash,
	}
	err = repository.CreateUser(&user)
	if err != nil {
		log.Fatal("插入更新失败",err)
	}
	return req.Username,nil
}

//登录
func Login(req RegisterRecord) (string,error) {
	users := model.User{
		UserName : req.Username,
	}
	err := repository.First(&users)
	if err != nil {
		return "",err
	}
	match,err :=  argon2id.ComparePasswordAndHash(req.Password,users.PasswordHash)
	if !match || err == nil {
		return "",err
	}
    Sid,err := GenerateID()
	if err != nil {
		return "",err
	}
	Sessions[Sid] = Session{
		SessionName: req.Username,
		ExpireAt: time.Now().Add(2 * time.Hour),
	}
	return Sid,nil
}

//检查是否为管理员
func CheckIsAdmin(user model.User) error{
	return repository.CheckIsAdmin(user.UserName,&user)
}