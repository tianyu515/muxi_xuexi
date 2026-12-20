package repository
import(
	"library_system/model"
	//"log"
	//"errors"
)

func CreateUser(user *model.User) error{
	return db.Create(user).Error
}
func CreateAdmin() error{
	user := model.User{
		UserName: "lemon",
		Role : "admin",
	}
	result := db.Create(&user)
	if result.Error != nil {
		return result.Error
	}
	return nil

}
func First(user *model.User) error{
	result := db.Where("username = ?",user.UserName).First(user)
	return result.Error
}

func CheckIsAdmin(name string,user *model.User) error{
	return db.Where("username = ?",name).First(user).Error
}